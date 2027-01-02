package statustest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// The helpers here are prefixed where*. The worktrees directory has a space
// and a quote in its name, so a command printed unquoted fails when it is run.
const whereAdapter = "forge: none\njudges: []\nsession: {worktrees: \"../owner's trees\"}\n"

const whereBranch = "feat/T-1-t-1-title"

// whereRepo is two clones, w and v, of an origin with T-1 and T-2 ready,
// T-3 parked and T-4 done.
func whereRepo(t *testing.T) (w, v string) {
	t.Helper()
	return factorytest.ClaimRepo(t, whereAdapter, map[string]string{
		"T-1": item("T-1", "pending"), "T-2": item("T-2", "pending"),
		"T-3": item("T-3", "parked"), "T-4": item("T-4", "done"),
	})
}

// whereClaimed is whereRepo's w, on main, with T-1 claimed from v. The
// clones share a parent, so claim puts both clones' worktrees in one
// directory: v's is removed, as if v were on another machine.
func whereClaimed(t *testing.T) string {
	t.Helper()
	w, v := whereRepo(t)
	factory(t, v, "claim", "T-1")
	sh(t, v, "git", "worktree", "remove", whereTree(t, v, "T-1"))
	sh(t, w, "git", "fetch", "-q", "origin")
	return w
}

// whereTree is where claim puts id's worktree for the clone w.
func whereTree(t *testing.T, w, id string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(filepath.Dir(w))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "owner's trees", id)
}

// whereBrief runs factory brief on dir and returns stdout and the stderr
// lines that start "factory: worktree: ", without that prefix.
func whereBrief(t *testing.T, dir string, args ...string) (string, []string) {
	t.Helper()
	args = append([]string{"--repo", dir, "--offline"}, args...)
	out, errs, code := factorytest.Run(t.Context(), dir, nil, args...)
	if code != 0 {
		t.Fatalf("factory %v: exit %d\n%s", args, code, errs)
	}
	var notes []string
	for l := range strings.SplitSeq(errs, "\n") {
		if n, ok := strings.CutPrefix(l, "factory: worktree: "); ok {
			notes = append(notes, n)
		}
	}
	return out, notes
}

// whereHolds fails unless there is one note and it holds every want.
func whereHolds(t *testing.T, notes []string, want ...string) string {
	t.Helper()
	if len(notes) != 1 {
		t.Fatalf("worktree notes %q, want one", notes)
	}
	for _, s := range want {
		if !strings.Contains(notes[0], s) {
			t.Errorf("the note lacks %q:\n%s", s, notes[0])
		}
	}
	return notes[0]
}

// whereRun runs the command the note ends with, as printed, in a shell
// whose directory is not the clone.
func whereRun(t *testing.T, note string) {
	t.Helper()
	_, cmd, ok := strings.Cut(note, "run: ")
	if !ok {
		t.Fatalf("the note gives no command:\n%s", note)
	}
	sh(t, t.TempDir(), "sh", "-c", cmd)
}

