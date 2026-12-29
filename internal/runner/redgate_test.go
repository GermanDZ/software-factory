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

// redGateClaude keeps each call's prompt in $Q/prompt-<n> and, when $Q/fix
// exists and the call resumes a session, commits the file the gate wants.
const redGateClaude = `#!/bin/sh
n=$(($(ls "$Q" | grep -c '^prompt-')+1))
cat > "$Q/prompt-$n"
case "$*" in *--resume*)
  if [ -f "$Q/fix" ]; then touch docs/work-items/BUG-1/fixed && git add -A && git commit -qm "fix(x): BUG-1 gate" >&2; fi ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

// TestARedGateResumesAShippedShip: the ship step leaves a clean merge to the
// runner's gate (T-147, D-251), so a red one goes back to the session when
// the item's pull request is already open too, not to the next run.
func TestARedGateResumesAShippedShip(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		fix      bool
		attempts int
		held     bool
	}{
		{"a session that fixes it is resumed once", true, 2, true},
		{"one that does not is resumed up to session.retries, then stuck", false, 2, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root, dir := mergeQueueRepo(t)
			q := filepath.Join(root, "q")
			if err := os.Mkdir(q, 0o755); err != nil {
				t.Fatal(err)
			}
			if c.fix {
				if err := os.WriteFile(filepath.Join(q, "fix"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			fake, ghBin := filepath.Join(root, "claude"), t.TempDir()
			for path, script := range map[string]string{fake: redGateClaude, filepath.Join(ghBin, "gh"): fakeGHLog} {
				if err := testbin.WriteFile(path, []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self", Judges: []string{},
				Commands: map[string]string{"gate": "test -f docs/work-items/BUG-1/fixed || { echo no fixed file; exit 1; }"}}
			a.Defaults()
			a.Session.Retries = 1
			r := &Runner{Root: dir, Claude: fake, Env: []string{"Q=" + q},
				Environ: append(os.Environ(), "PATH="+ghBin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_LOG="+filepath.Join(ghBin, "gh.log")),
				Engine: func() (*state.Engine, error) {
					return state.New(dir, a, func(string) (*state.PR, error) { return &state.PR{Number: 1, State: "OPEN", URL: "u"}, nil })
				}}
			res, err := r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			if res.From != state.Shipped || res.To != state.Shipped || res.Attempts != c.attempts || res.Held != c.held {
				t.Errorf("result %+v, want shipped to shipped, %d attempts, held %v", res, c.attempts, c.held)
			}
			b, err := os.ReadFile(filepath.Join(q, "prompt-2"))
			if err != nil {
				t.Fatalf("the session was not resumed on the red gate: %v", err)
			}
			if !strings.Contains(string(b), "the factory ran `factory gate BUG-1`, and it failed") {
				t.Errorf("the resumed prompt does not name the red gate:\n%s", b)
			}
		})
	}
}
