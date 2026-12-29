package sessiontest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestFileCommand(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	setup := func(t *testing.T, mode string) (repo, out string, env []string) {
		t.Helper()
		repo = plugRepo(t)
		fake, out := t.TempDir(), t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(fileFake), 0o755); err != nil {
			t.Fatal(err)
		}
		env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "FILE_OUT="+out, "FILE_MODE="+mode)
		return repo, out, env
	}

	t.Run("T-003 AC-3: factory file runs the step in the repository's main checkout, prints the new id, and status then reads the item on its pushed branch", func(t *testing.T) {
		repo, out, env := setup(t, "branch")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "file", "tea shops want a loyalty card")
		if err != nil {
			t.Fatalf("file: %v\n%s", err, stderr)
		}
		if strings.TrimSpace(stdout) != "T-2" {
			t.Errorf("file printed %q, want T-2", stdout)
		}
		want, _ := filepath.EvalSymlinks(repo)
		if b, _ := os.ReadFile(filepath.Join(out, "pwd")); strings.TrimSpace(string(b)) != want {
			t.Errorf("the session ran in %q, want the main checkout %s", b, want)
		}
		p, _ := os.ReadFile(filepath.Join(out, "prompt.md"))
		for _, w := range []string{"# sf-item", "File a work item for: tea shops want a loyalty card", "factory next-id <PREFIX>"} {
			if !strings.Contains(string(p), w) {
				t.Errorf("the prompt lacks %q:\n%s", w, p)
			}
		}
		status, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "status", "--all")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, stderr)
		}
		if !strings.Contains(status, "T-2") || !strings.Contains(status, "docs/T-2-file") {
			t.Errorf("status does not read T-2 on docs/T-2-file:\n%s", status)
		}
	})

	t.Run("a session that files nothing makes factory file fail", func(t *testing.T) {
		repo, _, env := setup(t, "nothing")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "file", "an idea already covered")
		if err == nil || !strings.Contains(stderr, "no new item") || strings.TrimSpace(stdout) != "" {
			t.Errorf("file: err %v, stdout %q, stderr:\n%s", err, stdout, stderr)
		}
	})

	t.Run("file takes exactly one sentence", func(t *testing.T) {
		repo, out, env := setup(t, "branch")
		for _, args := range [][]string{{"file"}, {"file", "a", "b"}, {"file", " "}} {
			_, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline"}, args...)...)
			if err == nil || !strings.Contains(stderr, "usage: factory file") {
				t.Errorf("%q: err %v, stderr:\n%s", args, err, stderr)
			}
		}
		if _, err := os.Stat(filepath.Join(out, "prompt.md")); err == nil {
			t.Error("a session ran on a bad call")
		}
	})
}
