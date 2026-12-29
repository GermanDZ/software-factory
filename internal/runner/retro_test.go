package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake retrospective session. It keeps its prompt and the directory it ran
// in, then writes a retrospective for $FAKE_DATE as $FAKE_MODE says: on a
// pushed docs/retro-<date> branch, on a branch it never pushes, on a pushed
// branch named otherwise, rewriting a file the branch already holds, adding
// <date>-2.md beside it, or nothing at all. With $FAKE_FILE set to an id it
// first files that item as a nested factory file does under the runner: a
// commit on a local docs/<id>-file whose worktree it then removes.
const fakeRetro = `#!/bin/sh
cat > ../retro-prompt.md
pwd -P > ../retro-pwd
d=$FAKE_DATE
if [ -n "$FAKE_FILE" ]; then
	git worktree add -q --no-track -B "docs/$FAKE_FILE-file" ../filewt origin/main >/dev/null 2>&1
	mkdir -p ../filewt/docs/work-items
	printf -- '---\nid: %s\ntitle: a finding\nstatus: pending\nkind: chore\npriority: low\nacceptance: ["AC-1 x"]\n---\n' "$FAKE_FILE" > "../filewt/docs/work-items/$FAKE_FILE.md"
	git -C ../filewt add -A && git -C ../filewt commit -qm "docs($FAKE_FILE): file"
	git worktree remove --force ../filewt
fi
[ "$FAKE_MODE" = nothing ] && { echo '{"session_id":"r1","total_cost_usd":0.4,"num_turns":3,"is_error":false,"result":"nothing"}'; exit 0; }
branch=docs/retro-$d
[ "$FAKE_MODE" = misnamed ] && branch=docs/retros-x
git fetch -q origin
start=origin/main
git rev-parse -q --verify "refs/remotes/origin/$branch" >/dev/null && start="origin/$branch"
git worktree add -q --no-track -B "$branch" ../retro "$start"
cd ../retro
mkdir -p docs/retros
f=docs/retros/$d.md
[ "$FAKE_MODE" = second ] && f=docs/retros/$d-2.md
[ "$FAKE_MODE" = gotchas ] && f=docs/gotchas.md
echo "retrospective, $FAKE_MODE" > "$f"
git add -A && git commit -qm "docs(retro): $d"
[ "$FAKE_MODE" = local ] || git push -q -u origin "$branch"
echo '{"session_id":"r1","total_cost_usd":0.4,"num_turns":3,"is_error":false,"result":"retro written"}'
`

