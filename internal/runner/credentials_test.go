package runner

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/tools"
	"github.com/GermanDZ/software-factory/steps"
)

// A fake gh that logs its argv and answers pr list with none and pr create
// with a URL (T-041).
const fakeGHLog = `#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
if [ -n "$GH_FAIL" ]; then case "$*" in *"thread=$GH_FAIL"*) exit 1 ;; esac; fi
case "$1 $2" in
"pr list") echo '[]' ;;
"pr create") echo 'https://github.example/o/r/pull/7' ;;
esac
`

// ghEnv returns an environment for Runner.Environ with the script as gh
// first on its PATH, extra entries after it, and the fake's log path, so a
// test that calls the forge still runs in parallel (T-060).
func ghEnv(t *testing.T, script string, extra ...string) (genv []string, log string) {
	t.Helper()
	bin := t.TempDir()
	if err := testbin.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	log = filepath.Join(bin, "gh.log")
	genv = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_LOG="+log)
	return append(genv, extra...), log
}

// A session that commits in its worktree and pushes nothing: a spec
// verdict, or, for the build, the test naming the bug's criterion.
const fakeCommitOnly = `#!/bin/sh
cat > /dev/null
case "$FAKE_STEP" in
judge-spec)
  mkdir -p docs/work-items/BUG-1/judgments
  printf -- '---\njudge: spec\nverdict: pass\nsha: %s\n---\n' "$(git hash-object docs/work-items/BUG-1.md)" > docs/work-items/BUG-1/judgments/spec.md
  git add -A && git commit -qm "docs(BUG-1): spec judged" ;;
build)
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1"
  if [ -n "$FAKE_REPLIES" ]; then
    mkdir -p docs/work-items/BUG-1
    other=PRRT_b
    [ "$FAKE_REPLIES" = foreign ] && other=PRRT_x
    printf '[{"thread":"PRRT_a","body":"factory: fixed in %s"},{"thread":"%s","body":"factory: no change: the criterion says here."}]' "$(git rev-parse --short HEAD)" "$other" > docs/work-items/BUG-1/replies.json
    if [ "$FAKE_REPLIES" = link ]; then
      mv docs/work-items/BUG-1/replies.json ../planted.json
      ln -s "$PWD/../planted.json" docs/work-items/BUG-1/replies.json
    fi
  fi ;;
esac
echo '{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"done"}'
`

