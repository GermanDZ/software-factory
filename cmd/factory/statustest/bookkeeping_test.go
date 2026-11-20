package statustest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBookkeepingRefused(t *testing.T) {
	t.Parallel()

	t.Run("T-042 AC-5: factory status given a bookkeeping entry that is absolute, holds .. or lies under items_dir exits non-zero naming the entry and the rule", func(t *testing.T) {
		dir, _ := cliRepo(t, nil)
		cases := []struct{ entry, rule string }{
			{"/etc/x", "is absolute"},
			{"../x", "holds .."},
			{"docs/../../x", "holds .."},
			{"docs/work-items/x", "lies under items_dir docs/work-items"},
			{"docs/work-items", "lies under items_dir docs/work-items"},
			{".", "names the whole repository"},
		}
		for _, c := range cases {
			tmp := t.TempDir()
			cfg := filepath.Join(tmp, "factory.yml")
			write(t, tmp, "factory.yml", cliAdapter+"bookkeeping: [\""+c.entry+"\"]\n")
			out, errs, code := cliRun(t, dir, cfg, "status")
			if code == 0 {
				t.Errorf("bookkeeping [%s]: status exited 0:\n%s", c.entry, out)
			}
			for _, want := range []string{`bookkeeping entry "` + c.entry + `"`, c.rule} {
				if !strings.Contains(errs, want) {
					t.Errorf("bookkeeping [%s]: stderr lacks %q:\n%s", c.entry, want, errs)
				}
			}
		}

		// The same refusal when the base's own adapter holds the entry, read
		// from origin with no --config.
		write(t, dir, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\nforge: none\nbookkeeping: [/etc/x]\n")
		sh(t, dir, "git", "commit", "-qam", "bad bookkeeping")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		out, errs, code := toolsRun(bin, dir, "--offline", "status")
		if code == nil {
			t.Fatalf("status with the base's bad bookkeeping exited 0:\n%s", out)
		}
		if !strings.Contains(errs, `bookkeeping entry "/etc/x" is absolute`) {
			t.Errorf("stderr does not name the base's entry and its rule:\n%s", errs)
		}

		// A good entry is accepted.
		tmp := t.TempDir()
		write(t, tmp, "factory.yml", cliAdapter+"bookkeeping: [docs/progress.md]\n")
		if out, errs, code := cliRun(t, dir, filepath.Join(tmp, "factory.yml"), "status"); code != 0 {
			t.Errorf("a good bookkeeping entry was refused (exit %d):\n%s%s", code, out, errs)
		}
	})
}
