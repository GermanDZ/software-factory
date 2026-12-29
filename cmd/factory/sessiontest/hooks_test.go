package sessiontest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestAdoptRunsNoHooks(t *testing.T) {
	t.Parallel()
	t.Run("BUG-034 AC-3: factory adopt --offline, with core.hooksPath set to hooks that each write a marker and no adapter on origin's default branch, leaves no marker from its worktrees add", func(t *testing.T) {
		t.Parallel()
		repo, out, env := adoptSetup(t, "ok")
		// The session's own git runs no hook here: a command a session
		// runs is out of BUG-034's scope, and its marker would hide the
		// factory's.
		fake := strings.NewReplacer("git add", "git -c core.hooksPath=/dev/null add",
			"git -c user.name", "git -c core.hooksPath=/dev/null -c user.name",
			"git push", "git -c core.hooksPath=/dev/null push").Replace(adoptFake)
		var fakeDir string
		for _, e := range env {
			if p, ok := strings.CutPrefix(e, "PATH="); ok {
				fakeDir = strings.Split(p, string(os.PathListSeparator))[0]
			}
		}
		if err := testbin.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
		marks := factorytest.MarkHooks(t, repo)
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "adopt", repo)
		if err != nil {
			t.Fatalf("adopt: %v\n%s%s", err, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(out, "ran")); err != nil {
			t.Fatalf("the adopt session never ran: %v", err)
		}
		if !strings.Contains(stdout, "branch chore/adopt-factory") {
			t.Fatalf("adopt did not report the pushed branch:\n%s", stdout)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(repo), "repo-worktrees", "adopt-factory")); err != nil {
			t.Fatalf("adopt made no worktree: %v", err)
		}
		if ran := factorytest.HookMarks(t, marks); len(ran) != 0 {
			t.Errorf("hooks ran during factory adopt:\n%s", strings.Join(ran, "\n"))
		}
	})
}
