package prtest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestShipToolsRunNoHooks(t *testing.T) {
	t.Parallel()
	t.Run("BUG-034 AC-1: with core.hooksPath set to hooks that each write a marker, factory gate on a branch whose base has moved, then factory done and factory pr, leave no marker", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := shipPRRepo(t, "")
		// The base moves after the branch was cut: a later commit on
		// origin's main the clone has not fetched, so the gate fetches
		// and merges it.
		old := claimGit(w, "rev-parse", "refs/remotes/origin/main")
		toolsWrite(t, w, "later.txt", "later\n", 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "later on main")
		later := claimGit(w, "rev-parse", "HEAD")
		toolsGit(t, w, "push", "-q", "origin", "main")
		toolsGit(t, w, "update-ref", "refs/remotes/origin/main", old)
		marks := factorytest.MarkHooks(t, wt)
		env, logFile, _ := shipGH(t)

		for _, args := range [][]string{{"--offline", "gate", "T-1"}, {"--offline", "done", "T-1"}, {"--offline", "pr", "T-1"}} {
			if out, errs, code := shipRun(t, w, env, args...); code != 0 {
				t.Fatalf("factory %s exited %d:\n%s%s", strings.Join(args, " "), code, out, errs)
			}
		}
		if !shipAncestor(w, later, branch) {
			t.Fatalf("%s does not hold the base's later commit: the gate did not merge the moved base", branch)
		}
		if parents := strings.Fields(claimGit(wt, "rev-list", "--parents", "-n1", "--merges", "HEAD")); len(parents) != 3 {
			t.Fatalf("no merge commit of the base on %s: %v", branch, parents)
		}
		if s := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(s, "status: done") {
			t.Fatalf("factory done did not commit status: done:\n%s", s)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") {
			t.Fatalf("factory pr did not create the pull request:\n%s", calls)
		}
		if ran := factorytest.HookMarks(t, marks); len(ran) != 0 {
			t.Errorf("hooks ran during gate, done and pr:\n%s", strings.Join(ran, "\n"))
		}
	})
}
