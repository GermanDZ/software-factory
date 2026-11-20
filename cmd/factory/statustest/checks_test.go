package statustest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestChecksRefused(t *testing.T) {
	t.Parallel()

	t.Run("T-044 AC-5: factory status given a checks entry that is absolute or holds .. exits non-zero naming the entry and the rule", func(t *testing.T) {
		dir, _ := cliRepo(t, nil)
		for _, c := range []struct{ entry, rule string }{
			{"/etc/x", "is absolute"},
			{"../x", "holds .."},
			{"docs/../../x", "holds .."},
		} {
			tmp := t.TempDir()
			write(t, tmp, "factory.yml", cliAdapter+"checks: [\""+c.entry+"\"]\n")
			out, errs, code := cliRun(t, dir, filepath.Join(tmp, "factory.yml"), "status")
			if code == 0 {
				t.Errorf("checks [%s]: status exited 0:\n%s", c.entry, out)
			}
			for _, want := range []string{`checks entry "` + c.entry + `"`, c.rule} {
				if !strings.Contains(errs, want) {
					t.Errorf("checks [%s]: stderr lacks %q:\n%s", c.entry, want, errs)
				}
			}
		}

		// The same refusal from the base's own adapter, with no --config.
		write(t, dir, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\nforge: none\nchecks: [../x]\n")
		sh(t, dir, "git", "commit", "-qam", "bad checks")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		out, errs, code := toolsRun(bin, dir, "--offline", "status")
		if code == nil {
			t.Fatalf("status with the base's bad checks exited 0:\n%s", out)
		}
		if !strings.Contains(errs, `checks entry "../x" holds ..`) {
			t.Errorf("stderr does not name the base's entry and its rule:\n%s", errs)
		}

		// Good entries, a glob among them, are accepted.
		tmp := t.TempDir()
		write(t, tmp, "factory.yml", cliAdapter+"checks: [Makefile, tools/process/, \"steps/judge-*.md\"]\n")
		if out, errs, code := cliRun(t, dir, filepath.Join(tmp, "factory.yml"), "status"); code != 0 {
			t.Errorf("good checks entries were refused (exit %d):\n%s%s", code, out, errs)
		}
	})
}
