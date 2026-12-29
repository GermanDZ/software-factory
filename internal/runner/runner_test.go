package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
)

func sh(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

// A fake claude: the first session claims the bug's branch and stops short;
// the resumed one writes the test that names AC-1 and commits. The engine,
// not the fake's report, decides each time.
const fakeClaude = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*)
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1" ;;
*)
  : # the runner claimed it before the session (before: [claim], T-041) ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done, all good"}'
`

// bugRepo is a clone with one pending bug, BUG-1, pushed to origin/main.
func bugRepo(t *testing.T) (root, dir string) {
	t.Helper()
	root = t.TempDir()
	_, dir = gitfixture.Copy(t, root, "main", "o.git", "repo")
	if err := os.MkdirAll(filepath.Join(dir, "docs/work-items"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-1.md"), []byte("---\nid: BUG-1\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "init")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return root, dir
}

func TestStepResumesUntilTheStateIsReached(t *testing.T) {
	t.Parallel()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
	r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}

	res, err := r.Step("BUG-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Advanced || res.To != state.Built || res.Attempts != 2 || res.CostUSD != 0.5 {
		t.Fatalf("result %+v, want built on the second attempt", res)
	}
	p, _ := r.LogPath()
	log, err := readEndedFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"outcome":"retry"`) || !strings.Contains(lines[0], `"reached":"claimed"`) || !strings.Contains(lines[1], `"outcome":"advanced"`) {
		t.Fatalf("run log:\n%s", log)
	}
	if _, err := os.Stat(filepath.Join(root, "repo-worktrees", "BUG-1", "x_test.go")); err != nil {
		t.Errorf("the session did not run in the item's worktree: %v", err)
	}
	t.Run("the report folds the log the step wrote", func(t *testing.T) {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		entries, skipped, err := readEnded(f)
		if err != nil || skipped != 0 {
			t.Fatalf("ReadLog: %d skipped, %v", skipped, err)
		}
		rows := Report(entries)
		if len(rows) != 1 {
			t.Fatalf("rows %+v, want one for BUG-1", rows)
		}
		got := rows[0]
		if got.Item != "BUG-1" || got.Steps != 1 || got.First != 0 || got.Retries != 1 || got.CostUSD != 0.5 || got.Shipped != nil || got.CycleSeconds != nil {
			t.Errorf("row %+v, want BUG-1: 1 step, 0 first, 1 retry, $0.50 (the resumed session added nothing), not shipped", got)
		}
	})
}

// A fake claude that changes nothing and reports one session, in error
// when FAKE_IS_ERROR is set.
const fakeSession = `#!/bin/sh
cat > /dev/null
if [ -n "$FAKE_IS_ERROR" ]; then
  echo '{"session_id":"s9","total_cost_usd":0.75,"num_turns":4,"is_error":true,"subtype":"error_max_turns","result":"ran out of turns"}'
else
  echo '{"session_id":"s9","total_cost_usd":0.75,"num_turns":4,"is_error":false,"result":"done"}'
fi
`

