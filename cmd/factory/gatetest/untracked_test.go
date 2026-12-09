package gatetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGateUntracked holds factory gate to the commit it records: a file
// the worktree holds and git neither tracks nor ignores is not in that
// commit, so the gate refuses before running anything (BUG-035).
func TestGateUntracked(t *testing.T) {
	t.Parallel()
	t.Run("BUG-035 AC-1: factory gate refuses an untracked file git does not ignore, naming it, running no gate command and writing no gate.md", func(t *testing.T) {
		t.Parallel()
		for _, stray := range []string{"stray.go", "pkg/deep/new_test.go"} {
			w, wt, branch := shipRepo(t, shipGateCmd)
			toolsWrite(t, wt, stray, "package x\n", 0o644)
			before := claimGit(w, "rev-parse", branch)
			out, errs, code, pwdFile := shipGate(t, w)
			if code != 1 {
				t.Fatalf("%s: factory gate exited %d, want 1:\n%s%s", stray, code, out, errs)
			}
			if !strings.Contains(errs, stray) {
				t.Errorf("%s: the error does not name the file:\n%s", stray, errs)
			}
			if _, err := os.Stat(pwdFile); err == nil {
				t.Errorf("%s: the gate command ran", stray)
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/gate.md")); err == nil {
				t.Errorf("%s: gate.md was written", stray)
			}
			if after := claimGit(w, "rev-parse", branch); after != before {
				t.Errorf("%s: %s moved from %s to %s", stray, branch, before, after)
			}
			if _, err := os.Stat(filepath.Join(wt, stray)); err != nil {
				t.Errorf("%s: the untracked file is gone: %v", stray, err)
			}
		}
	})

	t.Run("BUG-035 AC-3: with only ignored files untracked, factory gate runs the gate and records it as before", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := shipRepo(t, shipGateCmd)
		toolsWrite(t, wt, ".gitignore", "/out/\n", 0o644)
		toolsGit(t, wt, "add", ".gitignore")
		toolsGit(t, wt, "commit", "-qm", "ignore out")
		toolsWrite(t, wt, "out/factory", "built\n", 0o755)
		out, errs, code, pwdFile := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate exited %d, want 0:\n%s%s", code, out, errs)
		}
		if ran, err := os.ReadFile(pwdFile); err != nil || !claimSame(strings.TrimSpace(string(ran)), wt) {
			t.Errorf("the gate ran in %q (%v), want the worktree %s", ran, err, wt)
		}
		if rec := shipGateRecord(t, w, branch); rec["result"] != "pass" {
			t.Errorf("the record's result is %q, want pass", rec["result"])
		}
		if _, err := os.Stat(filepath.Join(wt, "out/factory")); err != nil {
			t.Errorf("the ignored file is gone: %v", err)
		}
	})
}
