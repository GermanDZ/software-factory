package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

func TestFixturesCopyOneBase(t *testing.T) {
	t.Parallel()
	t.Run("T-060 AC-1: two newRepo calls a second apart with the same branch return origins with the same first commit, and one copy's commit, push and config stay its own", func(t *testing.T) {
		out := func(dir string, args ...string) string {
			t.Helper()
			b, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
			if err != nil {
				t.Fatalf("git %v: %v", args, err)
			}
			return strings.TrimSpace(string(b))
		}
		first := func(dir string) string { return out(dir, "rev-list", "--max-parents=0", "origin/trunk") }
		a, _, _ := newRepo(t, "trunk")
		time.Sleep(1100 * time.Millisecond)
		b, _, _ := newRepo(t, "trunk")
		if fa, fb := first(a), first(b); fa == "" || fa != fb {
			t.Fatalf("first commits differ: %q %q", fa, fb)
		}
		for _, dir := range []string{a, b} {
			if got := out(dir, "symbolic-ref", "refs/remotes/origin/HEAD"); got != "refs/remotes/origin/trunk" {
				t.Errorf("origin/HEAD = %q", got)
			}
			if url := out(dir, "config", "remote.origin.url"); filepath.Dir(url) != filepath.Dir(dir) {
				t.Errorf("%s's origin is %s, not its own", dir, url)
			}
		}
		sh(t, a, "git", "commit", "-q", "--allow-empty", "-m", "x")
		sh(t, a, "git", "push", "-q", "origin", "trunk")
		sh(t, a, "git", "config", "t060.mark", "a")
		sh(t, b, "git", "fetch", "-q", "origin")
		if strings.Contains(out(b, "log", "--format=%H", "origin/trunk"), out(a, "rev-parse", "HEAD")) {
			t.Error("b's origin holds a's push")
		}
		if err := exec.Command("git", "-C", b, "config", "--get", "t060.mark").Run(); err == nil {
			t.Error("b reads a's config")
		}
	})
}

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	gitfixture.Cleanup()
	os.Exit(code)
}