func TestStepLogsAnAttemptTheEngineCannotJudge(t *testing.T) {
	t.Parallel()
	t.Run("BUG-003 AC-1: when the fresh engine or its read of the item fails after a session, factory step still appends that attempt to the run log with its cost, its session and the error", func(t *testing.T) {
		cases := []struct {
			name, isError string
			after         func(dir string, a *adapter.Adapter) (*state.Engine, error)
			want          []string // in the logged error
		}{
			{"the engine cannot be rebuilt", "",
				func(string, *adapter.Adapter) (*state.Engine, error) {
					return nil, errors.New("git fetch: network is down")
				},
				[]string{"network is down"}},
			{"the item cannot be read, after a session that ended in error", "1",
				func(dir string, a *adapter.Adapter) (*state.Engine, error) {
					other := *a
					other.ItemsDir = "elsewhere" // a fresh engine that holds no BUG-1
					return state.New(dir, &other, nil)
				},
				[]string{"session ended in error (error_max_turns): ran out of turns", "no work item BUG-1 in elsewhere"}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				root, dir := bugRepo(t)
				fake := filepath.Join(root, "claude")
				if err := testbin.WriteFile(fake, []byte(fakeSession), 0o755); err != nil {
					t.Fatal(err)
				}
				a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
				a.Defaults()
				a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
				calls := 0
				r := &Runner{Env: []string{"FAKE_IS_ERROR=" + c.isError}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) {
					if calls++; calls <= 3 { // the step's read, its before claim (T-041) and the brief after it
						return state.New(dir, a, nil)
					}
					return c.after(dir, a)
				}}

				res, err := r.Step("BUG-1", "")
				if err == nil || !strings.Contains(err.Error(), c.want[len(c.want)-1]) {
					t.Fatalf("Step returned %v, want the engine's error", err)
				}
				if res == nil || res.Attempts != 1 || res.CostUSD != 0.75 || res.Advanced {
					t.Fatalf("result %+v, want one attempt costing $0.75", res)
				}

				p, _ := r.LogPath()
				f, err := os.Open(p)
				if err != nil {
					t.Fatalf("no run log: %v", err)
				}
				defer f.Close()
				entries, skipped, err := readEnded(f)
				if err != nil || skipped != 0 || len(entries) != 1 {
					t.Fatalf("run log: %d entries, %d skipped, %v; want the one attempt", len(entries), skipped, err)
				}
				got := entries[0]
				if got.Item != "BUG-1" || got.Step != "build" || got.Attempt != 1 || got.From != "ready" ||
					got.Session != "s9" || got.Turns != 4 || got.CostUSD != 0.75 || got.Outcome != "stuck" || got.Reached != "" {
					t.Errorf("entry %+v, want BUG-1 build attempt 1 from ready, session s9, 4 turns, $0.75, stuck, nothing reached", got)
				}
				for _, w := range c.want {
					if !strings.Contains(got.Error, w) {
						t.Errorf("logged error %q lacks %q", got.Error, w)
					}
				}
				if rows := Report(entries); len(rows) != 1 || rows[0].Steps != 1 || rows[0].CostUSD != 0.75 {
					t.Errorf("report %+v, want BUG-1 with one step and $0.75", rows)
				}
			})
		}
	})
}

func TestRunReportsAStepTheEngineCannotJudge(t *testing.T) {
	t.Parallel()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeSession), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
	calls := 0
	r := &Runner{Env: []string{"FAKE_IS_ERROR="}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) {
		if calls++; calls <= 4 { // Run's pick, Step's brief, its before claim (T-041) and the brief after it
			return state.New(dir, a, nil)
		}
		return nil, errors.New("git fetch: network is down")
	}}
	out, err := r.Run(context.Background(), 5, 0)
	if err == nil || !strings.Contains(err.Error(), "network is down") {
		t.Fatalf("Run returned %v, want the engine's error", err)
	}
	if len(out) != 1 || out[0].Item != "BUG-1" || out[0].CostUSD != 0.75 {
		t.Errorf("results %+v, want BUG-1's failed step with its $0.75", out)
	}
}

func TestTheAdapterCannotWidenPermissions(t *testing.T) {
	t.Parallel()
	if _, _, err := checkSession(adapter.Session{PermissionMode: "bypassPermissions"}, nil); err == nil {
		t.Error("bypassPermissions was accepted")
	}
	s := adapter.Session{PermissionMode: "auto", AllowedTools: []string{
		"Bash(make:*)", "Bash(git:*)", // kept
		"Bash", "*", "Bash(*)", "Bash(make:*) Bash", "Read,Bash", "Bash(sh:*)", "Bash(SH:*)",
		"Bash(Python3:*)", "Bash(/bin/sh:*)", "Bash(sqlite3:*)", "Bash(rake:*)",
	}}
	kept, dropped, err := checkSession(s, nil)
	if err != nil || strings.Join(kept, " ") != "Bash(make:*) Bash(git:*)" || len(dropped) != 11 {
		t.Errorf("kept %v, dropped %v, %v", kept, dropped, err)
	}
	kept, _, _ = checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(rake:*)"}}, []string{"rake"})
	if len(kept) != 1 {
		t.Error("the operator allowed rake, but it was dropped")
	}
}

