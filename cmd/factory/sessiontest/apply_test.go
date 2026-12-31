package sessiontest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

const applyNoJudge = applyOn + "judges: []\n"

// applyFail puts a gh before the fixture's that fails every comment posted
// while $GH_DIR/post.fail exists.
func (f *applyFix) applyFail(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
case "$*" in *"-X POST"*comments*) [ -f "$GH_DIR/post.fail" ] && { echo "HTTP 502" >&2; exit 1; } ;; esac
PATH=${PATH#*:}; exec gh "$@"
`
	if err := testbin.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, kv := range f.env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.env[i] = "PATH=" + dir + string(os.PathListSeparator) + p
		}
	}
	plugWrite(t, filepath.Join(f.gh, "post.fail"), "")
}

func (f *applyFix) applyWorktree() string {
	return filepath.Join(filepath.Dir(f.repo), "repo-worktrees", "T-1")
}

func TestApplyResumes(t *testing.T) {
	t.Parallel()
	for _, claimed := range []bool{false, true} {
		t.Run(fmt.Sprintf("a comment the forge refused after the push is posted by the next step with no session, commit or pull request more (claimed %v)", claimed), func(t *testing.T) {
			t.Parallel()
			status := "pending"
			var f *applyFix
			if claimed {
				status = "in-progress"
				f = inFlight(t, applyNoJudge, nil, map[string]string{planPath: onePlan})
			} else {
				f = agreed(t, applyNoJudge, status, nil)
			}
			f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem(status))}, "", "")
			f.applyFail(t)
			before := f.refs(t)
			_, _ = f.discuss(t, "T-1")
			pushed, ran := f.refs(t), len(f.sessions(t))
			if pushed == before || len(f.posted(t)) != 0 {
				t.Fatalf("want the change pushed and nothing posted; posted %q", f.posted(t))
			}
			if err := os.Remove(filepath.Join(f.gh, "post.fail")); err != nil {
				t.Fatal(err)
			}
			all, err := f.discuss(t, "T-1")
			if err != nil {
				t.Errorf("the next step: %v\n%s", err, all)
			}
			if now := f.refs(t); now != pushed || len(f.sessions(t)) != ran {
				t.Errorf("the next step pushed or started a session:\n%s\nwas\n%s\n%s", now, pushed, all)
			}
			link := "https://forge.test/pr/100"
			if claimed {
				link = "https://forge.test/commit/" + f.tip(t, "feat/T-1-x")
			} else {
				f.onePR(t, all)
			}
			f.wantApplied(t, 11, link, all)
		})
	}
}

func TestApplyPending(t *testing.T) {
	t.Parallel()
	pendingAt := func(t *testing.T, at string) *applyFix {
		f := agreed(t, applyNoJudge, "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		env := f.env
		f.env = append(slices.Clone(env), "GIT_COMMITTER_DATE="+at) // the change's commit
		if all, err := f.discuss(t, "T-1"); err != nil {
			t.Fatalf("the step: %v\n%s", err, all)
		}
		f.env = env
		return f
	}

	pending := func(t *testing.T) *applyFix { return pendingAt(t, "2026-11-20T12:00:00Z") }

	t.Run("a run leaves a change just pushed until the forge can have started its checks", func(t *testing.T) {
		t.Parallel()
		f := pendingAt(t, time.Now().UTC().Format(time.RFC3339))
		f.base(t, map[string]string{"docs/work-items/T-2.md": noIssue(discussItem("T-2", "parked", "low", 0, `"AC-1 x"`))})
		main := f.tip(t, "main")
		_, all, _ := f.factory(t, "waiting until", "run", "--max", "3")
		if f.tip(t, "main") != main || !strings.Contains(all, "may not have started") {
			t.Errorf("merged, or does not say what it waits for\n%s", all)
		}
	})

	t.Run("claim refuses an item whose agreed change is not merged and names its pull request, and claims it once that is closed", func(t *testing.T) {
		t.Parallel()
		f := pending(t)
		before, pr := f.refs(t), f.onePR(t, "")
		_, all, err := f.factory(t, "", "claim", "T-1")
		if err == nil || !strings.Contains(all, pr.url) || f.refs(t) != before {
			t.Fatalf("claim (%v) did not refuse naming %s\n%s", err, pr.url, all)
		}
		plugWrite(t, filepath.Join(f.gh, "prs", pr.n, "state"), "CLOSED\n")
		if _, all, err = f.factory(t, "", "claim", "T-1"); err != nil {
			t.Errorf("claim after the close: %v\n%s", err, all)
		}
	})

	t.Run("a second change while the first is not merged applies nothing and names the first", func(t *testing.T) {
		t.Parallel()
		f := pending(t)
		before := f.refs(t)
		f.say(t, 11, "OWNER", "And make it low priority.")
		all, _ := f.discuss(t, "T-1")
		posted := f.posted(t)
		if f.refs(t) != before || len(posted) != 2 || !strings.Contains(posted[1], "not applied") || !strings.Contains(posted[1], "https://forge.test/pr/100") {
			t.Errorf("posted %q, want a second comment that names the first pull request\n%s", posted, all)
		}
	})

	t.Run("a comment nobody has answered keeps the change from merging", func(t *testing.T) {
		t.Parallel()
		f := pending(t)
		main := f.tip(t, "main")
		f.say(t, 11, "OWNER", "Wait, not yet.")
		_, all, _ := f.factory(t, "", "merge", "T-1")
		if f.tip(t, "main") != main || !strings.Contains(all, "a reply is owed on issue #11") {
			t.Errorf("merged, or does not say why not\n%s", all)
		}
	})

	t.Run("a run with nothing else to do waits for a running check and says what the item waits for", func(t *testing.T) {
		t.Parallel()
		f := pending(t)
		f.base(t, map[string]string{"docs/work-items/T-2.md": noIssue(discussItem("T-2", "parked", "low", 0, `"AC-1 x"`))})
		f.checks(t, "IN_PROGRESS", "")
		_, all, _ := f.factory(t, "waiting until", "run", "--max", "3")
		for _, w := range []string{"T-1 waits: its agreed change is in https://forge.test/pr/100", "waiting until", "still runs"} {
			if !strings.Contains(all, w) {
				t.Errorf("the run does not say %q\n%s", w, all)
			}
		}
		f.checks(t, "COMPLETED", "FAILURE")
		_, all, err := f.factory(t, "", "run", "--max", "3")
		if err != nil || strings.Contains(all, "waiting until") {
			t.Errorf("the run (%v) waits for a red check\n%s", err, all)
		}
	})
}

func TestApplyClaimedClone(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) *applyFix {
		f := inFlight(t, applyNoJudge, nil, map[string]string{planPath: onePlan})
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("in-progress"))}, "", "")
		plugGit(t, f.repo, "worktree", "add", "-q", f.applyWorktree(), "feat/T-1-x")
		return f
	}

	t.Run("the item's worktree follows the pushed commit and keeps uncommitted work in other files", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		notes := filepath.Join(f.applyWorktree(), "notes.txt")
		plugWrite(t, notes, "mine\n")
		all, err := f.discuss(t, "T-1")
		if err != nil {
			t.Fatalf("the step: %v\n%s", err, all)
		}
		b, err := os.ReadFile(filepath.Join(f.applyWorktree(), itemPath))
		if err != nil || !strings.Contains(string(b), "kestrel") {
			t.Errorf("the worktree's item lacks the change (%v):\n%s", err, b)
		}
		if _, err := os.Stat(filepath.Join(f.applyWorktree(), planPath)); err == nil {
			t.Error("the worktree still holds the old plan")
		}
		if b, _ := os.ReadFile(notes); string(b) != "mine\n" {
			t.Errorf("the uncommitted file reads %q", b)
		}
	})

	t.Run("an uncommitted change to the item in its worktree, or a local branch that diverged, applies nothing and says so", func(t *testing.T) {
		t.Parallel()
		for name, spoil := range map[string]func(f *applyFix){
			"uncommitted": func(f *applyFix) {
				plugWrite(t, filepath.Join(f.applyWorktree(), itemPath), paperItem("in-progress")+"\nMine.\n")
			},
			"lacks": func(f *applyFix) {
				wt := f.applyWorktree()
				plugWrite(t, filepath.Join(wt, "a.txt"), "pushed\n")
				plugGit(t, wt, "add", "-A")
				plugGit(t, wt, "commit", "-qm", "pushed")
				plugGit(t, wt, "push", "-q", "origin", "feat/T-1-x")
				plugGit(t, wt, "reset", "-q", "--hard", "HEAD~1")
				plugWrite(t, filepath.Join(wt, "b.txt"), "local\n")
				plugGit(t, wt, "add", "-A")
				plugGit(t, wt, "commit", "-qm", "local")
			},
		} {
			f := setup(t)
			spoil(f)
			before := f.refs(t)
			all, _ := f.discuss(t, "T-1")
			f.wantUntouched(t, before, all)
			if got := f.posted(t); len(got) != 1 || !strings.Contains(got[0], "not applied") || !strings.Contains(got[0], name) {
				t.Errorf("%s: posted %q\n%s", name, got, all)
			}
		}
	})
}

func TestApplyRefusals(t *testing.T) {
	t.Parallel()
	item := paperItem("pending")
	for _, c := range []struct {
		name, body, decision, says string
	}{
		{"another issue", strings.Replace(onPaper(item), "issue: 11", "issue: 12", 1), "", "issue:"},
		{"a status a discussion may not set", strings.Replace(onPaper(item), "status: pending", "status: done", 1), "", "status:"},
		{"another id", strings.Replace(onPaper(item), "id: T-1", "id: T-9", 1), "", "T-9"},
		{"frontmatter that does not parse", strings.Replace(onPaper(item), "acceptance: [", "acceptance: [[", 1), "", "does not parse"},
		{"a factory marker in its decision", onPaper(item), "Paper. <!-- factory:covered T-2 -->", "marker"},
	} {
		t.Run("an edit with "+c.name+" is refused and told to the session, and nothing is posted", func(t *testing.T) {
			t.Parallel()
			f := agreed(t, applyNoJudge, "pending", nil)
			f.applies(t, "T-1", 11, map[string]string{itemPath: c.body}, "", c.decision)
			before := f.refs(t)
			all, err := f.discuss(t, "T-1")
			f.wantUntouched(t, before, all)
			if got := f.posted(t); err == nil || len(got) != 0 || !strings.Contains(all, c.says) {
				t.Errorf("the step (%v) posted %q, want a refusal that says %q\n%s", err, got, c.says, all)
			}
		})
	}

	t.Run("where decisions are one file, a decision is refused and the edit alone is applied", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, strings.Replace(applyNoJudge, "decisions: docs/decisions", "decisions: docs/decisions.md", 1), "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(item)}, "", theCall)
		before := f.refs(t)
		all, err := f.discuss(t, "T-1")
		f.wantUntouched(t, before, all)
		if err == nil || !strings.Contains(all, "keeps no decision files") {
			t.Errorf("the step (%v) does not refuse the decision\n%s", err, all)
		}
		if err := os.Remove(filepath.Join(f.out, "reply/T-1/decision")); err != nil {
			t.Fatal(err)
		}
		all, _ = f.discuss(t, "T-1")
		f.onePR(t, all)
	})

	t.Run("parking an item is applied, and an unclaimed item's changed text drops the base's plan", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, applyNoJudge, "pending", map[string]string{planPath: onePlan})
		f.applies(t, "T-1", 11, map[string]string{itemPath: strings.Replace(onPaper(item), "status: pending", "status: parked", 1)}, "", "")
		main := f.tip(t, "main")
		all, _ := f.discuss(t, "T-1")
		want := []string{"D " + planPath, "M " + itemPath}
		if got := f.changed(t, main, f.onePR(t, all).head); !slices.Equal(got, want) {
			t.Errorf("the pull request changes %q, want %q", got, want)
		}
	})
}

func TestApplyBrief(t *testing.T) {
	t.Parallel()
	t.Run("a reply's brief names the one file to edit where the id stands, and the criteria a test names", func(t *testing.T) {
		t.Parallel()
		decisions := map[string]string{"docs/decisions/D-1.md": discussDecision, "docs/decisions/D-2.md": discussCited}
		unclaimed, done := agreed(t, applyNoJudge, "pending", nil), agreed(t, applyNoJudge, "done", nil)
		work := built(t, false)
		decided := applySetup(t, applyNoJudge, decisions)
		decided.issue(t, 12, "OWNER", "the ledger")
		decided.say(t, 12, "OWNER", "<!-- factory:covered D-1 -->\nNo.")
		for _, c := range []struct {
			f         *applyFix
			id        string
			has, lack string
		}{
			{unclaimed, "T-1", "Edit `" + itemPath + "`", "new-item.md"},
			{work, "T-1", "Tests already name AC-1", "new-item.md"},
			{done, "T-1", "`" + newItemPath + "`", "Edit `"},
			{decided, "D-1", "Edit no file.", "Edit `"},
		} {
			_, all, err := c.f.factory(t, "", "brief", c.id, "--step", "discuss")
			_, where, _ := strings.Cut(all, "### Where a change goes")
			if err != nil || !strings.Contains(where, c.has) || strings.Contains(where, c.lack) {
				t.Errorf("%s (%v): want %q and not %q in:\n%s", c.id, err, c.has, c.lack, where)
			}
		}
	})
}