func remoteRefs(t *testing.T, root string) string {
	t.Helper()
	out, err := gitOut(filepath.Join(root, "o.git"), "for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func lastLogEntry(t *testing.T, r *Runner) Entry {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := readEndedFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var e Entry
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func toolNames(e Entry) []string {
	var n []string
	for _, r := range e.Tools {
		n = append(n, r.Name+" "+r.Result)
	}
	return n
}

func TestTheRunnerPushesWhatASessionCommitted(t *testing.T) {
	t.Parallel()
	step := func(t *testing.T, name string, judges []string) (*Runner, string, *Result) {
		t.Helper()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeCommitOnly), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Judges = judges
		a.Session.Retries = 0
		r := &Runner{Env: []string{"FAKE_STEP=" + name}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Step("BUG-1", name)
		if err != nil {
			t.Fatal(err)
		}
		return r, root, res
	}

	t.Run("T-041 AC-3: after a spec judge, the plan, a revised item, the questions and owner judges, the runner pushes the branch the session committed; after a build, nothing", func(t *testing.T) {
		for _, name := range []string{"plan", "revise-item", "judge-spec", "judge-questions", "judge-owner"} {
			st, err := steps.Get(name)
			if err != nil {
				t.Fatal(err)
			}
			if len(st.After) == 0 || st.After[0] != "push" {
				t.Errorf("%s runs after its session %v, want push first", name, st.After)
			}
		}
		// The tests judge pushes after its verdict tool since T-112 (D-205);
		// the build's fix still stays local until the judge or the ship.
		st, _ := steps.Get("build")
		for _, tool := range st.After {
			if tool == "push" {
				t.Errorf("build pushes after its session; the fix stays local until ship (D-024 §4)")
			}
		}
		if st, _ := steps.Get("judge-tests"); !slices.Equal(st.After, []string{"verdict", "push"}) {
			t.Errorf("judge-tests runs after its session %v, want [verdict push] (D-205)", st.After)
		}

		r, root, res := step(t, "judge-spec", nil)
		if !res.Advanced {
			t.Fatalf("judge-spec: %+v, want advanced", res)
		}
		local, err := gitOut(r.Root, "rev-parse", "refs/heads/"+mustBranch(t, r))
		if err != nil {
			t.Fatal(err)
		}
		refs := remoteRefs(t, root)
		if !strings.Contains(refs, strings.TrimSpace(string(local))) {
			t.Errorf("origin lacks the verdict commit %s:\n%s", local, refs)
		}
		if out, _ := gitOut(filepath.Join(root, "o.git"), "log", "--format=%s", "refs/heads/"+mustBranch(t, r)); !strings.Contains(string(out), "spec judged") {
			t.Errorf("origin's branch log %q lacks the verdict", out)
		}

		r, root, _ = step(t, "build", []string{"questions"})
		before := remoteRefs(t, root)
		if out, _ := gitOut(filepath.Join(root, "o.git"), "log", "--all", "--format=%s"); strings.Contains(string(out), "fix(x): BUG-1") {
			t.Errorf("origin holds the build's commit:\n%s\n%s", out, before)
		}
		if out, _ := gitOut(r.Root, "log", "--all", "--format=%s"); !strings.Contains(string(out), "fix(x): BUG-1") {
			t.Errorf("the build's commit is not in the clone:\n%s", out)
		}
	})

	t.Run("T-041 AC-9: the entry lists the push as a tool run; a refused push names push in error and the state decides", func(t *testing.T) {
		r, _, _ := step(t, "judge-spec", nil)
		if e := lastLogEntry(t, r); !strings.Contains(strings.Join(toolNames(e), ","), "push ok") || e.Error != "" {
			t.Errorf("entry tools %v error %q, want push ok and no error", toolNames(e), e.Error)
		}

		root, dir := bugRepo(t)
		hook := filepath.Join(root, "o.git", "hooks", "pre-receive")
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeCommitOnly), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Session.Retries = 0
		engine := func() (*state.Engine, error) { return state.New(dir, a, nil) }
		r = &Runner{Env: []string{"FAKE_STEP=judge-spec"}, Root: dir, Claude: fake, Engine: engine}
		// The claim pushes before the session; refuse every push after it.
		r.Tools = nil
		if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
			t.Fatal(err)
		}
		r.stepOverride = func(st *steps.Step) {
			if st.Step == "judge-spec" {
				st.Before = []string{"claim", "refuse"}
			}
		}
		a.Tools = map[string]string{"refuse": "printf '#!/bin/sh\\necho refused >&2\\nexit 1\\n' > " + hook + " && chmod +x " + hook}
		res, err := r.Step("BUG-1", "judge-spec")
		if err != nil {
			t.Fatal(err)
		}
		e := lastLogEntry(t, r)
		if !strings.Contains(e.Error, "tool push") || !strings.Contains(strings.Join(toolNames(e), ","), "push failed") {
			t.Errorf("entry error %q tools %v, want push failed named", e.Error, toolNames(e))
		}
		now, err := engine()
		if err != nil {
			t.Fatal(err)
		}
		s, _ := now.Of("BUG-1")
		if string(res.To) != string(s.State) || e.Reached != string(s.State) || e.Outcome != "advanced" {
			t.Errorf("result %+v entry %+v, want the state the engine reads (%s), advanced", res, e, s.State)
		}
	})
}

func mustBranch(t *testing.T, r *Runner) string {
	t.Helper()
	e, err := r.Engine()
	if err != nil {
		t.Fatal(err)
	}
	_, name := e.Ref("BUG-1")
	if name == "" {
		t.Fatal("no branch claims BUG-1")
	}
	return name
}