func TestRetroReadsANewFile(t *testing.T) {
	t.Parallel()
	day := time.Date(2026, 11, 13, 9, 30, 0, 0, time.Local)
	const d = "2026-11-13"
	setup := func(t *testing.T, mode string) (r *Runner, root string) {
		t.Helper()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeRetro), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{Forge: "none", Merge: "self"}
		a.Defaults()
		return &Runner{Env: []string{"FAKE_MODE=" + mode, "FAKE_DATE=" + d}, Root: dir, Claude: fake, Now: func() time.Time { return day }, Engine: func() (*state.Engine, error) {
			c := *a
			return state.New(dir, &c, nil)
		}}, root
	}
	// earlier pushes a retrospective for the day from another clone, as a
	// run earlier the same day left it.
	earlier := func(t *testing.T, root string) {
		t.Helper()
		other := filepath.Join(root, "other")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		sh(t, other, "git", "config", "user.email", "t@example.com")
		sh(t, other, "git", "config", "user.name", "t")
		sh(t, other, "git", "switch", "-q", "-c", "docs/retro-"+d)
		if err := os.MkdirAll(filepath.Join(other, "docs/retros"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(other, "docs/retros", d+".md"), []byte("the morning's retrospective\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, other, "git", "add", "-A")
		sh(t, other, "git", "commit", "-qm", "docs(retro): "+d)
		sh(t, other, "git", "push", "-q", "origin", "docs/retro-"+d)
	}
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	last := func(t *testing.T, r *Runner) Entry {
		t.Helper()
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		es, _, err := readEnded(f)
		if err != nil || len(es) == 0 {
			t.Fatalf("run log: %d entries, %v", len(es), err)
		}
		return es[len(es)-1]
	}

	t.Run("T-026 AC-3: factory retro runs the step in the main checkout and succeeds only when the engine afterwards reads a new retrospective file on the docs/retro-<date> branch", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name, mode string
			before     bool
			old        bool   // the base already holds an older, merged retrospective
			want       string // the path returned; empty: stuck
		}{
			{"a new file on the dated branch pushed to origin", "branch", false, false, "docs/retros/" + d + ".md"},
			{"a new file beside an older retrospective the base already holds", "branch", false, true, "docs/retros/" + d + ".md"},
			{"a second run the same day that adds a file beside the first", "second", true, false, "docs/retros/" + d + "-2.md"},
			{"T-041 AC-3: a retrospective the session committed on a local branch is pushed by the runner after it", "local", false, false, "docs/retros/" + d + ".md"},
			{"a session that writes nothing is stuck", "nothing", false, false, ""},
			{"a pushed branch not named after the day is stuck", "misnamed", false, false, ""},
			{"a second run the same day that rewrites the first file is stuck", "again", true, false, ""},
			{"a branch from a base with an older retrospective that adds only a gotcha is stuck", "gotchas", false, true, ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				r, root := setup(t, tc.mode)
				if tc.old {
					if err := os.MkdirAll(filepath.Join(r.Root, "docs/retros"), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(r.Root, "docs/retros/2026-11-01.md"), []byte("an older retrospective\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					sh(t, r.Root, "git", "add", "-A")
					sh(t, r.Root, "git", "commit", "-qm", "docs(retro): 2026-11-01")
					sh(t, r.Root, "git", "push", "-q", "origin", "main")
				}
				if tc.before {
					earlier(t, root)
				}
				path, err := r.Retro(Reports{Log: "ITEM  STEPS\nT-1  2\n", LogRows: 1})
				dir, _ := filepath.EvalSymlinks(r.Root)
				if got := strings.TrimSpace(read(t, filepath.Join(root, "retro-pwd"))); got != dir {
					t.Errorf("the session ran in %s, want the main checkout %s", got, dir)
				}
				p := read(t, filepath.Join(root, "retro-prompt.md"))
				if !strings.Contains(p, "# sf-retro") || !strings.Contains(p, "The end of your turn is the end of this session") || !strings.Contains(p, "`<date>` is "+d+": the branch is `docs/retro-"+d+"`") {
					t.Errorf("the prompt is not the retro step's brief:\n%s", p)
				}
				e := last(t, r)
				if e.Item != "-" || e.Step != "retro" || e.CostUSD != 0.4 || e.Turns != 3 || e.BriefBytes == nil || *e.BriefBytes != len(p) {
					t.Errorf("run log entry %+v: want item -, step retro, cost 0.4, 3 turns, brief_bytes %d", e, len(p))
				}
				if tc.want != "" {
					if err != nil || path != tc.want {
						t.Fatalf("retro: %q, %v; want %s", path, err, tc.want)
					}
					if e.Outcome != "advanced" || e.Reached != "retro" || e.Error != "" {
						t.Errorf("run log entry %+v: want advanced to retro", e)
					}
					return
				}
				reason := "no new file under docs/retros/ on origin/docs/retro-" + d
				if err == nil || !strings.Contains(err.Error(), reason) {
					t.Fatalf("retro: %q, %v; want stuck with %q", path, err, reason)
				}
				if e.Outcome != "stuck" || !strings.Contains(e.Error, reason) {
					t.Errorf("run log entry %+v: want stuck with %q", e, reason)
				}
			})
		}
	})

	t.Run("the prompt holds both reports verbatim and a line for each that is empty", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name      string
			rep       Reports
			has, lack []string
		}{
			{"the outcomes empty", Reports{Log: "ITEM  STEPS\nT-1  2\n", LogRows: 1, Outcomes: "ITEM  PR\nmerged as opened  -\n"},
				[]string{"ITEM  STEPS\nT-1  2\n", "ITEM  PR\nmerged as opened  -\n", OutcomesEmpty}, []string{LogEmpty}},
			{"the log empty", Reports{Log: "ITEM  STEPS\n", Outcomes: "ITEM  PR\nT-1  #4\n", OutcomeRows: 1},
				[]string{"ITEM  STEPS\n", "ITEM  PR\nT-1  #4\n", LogEmpty}, []string{OutcomesEmpty}},
			{"both full", Reports{Log: "L\n", LogRows: 2, Outcomes: "O\n", OutcomeRows: 3},
				[]string{"## The run log (`factory log`)", "## The outcomes (`factory log --outcomes`)"}, []string{LogEmpty, OutcomesEmpty}},
			{"a report holding a fence is fenced by a longer one", Reports{Log: "a ```` b\n", LogRows: 1, Outcomes: "O\n", OutcomeRows: 1},
				[]string{"`````text\na ```` b\n`````\n"}, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				r, root := setup(t, "nothing")
				if _, err := r.Retro(tc.rep); err == nil {
					t.Fatal("a session that writes nothing succeeded")
				}
				p := read(t, filepath.Join(root, "retro-prompt.md"))
				for _, s := range tc.has {
					if !strings.Contains(p, s) {
						t.Errorf("the prompt lacks %q:\n%s", s, p)
					}
				}
				for _, s := range tc.lack {
					if strings.Contains(p, s) {
						t.Errorf("the prompt holds %q:\n%s", s, p)
					}
				}
			})
		}
	})
}

