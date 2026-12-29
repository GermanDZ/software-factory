package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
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
	if err := testbin.WriteFile(fake, []byte(fakeRefused), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a ready bug goes to sf-build
	a.Session.Retries = retries
	out = &strings.Builder{}
	r = &Runner{Env: []string{"FAKE_CALLS=" + filepath.Join(root, "calls"), "FAKE_STATUS=" + status, "FAKE_RESULT=" + result, "FAKE_STDERR=" + stderr}, Root: dir, Claude: fake, Out: out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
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
	entries, skipped, err := readEnded(f)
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
	t.Parallel()
	t.Run("BUG-012 AC-1: a session that exits non-zero with is_error and an api_error_status logs and prints the result's text and the status, not only exit status 1", func(t *testing.T) {
		t.Parallel()
		cases := []struct{ name, status, result string }{
			{"a rate limit", "429", "You've hit your 5-hour limit · resets 1:30pm (Europe/Madrid)"},
			{"a refused login", "403", "Failed to authenticate. API Error: 403 Attention Required! | Cloudflare"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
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
		t.Parallel()
		cases := []struct{ name, status string }{{"with an API error", "429"}, {"with none", ""}}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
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
		t.Parallel()
		// A 403: since T-032 a 429 waits for its reset instead (decision A).
		r, root, dir, out := refusedRunner(t, 3, "403", "Failed to authenticate. API Error: 403", "")
		if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-2.md"), []byte("---\nid: BUG-2\ntitle: another bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "BUG-2")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		res, err := r.Run(context.Background(), 10, 0)
		var api *APIError
		if !errors.As(err, &api) || api.Status != 403 {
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
		t.Parallel()
		cases := []struct{ name, status string }{{"the field null", "null"}, {"the field unset", ""}}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				r, root, _, _ := refusedRunner(t, 2, c.status, "ran out of budget", "")
				if c.name == "the field unset" {
					// A CLI that no longer prints the field: today's behaviour.
					script := strings.Replace(fakeRefused, `"api_error_status":%s,`, "", 1)
					script = strings.Replace(script, `"${FAKE_STATUS:-null}" `, "", 1)
					if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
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

// fakeWorkThenRefused claims BUG-1 and names its criterion in a test, so
// the build reaches built, and then the API refuses the session.
const fakeWorkThenRefused = `#!/bin/sh
cat > /dev/null
echo x >> "$FAKE_CALLS"
: # the runner claimed it (before: [claim], T-041)
printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
git add -A && git commit -qm "fix(x): BUG-1"
echo '{"type":"result","subtype":"success","is_error":true,"session_id":"s7","total_cost_usd":0.3,"num_turns":4,"api_error_status":'"${FAKE_STATUS:-429}"',"result":"You have hit your limit"}'
exit 1
`

func TestARefusedSessionThatDidItsWork(t *testing.T) {
	t.Parallel()
	t.Run("a session the API refused (403) after it reached the step's state still stops factory run", func(t *testing.T) {
		r, root, dir, out := refusedRunner(t, 3, "403", "", "")
		if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(fakeWorkThenRefused), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-2.md"), []byte("---\nid: BUG-2\ntitle: another bug\nstatus: pending\nkind: bug\npriority: low\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "BUG-2")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		res, err := r.Run(context.Background(), 10, 0)
		var api *APIError
		if !errors.As(err, &api) {
			t.Fatalf("Run returned %v, want the API error", err)
		}
		if n := calls(t, root); n != 1 {
			t.Errorf("%d sessions started, want 1\n%s", n, out)
		}
		if len(res) != 1 || !res[0].Advanced || res[0].To != state.Built {
			t.Errorf("results %+v, want BUG-1 advanced to built", res)
		}
		if e := readEntries(t, r); len(e) != 1 || e[0].Outcome != "advanced" || !strings.Contains(e[0].Error, "403") {
			t.Errorf("run log %+v, want one advanced entry naming the 403", e)
		}
	})
}

func TestTheResultIsReadWhateverTheStatusFieldHolds(t *testing.T) {
	t.Parallel()
	t.Run("an api_error_status that is not a number does not lose the session", func(t *testing.T) {
		r, root, _, _ := refusedRunner(t, 0, "", "", "")
		script := "#!/bin/sh\ncat > /dev/null\necho '{\"session_id\":\"s8\",\"total_cost_usd\":0.2,\"num_turns\":2,\"is_error\":false,\"api_error_status\":\"overloaded\",\"result\":\"done\"}'\n"
		if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatalf("Step returned %v", err)
		}
		if e := readEntries(t, r); len(e) != 1 || e[0].Session != "s8" || e[0].CostUSD != 0.2 || e[0].Error != "" {
			t.Errorf("run log %+v, want session s8 at $0.20 and no error", e)
		}
	})

	t.Run("a non-zero exit with a result not in error carries the result's text", func(t *testing.T) {
		r, root, _, _ := refusedRunner(t, 0, "", "", "")
		script := "#!/bin/sh\ncat > /dev/null\necho '{\"session_id\":\"s8\",\"is_error\":false,\"result\":\"killed mid-turn\"}'\nexit 2\n"
		if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		r.Step("BUG-1", "")
		if e := readEntries(t, r); len(e) != 1 || !strings.Contains(e[0].Error, "exit status 2") || !strings.Contains(e[0].Error, "killed mid-turn") {
			t.Errorf("run log %+v, want the exit status and the result's text", e)
		}
	})
}

func TestAnAPIErrorNamesItself(t *testing.T) {
	t.Parallel()
	if got := (&APIError{Status: 429}).Error(); !strings.Contains(got, "429") {
		t.Errorf("an APIError with no Err reads %q", got)
	}
}

func TestTheRunLogNamesTheAPIError(t *testing.T) {
	t.Parallel()
	t.Run("BUG-013 AC-1: a session whose result carries an api_error_status is logged with that status on the attempt it ended, whatever the step's outcome", func(t *testing.T) {
		for _, status := range []int{429, 403} {
			t.Run(fmt.Sprintf("stuck on %d", status), func(t *testing.T) {
				r, _, _, _ := refusedRunner(t, 3, fmt.Sprint(status), "refused", "")
				r.Step("BUG-1", "")
				e := readEntries(t, r)
				if len(e) != 1 || e[0].Outcome != "stuck" || e[0].APIStatus != status {
					t.Fatalf("run log %+v, want one stuck entry with api_error %d", e, status)
				}
				if lines, _ := runLog(t, r); !strings.Contains(lines[0], fmt.Sprintf(`"api_error":%d`, status)) {
					t.Errorf("the run log line lacks api_error %d:\n%s", status, lines[0])
				}
			})
		}

		t.Run("advanced on 429", func(t *testing.T) {
			r, root, _, _ := refusedRunner(t, 3, "", "", "")
			if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(fakeWorkThenRefused), 0o755); err != nil {
				t.Fatal(err)
			}
			r.Step("BUG-1", "")
			if e := readEntries(t, r); len(e) != 1 || e[0].Outcome != "advanced" || e[0].APIStatus != 429 {
				t.Errorf("run log %+v, want one advanced entry with api_error 429", e)
			}
		})

		t.Run("the attempt it ended on, after a retry with none", func(t *testing.T) {
			// Attempt 1 ends with a null status and is resumed; attempt 2 is refused.
			r, root, _, _ := refusedRunner(t, 3, "", "", "")
			script := strings.Replace(fakeRefused, `"${FAKE_STATUS:-null}"`, `"$([ -s "$FAKE_CALLS" ] && [ "$(wc -l < "$FAKE_CALLS")" -gt 1 ] && echo 429 || echo null)"`, 1)
			if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			r.Step("BUG-1", "")
			e := readEntries(t, r)
			if len(e) != 2 || e[0].APIStatus != 0 || e[1].APIStatus != 429 || e[1].Outcome != "stuck" {
				t.Fatalf("run log %+v, want attempt 1 with no api_error and attempt 2 stuck with 429", e)
			}
			if lines, _ := runLog(t, r); strings.Contains(lines[0], "api_error") {
				t.Errorf("attempt 1's line names an api_error it did not have: %s", lines[0])
			}
		})

		t.Run("none when the session ended well, whatever the field holds", func(t *testing.T) {
			// Exit 0 and is_error false: the runner does not read it as
			// refused, so neither does the run log.
			r, root, _, _ := refusedRunner(t, 0, "", "", "")
			script := "#!/bin/sh\ncat > /dev/null\necho '{\"session_id\":\"s8\",\"total_cost_usd\":0.2,\"num_turns\":2,\"is_error\":false,\"api_error_status\":429,\"result\":\"done\"}'\n"
			if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			r.Step("BUG-1", "")
			if lines, e := runLog(t, r); len(e) != 1 || e[0].APIStatus != 0 || strings.Contains(lines[0], "api_error") {
				t.Errorf("run log %v, want one line with no api_error", lines)
			}
		})
	})
}