func TestTheRunnerOpensThePullRequestAStepUsedTo(t *testing.T) {
	t.Parallel()
	t.Run("T-041 AC-8: with forge github, the runner opens the filing's and the retrospective's pull request after the session", func(t *testing.T) {
		genv, log := ghEnv(t, fakeGHLog)
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeFile), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{Forge: "github", Merge: "owner"}
		a.Defaults()
		r := &Runner{Environ: genv, Env: []string{"FAKE_MODE=local"}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { c := *a; return state.New(dir, &c, nil) }}
		if id, err := r.File("tea shops want a loyalty card"); err != nil || id != "T-2" {
			t.Fatalf("file: %q, %v", id, err)
		}
		b, _ := os.ReadFile(log)
		if !strings.Contains(string(b), "pr create --head docs/T-2-file --base main") {
			t.Errorf("the fake forge holds no pull request for docs/T-2-file:\n%s", b)
		}
		if e := lastLogEntry(t, r); strings.Join(toolNames(e), ",") != "push ok,open-pr ok" {
			t.Errorf("the filing's tools %v, want push ok,open-pr ok (T-041 AC-9)", toolNames(e))
		}

		if err := testbin.WriteFile(fake, []byte(fakeRetro), 0o755); err != nil {
			t.Fatal(err)
		}
		d := "2026-11-13"
		r.Env = []string{"FAKE_DATE=" + d}
		r.Now = func() time.Time { return time.Date(2026, 11, 13, 12, 0, 0, 0, time.Local) }
		if _, err := r.Retro(Reports{Log: "x\n", LogRows: 1}); err != nil {
			t.Fatalf("retro: %v", err)
		}
		b, _ = os.ReadFile(log)
		if !strings.Contains(string(b), "pr create --head docs/retro-"+d+" --base main") {
			t.Errorf("the fake forge holds no pull request for docs/retro-%s:\n%s", d, b)
		}
		if e := lastLogEntry(t, r); strings.Join(toolNames(e), ",") != "push ok,open-pr ok" {
			t.Errorf("the retrospective's tools %v, want push ok,open-pr ok", toolNames(e))
		}
	})
}