// applyShipSays has the owner's comment arrive during T-1's first ship
// session.
func (f *applyFix) applyShipSays(t *testing.T, body string) {
	t.Helper()
	writeComment(t, filepath.Join(f.out, "shipsay"), "OWNER", body, time.Now())
	dir := t.TempDir()
	script := `#!/bin/sh
p=$(mktemp); cat > "$p"
if head -1 "$p" | grep -q sf-ship && [ -d "$OUT/shipsay" ]; then
  mv "$OUT/shipsay" "$GH_DIR/issues/11/c/1900"; echo 1900 > "$GH_DIR/seq"
fi
PATH=${PATH#*:}; claude "$@" < "$p"; rm -f "$p"
`
	if err := testbin.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, kv := range f.env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.env[i] = "PATH=" + dir + string(os.PathListSeparator) + p
		}
	}
}

func TestApplyReview(t *testing.T) {
	t.Parallel()

	t.Run("claim sees a later agreed change behind an earlier one whose pull request was closed", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, applyNoJudge, "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		_, _ = f.discuss(t, "T-1")
		plugWrite(t, filepath.Join(f.gh, "prs", f.onePR(t, "").n, "state"), "CLOSED\n")
		f.say(t, 11, "OWNER", "After all, yes.")
		all, _ := f.discuss(t, "T-1")
		if l := f.prs(t); len(l) != 2 {
			t.Fatalf("pull requests %v, want a second\n%s", l, all)
		}
		if _, all, err := f.factory(t, "", "claim", "T-1"); err == nil || !strings.Contains(all, "https://forge.test/pr/101") {
			t.Errorf("claim (%v) does not name the second pull request\n%s", err, all)
		}
	})

	t.Run("offline merges no agreed change, by run or merge", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, applyNoJudge, "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		_, _ = f.discuss(t, "T-1")
		f.say(t, 11, "OWNER", "Wait, not yet.")
		main := f.tip(t, "main")
		_, all, _ := f.factory(t, "", "--offline", "merge", "T-1")
		_, more, _ := f.factory(t, "", "--offline", "run", "--max", "1")
		if f.tip(t, "main") != main {
			t.Errorf("merged\n%s%s", all, more)
		}
	})

	t.Run("a comment that came while the session wrote is read before a claimed item's branch is touched", func(t *testing.T) {
		t.Parallel()
		f := inFlight(t, applyNoJudge, nil, map[string]string{planPath: onePlan})
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("in-progress"))}, "", "")
		writeComment(t, filepath.Join(f.out, "reply/T-1/late"), "OWNER", "Wait, don't.", time.Now())
		before := f.refs(t)
		all, _ := f.discuss(t, "T-1")
		f.wantUntouched(t, before, all)
		if got := f.posted(t); len(got) != 1 || !strings.Contains(got[0], "not applied") {
			t.Errorf("posted %q, want one that says it was not applied\n%s", got, all)
		}
		wantList(t, "the replies owed", nexts(f.rows(t), "sf-discuss"), []string{"T-1 #11"})
	})

	t.Run("a filter the session configured runs no command when its edits are read", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, applyNoJudge, "pending", nil)
		mark := filepath.Join(t.TempDir(), "ran")
		script := "git config filter.x.clean 'touch " + mark + "; cat'\ngit config filter.x.required true\necho '* filter=x' > .gitattributes\necho '// x' >> main.go\n"
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, script, "")
		before := f.refs(t)
		all, _ := f.discuss(t, "T-1")
		f.wantUntouched(t, before, all)
		if _, err := os.Stat(mark); err == nil {
			t.Error("the filter's command ran")
		}
		if got := f.posted(t); len(got) != 1 || !strings.Contains(got[0], ".gitattributes") || !strings.Contains(got[0], "main.go") {
			t.Errorf("posted %q, want the two paths named\n%s", got, all)
		}
	})

	t.Run("a ship the owner's comment held is tried again in the same run once the comment is answered", func(t *testing.T) {
		t.Parallel()
		f := inFlight(t, applyNoJudge, nil, map[string]string{
			itemPath: paperItem("done"), "main.go": "package main\n\n// mails\n", "main_test.go": "package main\n\n// T-1 AC-1: the till mails a receipt\n",
		})
		f.say(t, 11, "OWNER", "factory: answer\n\nIt mails.")
		f.open(t, "feat/T-1-x", "It mails.")
		f.applyShipSays(t, "What does this cost?")
		f.reply(t, "T-1", 11, "factory: answer\n\nNothing.")
		_, all, _ := f.factory(t, "", "run", "--max", "3")
		if got := ofID(f.sessions(t), "T-1"); len(got) != 3 || got[1] != "sf-discuss T-1" || got[2] != "sf-ship T-1" {
			t.Errorf("T-1's sessions %q, want ship, discuss, ship\n%s", got, all)
		}
	})

	t.Run("an item filed on the default branch after its group's branch was cut gets its change there", func(t *testing.T) {
		t.Parallel()
		group := applyNoJudge + "item_base: {field: epic, ref: \"origin/epic/{value}\", pattern: \"[a-z]+\"}\n"
		f := agreed(t, group, "pending", nil)
		plugGit(t, f.repo, "push", "-q", "origin", "main:refs/heads/epic/x")
		file := strings.Replace(discussItem("T-9", "pending", "high", 19, `"AC-1 the till mails a receipt"`), "issue: 19\n", "issue: 19\nepic: x\n", 1)
		f.base(t, map[string]string{"docs/work-items/T-9.md": file})
		f.issue(t, 19, "OWNER", "receipts")
		f.say(t, 19, "OWNER", "On paper.")
		f.applies(t, "T-9", 19, map[string]string{"docs/work-items/T-9.md": onPaper(file)}, "", "")
		all, err := f.discuss(t, "T-9")
		if pr := f.onePR(t, all); err != nil || pr.base != "main" {
			t.Errorf("(%v) the pull request is %+v, want it into main\n%s", err, pr, all)
		}
		if _, all, _ = f.factory(t, "", "merge", "T-9"); f.onePR(t, all).state != "MERGED" {
			t.Errorf("factory merge T-9 did not merge it\n%s", all)
		}
	})
}

