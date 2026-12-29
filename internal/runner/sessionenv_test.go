package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSettings records the --settings value it was given and the TMPDIR its
// own environment holds, in its worktree (BUG-050).
const fakeSettings = `#!/bin/sh
cat > /dev/null
s=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--settings" ]; then s="$2"; fi
  shift
done
printf '%s' "$s" > settings.json
printf '%s' "$TMPDIR" > tmpdir
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestSessionSettingsEnv(t *testing.T) {
	t.Parallel()
	t.Run("BUG-050 AC-2: with session.sandbox true, the session's --settings env TMPDIR is the sandbox's per-session directory, not the runner's", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f := sandboxRunner(t, "  sandbox: true\n", fakeSettings)
		runnerTmp := t.TempDir()
		f.r.Environ = append(f.r.Environ, "TMPDIR="+runnerTmp, "GOTMPDIR="+runnerTmp, "GOMODCACHE="+filepath.Join(runnerTmp, "mod"))
		if _, err := f.r.Step("BUG-1", "build"); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(f.worktree, "settings.json"))
		if err != nil {
			t.Fatalf("the session recorded nothing: %v\n%s", err, f.log())
		}
		var s struct {
			Env map[string]string `json:"env"`
		}
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("--settings %q: %v", raw, err)
		}
		seen, _ := os.ReadFile(filepath.Join(f.worktree, "tmpdir"))
		got := s.Env["TMPDIR"]
		if got == "" || got == runnerTmp || !strings.Contains(got, "factory-session-") {
			t.Errorf("--settings env TMPDIR %q, want the sandbox's per-session directory, not the runner's %q", got, runnerTmp)
		}
		if got != string(seen) {
			t.Errorf("--settings env TMPDIR %q, the session's process had %q", got, seen)
		}
		for _, k := range []string{"GOTMPDIR", "GOCACHE", "GOMODCACHE", "STATICCHECK_CACHE"} {
			if v := s.Env[k]; got == "" || !strings.HasPrefix(v, got) {
				t.Errorf("--settings env %s %q, want a path under the per-session TMPDIR %q", k, v, got)
			}
		}
		if exists(got) {
			t.Errorf("the per-session TMPDIR %s is left after the session", got)
		}
	})
}
