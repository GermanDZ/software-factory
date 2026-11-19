package state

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
	t.Run("T-060 AC-1: two newRepo calls a second apart return origins with the same first commit, and one copy's commit, push and config stay its own", func(t *testing.T) {
		out := func(dir string, args ...string) string {
			t.Helper()
			b, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
			if err != nil {
				t.Fatalf("git %v: %v", args, err)
			}
			return strings.TrimSpace(string(b))
		}
		first := func(r *repo) string { return out(r.dir, "rev-list", "--max-parents=0", "origin/main") }
		a := newRepo(t)
		time.Sleep(1100 * time.Millisecond)
		b := newRepo(t)
		if fa, fb := first(a), first(b); fa == "" || fa != fb {
			t.Fatalf("first commits differ: %q %q", fa, fb)
		}
		for _, r := range []*repo{a, b} {
			if files := out(r.dir, "ls-tree", "-r", "--name-only", first(r)); files != "" {
				t.Errorf("the first commit holds files: %q", files)
			}
			if got := out(r.dir, "show", "origin/main:README.md"); got != "x" {
				t.Errorf("origin/main's README.md = %q", got)
			}
			if url := out(r.dir, "config", "remote.origin.url"); filepath.Clean(url) != filepath.Clean(r.upstr) {
				t.Errorf("origin is %s, want %s", url, r.upstr)
			}
		}
		a.write("x.txt", "x\n")
		a.commit("x")
		a.git("push", "-q", "origin", "main")
		a.git("config", "t060.mark", "a")
		b.git("fetch", "-q", "origin")
		if strings.Contains(out(b.dir, "log", "--format=%H", "origin/main"), out(a.dir, "rev-parse", "HEAD")) {
			t.Error("b's origin holds a's push")
		}
		if err := exec.Command("git", "-C", b.dir, "config", "--get", "t060.mark").Run(); err == nil {
			t.Error("b reads a's config")
		}
	})
}

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	gitfixture.Cleanup()
	os.Exit(code)
}