// retroRules are the retrospective's two sentences on review rules
// (T-045), whitespace folded.
var retroRules = []string{
	"A miss, an item reworked after the tests judge passed it, seen in at least two items and visible from a diff, is filed with `factory file \"<sentence>\"` as a new review rule for",
	"A rule whose trigger matched no diff in the span read, or that no finding cited, is a finding to prune it, filed the same way.",
}

func TestRetroReviewRules(t *testing.T) {
	t.Parallel()
	t.Run("T-045 AC-5: the prompt factory retro sends tells the session to file a repeated miss as a review rule and to prune a rule that matched no diff or no finding cited", func(t *testing.T) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeRetro), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{Forge: "none", Merge: "self", Review: "docs/review.md"}
		a.Defaults()
		r := &Runner{Env: []string{"FAKE_MODE=nothing", "FAKE_DATE=2026-11-13"}, Root: dir, Claude: fake,
			Now: func() time.Time { return time.Date(2026, 11, 13, 9, 30, 0, 0, time.Local) },
			Engine: func() (*state.Engine, error) {
				c := *a
				return state.New(dir, &c, nil)
			}}
		_, _ = r.Retro(Reports{})
		b, err := os.ReadFile(filepath.Join(root, "retro-prompt.md"))
		if err != nil {
			t.Fatal(err)
		}
		p := strings.Join(strings.Fields(string(b)), " ")
		for _, want := range retroRules {
			if !strings.Contains(p, want) {
				t.Errorf("the prompt lacks %q:\n%s", want, p)
			}
		}
		if !strings.Contains(p, "as a new review rule for `docs/review.md`") {
			t.Errorf("the prompt does not name the adapter's review file:\n%s", p)
		}
	})
}

