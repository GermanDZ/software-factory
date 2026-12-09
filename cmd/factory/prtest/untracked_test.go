package prtest

import (
	"os"
	"strings"
	"testing"
)

// TestPRUntracked holds factory pr to the commit it pushes, as factory
// gate is held: a file git neither tracks nor ignores refuses (BUG-035).
func TestPRUntracked(t *testing.T) {
	t.Parallel()
	t.Run("BUG-035 AC-2: factory pr refuses an untracked file git does not ignore, naming it, and pushes nothing", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := shipPRRepo(t, "")
		toolsWrite(t, wt, "pkg/stray.go", "package pkg\n", 0o644)
		env, logFile, _ := shipGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 1 {
			t.Fatalf("factory pr exited %d, want 1:\n%s%s", code, out, errs)
		}
		if !strings.Contains(errs, "pkg/stray.go") {
			t.Errorf("the error does not name the file:\n%s", errs)
		}
		if remote := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch); remote != "" && strings.Fields(remote)[0] == claimGit(wt, "rev-parse", "HEAD") {
			t.Errorf("pr pushed %s", branch)
		}
		if b, err := os.ReadFile(logFile); err == nil && len(b) > 0 {
			t.Errorf("pr called gh:\n%s", b)
		}
	})
}