// applyOpened dates every issue of the forge's GraphQL listing at, and
// titles issue n.
func (f *applyFix) applyOpened(t *testing.T, n int, title, at string) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
PATH=${PATH#*:}; export PATH
case "$*" in *graphql*createdAt*) ;; *) exec gh "$@" ;; esac
out=$(gh "$@") || exit 1
printf '%s\n' "$out" | sed 's|"url":"https://forge.test/issues/|"createdAt":"` + at + `",&|'
`
	if err := testbin.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, kv := range f.env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.env[i] = "PATH=" + dir + string(os.PathListSeparator) + p
		}
	}
	plugWrite(t, filepath.Join(f.gh, "issues", fmt.Sprint(n), "title"), title+"\n")
}

func TestApplyBody(t *testing.T) {
	t.Parallel()
	t.Run("T-154 AC-2: an instruction in the body alone is applied on a branch named by the issue, with a decision by its author on the day it was opened", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, applyNoJudge, "pending", map[string]string{"docs/decisions/D-1.md": discussDecision})
		f.close(t, 11)
		for n, id := range map[int]string{21: "T-1", 22: "D-1"} {
			f.issue(t, n, "OWNER", "Do it on paper.")
			f.applyOpened(t, n, id+": on paper", "2026-03-04T10:00:00Z")
		}
		f.applies(t, "T-1", 21, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		f.applies(t, "D-1", 22, nil, "", "Paper it is.\n\nThe customers asked.")
		for _, id := range []string{"T-1", "D-1"} {
			if all, err := f.discuss(t, id); err != nil {
				t.Fatalf("%s: %v\n%s", id, err, all)
			}
		}
		if got := f.git(t, "show", "docs/discuss-T-1-21:"+itemPath); !strings.Contains(got, "kestrel") {
			t.Errorf("the branch's item lacks the change:\n%s", got)
		}
		var made string
		for _, l := range f.changed(t, "main", "docs/discuss-D-1-22") {
			if p, ok := strings.CutPrefix(l, "A "); ok {
				made = f.git(t, "show", "docs/discuss-D-1-22:"+p)
			}
		}
		for _, w := range []string{"**Date**: 2026-03-04", "2026-03-04, on issue #22: https://forge.test/issues/22", "Paper it is."} {
			if !strings.Contains(made, w) {
				t.Errorf("the decision lacks %q:\n%s", w, made)
			}
		}
	})
}
