package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checksAdapter is the base's adapter tail for T-044's evidence tests:
// the test command, then the checks.
const (
	checksCommands = "commands:\n  test: sh {paths}\n"
	checksList     = "checks: [Makefile, tools/process/]\n"
)

// checksBase is what origin/main holds before T-1 is claimed.
var checksBase = map[string]string{
	"Makefile":                          "check:\n\tgo test ./...\n",
	"tools/process/conformance_test.go": "a\nb\nc\n",
	"notes.txt":                         "x\n",
}

// noChecksConfig writes the base's adapter without checks:, for --config.
func noChecksConfig(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yml")
	if err := os.WriteFile(p, []byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+checksCommands), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestChecksEvidence(t *testing.T) {
	t.Parallel()
	t.Run("T-044 AC-1: factory evidence prints a Checks changed section naming each changed check path with its counts, none when no listed path changed, and never changes its exit code", func(t *testing.T) {
		for _, c := range []struct {
			name, two string
			code      int
		}{
			{"passing", "exit 0", 0},
			{"failing", "exit 1", 1},
		} {
			files := map[string]string{
				"a/one_test.go":                     "# T-1 AC-1\nexit 0\n",
				"b/two_test.go":                     "# T-1 AC-2\n" + c.two + "\n",
				"c/three_test.go":                   "# T-1 AC-3\nexit 0\n",
				"tools/process/conformance_test.go": "a\nB\nc\nd\n",
			}
			w, _ := shipEvidenceRepoOn(t, checksCommands+checksList, checksBase, files)
			out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
			if code != c.code {
				t.Errorf("%s: evidence exited %d, want %d:\n%s%s", c.name, code, c.code, out, errs)
			}
			table := strings.Index(out, "| AC-3")
			sec := strings.Index(out, "## Checks changed")
			if sec < 0 || sec < table {
				t.Fatalf("%s: no Checks changed section after the table:\n%s", c.name, out)
			}
			if !strings.Contains(out[sec:], "- `tools/process/conformance_test.go`: +2 −1\n") {
				t.Errorf("%s: the section does not name the path and its counts:\n%s", c.name, out[sec:])
			}
			if strings.Contains(out[sec:], "Makefile`") || strings.Contains(out[sec:], "a/one_test.go") {
				t.Errorf("%s: the section names a path the branch did not change, or one not listed:\n%s", c.name, out[sec:])
			}
			plain, _, plainCode := shipRun(t, w, nil, "--offline", "--config", noChecksConfig(t), "evidence", "T-1")
			if plainCode != code {
				t.Errorf("%s: with no checks evidence exited %d, with them %d", c.name, plainCode, code)
			}
			if strings.Contains(plain, "Checks changed") {
				t.Errorf("%s: with no checks the section is printed:\n%s", c.name, plain)
			}
		}

		// A branch that changes only a path not listed prints no section.
		w, _ := shipEvidenceRepoOn(t, checksCommands+checksList, checksBase, map[string]string{
			"a/one_test.go": "# T-1 AC-1\nexit 0\n",
			"notes.txt":     "y\n",
		})
		out, errs, _ := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if strings.Contains(out, "Checks changed") || !strings.Contains(out, "| AC-1") {
			t.Errorf("a branch changing no listed path:\n%s%s", out, errs)
		}
	})
}