func TestBriefOutsideTheWorktree(t *testing.T) {
	t.Parallel()

	t.Run("BUG-059 AC-1: on main, with T-1 claimed by a pushed branch and no worktree here, factory brief T-1 names the branch, warns of the session holding the claim, and its command as printed makes the worktree where claim would, in which the note is gone", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		_, notes := whereBrief(t, w, "brief", "T-1")
		note := whereHolds(t, notes, "is not T-1's worktree", whereBranch, "may be working on it elsewhere")

		whereRun(t, note)
		wt := whereTree(t, w, "T-1")
		if got := strings.TrimSpace(sh(t, wt, "git", "symbolic-ref", "--short", "HEAD")); got != whereBranch {
			t.Errorf("the worktree is on %q, want %s", got, whereBranch)
		}
		if got := strings.TrimSpace(sh(t, wt, "git", "rev-parse", "--abbrev-ref", "@{upstream}")); got != "origin/"+whereBranch {
			t.Errorf("the branch's upstream is %q", got)
		}
		if _, notes = whereBrief(t, wt, "brief", "T-1"); len(notes) != 0 {
			t.Errorf("in the new worktree: %q, want no note", notes)
		}
		if _, notes = whereBrief(t, filepath.Join(wt, "docs"), "brief", "T-1"); len(notes) != 0 {
			t.Errorf("in a directory of the new worktree: %q, want no note", notes)
		}
	})

	t.Run("BUG-059 AC-1: the binary run with no --repo says it in the clone, naming its directory, and says none of it in T-1's worktree", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		brief := func(dir string) string {
			cmd := exec.Command(bin, "--offline", "brief", "T-1")
			cmd.Dir = dir
			var errb strings.Builder
			cmd.Stderr = &errb
			if err := cmd.Run(); err != nil {
				t.Fatalf("factory brief T-1 in %s: %v\n%s", dir, err, errb.String())
			}
			return errb.String()
		}
		note := brief(w)
		if want := "this checkout (" + filepath.Join(filepath.Dir(filepath.Dir(whereTree(t, w, "T-1"))), "w") + ") is not T-1's worktree"; !strings.Contains(note, want) {
			t.Errorf("stderr lacks %q:\n%s", want, note)
		}
		whereRun(t, strings.TrimSpace(note))
		if errs := brief(whereTree(t, w, "T-1")); strings.Contains(errs, "worktree: ") {
			t.Errorf("in T-1's worktree: %s", errs)
		}
	})

	t.Run("BUG-059 AC-1: run from another item's worktree, the command still makes T-1's where claim would, with a second remote holding the branch too", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		factory(t, w, "claim", "T-2")
		sh(t, w, "git", "remote", "add", "fork", strings.TrimSpace(sh(t, w, "git", "remote", "get-url", "origin")))
		sh(t, w, "git", "fetch", "-q", "fork")
		_, notes := whereBrief(t, whereTree(t, w, "T-2"), "brief", "T-1")
		whereRun(t, whereHolds(t, notes, whereBranch))
		if _, notes = whereBrief(t, whereTree(t, w, "T-1"), "brief", "T-1"); len(notes) != 0 {
			t.Errorf("in the new worktree: %q, want no note", notes)
		}
	})

	t.Run("BUG-059 AC-1: when T-1's worktree was deleted by hand and git still lists it, the command makes it again", func(t *testing.T) {
		t.Parallel()
		w, _ := whereRepo(t)
		factory(t, w, "claim", "T-1")
		wt := whereTree(t, w, "T-1")
		if err := os.RemoveAll(wt); err != nil {
			t.Fatal(err)
		}
		_, notes := whereBrief(t, w, "brief", "T-1")
		whereRun(t, whereHolds(t, notes, "may be working on it elsewhere"))
		if _, notes = whereBrief(t, wt, "brief", "T-1"); len(notes) != 0 {
			t.Errorf("in the new worktree: %q, want no note", notes)
		}
	})

	t.Run("BUG-059 AC-1: with a local branch left behind origin's, the command makes the worktree at origin's tip; with one that diverged from it no command is given", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		tip := sh(t, w, "git", "rev-parse", "origin/"+whereBranch)
		sh(t, w, "git", "branch", "-q", whereBranch, "origin/main")
		_, notes := whereBrief(t, w, "brief", "T-1")
		whereRun(t, whereHolds(t, notes, whereBranch))
		wt := whereTree(t, w, "T-1")
		if got := sh(t, wt, "git", "rev-parse", "HEAD"); got != tip {
			t.Errorf("the worktree is at %s, want origin's %s", got, tip)
		}

		sh(t, wt, "git", "reset", "-q", "--hard", "origin/main")
		sh(t, wt, "git", "commit", "-q", "--allow-empty", "-m", "another start")
		sh(t, w, "git", "worktree", "remove", wt)
		_, notes = whereBrief(t, w, "brief", "T-1")
		if n := whereHolds(t, notes, whereBranch, "diverged"); strings.Contains(n, "run: ") {
			t.Errorf("a command is given for a diverged branch:\n%s", n)
		}
	})

	t.Run("BUG-059 AC-1: a local branch ahead of origin's keeps its commits in the worktree the command makes", func(t *testing.T) {
		t.Parallel()
		w, _ := whereRepo(t)
		factory(t, w, "claim", "T-1")
		wt := whereTree(t, w, "T-1")
		sh(t, wt, "git", "commit", "-q", "--allow-empty", "-m", "not pushed")
		tip := sh(t, wt, "git", "rev-parse", "HEAD")
		sh(t, w, "git", "worktree", "remove", wt)
		_, notes := whereBrief(t, w, "brief", "T-1")
		whereRun(t, whereHolds(t, notes, whereBranch))
		if got := sh(t, wt, "git", "rev-parse", "HEAD"); got != tip {
			t.Errorf("the worktree is at %s, want the unpushed %s", got, tip)
		}
	})

	t.Run("BUG-059 AC-1: no command is given when git holds the item's missing worktree locked", func(t *testing.T) {
		t.Parallel()
		w, _ := whereRepo(t)
		factory(t, w, "claim", "T-1")
		wt := whereTree(t, w, "T-1")
		sh(t, w, "git", "worktree", "lock", "--reason", "on a disk not mounted", wt)
		if err := os.RemoveAll(wt); err != nil {
			t.Fatal(err)
		}
		_, notes := whereBrief(t, w, "brief", "T-1")
		if n := whereHolds(t, notes, wt, "locked"); strings.Contains(n, "run: ") {
			t.Errorf("a command git refuses is given:\n%s", n)
		}
	})

	t.Run("BUG-059 AC-1: with the base on another remote, the command makes the worktree from origin's branch, the one the brief read", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		tip := sh(t, w, "git", "rev-parse", "origin/"+whereBranch)
		sh(t, w, "git", "remote", "add", "upstream", strings.TrimSpace(sh(t, w, "git", "remote", "get-url", "origin")))
		sh(t, w, "git", "fetch", "-q", "upstream", "main")
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		toolsWrite(t, filepath.Dir(cfg), "factory.yml", "items_dir: docs/work-items\nbase: upstream/main\ntest_globs: [\"*_test.go\"]\n"+whereAdapter, 0o644)
		_, notes := whereBrief(t, w, "--config", cfg, "brief", "T-1")
		whereRun(t, whereHolds(t, notes, whereBranch))
		if got := sh(t, whereTree(t, w, "T-1"), "git", "rev-parse", "HEAD"); got != tip {
			t.Errorf("the worktree is at %s, want origin's %s", got, tip)
		}
	})

	t.Run("BUG-059 AC-1: no command is given for a directory at T-1's path that is not on its branch, nor for a branch name claim would refuse", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		wt := whereTree(t, w, "T-1")
		sh(t, w, "git", "worktree", "add", "-q", "--detach", wt, "origin/main")
		_, notes := whereBrief(t, w, "brief", "T-1")
		if n := whereHolds(t, notes, whereBranch, wt, "not on that branch"); strings.Contains(n, "run: ") {
			t.Errorf("a command that would fail is given:\n%s", n)
		}

		sh(t, w, "git", "push", "-q", "origin", "origin/"+whereBranch+":refs/heads/feat/T-2-$(id)")
		sh(t, w, "git", "fetch", "-q", "origin")
		_, notes = whereBrief(t, w, "brief", "T-2")
		if n := whereHolds(t, notes, `"feat/T-2-$(id)"`); strings.Contains(n, "run: ") {
			t.Errorf("a command is given for an unsafe branch name:\n%s", n)
		}
	})

	t.Run("BUG-059 AC-2: for an item no branch claims the note says so and names factory claim; for one whose worktree this clone has it names the path", func(t *testing.T) {
		t.Parallel()
		w, _ := whereRepo(t)
		_, notes := whereBrief(t, w, "brief", "T-2")
		whereHolds(t, notes, "is not T-2's worktree", "no branch claims T-2", "factory claim T-2")

		factory(t, w, "claim", "T-2")
		_, notes = whereBrief(t, w, "brief", "T-2")
		n := whereHolds(t, notes, "is not T-2's worktree", "feat/T-2-t-2-title", whereTree(t, w, "T-2"))
		if strings.Contains(n, "factory claim") || strings.Contains(n, "run: ") {
			t.Errorf("the note sends the reader past the worktree that exists:\n%s", n)
		}
	})

	t.Run("BUG-059 AC-2: a parked or done item, which claim refuses, is said to be unclaimed without naming factory claim", func(t *testing.T) {
		t.Parallel()
		w, _ := whereRepo(t)
		for id, st := range map[string]string{"T-3": "parked", "T-4": "done"} {
			_, notes := whereBrief(t, w, "brief", id, "--step", "build")
			if n := whereHolds(t, notes, "no branch claims "+id, st); strings.Contains(n, "factory claim") {
				t.Errorf("claim refuses %s, and the note names it:\n%s", id, n)
			}
		}
	})

	t.Run("BUG-059 AC-3: in each case stdout is the brief printed without the note, and --json has the note under notes and not in brief", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		check := func(name, id, want string) {
			out, notes := whereBrief(t, w, "brief", id, "--step", "build")
			note := whereHolds(t, notes)
			if out != want {
				t.Errorf("%s: stdout differs from the brief without the note:\n%s", name, out)
			}
			js, _ := whereBrief(t, w, "--json", "brief", id, "--step", "build")
			var got struct {
				Brief string   `json:"brief"`
				Notes []string `json:"notes"`
			}
			if err := json.Unmarshal([]byte(js), &got); err != nil {
				t.Fatalf("%s: not JSON: %v\n%s", name, err, js)
			}
			if got.Brief != want {
				t.Errorf("%s: --json's brief differs from the brief without the note", name)
			}
			if len(got.Notes) != 1 || got.Notes[0] != "worktree: "+note {
				t.Errorf("%s: notes %q, want the one on stderr: %q", name, got.Notes, note)
			}
		}
		// The brief without the note: T-1's from a worktree on its branch.
		// It is removed again for the case with none.
		wt := whereTree(t, w, "T-1")
		sh(t, w, "git", "worktree", "add", "-q", "-b", whereBranch, wt, "origin/"+whereBranch)
		plain, notes := whereBrief(t, wt, "brief", "T-1", "--step", "build")
		if len(notes) != 0 {
			t.Fatalf("on the branch: notes %q, want none", notes)
		}
		check("claimed, with a worktree", "T-1", plain)
		sh(t, w, "git", "worktree", "remove", wt)
		check("claimed, with no worktree", "T-1", plain)

		// An unclaimed item has no worktree to print it from: what the
		// brief holds is the text with no line of the note in it.
		out, notes := whereBrief(t, w, "brief", "T-2", "--step", "build")
		if n := whereHolds(t, notes); strings.Contains(out, n) || strings.Contains(out, "is not T-2's worktree") {
			t.Errorf("the note is in the brief:\n%s", out)
		}
		check("not claimed", "T-2", out)
	})

	t.Run("BUG-059 AC-3: the brief factory step gives its session holds no such note", func(t *testing.T) {
		t.Parallel()
		w := whereClaimed(t)
		_, notes := whereBrief(t, w, "brief", "T-1", "--step", "build")
		whereHolds(t, notes, "is not T-1's worktree", "may be working on it elsewhere")
		dir := t.TempDir()
		prompt := filepath.Join(dir, "prompt")
		toolsWrite(t, dir, "claude", "#!/bin/sh\ncat > '"+prompt+"'\n"+
			`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'`+"\n", 0o755)
		env := plugEnv(t.TempDir(), dir, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
		_, errs, _ := factorytest.Run(t.Context(), w, env, "--repo", w, "--offline", "step", "T-1", "--step", "build")
		b, err := os.ReadFile(prompt)
		if err != nil {
			t.Fatalf("no session started: %v\n%s", err, errs)
		}
		if !strings.Contains(string(b), "# sf-build T-1") {
			t.Fatalf("the session's prompt is not T-1's brief:\n%s", b)
		}
		for _, s := range []string{"is not T-1's worktree", "may be working on it elsewhere"} {
			if strings.Contains(string(b), s) {
				t.Errorf("the session's brief holds %q", s)
			}
		}
	})

	t.Run("BUG-059 AC-3: a decision's brief, whose step works on no item's branch, carries no note", func(t *testing.T) {
		t.Parallel()
		w, _ := factorytest.ClaimRepo(t, whereAdapter+"decisions: docs/decisions\n", map[string]string{"T-1": item("T-1", "pending")})
		toolsWrite(t, w, "docs/decisions/D-001.md", "# D-001 — A call\n\n**Date**: 2026-01-01\n\n**status**: proposed\n\n**Decision**: one.\n", 0o644)
		sh(t, w, "git", "add", "-A")
		sh(t, w, "git", "commit", "-qm", "a decision")
		sh(t, w, "git", "push", "-q", "origin", "main")
		_, notes := whereBrief(t, w, "brief", "T-1", "--step", "judge-owner")
		whereHolds(t, notes, "no branch claims T-1")
		out, notes := whereBrief(t, w, "brief", "D-001", "--step", "judge-owner")
		if !strings.Contains(out, "D-001") || len(notes) != 0 {
			t.Errorf("notes %q, want none, on:\n%s", notes, out)
		}
	})
}
