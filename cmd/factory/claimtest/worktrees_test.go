package claimtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorktreesPattern(t *testing.T) {
	t.Parallel()
	t.Run("T-053 AC-1: with session.worktrees ../<repo>-{id}, claim makes the item's worktree there, and done and gate find it", func(t *testing.T) {
		w, _ := claimRepo(t, "commands: {gate: \"true\"}\nsession: {worktrees: \"../w-{id}\"}\n", map[string]string{
			"T-1": claimItem("T-1", "A sibling worktree", "pending", "feature"),
		})
		wt := filepath.Join(filepath.Dir(w), "w-T-1")

		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		if !claimRegistered(w, wt) {
			t.Fatalf("%s is not a registered worktree:\n%s", wt, claimGit(w, "worktree", "list"))
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(w), "w-worktrees")); err == nil {
			t.Errorf("claim also made the default ../w-worktrees")
		}

		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		if body := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(body, "\nstatus: done\n") {
			t.Errorf("done did not commit status: done in %s:\n%s", wt, body)
		}

		if out, errs, err := toolsRun(bin, w, "--offline", "gate", "T-1"); err != nil {
			t.Fatalf("factory gate T-1: %v\n%s%s", err, out, errs)
		}
		if rec := claimGit(wt, "show", "HEAD:docs/work-items/T-1/gate.md"); !strings.Contains(rec, "result: pass") {
			t.Errorf("gate did not record a pass in %s:\n%s", wt, rec)
		}
	})
}
