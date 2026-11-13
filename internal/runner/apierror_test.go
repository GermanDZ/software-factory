package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// fakeRefused is a claude that changes nothing, counts its calls in
// $FAKE_CALLS, prints a JSON result in error and exits 1, as the CLI does
// when the API refuses a session. FAKE_STATUS is the api_error_status
// field's value (null when unset), FAKE_RESULT the result text and
// FAKE_STDERR what it writes to stderr (nothing when unset).
const fakeRefused = `#!/bin/sh
cat > /dev/null
echo x >> "$FAKE_CALLS"
[ -n "$FAKE_STDERR" ] && printf 'starting\n%s\n' "$FAKE_STDERR" >&2
printf '{"type":"result","subtype":"success","is_error":true,"session_id":"s7","total_cost_usd":0,"num_turns":1,"api_error_status":%s,"result":"%s"}\n' "${FAKE_STATUS:-null}" "$FAKE_RESULT"
exit 1
`

// refusedRunner is bugRepo with fakeRefused as its claude and retries
// sessions; the progress output is returned beside it.
func refusedRunner(t *testing.T, retries int, status, result, stderr string) (r *Runner, root, dir string, out *strings.Builder) {
	t.Helper()
	root, dir = bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := os.WriteFile(fake, []byte(fakeRefused), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_CALLS", filepath.Join(root, "calls"))
	t.Setenv("FAKE_STATUS", status)
	t.Setenv("FAKE_RESULT", result)
	t.Setenv("FAKE_STDERR", stderr)
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
	a.Session.Retries = retries
	out = &strings.Builder{}
	r = &Runner{Root: dir, Claude: fake, Out: out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	return r, root, dir, out
}

func readEntries(t *testing.T, r *Runner) []Entry {
	t.Helper()
	p, _ := r.LogPath()
	f, err := os.Open(p)
	if err != nil {
		t.Fatalf("no run log: %v", err)
	}
	defer f.Close()
	entries, skipped, err := ReadLog(f)
	if err != nil || skipped != 0 {
		t.Fatalf("run log: %d skipped, %v", skipped, err)
	}
	return entries
}

func calls(t *testing.T, root string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "calls"))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "x")
}

func TestASessionTheAPIRefused(t *testing.T) {
	t.Run("BUG-012 AC-1: a session that exits non-zero with is_error and an api_error_status logs and prints the result's text and the status, not only exit status 1", func(t *testing.T) {
		cases := []struct{ name, status, result string }{
			{"a rate limit", "429", "You've hit your 5-hour limit · resets 1:30pm (Europe/Madrid)"},
			{"a refused login", "403", "Failed to authenticate. API Error: 403 Attention Required! | Cloudflare"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				r, _, _, out := refusedRunner(t, 3, c.status, c.result, "")
				r.Step("BUG-1", "")
				entries := readEntries(t, r)
				if len(entries) == 0 {
					t.Fatal("no entry logged")
				}
				want := c.status + ": " + c.result
				if got := entries[0].Error; !strings.Contains(got, want) || !strings.Contains(got, "exit status 1") {
					t.Errorf("logged error %q, want the exit status and %q", got, want)
				}
				if !strings.Contains(out.String(), want) {
					t.Errorf("the progress output lacks %q:\n%s", want, out)
				}
			})
		}
	})

	t.Run("BUG-012 AC-2: a session that exits non-zero, prints a JSON result and writes to stderr logs stderr's last line as well", func(t *testing.T) {
		cases := []struct{ name, status string }{{"with an API error", "429"}, {"with none", ""}}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				r, _, _, out := refusedRunner(t, 0, c.status, "it went wrong", "error: the socket closed")
				r.Step("BUG-1", "")
				entries := readEntries(t, r)
				if len(entries) != 1 {
					t.Fatalf("%d entries, want 1", len(entries))
				}
				got := entries[0].Error
				for _, w := range []string{"exit status 1", "it went wrong", "error: the socket closed"} {
					if !strings.Contains(got, w) {
						t.Errorf("logged error %q lacks %q", got, w)
					}
				}
				if strings.Contains(got, "starting") {
					t.Errorf("logged error %q carries more than stderr's last line", got)
				}
				if !strings.Contains(out.String(), "error: the socket closed") {
					t.Errorf("the progress output lacks stderr's last line:\n%s", out)
				}
			})
		}
	})

	t.Run("BUG-012 AC-4: factory run over two ready items stops after the first item's session ends in an API error, and says why", func(t *testing.T) {
		r, root, dir, out := refusedRunner(t, 3, "429", "You've hit your 5-hour limit", "")
		if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-2.md"), []byte("---\nid: BUG-2\ntitle: another bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "BUG-2")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		res, err := r.Run(10, 0)
		var api *APIError
		if !errors.As(err, &api) || api.Status != 429 {
			t.Fatalf("Run returned %v, want the API error", err)
		}
		if n := calls(t, root); n != 1 {
			t.Errorf("%d sessions started, want 1: none for the second item", n)
		}
		if len(res) != 1 || res[0].Item != "BUG-1" || res[0].Advanced {
			t.Errorf("results %+v, want BUG-1's one stuck step", res)
		}
		entries := readEntries(t, r)
		if len(entries) != 1 || entries[0].Item != "BUG-1" || entries[0].Outcome != "stuck" {
			t.Errorf("run log %+v, want BUG-1's one stuck entry", entries)
		}
		if !strings.Contains(out.String(), "run stopped") || !strings.Contains(out.String(), "the API refused") {
			t.Errorf("the progress output does not say why the run stopped:\n%s", out)
		}
	})

	t.Run("BUG-012 AC-5: a session that exits non-zero with no api_error_status is still resumed up to retries times", func(t *testing.T) {
		cases := []struct{ name, status string }{{"the field null", "null"}, {"the field unset", ""}}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				r, root, _, _ := refusedRunner(t, 2, c.status, "ran out of budget", "")
				if c.name == "the field unset" {
					// A CLI that no longer prints the field: today's behaviour.
					script := strings.Replace(fakeRefused, `"api_error_status":%s,`, "", 1)
					script = strings.Replace(script, `"${FAKE_STATUS:-null}" `, "", 1)
					if err := os.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				res, err := r.Step("BUG-1", "")
				if err != nil {
					t.Fatalf("Step returned %v, want a stuck result and no error", err)
				}
				if res.Attempts != 3 || res.Advanced {
					t.Errorf("result %+v, want three attempts, stuck", res)
				}
				if n := calls(t, root); n != 3 {
					t.Errorf("%d sessions ran, want 3", n)
				}
				entries := readEntries(t, r)
				if len(entries) != 3 || entries[0].Outcome != "retry" || entries[1].Outcome != "retry" || entries[2].Outcome != "stuck" {
					t.Errorf("run log %+v, want retry, retry, stuck", entries)
				}
				for _, e := range entries {
					if !strings.Contains(e.Error, "ran out of budget") {
						t.Errorf("logged error %q lacks the result's text", e.Error)
					}
				}
			})
		}
	})
}
