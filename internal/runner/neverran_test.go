package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// fakeEndedSession is a ship session that changes nothing and ends in
// error, as the CLI does: a JSON result with is_error, the
// api_error_status in $FAKE_STATUS (null when unset), the turns in
// $FAKE_TURNS and the cost in $FAKE_COST, and exit 1 (BUG-044). With
// FAKE_FIRST_OK=1 a first call (no --resume) ends well instead, at $1.20
// over 30 turns, and a resumed one reports the session's totals.
const fakeEndedSession = `#!/bin/sh
cat > /dev/null
case "$FAKE_FIRST_OK:$*" in
1:*--resume*) ;;
1:*) echo '{"session_id":"s9","total_cost_usd":1.2,"num_turns":30,"is_error":false,"result":"short"}'; exit 0 ;;
esac
printf '{"type":"result","subtype":"success","is_error":true,"session_id":"s9","total_cost_usd":%s,"num_turns":%s,"api_error_status":%s,"result":"ended"}\n' "${FAKE_COST:-0}" "${FAKE_TURNS:-1}" "${FAKE_STATUS:-null}"
exit 1
`

// endedShip runs the real ship step, after: [gate, pr, merge], on a built
// BUG-1 under a fake forge, with a session that ends as the arguments say.
// It returns the run log's last line, the forge's calls, and the item's
// branch on the origin before and after.
func endedShip(t *testing.T, status, turns, cost string) (e Entry, gh, before, after string) {
	t.Helper()
	x := shipEnded(t, ship{status: status, turns: turns, cost: cost})
	return x.entries[len(x.entries)-1], x.gh, x.before, x.after
}

type ship struct {
	status, turns, cost string
	firstOK             bool // the first attempt ends well, short of the step's to states
	retries             int
	open                bool // the forge holds an open pull request for the branch
}

type shipped struct {
	entries           []Entry
	gh, before, after string
	res               *Result
	err               error
}

func shipEnded(t *testing.T, c ship) shipped {
	t.Helper()
	genv, logFile := ghEnv(t, fakeShipForge, "GH_GATE=success")
	root, dir := mergeQueueRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeEndedSession), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self",
		Commands: map[string]string{"gate": "true", "test": "true {paths}"}}
	a.Defaults()
	a.Judges = []string{"questions"} // no tests judge: built goes to ship
	a.Session.Retries = c.retries
	lookup := func(string) (*state.PR, error) {
		if c.open {
			return &state.PR{Number: 7, State: "OPEN", URL: "https://github.example/o/r/pull/7"}, nil
		}
		return nil, nil
	}
	tip := func() string {
		out, err := gitOut(filepath.Join(root, "o.git"), "rev-parse", "refs/heads/fix/BUG-1-thing")
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	before := tip()
	env := []string{"FAKE_STATUS=" + c.status, "FAKE_TURNS=" + c.turns, "FAKE_COST=" + c.cost}
	if c.firstOK {
		env = append(env, "FAKE_FIRST_OK=1")
	}
	r := &Runner{Environ: genv, Env: env,
		Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, lookup) }}
	res, err := r.Step("BUG-1", "ship") // a refused session's error is the runner's, not the test's
	b, _ := os.ReadFile(logFile)
	return shipped{entries: readEntries(t, r), gh: string(b), before: before, after: tip(), res: res, err: err}
}

func TestAfterToolsOfASessionThatNeverRan(t *testing.T) {
	t.Parallel()

	t.Run("BUG-044 AC-1: a ship session refused with an api_error_status after at most one turn and at no cost runs none of its after tools", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ name, status, turns string }{
			{"429, one turn", "429", "1"},
			{"403, one turn", "403", "1"},
			{"429, no turn", "429", "0"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				e, gh, before, after := endedShip(t, c.status, c.turns, "0")
				if e.APIStatus == 0 || e.Step != "ship" {
					t.Fatalf("last run log line %+v, want the ship's refused attempt", e)
				}
				if len(e.Tools) != 0 {
					t.Errorf("tools %v, want none for a session that never ran", toolNames(e))
				}
				if before != after {
					t.Errorf("the item's branch moved on the origin: %s -> %s", before, after)
				}
				for _, call := range []string{"pr create", "pr edit", "pr merge", "statuses/"} {
					if strings.Contains(gh, call) {
						t.Errorf("the forge saw %q for a session that never ran:\n%s", call, gh)
					}
				}
			})
		}
	})

	t.Run("BUG-044 AC-1: a refused attempt that resumed a session which ran before runs none of its after tools, though the session's totals carry the earlier attempt's turns and cost", func(t *testing.T) {
		t.Parallel()
		x := shipEnded(t, ship{status: "429", turns: "30", cost: "1.2", firstOK: true, retries: 1})
		if len(x.entries) != 2 || x.entries[1].APIStatus != 429 {
			t.Fatalf("run log %+v, want a first attempt, then the refused resume", x.entries)
		}
		if got := toolNames(x.entries[0]); len(got) == 0 || got[0] != "gate ok" {
			t.Errorf("first attempt's tools %v, want gate first: that session ran", got)
		}
		if got := toolNames(x.entries[1]); len(got) != 0 {
			t.Errorf("refused attempt's tools %v, want none", got)
		}
	})

	t.Run("BUG-044 AC-1: a refused ship from shipped with its pull request open is logged stuck, not held, and its error is the refusal", func(t *testing.T) {
		t.Parallel()
		x := shipEnded(t, ship{status: "429", turns: "1", cost: "0", open: true})
		e := x.entries[len(x.entries)-1]
		if e.From != "shipped" {
			t.Fatalf("the step started from %q, want shipped (run log %+v)", e.From, x.entries)
		}
		if len(e.Tools) != 0 || e.Outcome != "stuck" || !IsRefused(e) {
			t.Errorf("entry %+v, want stuck, refused, and no tools", e)
		}
		var apiErr *APIError
		if x.res == nil || x.res.Held || !errors.As(x.err, &apiErr) {
			t.Errorf("result %+v, err %v, want not held and the APIError", x.res, x.err)
		}
	})

	t.Run("BUG-044 AC-2: a ship session that ends in an error after more than one turn, or at a cost, still runs its after tools", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ name, status, turns, cost string }{
			{"403 after two turns", "403", "2", "0"},
			{"403 after one turn at a cost", "403", "1", "0.2"},
			{"no API status, one turn, no cost", "null", "1", "0"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				e, _, _, _ := endedShip(t, c.status, c.turns, c.cost)
				if got := toolNames(e); len(got) == 0 || got[0] != "gate ok" {
					t.Errorf("tools %v, want gate first (error %q)", got, e.Error)
				}
			})
		}
	})

	t.Run("BUG-044 AC-3: a ship session that ends with a 429 after 4 turns still runs its after tools", func(t *testing.T) {
		t.Parallel()
		e, _, _, _ := endedShip(t, "429", "4", "0")
		if e.APIStatus != 429 {
			t.Fatalf("last run log line %+v, want the 429", e)
		}
		if got := toolNames(e); len(got) == 0 || got[0] != "gate ok" {
			t.Errorf("tools %v, want gate first (error %q)", got, e.Error)
		}
	})
}
