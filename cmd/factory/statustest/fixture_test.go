package statustest

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFixturesCopyOneBase(t *testing.T) {
	t.Parallel()
	t.Run("T-060 AC-1: clone and newRepo, called a second apart with any arguments, return origins with the same first commit, and one copy's commit, push and config stay its own", func(t *testing.T) {
		git := func(dir string, args ...string) string {
			t.Helper()
			return strings.TrimSpace(sh(t, dir, "git", args...))
		}
		first := func(dir string) string {
			t.Helper()
			return git(dir, "rev-list", "--max-parents=0", "origin/main")
		}
		a := clone(t, map[string]string{"docs/work-items/T-1.md": item("T-1", "pending")})
		time.Sleep(1100 * time.Millisecond)
		b := newRepo(t, "docs/decisions", "")
		c := clone(t, map[string]string{"docs/work-items/T-2.md": item("T-2", "ready")})
		if fa, fb, fc := first(a), first(b), first(c); fa == "" || fa != fb || fa != fc {
			t.Fatalf("first commits differ: %q %q %q", fa, fb, fc)
		}
		// The fixture's own files are in a later commit than the first.
		for _, dir := range []string{a, b, c} {
			if out := git(dir, "ls-tree", "-r", "--name-only", first(dir)); out != "" {
				t.Errorf("the first commit holds files: %q", out)
			}
			if out := git(dir, "show", "origin/main:.claude/factory.yml"); !strings.Contains(out, "items_dir: docs/work-items") {
				t.Errorf("origin/main lacks the adapter: %q", out)
			}
			if url := git(dir, "config", "remote.origin.url"); filepath.Dir(url) != filepath.Dir(dir) {
				t.Errorf("%s's origin is %s, not its own", dir, url)
			}
		}
		if out := git(c, "show", "origin/main:docs/work-items/T-2.md"); !strings.Contains(out, "status: ready") {
			t.Errorf("c's origin/main lacks T-2: %q", out)
		}
		// One copy's commit, push and config change are not seen in another.
		write(t, a, "x.txt", "x\n")
		git(a, "add", "-A")
		git(a, "commit", "-qm", "x")
		git(a, "push", "-q", "origin", "main")
		git(a, "config", "t060.mark", "a")
		head := git(a, "rev-parse", "HEAD")
		for _, dir := range []string{b, c} {
			git(dir, "fetch", "-q", "origin")
			if strings.Contains(git(dir, "log", "--format=%H", "origin/main"), head) {
				t.Errorf("%s's origin holds a's push", dir)
			}
			if out, _, _ := toolsRun("git", dir, "config", "--get", "t060.mark"); out != "" {
				t.Errorf("%s reads a's config: %q", dir, out)
			}
		}
	})
}
