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

// A fake forge for the ship's after tools: it logs every call, keeps the
// body of the pull request it creates, and answers pr view and the
// combined status from the gate state in $GH_GATE (T-041).
const fakeShipForge = `#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$*" in
"pr list"*) echo '[]' ;;
"repo view"*) echo 'https://github.example/o/r' ;;
"pr create"*)
  while [ $# -gt 0 ]; do [ "$1" = --body-file ] && cp "$2" "$GH_LOG.body"; shift; done
  echo 'https://github.example/o/r/pull/7' ;;
"pr view"*) printf '{"number":7,"state":"OPEN","isDraft":false,"mergeable":"MERGEABLE","headRefOid":"%s","files":[],"statusCheckRollup":[]}\n' "$(git rev-parse "refs/remotes/origin/$3")" ;;
"api repos/{owner}/{repo}/commits/"*) printf '{"statuses":[{"context":"factory/gate","state":"%s"}]}\n' "$GH_GATE" ;;
esac
exit 0
`

// A ship session that commits its notes and, with SHIP_DONE=1, the item's
// status: done (as factory done does), and nothing else.
const fakeShipSession = `#!/bin/sh
cat > /dev/null
mkdir -p docs/work-items/BUG-1
printf '# ship notes\n\n## Not checked\n\n- Nit: none\n' > docs/work-items/BUG-1/ship-notes.md
git add -A && git commit -qm "docs(BUG-1): ship notes"
if [ "$SHIP_DONE" = 1 ]; then
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/BUG-1.md && rm docs/work-items/BUG-1.md.bak
  git commit -qam "docs(BUG-1): done"
fi
echo '{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"shipped"}'
`

func TestTheShipFinishesThroughAfterTools(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, gate string, done bool) (log, body string, e Entry, root string, dir string) {
		t.Helper()
		genv, logFile := ghEnv(t, fakeShipForge, "GH_GATE="+gate)
		root, dir = mergeQueueRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeShipSession), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self",
			Commands: map[string]string{"gate": "true", "test": "true {paths}"}}
		a.Defaults()
		a.Judges = []string{"questions"} // no tests judge: built goes to ship
		a.Session.Retries = 0
		// The pull request is open once the fake forge created it.
		lookup := func(branch string) (*state.PR, error) {
			b, _ := os.ReadFile(logFile)
			if strings.Contains(string(b), "pr create --head "+branch+" ") {
				return &state.PR{Number: 7, State: "OPEN", URL: "https://github.example/o/r/pull/7"}, nil
			}
			return nil, nil
		}
		var env []string
		if done {
			env = []string{"SHIP_DONE=1"}
		}
		r := &Runner{Environ: genv, Env: env, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, lookup) }}
		if _, err := r.Step("BUG-1", "ship"); err != nil {
			t.Fatal(err)
		}
		lb, _ := os.ReadFile(logFile)
		bb, _ := os.ReadFile(logFile + ".body")
		return string(lb), string(bb), lastLogEntry(t, r), root, dir
	}

	t.Run("T-041 AC-5: after a ship session that holds no credentials, the runner's gate, evidence and pr open the pull request with the evidence table and post factory/gate at the branch's head", func(t *testing.T) {
		t.Parallel()
		gh, body, e, root, _ := run(t, "success", true)
		if !strings.Contains(gh, "pr create --head fix/BUG-1-thing") || !strings.Contains(body, "## Evidence") || !strings.Contains(body, "AC-1") {
			t.Errorf("no pull request with the evidence table:\n%s\n%s", gh, body)
		}
		head, err := gitOut(filepath.Join(root, "o.git"), "rev-parse", "refs/heads/fix/BUG-1-thing")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(gh, "statuses/"+strings.TrimSpace(string(head))+" -f state=success -f context=factory/gate") {
			t.Errorf("no factory/gate success at the pushed head %s:\n%s", head, gh)
		}
		if got := strings.Join(toolNames(e), ","); !strings.HasPrefix(got, "gate ok,pr ok") {
			t.Errorf("tools %s, want gate, evidence and pr ok (error %q)", got, e.Error)
		}
	})

	t.Run("T-041 AC-6: under merge self the runner's merge tool merges a green shipped pull request and the run log lists it; a red factory/gate is not merged", func(t *testing.T) {
		t.Parallel()
		gh, _, e, _, _ := run(t, "success", true)
		if !strings.Contains(gh, "pr merge 7 --merge") || !strings.Contains(strings.Join(toolNames(e), ","), "merge ok") {
			t.Errorf("not merged by the runner: tools %v\n%s", toolNames(e), gh)
		}
		gh, _, _, _, _ = run(t, "failure", true)
		if strings.Contains(gh, "pr merge") {
			t.Errorf("a red factory/gate was merged:\n%s", gh)
		}
	})

	t.Run("T-041 AC-6: under merge self the runner's merge tool does not merge a green pull request whose item still reads in-progress on the pushed branch (BUG-019)", func(t *testing.T) {
		t.Parallel()
		gh, _, e, _, _ := run(t, "success", false)
		if !strings.Contains(gh, "pr create --head fix/BUG-1-thing") {
			t.Fatalf("no pull request opened:\n%s", gh)
		}
		if strings.Contains(gh, "pr merge") {
			t.Errorf("an in-progress item was merged:\n%s", gh)
		}
		if !strings.Contains(strings.Join(toolNames(e), ","), "merge ok") {
			t.Errorf("tools %v, want merge ok (declining is no failure; error %q)", toolNames(e), e.Error)
		}
	})
}
