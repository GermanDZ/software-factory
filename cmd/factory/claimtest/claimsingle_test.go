package claimtest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// TestClaimSingleBranch runs claim in a clone whose fetch refspec names the
// base's branch alone, as git clone --single-branch leaves it (T-107): the
// origin's item branches never reach it through a plain fetch.
func TestClaimSingleBranch(t *testing.T) {
	t.Parallel()

	// single clones the origin beside w with --single-branch, the identity
	// set so a claim that went ahead would commit rather than fail early.
	single := func(t *testing.T, w string) string {
		t.Helper()
		root := filepath.Dir(w)
		s := filepath.Join(root, "s")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), s, "--single-branch", "-b", "main")
		toolsGit(t, s, "config", "user.email", "s@example.com")
		toolsGit(t, s, "config", "user.name", "s")
		if got := pushGit(t, s, "config", "--get-all", "remote.origin.fetch"); got != "+refs/heads/main:refs/remotes/origin/main" {
			t.Fatalf("the single-branch clone fetches %q", got)
		}
		return s
	}

	for _, c := range []struct{ id, title, kind, branch string }{
		{"T-2", "Held elsewhere", "feature", "feat/T-2-held-elsewhere"},
		{"BUG-3", "!!!", "bug", "fix/BUG-3"},
	} {
		t.Run("T-107 AC-1: in a --single-branch clone, claim of an item the origin already holds names the holder's branch and makes no branch, worktree or push: "+c.branch, func(t *testing.T) {
			t.Parallel()
			w, v := claimRepo(t, "", map[string]string{
				c.id: claimItem(c.id, c.title, "pending", c.kind),
				// An item whose id starts with c.id's: claim's fetch brings its
				// branch too, and it must not stand for c.id's.
				c.id + "5": claimItem(c.id+"5", "Neighbour", "pending", c.kind),
			})
			s := single(t, w)
			for _, id := range []string{c.id + "5", c.id} {
				if out, errs, err := toolsRun(bin, w, "--offline", "claim", id); err != nil {
					t.Fatalf("w's claim of %s: %v\n%s%s", id, err, out, errs)
				}
			}
			if pushGit(t, w, "ls-remote", "origin", "refs/heads/"+c.branch) == "" {
				t.Fatalf("origin holds no %s after w's claim", c.branch)
			}
			heads := pushGit(t, w, "ls-remote", "--heads", "origin")
			config := pushGit(t, s, "config", "--get-all", "remote.origin.fetch")

			out, errs, err := toolsRun(bin, s, "--offline", "claim", c.id)
			if err != nil {
				t.Fatalf("s's claim of %s held by w: %v\n%s%s", c.id, err, out, errs)
			}
			if !strings.Contains(out, "claimed: "+c.branch+" (") || !strings.Contains(out, "worktree none") {
				t.Errorf("s's claim does not name the holder's branch:\n%s%s", out, errs)
			}
			if got := pushGit(t, s, "for-each-ref", "--format=%(refname)", "refs/heads/"); got != "refs/heads/main" {
				t.Errorf("s made a branch: %q", got)
			}
			if n := claimWorktrees(s); n != 1 {
				t.Errorf("s has %d worktrees, want its main checkout alone", n)
			}
			if got := pushGit(t, w, "ls-remote", "--heads", "origin"); got != heads {
				t.Errorf("origin's branches changed under s's claim:\n%s\nwere\n%s", got, heads)
			}
			if got := pushGit(t, s, "config", "--get-all", "remote.origin.fetch"); got != config {
				t.Errorf("claim rewrote s's fetch refspec to %q", got)
			}
			// Nothing would move or prune a tracking ref s's own refspec does
			// not map: claim leaves none of the ones it fetched.
			// (git's own fetch may add origin/HEAD, so only item refs count.)
			if got := pushGit(t, s, "for-each-ref", "--format=%(refname)", "refs/remotes/origin/*/"+c.id+"*"); got != "" {
				t.Errorf("s keeps tracking refs its refspec does not map:\n%s", got)
			}

			// A full clone keeps what its own refspec fetched.
			if out, errs, err := toolsRun(bin, v, "--offline", "claim", c.id); err != nil || !strings.Contains(out, "claimed: "+c.branch+" (") {
				t.Errorf("v's claim of %s held by w: %v\n%s%s", c.id, err, out, errs)
			}
			if pushGit(t, v, "rev-parse", "--verify", "-q", "refs/remotes/origin/"+c.branch) == "" {
				t.Errorf("v lost refs/remotes/origin/%s, which its refspec fetches", c.branch)
			}
		})
	}
}