func TestRetroPushesItsFilings(t *testing.T) {
	t.Parallel()
	const d = "2026-11-23"
	setup := func(t *testing.T, forge string, env ...string) (r *Runner, root, ghLog string) {
		t.Helper()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeRetro), 0o755); err != nil {
			t.Fatal(err)
		}
		genv, ghLog := ghEnv(t, fakeGHLog)
		a := &adapter.Adapter{Forge: forge, Merge: "self"}
		a.Defaults()
		// local: the session commits its retrospective and pushes nothing,
		// as a locked session does (D-096).
		return &Runner{Environ: genv, Env: append([]string{"FAKE_MODE=local", "FAKE_DATE=" + d}, env...), Root: dir, Claude: fake,
			Now:    func() time.Time { return time.Date(2026, 11, 23, 10, 0, 0, 0, time.Local) },
			Engine: func() (*state.Engine, error) { c := *a; return state.New(dir, &c, nil) }}, root, ghLog
	}
	heads := func(t *testing.T, root string) []string {
		t.Helper()
		out, err := gitOut(filepath.Join(root, "o.git"), "for-each-ref", "--format=%(refname)", "refs/heads/")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(out))
	}

	t.Run("T-083 AC-1: after a factory retro whose session commits a new item on a local docs/<ID>-file branch no worktree holds, origin holds that branch and, with forge github, its pull request is opened; the retrospective's run-log line lists the push", func(t *testing.T) {
		for _, forge := range []string{"github", "none"} {
			t.Run(forge, func(t *testing.T) {
				r, root, ghLog := setup(t, forge, "FAKE_FILE=T-9")
				if _, err := r.Retro(Reports{Log: "x\n", LogRows: 1}); err != nil {
					t.Fatalf("retro: %v", err)
				}
				if got, want := strings.Join(heads(t, root), " "), "refs/heads/docs/T-9-file refs/heads/docs/retro-"+d+" refs/heads/main"; got != want {
					t.Errorf("origin's branches %q, want %q", got, want)
				}
				if got, err := gitOut(filepath.Join(root, "o.git"), "show", "docs/T-9-file:docs/work-items/T-9.md"); err != nil || !strings.Contains(string(got), "id: T-9") {
					t.Errorf("origin's docs/T-9-file does not hold the filing: %q, %v", got, err)
				}
				b, _ := os.ReadFile(ghLog)
				opened := strings.Contains(string(b), "pr create --head docs/T-9-file --base main")
				if forge == "github" && !opened {
					t.Errorf("no pull request opened for docs/T-9-file:\n%s", b)
				}
				if forge == "none" && len(b) != 0 {
					t.Errorf("forge none called gh:\n%s", b)
				}
				e := lastLogEntry(t, r)
				if e.Step != "retro" || e.Outcome != "advanced" || e.Error != "" {
					t.Errorf("run log entry %+v: want the retrospective's, advanced", e)
				}
				if got, want := strings.Join(toolNames(e), ","), "push ok,open-pr ok,push ok,open-pr ok"; got != want {
					t.Errorf("the retrospective's tools %q, want its own push and open-pr, then the filing's: %q", got, want)
				}
			})
		}
	})

	t.Run("T-083 AC-2: a factory retro whose session files nothing pushes no branch but its own docs/retro-<date>", func(t *testing.T) {
		r, root, _ := setup(t, "github")
		// A filing left local before the retrospective is not its session's:
		// the runner leaves it for whoever filed it.
		sh(t, r.Root, "git", "switch", "-q", "-c", "docs/T-8-file")
		if err := os.WriteFile(filepath.Join(r.Root, "docs/work-items/T-8.md"), []byte("---\nid: T-8\ntitle: earlier\nstatus: pending\nkind: chore\npriority: low\nacceptance: [\"AC-1 x\"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, r.Root, "git", "add", "-A")
		sh(t, r.Root, "git", "commit", "-qm", "docs(T-8): file")
		sh(t, r.Root, "git", "switch", "-q", "main")
		if _, err := r.Retro(Reports{Log: "x\n", LogRows: 1}); err != nil {
			t.Fatalf("retro: %v", err)
		}
		if got, want := strings.Join(heads(t, root), " "), "refs/heads/docs/retro-"+d+" refs/heads/main"; got != want {
			t.Errorf("origin's branches %q, want %q", got, want)
		}
		if got, want := strings.Join(toolNames(lastLogEntry(t, r)), ","), "push ok,open-pr ok"; got != want {
			t.Errorf("the retrospective's tools %q, want only its own %q", got, want)
		}
	})
}