func TestAWorktreeIsOnlyMadeForAnItemID(t *testing.T) {
	t.Parallel()
	r := &Runner{Root: t.TempDir()}
	a := &adapter.Adapter{}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
	if _, err := r.worktree(&state.Engine{Adapter: a}, "../../etc"); err == nil {
		t.Error("a path was accepted as an id")
	}
}

// A fake inception session: it keeps the prompt, writes the adapter with
// the base the prompt gives and one item, and pushes where the prompt says
// (or to $FAKE_PUSH, to play a session that pushes elsewhere).
const fakeInception = `#!/bin/sh
cat > ../prompt.md
[ -n "$FAKE_NOTHING" ] && { echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"nothing"}'; exit 0; }
mkdir -p .claude docs/work-items
{ echo 'items_dir: docs/work-items'; grep -o 'base: origin/[A-Za-z0-9._/-]*' ../prompt.md | head -1; } > .claude/factory.yml
cat > docs/work-items/T-001.md <<'ITEM'
---
id: T-001
title: the skeleton
status: pending
kind: chore
priority: high
milestone: M1
---
ITEM
git add -A && git commit -qm "docs: inception from the stakeholder brief" # the runner pushes (T-041)
[ -n "$FAKE_PUSH" ] && git push -q origin HEAD:"$FAKE_PUSH" 2>/dev/null # a session's own push fails: it holds no credentials
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`

// newRepo is a clone of a remote whose default branch is branch, with one
// commit on it, and the fake inception session beside it.
func newRepo(t *testing.T, branch string) (dir, fake, prompt string) {
	t.Helper()
	root := t.TempDir()
	_, dir = gitfixture.Copy(t, root, branch, "o.git", "repo") // records origin/HEAD -> origin/<branch>
	fake = filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeInception), 0o755); err != nil {
		t.Fatal(err)
	}
	brief := filepath.Join(root, "brief.md")
	if err := os.WriteFile(brief, []byte("A tool for tea shops."), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, fake, filepath.Join(root, "prompt.md")
}

