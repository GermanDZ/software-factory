package sessiontest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
	pending := func(t *testing.T) *applyFix {
		f := agreed(t, applyNoJudge, "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		if all, err := f.discuss(t, "T-1"); err != nil {
			t.Fatalf("the step: %v\n%s", err, all)
		}
		return f
	}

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
