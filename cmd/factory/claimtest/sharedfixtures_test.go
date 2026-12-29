package claimtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// logGit puts a git first on the process's PATH that logs each start, and
// returns the starts logged so far. The fixtures look git up on the test
// process's PATH, so a test that calls it is serial.
func logGit(t *testing.T) func() []string {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "git.log")
	d := toolsPathDir(t, map[string]string{"git": "#!/bin/sh\necho \"$*\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"})
	t.Setenv("PATH", d+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		b, err := os.ReadFile(log)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
}

// pushFrom commits a file in the clone dir and pushes it to its origin's
// main; it returns the commit, which the origin beside dir then holds.
func pushFrom(t *testing.T, dir string) string {
	t.Helper()
	toolsWrite(t, dir, "pushed.txt", "from the first ask\n", 0o644)
	toolsGit(t, dir, "add", "-A")
	toolsGit(t, dir, "commit", "-qm", "pushed")
	toolsGit(t, dir, "push", "-q", "origin", "main")
	sha := claimGit(dir, "rev-parse", "HEAD")
	if got := claimGit(originOf(dir), "rev-parse", "main"); sha == "" || got != sha {
		t.Fatalf("the first ask's origin is at %q after the push, want %q", got, sha)
	}
	return sha
}

// originOf is the bare origin the fixtures put beside their clones.
func originOf(clone string) string { return filepath.Join(filepath.Dir(clone), "o.git") }

// ownRepo fails unless clone's remote is the origin beside it, and that
// origin holds main without the commit sha.
func ownRepo(t *testing.T, clone, sha string) {
	t.Helper()
	o := originOf(clone)
	if url := claimGit(clone, "remote", "get-url", "origin"); !claimSame(url, o) {
		t.Errorf("%s's origin is %q, want %s", clone, url, o)
	}
	if tip := claimGit(o, "rev-parse", "main"); tip == "" || tip == sha {
		t.Errorf("the second ask's origin/main is %q; the first ask pushed %s", tip, sha)
	}
	if _, _, err := toolsRun("git", o, "cat-file", "-e", sha); err == nil {
		t.Errorf("the second ask's origin holds %s, pushed from the first ask's clone", sha)
	}
}

// Serial: logGit sets the process's PATH.
func TestClaimRepoBuiltOnce(t *testing.T) {
	t.Run("T-123 AC-1: a second ClaimRepo for the same adapter lines and items is its own repository and starts no git", func(t *testing.T) {
		starts := logGit(t)
		yaml := "forge: none\n# T-123 AC-1\n"
		items := func(title string) map[string]string {
			return map[string]string{
				"T-1": claimItem("T-1", title, "pending", "feature"),
				"T-2": claimItem("T-2", "two", "pending", "feature"),
			}
		}
		w1, _ := claimRepo(t, yaml, items("one"))
		before := len(starts())
		w2, v2 := claimRepo(t, yaml, items("one"))
		if again := starts()[before:]; len(again) != 0 {
			t.Errorf("the second ask started git %d times, want 0:\n%s", len(again), strings.Join(again, "\n"))
		}

		logged := len(starts())
		sha := pushFrom(t, w1)
		if len(starts()) == logged {
			t.Fatal("the logging git recorded nothing for a commit and a push: the count above proves nothing")
		}
		ownRepo(t, w2, sha)
		ownRepo(t, v2, sha)
		if w, v := claimGit(w2, "config", "user.email"), claimGit(v2, "config", "user.email"); w != "t@example.com" || v != "v@example.com" {
			t.Errorf("the clones commit as %q and %q, want t@example.com and v@example.com", w, v)
		}

		// Another item body, or other adapter lines, is another fixture.
		w3, _ := claimRepo(t, yaml, items("another title"))
		if got := claimGit(w3, "show", "origin/main:docs/work-items/T-1.md"); !strings.Contains(got, "another title") {
			t.Errorf("an ask with another T-1 got:\n%s", got)
		}
		w4, _ := claimRepo(t, yaml+"# other lines\n", items("one"))
		if got := claimGit(w4, "show", "origin/main:.claude/factory.yml"); !strings.Contains(got, "# other lines") {
			t.Errorf("an ask with other adapter lines got:\n%s", got)
		}
	})
}

// Serial: logGit sets the process's PATH.
func TestPlugRepoBuiltOnce(t *testing.T) {
	t.Run("T-123 AC-2: a second PlugRepo is its own repository and starts no git", func(t *testing.T) {
		starts := logGit(t)
		first := factorytest.PlugRepo(t)
		before := len(starts())
		second := factorytest.PlugRepo(t)
		if again := starts()[before:]; len(again) != 0 {
			t.Errorf("the second ask started git %d times, want 0:\n%s", len(again), strings.Join(again, "\n"))
		}

		logged := len(starts())
		sha := pushFrom(t, first)
		if len(starts()) == logged {
			t.Fatal("the logging git recorded nothing for a commit and a push: the count above proves nothing")
		}
		ownRepo(t, second, sha)
	})
}
