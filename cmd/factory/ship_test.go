package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The helpers here are prefixed ship*, so they sit beside the other test
// files' without clashing; they reuse claimRepo, claimItem, claimGit,
// claimSame, toolsWrite and toolsGit.

// shipGateScript is a gate that writes the directory it ran in to
// $SHIP_PWD, prints 40 numbered lines and exits $SHIP_EXIT (default 0).
const shipGateScript = "#!/bin/sh\npwd > \"$SHIP_PWD\"\ni=1\nwhile [ $i -le 40 ]; do echo \"line $i\"; i=$((i+1)); done\nexit ${SHIP_EXIT:-0}\n"

// shipRepo is a bare origin and a clone w whose origin/main holds an
// adapter with the given commands: lines (indented two spaces each), T-1
// and ci/gate.sh. T-1 is claimed with the real binary, so its branch is
// pushed and its worktree wt registered. A later commit on origin/main
// (later.txt) is not yet on the branch.
func shipRepo(t *testing.T, commands string) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, commands, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	toolsWrite(t, w, "ci/gate.sh", shipGateScript, 0o755)
	toolsWrite(t, w, "shared.txt", "one\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "gate script")
	toolsGit(t, w, "push", "-q", "origin", "main")
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, w, "later.txt", "later\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "later on main")
	toolsGit(t, w, "push", "-q", "origin", "main")
	return w, wt, branch
}

// shipRun runs the binary in dir with the extra environment and returns
// stdout, stderr and the exit code.
func shipRun(t *testing.T, dir string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return out.String(), errb.String(), 0
	case errors.As(err, &ee):
		return out.String(), errb.String(), ee.ExitCode()
	}
	t.Fatalf("running factory %v: %v", args, err)
	return "", "", -1
}

// shipGate runs factory --offline gate T-1 from w, the gate writing its
// directory to a file it returns.
func shipGate(t *testing.T, w string, env ...string) (stdout, stderr string, code int, pwdFile string) {
	t.Helper()
	pwdFile = filepath.Join(t.TempDir(), "pwd")
	stdout, stderr, code = shipRun(t, w, append([]string{"SHIP_PWD=" + pwdFile}, env...), "--offline", "gate", "T-1")
	return stdout, stderr, code, pwdFile
}

const shipGateCmd = "commands:\n  gate: sh ci/gate.sh\n"

func TestGate(t *testing.T) {
	t.Run("T-013 AC-1: factory gate merges the base, runs the gate in the worktree and commits gate.md with the command, the sha and the last lines", func(t *testing.T) {
		w, wt, branch := shipRepo(t, shipGateCmd)
		out, errs, code, pwdFile := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if !shipAncestor(w, "origin/main", branch) {
			t.Errorf("%s does not hold origin/main's later commit after the gate", branch)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		if parents := strings.Fields(claimGit(w, "rev-list", "--parents", "-n1", merge)); len(parents) != 3 {
			t.Errorf("%s^ is not the base's merge: parents %v", branch, parents)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate pass at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.md" {
			t.Errorf("the record's commit touches %q, want only gate.md", files)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"tool: gate\n", "command: sh ci/gate.sh\n", "sha: " + merge + "\n", "result: pass\n", "exit: 0\n"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		lines := strings.Split(rec, "\n")
		has := func(l string) bool {
			for _, x := range lines {
				if x == l {
					return true
				}
			}
			return false
		}
		for i := 11; i <= 40; i++ {
			if l := "line " + strconv.Itoa(i); !has(l) {
				t.Errorf("gate.md lacks %q", l)
			}
		}
		if has("line 10") {
			t.Errorf("gate.md holds line 10; it keeps the last 30 lines:\n%s", rec)
		}
		ran, err := os.ReadFile(pwdFile)
		if err != nil || !claimSame(strings.TrimSpace(string(ran)), wt) {
			t.Errorf("the gate ran in %q (%v), want the worktree %s", ran, err, wt)
		}
		for _, want := range []string{"docs/work-items/T-1/gate.md", merge[:7], "pass"} {
			if !strings.Contains(out, want) {
				t.Errorf("gate's output lacks %q:\n%s", want, out)
			}
		}
		if s := claimGit(wt, "status", "--porcelain", "--untracked-files=no"); s != "" {
			t.Errorf("the worktree is left dirty:\n%s", s)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+branch) == claimGit(w, "rev-parse", branch) {
			t.Errorf("gate pushed %s; pushing is pr's", branch)
		}
	})

	t.Run("a failing gate is recorded as fail with its exit, committed, and exits 1", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		out, errs, code, _ := shipGate(t, w, "SHIP_EXIT=3")
		if code != 1 {
			t.Fatalf("factory gate exited %d with a red gate, want 1:\n%s%s", code, out, errs)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"result: fail\n", "exit: 3\n", "sha: " + merge + "\n", "line 40"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate fail at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
	})

	refused := []struct {
		name, commands, want string
		setup                func(t *testing.T, w, wt, branch string)
	}{
		{"no worktree", shipGateCmd, "no worktree", func(t *testing.T, w, wt, _ string) {
			toolsGit(t, w, "worktree", "remove", wt)
		}},
		{"a worktree on another branch", shipGateCmd, "is on other", func(t *testing.T, _, wt, _ string) {
			toolsGit(t, wt, "switch", "-q", "-c", "other")
		}},
		{"a dirty tracked tree", shipGateCmd, "uncommitted", func(t *testing.T, _, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "dirty\n", 0o644)
		}},
		{"no gate command", "", "no gate command", nil},
		{"a merge conflict", shipGateCmd, "shared.txt", func(t *testing.T, w, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "branch\n", 0o644)
			toolsGit(t, wt, "commit", "-qam", "branch side")
			toolsWrite(t, w, "shared.txt", "main\n", 0o644)
			toolsGit(t, w, "commit", "-qam", "main side")
			toolsGit(t, w, "push", "-q", "origin", "main")
		}},
	}
	for _, c := range refused {
		t.Run("refuses "+c.name+" and commits nothing", func(t *testing.T) {
			w, wt, branch := shipRepo(t, c.commands)
			if c.setup != nil {
				c.setup(t, w, wt, branch)
			}
			before := claimGit(w, "rev-parse", branch)
			out, errs, code, pwdFile := shipGate(t, w)
			if code != 1 {
				t.Fatalf("factory gate exited %d, want 1:\n%s%s", code, out, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("the error does not say %q:\n%s", c.want, errs)
			}
			if after := claimGit(w, "rev-parse", branch); after != before {
				t.Errorf("%s moved from %s to %s", branch, before, after)
			}
			if _, err := os.Stat(pwdFile); err == nil {
				t.Errorf("the gate command ran")
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/gate.md")); err == nil {
				t.Errorf("gate.md was written")
			}
			if shipIsDir(wt) {
				if claimGit(wt, "rev-parse", "-q", "--verify", "MERGE_HEAD") != "" {
					t.Errorf("the merge was left in progress")
				}
			}
		})
	}
}

// shipAncestor reports whether a is an ancestor of b in dir.
func shipAncestor(dir, a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = dir
	return cmd.Run() == nil
}

func shipIsDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
