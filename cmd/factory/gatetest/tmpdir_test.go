package gatetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/environ"
)

// leaveLine writes what a killed go test leaves under $TMPDIR: go's work
// directory, a t.TempDir root and a fixture root holding a read-only
// directory, as Go's module cache makes them. It records the TMPDIR it
// saw in $LEAVE_SEEN.
const leaveLine = `printf %s "$TMPDIR" > "$LEAVE_SEEN"; mkdir "$TMPDIR/go-build123" "$TMPDIR/TestX456" "$TMPDIR/gitfixture-789" "$TMPDIR/gitfixture-789/ro" && echo x > "$TMPDIR/gitfixture-789/ro/f" && chmod 555 "$TMPDIR/gitfixture-789/ro"`

// tmpdirLeft runs factory with args in w under TMPDIR=<an empty
// directory> and returns that directory's entries after the command,
// failing the test when the command did not run leaveLine or saw the
// operator's TMPDIR itself.
func tmpdirLeft(t *testing.T, w string, wantCode int, args ...string) []string {
	t.Helper()
	tmp := t.TempDir()
	// What a failing run leaves read-only is made writable for TempDir's
	// own removal, which runs after this.
	t.Cleanup(func() { environ.RemoveAll(tmp) })
	seen := filepath.Join(t.TempDir(), "seen")
	out, errs, code := shipRun(t, w, []string{"TMPDIR=" + tmp, "LEAVE_SEEN=" + seen, "BGATE_OUT=" + filepath.Join(t.TempDir(), "out")}, args...)
	if code != wantCode {
		t.Fatalf("factory %v exited %d, want %d:\n%s%s", args, code, wantCode, out, errs)
	}
	b, err := os.ReadFile(seen)
	if err != nil {
		t.Fatalf("the command never ran: %v\n%s%s", err, out, errs)
	}
	if got := string(b); got == "" || got == tmp || !strings.HasPrefix(got, tmp+string(filepath.Separator)) {
		t.Errorf("the command's TMPDIR is %q, want a directory of its own under the operator's %s", got, tmp)
	}
	ents, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	return names
}

func TestGateTmpdir(t *testing.T) {
	t.Parallel()

	t.Run("BUG-049 AC-1: a gate, smoke or base gate command that leaves directories under $TMPDIR, passing or failing, leaves the operator's $TMPDIR as it was", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, adapter string
			code          int
			args          []string
		}{
			{"gate passes", "commands:\n  gate: '" + leaveLine + "'\n", 0, []string{"--offline", "gate", "T-1"}},
			{"gate fails", "commands:\n  gate: '" + leaveLine + "; exit 3'\n", 1, []string{"--offline", "gate", "T-1"}},
			{"smoke", "commands:\n  gate: 'true'\n  smoke: '" + leaveLine + "'\n", 0, []string{"--offline", "gate", "T-1"}},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				w, _, _ := shipRepo(t, c.adapter)
				if left := tmpdirLeft(t, w, c.code, c.args...); len(left) > 0 {
					t.Errorf("the operator's TMPDIR holds %v after the command", left)
				}
			})
		}
		t.Run("gate --base", func(t *testing.T) {
			t.Parallel()
			w, _ := bgateRepo(t, "  smoke: '"+leaveLine+"'\nforge: none\n", false)
			if left := tmpdirLeft(t, w, 0, "--offline", "gate", "--base"); len(left) > 0 {
				t.Errorf("the operator's TMPDIR holds %v after gate --base", left)
			}
		})
	})

	t.Run("BUG-049 AC-2: a gate command killed mid-run, by a signal or a timeout's panic, leaves no entry it made in the operator's $TMPDIR", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ name, tail string }{
			{"killed", "; kill -KILL $$"},
			{"terminated", "; kill -TERM $$"},
			{"panicked", "; exit 2"}, // go test's exit when a package timeout panics, its TestMain's defers skipped
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				w, _, _ := shipRepo(t, "commands:\n  gate: '"+leaveLine+c.tail+"'\n")
				if left := tmpdirLeft(t, w, 1, "--offline", "gate", "T-1"); len(left) > 0 {
					t.Errorf("the operator's TMPDIR holds %v after the killed gate", left)
				}
			})
		}
	})
}