func TestInceptionUsesTheRepositorysDefaultBranch(t *testing.T) {
	t.Parallel()
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	t.Run("BUG-001 AC-2: factory inception on a repository whose default branch is not main renders the push target and checks for the adapter and items on that branch", func(t *testing.T) {
		dir, fake, prompt := newRepo(t, "trunk")
		r := &Runner{Root: dir, Claude: fake}
		if err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md")); err != nil {
			t.Fatalf("inception: %v", err)
		}
		p := read(t, prompt)
		for _, want := range []string{"pushes it to `trunk` after the session", "base: origin/trunk", "A tool for tea shops."} {
			if !strings.Contains(p, want) {
				t.Errorf("the prompt lacks %q:\n%s", want, p)
			}
		}
		if out, err := gitOut(dir, "show", "origin/trunk:.claude/factory.yml"); err != nil || !strings.Contains(string(out), "base: origin/trunk") {
			t.Errorf("origin/trunk's adapter: %q, %v", out, err)
		}
	})

	t.Run("a session that commits nothing leaves inception stuck", func(t *testing.T) {
		dir, fake, _ := newRepo(t, "trunk")
		r := &Runner{Env: []string{"FAKE_NOTHING=1"}, Root: dir, Claude: fake}
		err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md"))
		if err == nil || !strings.Contains(err.Error(), "origin/trunk") {
			t.Fatalf("inception returned %v, want it stuck on origin/trunk", err)
		}
	})

	// The name is kept from before T-041, when a push elsewhere left the
	// base without the commit; now the session's own push fails, the runner
	// pushes the base itself, and only the base holds the commit.
	t.Run("a session that pushes to another branch leaves inception stuck", func(t *testing.T) {
		dir, fake, _ := newRepo(t, "trunk")
		r := &Runner{Env: []string{"FAKE_PUSH=main"}, Root: dir, Claude: fake}
		if err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md")); err != nil {
			t.Fatalf("inception returned %v, want the runner's push of origin/trunk to carry it", err)
		}
		if refs, _ := gitOut(dir, "ls-remote", "origin", "refs/heads/main"); strings.TrimSpace(string(refs)) != "" {
			t.Errorf("the session's own push reached origin/main: %s", refs)
		}
	})

	t.Run("a repository with no origin/HEAD is taken to be on main", func(t *testing.T) {
		dir, fake, prompt := newRepo(t, "main")
		sh(t, dir, "git", "remote", "set-head", "origin", "-d")
		r := &Runner{Root: dir, Claude: fake}
		if err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md")); err != nil {
			t.Fatalf("inception: %v", err)
		}
		if p := read(t, prompt); !strings.Contains(p, "pushes it to `main`") || !strings.Contains(p, "base: origin/main") {
			t.Errorf("the prompt does not push to main:\n%s", p)
		}
	})
}

// A fake claude for BUG-008: a ship session commits a fix outside
// items_dir and ends there; a tests judge session passes the head.
const fakeShipFix = `#!/bin/sh
p=$(cat)
case "$p" in
"# sf-ship "*)
  echo "fix $(date +%s%N)" >> fix.go
  git add -A && git commit -qm "fix(x): BUG-1 what the review found" ;;
"# sf-judge-tests "*)
  sha=$(git rev-parse HEAD)
  mkdir -p docs/work-items/BUG-1/judgments
  printf -- '---\njudge: tests\nverdict: pass\nsha: %s\n---\n' "$sha" > docs/work-items/BUG-1/judgments/tests.md
  git add -A && git commit -qm "docs(BUG-1): tests judged" ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`

// verifiedRepo is bugRepo with BUG-1 claimed, a test naming AC-1 and a
// passing tests verdict at the work, pushed: it reads verified.
func verifiedRepo(t *testing.T) (root, dir string) {
	t.Helper()
	root, dir = bugRepo(t)
	sh(t, dir, "git", "switch", "-q", "-c", "fix/BUG-1-thing")
	sh(t, dir, "sed", "-i.bak", "s/status: pending/status: in-progress/", "docs/work-items/BUG-1.md")
	sh(t, dir, "rm", "docs/work-items/BUG-1.md.bak")
	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte("package x\n// t.Run(\"BUG-1 AC-1: fixed\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "fix(x): BUG-1")
	sha, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "docs/work-items/BUG-1/judgments"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-1/judgments/tests.md"), []byte("---\njudge: tests\nverdict: pass\nsha: "+strings.TrimSpace(string(sha))+"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "docs(BUG-1): tests judged")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "fix/BUG-1-thing")
	sh(t, dir, "git", "switch", "-q", "--detach", "main")
	return root, dir
}

