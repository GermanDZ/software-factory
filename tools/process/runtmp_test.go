package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// TestRunDirsUnderTMPDIR runs each target that runs the suite with a stub go
// that records the directories it was given: macOS's mktemp -d with no
// template ignores TMPDIR, so the run's directories once landed under
// /var/folders whatever TMPDIR named.
func TestRunDirsUnderTMPDIR(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"test", "test-fast", "test-times", "test-churn"} {
		t.Run("T-144 AC-4: make "+target+" makes its directories under TMPDIR, removes them and keeps go test's exit", func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			tmp, log, stub := filepath.Join(dir, "tmp"), filepath.Join(dir, "log"), filepath.Join(dir, "go")
			if err := os.Mkdir(tmp, 0o755); err != nil {
				t.Fatal(err)
			}
			// go list names a package; go run, the report's tool, drains its
			// input and fails when go test did, as the real ones do.
			script := `#!/bin/sh
case "$1" in
list) echo example.com/p ;;
run) if grep -q '^go-test-exit 3$'; then exit 3; fi ;;
test)
	test -d "$FACTORY_TEST_BIN_DIR" && test -d "$TMPDIR" || exit 9
	printf '%s\n%s\n' "$FACTORY_TEST_BIN_DIR" "$TMPDIR" > '` + log + `'
	exit 3 ;;
esac
`
			if err := testbin.WriteFile(stub, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("make", "-s", target, "GO="+stub)
			cmd.Dir = root
			for _, e := range os.Environ() {
				switch name, _, _ := strings.Cut(e, "="); name {
				case "MAKEFLAGS", "MFLAGS", "MAKELEVEL", "TMPDIR", "FACTORY_TEST_BIN_DIR":
				default:
					cmd.Env = append(cmd.Env, e)
				}
			}
			cmd.Env = append(cmd.Env, "TMPDIR="+tmp)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "Error 3") {
				t.Errorf("make %s with go test exiting 3: %v\n%s", target, err, out)
			}
			b, err := os.ReadFile(log)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			got := strings.Split(strings.TrimSpace(string(b)), "\n")
			if !strings.HasPrefix(got[0], tmp+"/") {
				t.Errorf("FACTORY_TEST_BIN_DIR = %s, want it under TMPDIR %s", got[0], tmp)
			}
			if target == "test-churn" && !strings.HasPrefix(got[1], tmp+"/") {
				t.Errorf("go test's TMPDIR = %s, want a directory under %s", got[1], tmp)
			}
			for _, d := range got {
				if _, err := os.Stat(d); d != tmp && !os.IsNotExist(err) {
					t.Errorf("make %s leaves %s (%v)", target, d, err)
				}
			}
		})
	}
}
