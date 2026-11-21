package statustest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestObserveRefused(t *testing.T) {
	t.Parallel()

	t.Run("T-050 AC-5: factory status given an observe entry other than tests or spec, or a judge judges does not run, exits non-zero naming it", func(t *testing.T) {
		dir, _ := cliRepo(t, nil)
		// cliAdapter runs judges: [questions, tests].
		for _, c := range []struct{ yml, want string }{
			{"observe: [owner]\n", `judge "owner" cannot be observed`},
			{"observe: [questions]\n", `judge "questions" cannot be observed`},
			{"observe: [nope]\n", `judge "nope" cannot be observed`},
			{"observe: [spec]\n", `judge "spec" is not run`},
		} {
			tmp := t.TempDir()
			write(t, tmp, "factory.yml", cliAdapter+c.yml)
			out, errs, code := cliRun(t, dir, filepath.Join(tmp, "factory.yml"), "status")
			if code == 0 {
				t.Errorf("%s: status exited 0:\n%s", strings.TrimSpace(c.yml), out)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("%s: stderr lacks %q:\n%s", strings.TrimSpace(c.yml), c.want, errs)
			}
		}

		// The same refusal from the base's own adapter, with no --config.
		write(t, dir, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\nforge: none\nobserve: [owner]\n")
		sh(t, dir, "git", "commit", "-qam", "bad observe")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		out, errs, code := toolsRun(bin, dir, "--offline", "status")
		if code == nil {
			t.Fatalf("status with the base's bad observe exited 0:\n%s", out)
		}
		if !strings.Contains(errs, `judge "owner" cannot be observed`) {
			t.Errorf("stderr does not name the base's entry:\n%s", errs)
		}

		// observe: [tests] is accepted.
		tmp := t.TempDir()
		write(t, tmp, "factory.yml", cliAdapter+"observe: [tests]\n")
		if out, errs, code := cliRun(t, dir, filepath.Join(tmp, "factory.yml"), "status"); code != 0 {
			t.Errorf("observe: [tests] was refused (exit %d):\n%s%s", code, out, errs)
		}
	})
}
