package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A ship session that commits its notes and reports a session id, so the
// runner can resume it.
const fakeOwnerShipSession = `#!/bin/sh
cat > /dev/null
mkdir -p docs/work-items/BUG-1
printf '# ship notes\n\n## Not checked\n\n- Nit: none\n' > docs/work-items/BUG-1/ship-notes.md
git add -A && git commit -qm "docs(BUG-1): ship notes"
echo '{"session_id":"s-1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"shipped"}'
`

// ownerShip runs the ship step on a verified BUG-1 (a passing tests
// verdict at its head) under merge self, with the given gate command and
// gate_owner_exit, and two retries. It returns the forge's log, the pull
// request's body, the result, the ship entries other than started, and
// the repository.
func ownerShip(t *testing.T, gate string, ownerExit int) (gh, body string, res *Result, ships []Entry, dir string, r *Runner) {
	t.Helper()
	genv, logFile := ghEnv(t, fakeShipForge, "GH_GATE=failure")
	root, dir := mergeQueueRepo(t)
	sh(t, dir, "git", "switch", "-q", "fix/BUG-1-thing")
	head, err := gitOut(dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "docs/work-items/BUG-1/judgments"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-1/judgments/tests.md"), []byte("---\njudge: tests\nverdict: pass\nsha: "+strings.TrimSpace(string(head))+"\n---\n\nPasses.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "docs(BUG-1): tests judged")
	sh(t, dir, "git", "push", "-q", "origin", "fix/BUG-1-thing")
	sh(t, dir, "git", "switch", "-q", "--detach", "main")
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeOwnerShipSession), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self", GateOwnerExit: ownerExit,
		Commands: map[string]string{"gate": gate, "test": "true {paths}"}}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	a.Session.Retries = 2
	// The pull request is open, with the body pr wrote, once the fake
	// forge created it.
	lookup := func(branch string) (*state.PR, error) {
		b, _ := os.ReadFile(logFile)
		if strings.Contains(string(b), "pr create --head "+branch+" ") {
			body, _ := os.ReadFile(logFile + ".body")
			return &state.PR{Number: 7, State: "OPEN", URL: "https://github.example/o/r/pull/7", Body: string(body)}, nil
		}
		return nil, nil
	}
	r = &Runner{Environ: genv, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, lookup) }}
	if from, err := r.reread("BUG-1"); err != nil || from.State != state.Verified {
		t.Fatalf("before the ship BUG-1 reads %+v (%v), want verified", from, err)
	}
	res, err = r.Step("BUG-1", "ship")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range logEntries(t, r) {
		if e.Item == "BUG-1" && e.Step == "ship" && e.Outcome != OutcomeStarted {
			ships = append(ships, e)
		}
	}
	lb, _ := os.ReadFile(logFile)
	bb, _ := os.ReadFile(logFile + ".body")
	return string(lb), string(bb), res, ships, dir, r
}

// gateRecordAt is BUG-1's gate.md on the pushed branch, or on the local
// worktree's branch when nothing was pushed.
func gateRecordAt(t *testing.T, dir string) string {
	t.Helper()
	wt := filepath.Join(filepath.Dir(dir), "repo-worktrees", "BUG-1")
	b, err := gitOut(wt, "show", "HEAD:docs/work-items/BUG-1/gate.md")
	if err != nil {
		t.Fatalf("no gate.md at the worktree's head: %v", err)
	}
	return string(b)
}

func TestGateOwnerExit(t *testing.T) {
	t.Parallel()
	t.Run("BUG-024 AC-1: a gate exiting the adapter's gate_owner_exit is recorded, pr opens a draft saying the owner reads the changed check files, the item reads shipped with next none, and the step is not retried", func(t *testing.T) {
		t.Parallel()
		gh, body, res, ships, dir, r := ownerShip(t, "echo check-set; exit 3", 3)
		if rec := gateRecordAt(t, dir); !strings.Contains(rec, "exit: 3") || !strings.Contains(rec, "result: fail") {
			t.Errorf("gate.md does not record exit 3:\n%s", rec)
		}
		if !strings.Contains(gh, "pr create --head fix/BUG-1-thing") || !strings.Contains(gh, "--draft") {
			t.Fatalf("no draft pull request opened:\n%s", gh)
		}
		for _, want := range []string{"exit 3", "gate_owner_exit", "check files this branch changes", "the owner"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
		if strings.Contains(gh, "pr merge") {
			t.Errorf("the hand-off draft was merged:\n%s", gh)
		}
		now, err := r.reread("BUG-1")
		if err != nil {
			t.Fatal(err)
		}
		if now.State != state.Shipped || now.Next != "none" {
			t.Errorf("after the ship BUG-1 reads %s, next %s; want shipped, next none (notes %q)", now.State, now.Next, now.Notes)
		}
		if res.Attempts != 1 || len(ships) != 1 || ships[0].Outcome != "advanced" {
			t.Errorf("attempts %d, ship entries %+v: want one, advanced", res.Attempts, ships)
		}
		if got := strings.Join(toolNames(ships[0]), ","); !strings.HasPrefix(got, "gate ok,pr ok") {
			t.Errorf("tools %s, want gate ok then pr ok (error %q)", got, ships[0].Error)
		}
	})

	t.Run("BUG-024 AC-2: with no gate_owner_exit, or a gate exiting another non-zero code, the gate's failure is recorded, the step is retried and reads stuck at verified after the adapter's attempts", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, gate string
			owner      int
		}{{"no field, exit 3", "exit 3", 0}, {"field 3, exit 1", "exit 1", 3}, {"field 3, exit 4", "exit 4", 3}} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				gh, _, res, ships, dir, _ := ownerShip(t, c.gate, c.owner)
				code := strings.TrimPrefix(c.gate, "exit ")
				if rec := gateRecordAt(t, dir); !strings.Contains(rec, "exit: "+code) || !strings.Contains(rec, "result: fail") {
					t.Errorf("gate.md does not record the failure:\n%s", rec)
				}
				if strings.Contains(gh, "pr create") {
					t.Errorf("a pull request was opened for a failing gate:\n%s", gh)
				}
				if res.To != state.Verified || res.Attempts != 3 || len(ships) != 3 || ships[2].Outcome != "stuck" || ships[0].Outcome != "retry" {
					t.Errorf("result %+v, entries %+v: want retried to stuck at verified after 3 attempts", res, ships)
				}
			})
		}
	})
}
