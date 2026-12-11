package claimtest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestClaimRunsNoHooks(t *testing.T) {
	t.Parallel()
	t.Run("BUG-034 AC-2: factory claim on a ready item, with core.hooksPath set to hooks that each write a marker, leaves no marker from its worktree add, commit and push", func(t *testing.T) {
		t.Parallel()
		w, _ := claimRepo(t, "", map[string]string{"T-1": claimItem("T-1", "Hooked", "pending", "feature")})
		marks := factorytest.MarkHooks(t, w)
		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		const b = "feat/T-1-hooked"
		wt := filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
		if got := claimGit(wt, "rev-parse", "--abbrev-ref", "HEAD"); got != b {
			t.Fatalf("the claim's worktree is on %q, want %s", got, b)
		}
		if s := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(s, "status: in-progress") {
			t.Fatalf("the claim did not commit status: in-progress:\n%s", s)
		}
		if got := claimGit(w, "ls-remote", "origin", "refs/heads/"+b); got == "" {
			t.Fatalf("the claim did not push %s", b)
		}
		if ran := factorytest.HookMarks(t, marks); len(ran) != 0 {
			t.Errorf("hooks ran during factory claim:\n%s", strings.Join(ran, "\n"))
		}
	})
}
