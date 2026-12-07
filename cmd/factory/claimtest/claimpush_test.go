package claimtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pushGit is git's trimmed stdout in dir; a git that fails fails the test,
// so "" means git found nothing, never that it could not look.
func pushGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, errs, err := toolsRun("git", dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, errs)
	}
	return strings.TrimSpace(out)
}

// TestClaimPushFails keeps a claim whose push fails for a reason other than
// a branch already on the origin apart from a lost race (BUG-030).
func TestClaimPushFails(t *testing.T) {
	t.Parallel()

	// cleaned checks that v holds no branch or worktree for T-2's claim.
	cleaned := func(t *testing.T, v, b string) {
		t.Helper()
		if claimGit(v, "rev-parse", "--verify", "-q", "refs/heads/"+b) != "" {
			t.Errorf("v kept its own %s after the failed push", b)
		}
		vwt := filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")
		if _, err := os.Stat(vwt); err == nil || claimWorktrees(v) != 1 {
			t.Errorf("v kept a worktree after the failed push: %d worktrees", claimWorktrees(v))
		}
	}

	t.Run("BUG-030 AC-1: a push URL that is not a repository fails the claim with git's reason, names no other clone, and leaves no branch or worktree", func(t *testing.T) {
		t.Parallel()
		_, v := claimRepo(t, "", map[string]string{"T-2": claimItem("T-2", "Pushed", "pending", "feature")})
		const b = "feat/T-2-pushed"
		toolsGit(t, v, "config", "remote.origin.pushurl", filepath.Join(filepath.Dir(v), "nowhere.git"))
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim with a push URL that is no repository succeeded: %q", errs)
		}
		for _, want := range []string{"pushing " + b + " to origin failed", "does not appear to be a git repository"} {
			if !strings.Contains(errs, want) {
				t.Errorf("claim's message lacks %q:\n%s", want, errs)
			}
		}
		if strings.Contains(errs, "another clone") || strings.Contains(errs, "refused") {
			t.Errorf("claim's message blames another clone:\n%s", errs)
		}
		cleaned(t, v, b)
		if got := pushGit(t, v, "ls-remote", "origin", "refs/heads/"+b); got != "" {
			t.Errorf("origin holds %s: %q", b, got)
		}
	})

	t.Run("BUG-030 AC-2: an origin whose pre-receive hook refuses the push fails the claim with the hook's reason, names no other clone, and holds no branch", func(t *testing.T) {
		t.Parallel()
		_, v := claimRepo(t, "", map[string]string{"T-2": claimItem("T-2", "Hooked", "pending", "feature")})
		const b = "feat/T-2-hooked"
		origin := filepath.Join(filepath.Dir(v), "o.git")
		toolsWrite(t, origin, "hooks/pre-receive", "#!/bin/sh\necho 'policy: no claims on Sundays' >&2\nexit 1\n", 0o755)
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim against a refusing hook succeeded: %q", errs)
		}
		for _, want := range []string{"pushing " + b + " to origin failed", "policy: no claims on Sundays"} {
			if !strings.Contains(errs, want) {
				t.Errorf("claim's message lacks %q:\n%s", want, errs)
			}
		}
		if strings.Contains(errs, "another clone") {
			t.Errorf("claim's message blames another clone:\n%s", errs)
		}
		cleaned(t, v, b)
		if got := pushGit(t, v, "ls-remote", "origin", "refs/heads/"+b); got != "" {
			t.Errorf("origin holds %s: %q", b, got)
		}
		if got := pushGit(t, v, "ls-remote", "--heads", "origin"); strings.Contains(got, "T-2") {
			t.Errorf("origin holds a branch for T-2: %q", got)
		}
	})
	t.Run("a push that reaches the origin but fails on a second push URL keeps this clone's claim and names no other clone", func(t *testing.T) {
		t.Parallel()
		_, v := claimRepo(t, "", map[string]string{"T-2": claimItem("T-2", "Twice", "pending", "feature")})
		const b = "feat/T-2-twice"
		origin := filepath.Join(filepath.Dir(v), "o.git")
		toolsGit(t, v, "config", "--add", "remote.origin.pushurl", origin)
		toolsGit(t, v, "config", "--add", "remote.origin.pushurl", filepath.Join(filepath.Dir(v), "nowhere.git"))
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil {
			t.Fatalf("claim with a failing second push URL succeeded: %q", errs)
		}
		for _, want := range []string{"origin holds this clone's claim of T-2", "does not appear to be a git repository"} {
			if !strings.Contains(errs, want) {
				t.Errorf("claim's message lacks %q:\n%s", want, errs)
			}
		}
		if strings.Contains(errs, "another clone") {
			t.Errorf("claim's message blames another clone for its own push:\n%s", errs)
		}
		local := pushGit(t, v, "rev-parse", "refs/heads/"+b)
		if got := pushGit(t, v, "ls-remote", "origin", "refs/heads/"+b); !strings.HasPrefix(got, local) {
			t.Errorf("origin's %s is %q, want this clone's %s", b, got, local)
		}
		if !claimRegistered(v, filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")) {
			t.Errorf("claim removed the worktree of a claim the origin holds")
		}
	})
}
