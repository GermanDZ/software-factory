package claimtest

import (
	"path/filepath"
	"strings"
	"testing"
)

// undoRepo is a clone v of T-2 whose origin's pre-receive hook refuses the
// push with "policy: closed" after holding the lock file v's git directory
// joined with lock ("" for none): the hook runs while claim's branch and
// worktree exist, so the lock can make claim's cleanup fail.
func undoRepo(t *testing.T, title string, lock ...string) string {
	t.Helper()
	_, v := claimRepo(t, "", map[string]string{"T-2": claimItem("T-2", title, "pending", "feature")})
	sh := ""
	if len(lock) > 0 {
		sh = "echo held > '" + filepath.Join(append([]string{pushGit(t, v, "rev-parse", "--absolute-git-dir")}, lock...)...) + "'\n"
	}
	toolsWrite(t, filepath.Join(filepath.Dir(v), "o.git"), "hooks/pre-receive", "#!/bin/sh\n"+sh+"echo 'policy: closed' >&2\nexit 1\n", 0o755)
	return v
}

// TestClaimUndoFails runs claims whose push fails and whose cleanup fails
// too, a step at a time, and reads what claim says it put back (T-108).
func TestClaimUndoFails(t *testing.T) {
	t.Parallel()

	has := func(t *testing.T, errs string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(errs, w) {
				t.Errorf("claim's message lacks %q:\n%s", w, errs)
			}
		}
	}
	lacks := func(t *testing.T, errs string, bad ...string) {
		t.Helper()
		for _, b := range bad {
			if strings.Contains(errs, b) {
				t.Errorf("claim's message says %q:\n%s", b, errs)
			}
		}
	}

	t.Run("T-108 AC-1: a claim whose push fails and whose new worktree cannot be removed says the worktree was kept, with git's reasons for the removal and the push", func(t *testing.T) {
		t.Parallel()
		// A locked worktree is not removed by a single --force.
		v := undoRepo(t, "Locked", "worktrees", "T-2", "locked")
		const b = "feat/T-2-locked"
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim succeeded: %q", errs)
		}
		has(t, errs, "pushing "+b+" to origin failed", "policy: closed", "worktree was kept", "git worktree remove", "locked")
		lacks(t, errs, "put back", "branch was deleted")
		wt := filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")
		if !claimRegistered(v, wt) {
			t.Errorf("the worktree %s is gone, though claim's cleanup could not remove it", wt)
		}
	})

	t.Run("T-108 AC-1b: a claim in the runner's worktree whose push fails and whose worktree cannot be detached says the worktree was kept on the claim branch, with git's reasons for the detach and the push", func(t *testing.T) {
		t.Parallel()
		// A held index lock stops git switch --detach.
		v := undoRepo(t, "Indexed", "worktrees", "T-2", "index.lock")
		const b = "feat/T-2-indexed"
		wt := filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")
		toolsGit(t, v, "worktree", "add", "-q", "--detach", wt, "origin/main")
		_, errs, err := toolsRun(bin, wt, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim succeeded: %q", errs)
		}
		has(t, errs, "pushing "+b+" to origin failed", "policy: closed", "worktree was kept on "+b, "git switch", "index.lock")
		lacks(t, errs, "put back", "branch was deleted")
		if got := pushGit(t, wt, "symbolic-ref", "--short", "HEAD"); got != b {
			t.Errorf("the worktree is on %q, want still %s", got, b)
		}
	})

	t.Run("T-108 AC-2: a claim whose push fails and whose branch cannot be deleted says the branch was kept, with git's reasons for the deletion and the push", func(t *testing.T) {
		t.Parallel()
		// A held ref lock stops git branch -D.
		const b = "feat/T-2-reflocked"
		v := undoRepo(t, "Reflocked", "refs", "heads", b+".lock")
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim succeeded: %q", errs)
		}
		has(t, errs, "pushing "+b+" to origin failed", "policy: closed", "branch was kept", "git branch", ".lock")
		lacks(t, errs, "branch was deleted")
		if claimGit(v, "rev-parse", "--verify", "-q", "refs/heads/"+b) == "" {
			t.Errorf("%s is gone, though claim's cleanup could not delete it", b)
		}
		// The worktree's removal did not fail, and the message says so.
		has(t, errs, "worktree was put back")
		if claimRegistered(v, filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")) {
			t.Errorf("the worktree was kept, though its removal could succeed")
		}
	})

	for _, runner := range []bool{false, true} {
		name := "a new worktree"
		if runner {
			name = "the runner's worktree"
		}
		t.Run("T-108 AC-3: a claim in "+name+" whose push fails and whose cleanup succeeds says the branch was deleted and the worktree put back, with git's push reason", func(t *testing.T) {
			t.Parallel()
			v := undoRepo(t, "Clean")
			const b = "feat/T-2-clean"
			dir, wt := v, filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")
			if runner {
				toolsGit(t, v, "worktree", "add", "-q", "--detach", wt, "origin/main")
				dir = wt
			}
			_, errs, err := toolsRun(bin, dir, "--offline", "claim", "T-2")
			if err == nil {
				t.Fatalf("claim succeeded: %q", errs)
			}
			has(t, errs, "pushing "+b+" to origin failed, so this run's branch was deleted and its worktree put back: ", "policy: closed")
			lacks(t, errs, "kept")
			if claimGit(v, "rev-parse", "--verify", "-q", "refs/heads/"+b) != "" {
				t.Errorf("v kept %s", b)
			}
			if runner {
				if got := claimGit(wt, "symbolic-ref", "-q", "--short", "HEAD"); got != "" {
					t.Errorf("the runner's worktree is on %q, want detached", got)
				}
			} else if claimRegistered(v, wt) {
				t.Errorf("the new worktree was kept")
			}
		})
	}
}