func TestASessionThatSendsTheItemBack(t *testing.T) {
	t.Parallel()
	t.Run("BUG-008 AC-3: factory run runs the tests judge after a ship session that commits a fix and ends at built, rather than retrying the ship", func(t *testing.T) {
		root, dir := verifiedRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeShipFix), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Judges: []string{"tests"}}
		a.Defaults()
		eng := func() (*state.Engine, error) { return state.New(dir, a, nil) }
		if e, _ := eng(); e != nil {
			if s, err := e.Of("BUG-1"); err != nil || s.State != state.Verified {
				t.Fatalf("the fixture reads %v (%v), want verified", s.State, err)
			}
		}
		var out strings.Builder
		r := &Runner{Root: dir, Claude: fake, Engine: eng, Out: &out}
		got, err := r.Run(context.Background(), 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Fatalf("results %+v, want the ship then the judge", got)
		}
		// The sent-back line says what the engine read, as the stuck and
		// resume lines do (BUG-011).
		if !strings.Contains(out.String(), "sent it back to built, next sf-judge-tests: ") || !strings.Contains(out.String(), "the tests verdict is stale") {
			t.Errorf("the sent-back line lacks the engine's notes:\n%s", out.String())
		}
		if s := got[0]; s.Step != "ship" || s.From != state.Verified || s.To != state.Built || !s.Advanced || !s.SentBack || s.Attempts != 1 {
			t.Errorf("the ship %+v, want sent back from verified to built on its one attempt", s)
		}
		if j := got[1]; j.Item != "BUG-1" || j.Step != "judge-tests" || j.From != state.Built || j.To != state.Verified || !j.Advanced {
			t.Errorf("then %+v, want the tests judge on BUG-1 from built to verified", j)
		}
		p, _ := r.LogPath()
		log, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		f, _ := os.Open(p)
		defer f.Close()
		entries, _, _ := readEnded(f)
		if len(entries) != 2 || entries[0].Outcome != "sent back" {
			t.Errorf("run log, want the ship's line to read sent back:\n%s", log)
		}
		if rows := Report(entries); len(rows) != 1 || rows[0].Shipped != nil {
			t.Errorf("report %+v: a ship sent back is not a ship", rows)
		}
	})

	t.Run("BUG-008 AC-3: a ship that starts at built and ends there is retried, not sent back", func(t *testing.T) {
		root, dir := verifiedRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeShipFix), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Judges: []string{}}
		a.Defaults()
		a.Session.Retries = 1
		r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		if res.Step != "ship" || res.From != state.Built || res.Advanced || res.SentBack || res.Attempts != 2 {
			t.Errorf("result %+v, want ship from built retried once and stuck", res)
		}
	})
}

// fakeJudge is a tests judge that commits the verdict it is given.
func fakeJudge(verdict string) string {
	return `#!/bin/sh
p=$(cat)
case "$p" in
"# sf-judge-tests "*)
  sha=$(git rev-parse HEAD)
  mkdir -p docs/work-items/BUG-1/judgments
  printf -- '---\njudge: tests\nverdict: ` + verdict + `\nsha: %s\n---\n\n- x_test.go:2: a finding\n' "$sha" > docs/work-items/BUG-1/judgments/tests.md
  git add -A && git commit -qm "docs(BUG-1): tests judged" ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`
}