func TestTheRunnerPostsTheReplies(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, replies string, extra ...string) (*Runner, string, Entry) {
		t.Helper()
		genv, log := ghEnv(t, fakeGHLog, extra...)
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeCommitOnly), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "owner"}
		a.Defaults()
		a.Judges = []string{"questions"}
		a.Session.Retries = 0
		// The item's open pull request has two review threads, PRRT_a and
		// PRRT_b; the engine reads them, never the session's file.
		r := &Runner{Environ: genv, Env: append([]string{"FAKE_STEP=build", "FAKE_REPLIES=" + replies}, extra...), Root: dir, Claude: fake, Engine: func() (*state.Engine, error) {
			e, err := state.New(dir, a, func(b string) (*state.PR, error) {
				// open once the build committed its fix, as a commented item's is
				if s, _ := gitOut(dir, "log", "-1", "--format=%s", b, "--"); strings.HasPrefix(b, "fix/BUG-1-") && strings.Contains(string(s), "fix(x)") {
					return &state.PR{Number: 7, State: "OPEN"}, nil
				}
				return nil, nil
			})
			if err == nil {
				e.LookupThreads = func(int) ([]state.Thread, error) {
					b := []state.Comment{{Body: "Y too?"}}
					if last := environ.Get(extra, "FAKE_B_LAST"); last != "" { // PRRT_b already answered
						b = append(b, state.Comment{Body: last})
					}
					return []state.Thread{{ID: "PRRT_a", Comments: []state.Comment{{Body: "X is off."}}}, {ID: "PRRT_b", Comments: b}}, nil
				}
			}
			return e, err
		}}
		if _, err := r.Step("BUG-1", "build"); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(log)
		return r, string(b), lastLogEntry(t, r)
	}

	t.Run("T-041 AC-7: a build session writes its replies to a file and runs no gh; the runner's replies tool posts each on its thread", func(t *testing.T) {
		t.Parallel()
		r, gh, e := run(t, "1")
		lines := strings.Split(strings.TrimSpace(gh), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], "addPullRequestReviewThreadReply") || !strings.Contains(lines[0], "thread=PRRT_a") || !strings.Contains(lines[0], "body=factory: fixed in ") || !strings.Contains(lines[1], "thread=PRRT_b") || !strings.Contains(lines[1], "body=factory: no change: the criterion says here.") {
			t.Errorf("the fake forge got %q, want one reply per thread and nothing else", gh)
		}
		if got := strings.Join(toolNames(e), ","); !strings.Contains(got, "replies ok") || e.Error != "" {
			t.Errorf("entry tools %s error %q, want replies ok and no error", got, e.Error)
		}
		e2, _ := r.Engine()
		wt := e2.Adapter.WorktreePath(r.Root, "BUG-1")
		if _, err := os.Stat(filepath.Join(wt, "docs/work-items/BUG-1/replies.json")); !os.IsNotExist(err) {
			t.Errorf("the posted replies file is still there: %v", err)
		}
	})

	repliesLeft := func(t *testing.T, r *Runner) string {
		t.Helper()
		e, err := r.Engine()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(e.Adapter.WorktreePath(r.Root, "BUG-1"), "docs/work-items/BUG-1/replies.json"))
		return string(b)
	}

	t.Run("T-041 AC-7: a reply to a thread that is not one of the item's own review threads posts nothing and names the thread", func(t *testing.T) {
		t.Parallel()
		r, gh, e := run(t, "foreign")
		if gh != "" {
			t.Errorf("the fake forge got %q, want nothing", gh)
		}
		if !strings.Contains(e.Error, "tool replies") || !strings.Contains(e.Error, "PRRT_x is not one of BUG-1's open review threads") {
			t.Errorf("entry error %q, want the replies tool naming PRRT_x", e.Error)
		}
		if !strings.Contains(repliesLeft(t, r), "PRRT_a") {
			t.Error("the refused replies file was removed")
		}
	})

	t.Run("T-041 AC-7: when the second post fails, the file keeps only the reply not posted", func(t *testing.T) {
		t.Parallel()
		r, gh, e := run(t, "1", "GH_FAIL=PRRT_b")
		if n := strings.Count(gh, "addPullRequestReviewThreadReply"); n != 2 {
			t.Errorf("the fake forge got %d posts, want 2:\n%s", n, gh)
		}
		if !strings.Contains(e.Error, "reply to PRRT_b (1 of 2 posted)") {
			t.Errorf("entry error %q, want the failed reply named", e.Error)
		}
		var left []tools.Reply
		if err := json.Unmarshal([]byte(repliesLeft(t, r)), &left); err != nil || len(left) != 1 || left[0].Thread != "PRRT_b" {
			t.Errorf("the replies file holds %+v (%v), want PRRT_b's alone", left, err)
		}
	})

	t.Run("T-041 AC-7: a thread whose last comment is already an answer gets no second reply", func(t *testing.T) {
		t.Parallel()
		_, gh, e := run(t, "1", "FAKE_B_LAST=factory: no change: said before.")
		if n := strings.Count(gh, "addPullRequestReviewThreadReply"); n != 1 || !strings.Contains(gh, "thread=PRRT_a") {
			t.Errorf("the fake forge got %q, want PRRT_a's reply alone", gh)
		}
		if e.Error != "" {
			t.Errorf("entry error %q, want none", e.Error)
		}
	})

	t.Run("T-041 AC-7: a replies file that is a symlink is refused and nothing is posted", func(t *testing.T) {
		t.Parallel()
		_, gh, e := run(t, "link")
		if gh != "" {
			t.Errorf("the fake forge got %q, want nothing", gh)
		}
		if !strings.Contains(e.Error, "tool replies") || !strings.Contains(e.Error, "not a regular file") {
			t.Errorf("entry error %q, want the replies tool refusing the symlink", e.Error)
		}
	})

	t.Run("T-041 AC-7: with no replies file the tool posts nothing and the run log shows no failure", func(t *testing.T) {
		t.Parallel()
		_, gh, e := run(t, "")
		if gh != "" {
			t.Errorf("the fake forge got %q, want nothing", gh)
		}
		if got := strings.Join(toolNames(e), ","); !strings.Contains(got, "replies ok") || e.Error != "" {
			t.Errorf("entry tools %s error %q, want replies ok and no error", got, e.Error)
		}
	})
}

func toolsRun(e *state.Engine, name, id string) error {
	return tools.Run(tools.New(e.Adapter, "", nil), tools.Env{Engine: e, Stdout: io.Discard, Stderr: io.Discard}, name, []string{id})
}
