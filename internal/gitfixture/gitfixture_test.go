package gitfixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
)

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	Cleanup()
	os.Exit(code)
}

func TestCopy(t *testing.T) {
	t.Run("a copy under a directory whose name git's config would read as a comment fetches and pushes its own origin", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), `a#b;c"d\e`)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		o, c := Copy(t, dir, "main", "o.git", "w")
		git := func(args ...string) string {
			t.Helper()
			out, err := exec.Command("git", append([]string{"-C", c}, args...)...).CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		if got := git("config", "remote.origin.url"); got != o {
			t.Fatalf("origin url %q, want %q", got, o)
		}
		git("-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x")
		git("push", "-q", "origin", "main")
		head := git("rev-parse", "HEAD")
		out, err := exec.Command("git", "-C", o, "rev-parse", "main").Output()
		if err != nil || strings.TrimSpace(string(out)) != head {
			t.Errorf("the copied origin's main is %q (%v), want the pushed %s", out, err, head)
		}
	})
	t.Run("the base is built under no global or system git config", func(t *testing.T) {
		home := t.TempDir()
		cfg := filepath.Join(home, "gitconfig")
		// A global config whose commits would fail: a signing program that does not exist.
		if err := os.WriteFile(cfg, []byte("[commit]\n\tgpgsign = true\n[gpg]\n\tprogram = /nonexistent/gpg\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GIT_CONFIG_GLOBAL", cfg)
		_, c := Copy(t, t.TempDir(), "isolated", "o.git", "w")
		out, err := exec.Command("git", "-C", c, "log", "-1", "--format=%s").Output()
		if err != nil || strings.TrimSpace(string(out)) != "init" {
			t.Errorf("the base's commit: %q, %v", out, err)
		}
	})
}