func TestTheJudgeOnAnOpenPullRequest(t *testing.T) {
	t.Parallel()
	t.Run("T-023 AC-6: factory step on a built item with an open pull request runs the judge and counts it done at verified, shipped or refuted", func(t *testing.T) {
		for _, c := range []struct {
			verdict string
			names   bool // the pull request's body names the judged head
			want    state.Name
		}{
			{"pass", false, state.Verified},
			{"pass", true, state.Shipped},
			{"fail", true, state.Refuted},
		} {
			root, dir := verifiedRepo(t)
			// The verdict deleted with a code change: the head is owed to the judge.
			sh(t, dir, "git", "switch", "-q", "fix/BUG-1-thing")
			if err := os.WriteFile(filepath.Join(dir, "fix.go"), []byte("package x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			sh(t, dir, "git", "rm", "-q", "docs/work-items/BUG-1/judgments/tests.md")
			sh(t, dir, "git", "add", "-A")
			sh(t, dir, "git", "commit", "-qm", "fix(x): BUG-1 after review")
			sh(t, dir, "git", "push", "-q")
			code, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
			if err != nil {
				t.Fatal(err)
			}
			sh(t, dir, "git", "switch", "-q", "--detach", "main")
			body := ""
			if c.names {
				body = "## Tests judge\n\n" + state.CoversHead(strings.TrimSpace(string(code)), strings.TrimSpace(string(code))) + ".\n"
			}
			fake := filepath.Join(root, "claude")
			if err := testbin.WriteFile(fake, []byte(fakeJudge(c.verdict)), 0o755); err != nil {
				t.Fatal(err)
			}
			a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "owner", Judges: []string{"tests"}}
			a.Defaults()
			a.Session.Retries = 1
			lookup := func(branch string) (*state.PR, error) {
				return &state.PR{Number: 3, State: "OPEN", URL: "u3", Body: body}, nil
			}
			eng := func() (*state.Engine, error) { return state.New(dir, a, lookup) }
			if e, _ := eng(); e != nil {
				if s, err := e.Of("BUG-1"); err != nil || s.State != state.Built || s.Next != "sf-judge-tests" {
					t.Fatalf("the fixture reads %+v (%v), want built, next sf-judge-tests", s, err)
				}
			}
			r := &Runner{Root: dir, Claude: fake, Engine: eng}
			res, err := r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			if res.Step != "judge-tests" || res.From != state.Built || res.To != c.want || !res.Advanced || res.Attempts != 1 {
				t.Errorf("verdict %s, body naming the head %v: %+v, want the judge done at %s on its one attempt", c.verdict, c.names, res, c.want)
			}
		}
	})
}

func TestInceptionTurnEndsTheSession(t *testing.T) {
	t.Parallel()
	t.Run("BUG-010 AC-2: the inception prompt, the project step's brief, says that the end of the session's turn ends the session, and that a check runs in the foreground with a timeout long enough for it, never in the background or under a watch the turn ends waiting on", func(t *testing.T) {
		dir, fake, prompt := newRepo(t, "main")
		r := &Runner{Root: dir, Claude: fake}
		if err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md")); err != nil {
			t.Fatalf("inception: %v", err)
		}
		b, err := os.ReadFile(prompt)
		if err != nil {
			t.Fatal(err)
		}
		p := strings.Join(strings.Fields(string(b)), " ")
		for _, want := range []string{
			"The end of your turn is the end of this session",
			"in the foreground",
			"timeout long enough for it",
			"never in the background",
			"never end your turn waiting on a background task or a Monitor",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("the inception prompt lacks %q:\n%s", want, b)
			}
		}
	})
}

// reviewFake is a claude whose build either commits a fix (fix), answers
// the threads (answer: it removes the threads file) or does nothing, and
// whose ship, standing in for factory pr, writes the body that names the
// head and, with thread, a new thread.
func reviewFake(root, build string, thread bool) string {
	ship := `cp "` + root + `/body.next" "` + root + `/body"`
	if thread {
		ship += `; touch "` + root + `/threads"`
	}
	return `#!/bin/sh
p=$(cat)
case "$p" in
"# sf-build "*)
  case "` + build + `" in
  fix) echo "package x // review" > review.go; git add -A && git commit -qm "fix(x): BUG-1 review" ;;
  answer) rm -f "` + root + `/threads" ;;
  esac ;;
"# sf-ship "*) ` + ship + ` ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`
}

// reviewEngine reads BUG-1's pull request as open, its body the file
// root/body, with one unanswered thread while root/threads exists.
func reviewEngine(root, dir string, retries int) func() (*state.Engine, error) {
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "owner", Judges: []string{"tests"}}
	a.Defaults()
	a.Session.Retries = retries
	return func() (*state.Engine, error) {
		e, err := state.New(dir, a, func(string) (*state.PR, error) {
			b, _ := os.ReadFile(filepath.Join(root, "body"))
			return &state.PR{Number: 3, State: "OPEN", URL: "u3", Body: string(b)}, nil
		})
		if err != nil {
			return nil, err
		}
		e.LookupThreads = func(int) ([]state.Thread, error) {
			if _, err := os.Stat(filepath.Join(root, "threads")); err != nil {
				return nil, nil
			}
			return []state.Thread{{ID: "PRRT_1", Path: "x.go", Line: 1, Comments: []state.Comment{{Author: "owner", Body: "Why?"}}}}, nil
		}
		return e, nil
	}
}

func TestAReviewRound(t *testing.T) {
	t.Parallel()
	// setup: verifiedRepo, its pull request's next body naming the judged
	// head; body is what the pull request says now, threads whether a
	// thread is open.
	setup := func(t *testing.T, names, threads bool) (root, dir string) {
		root, dir = verifiedRepo(t)
		code, err := exec.Command("git", "-C", dir, "rev-list", "-1", "fix/BUG-1-thing", "--", ".", ":(exclude)docs/work-items").Output()
		if err != nil {
			t.Fatal(err)
		}
		next := "## Tests judge\n\n" + state.CoversHead(strings.TrimSpace(string(code)), strings.TrimSpace(string(code))) + ".\n"
		body := ""
		if names {
			body = next
		}
		for p, b := range map[string]string{"body.next": next, "body": body} {
			if err := os.WriteFile(filepath.Join(root, p), []byte(b), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if threads {
			if err := os.WriteFile(filepath.Join(root, "threads"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return root, dir
	}
	run := func(t *testing.T, root, dir string, fake string, retries int, from state.Name) *Result {
		t.Helper()
		p := filepath.Join(root, "claude")
		if err := testbin.WriteFile(p, []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
		eng := reviewEngine(root, dir, retries)
		e, err := eng()
		if err != nil {
			t.Fatal(err)
		}
		if s, err := e.Of("BUG-1"); err != nil || s.State != from {
			t.Fatalf("the fixture reads %+v (%v), want %s", s, err, from)
		}
		r := &Runner{Root: dir, Claude: p, Engine: eng}
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	t.Run("T-023 AC-7: a build started at commented counts done at built or shipped, and a ship started at verified counts done at shipped or commented; neither is retried", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			what          string
			names, thread bool
			from          state.Name
			build         string
			shipThread    bool
			step          string
			to            state.Name
		}{
			{"a build that commits a fix", true, true, state.Commented, "fix", false, "build", state.Built},
			{"a build that only answers", true, true, state.Commented, "answer", false, "build", state.Shipped},
			{"a ship that updates the pull request", false, false, state.Verified, "", false, "ship", state.Shipped},
			{"a ship after which a thread is written", false, false, state.Verified, "", true, "ship", state.Commented},
		} {
			root, dir := setup(t, c.names, c.thread)
			res := run(t, root, dir, reviewFake(root, c.build, c.shipThread), 1, c.from)
			if res.Step != c.step || res.From != c.from || res.To != c.to || !res.Advanced || res.SentBack || res.Attempts != 1 {
				t.Errorf("%s: %+v, want %s from %s done at %s on its one attempt", c.what, res, c.step, c.from, c.to)
			}
		}

		// A build that leaves the threads unanswered has moved nothing.
		root, dir := setup(t, true, true)
		res := run(t, root, dir, reviewFake(root, "", false), 1, state.Commented)
		if res.Step != "build" || res.To != state.Commented || res.Advanced || res.Attempts != 2 {
			t.Errorf("a build that does nothing: %+v, want retried once and stuck at commented", res)
		}
	})
}

// conflictFake is a claude whose ship merges the base, which conflicts in
// path, resolves it with the branch's side and one more line, commits, and pushes when push
// is set (as factory pr would after a gate on that head).
func conflictFake(path string, push bool) string {
	after := ""
	if push {
		// Stands in for the runner's after pr, which pushes the branch: the
		// session's own push to origin is refused (T-041).
		after = "; git push -q \"$(git remote get-url origin)\" HEAD && git fetch -q origin"
	}
	return `#!/bin/sh
p=$(cat)
case "$p" in
"# sf-ship "*)
  git merge -q --no-edit origin/main >/dev/null 2>&1 && exit 3
  git checkout -q --ours "` + path + `" && echo "// resolved" >> "` + path + `"; git add -A && git commit -q --no-edit` + after + ` ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`
}

func TestAShipFromAConflict(t *testing.T) {
	t.Parallel()
	t.Run("T-024 AC-3: factory step on a conflicted item runs the ship step and counts it done at shipped, or sent back at built when the resolution changed files outside items_dir and the tests judge runs", func(t *testing.T) {
		for _, c := range []struct {
			what    string
			noJudge bool
			path    string // the file the base and the branch both write
			push    bool
			to      state.Name
			back    bool
		}{
			{"a conflict in items_dir, the judge running", false, "docs/work-items/BUG-1/notes.md", true, state.Shipped, false},
			{"a conflict in code, no tests judge", true, "x_test.go", true, state.Shipped, false},
			{"a conflict in code, the judge running", false, "x_test.go", false, state.Built, true},
		} {
			root, dir := verifiedRepo(t)
			sh(t, dir, "git", "switch", "-q", "fix/BUG-1-thing")
			if strings.HasPrefix(c.path, "docs/") {
				if err := os.WriteFile(filepath.Join(dir, c.path), []byte("the branch's\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				sh(t, dir, "git", "add", "-A")
				sh(t, dir, "git", "commit", "-qm", "docs(BUG-1): notes")
				sh(t, dir, "git", "push", "-q")
			}
			code, err := exec.Command("git", "-C", dir, "rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items").Output()
			if err != nil {
				t.Fatal(err)
			}
			body := "## Tests judge\n\n" + state.CoversHead(strings.TrimSpace(string(code)), strings.TrimSpace(string(code))) + ".\n"
			if err := os.WriteFile(filepath.Join(root, "body"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			// The base's tip writes the same path another way.
			sh(t, dir, "git", "switch", "-q", "main")
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, c.path)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, c.path), []byte("the base's\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			sh(t, dir, "git", "add", "-A")
			sh(t, dir, "git", "commit", "-qm", "the base moves")
			sh(t, dir, "git", "push", "-q", "origin", "main")
			sh(t, dir, "git", "switch", "-q", "--detach", "main")

			fake := filepath.Join(root, "claude")
			if err := testbin.WriteFile(fake, []byte(conflictFake(c.path, c.push)), 0o755); err != nil {
				t.Fatal(err)
			}
			eng := reviewEngine(root, dir, 1)
			if c.noJudge {
				inner := eng
				eng = func() (*state.Engine, error) {
					e, err := inner()
					if e != nil {
						e.Adapter.Judges = []string{}
					}
					return e, err
				}
			}
			e, err := eng()
			if err != nil {
				t.Fatal(err)
			}
			if e.Adapter.Runs("tests") == c.noJudge {
				t.Fatalf("%s: the adapter's judges are %v", c.what, e.Adapter.Judges)
			}
			if s, err := e.Of("BUG-1"); err != nil || s.State != state.Conflicted || s.Next != "sf-ship" {
				t.Fatalf("%s: the fixture reads %+v (%v), want conflicted, next sf-ship", c.what, s, err)
			}
			// The routing from conflicted, not the ship's after tools
			// (ship_tools_test.go): the fake stands in for their push.
			r := &Runner{Root: dir, Claude: fake, Engine: eng}
			r.stepOverride = func(st *steps.Step) { st.After = nil }
			res, err := r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			if res.Step != "ship" || res.From != state.Conflicted || res.To != c.to || !res.Advanced || res.SentBack != c.back || res.Attempts != 1 {
				t.Errorf("%s: %+v, want ship from conflicted done at %s (sent back %v) on its one attempt", c.what, res, c.to, c.back)
			}
		}
	})
}
