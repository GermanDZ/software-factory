package sessiontest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAStepTheAPIRefused(t *testing.T) {
	t.Parallel()
	t.Run("BUG-012 AC-3: factory step on a session that exits non-zero with an api_error_status runs one attempt, logs it stuck naming the API error, and exits non-zero saying the API refused the session", func(t *testing.T) {
		repo := plugRepo(t)
		plugGit(t, repo, "config", "user.name", "t")
		plugGit(t, repo, "config", "user.email", "t@example.com")
		fake := t.TempDir()
		// A session id, so the runner could resume it: only the API error
		// keeps it from doing so.
		plugWrite(t, filepath.Join(fake, "claude"), "#!/bin/sh\ncat > /dev/null\necho x >> '"+fake+"/calls'\n"+
			`echo '{"type":"result","subtype":"success","is_error":true,"session_id":"s7","total_cost_usd":0,"num_turns":1,"api_error_status":429,"result":"You'"'"'ve hit your 5-hour limit"}'`+"\nexit 1\n")
		if err := os.Chmod(filepath.Join(fake, "claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		plugWrite(t, cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 3}\njudges: [questions, tests]\n")

		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
		if err == nil {
			t.Fatalf("factory step exited 0 after the API refused the session\n%s", stderr)
		}
		if !strings.Contains(stderr, "the API refused the session") || !strings.Contains(stderr, "429: You've hit your 5-hour limit") {
			t.Errorf("stderr does not say the API refused the session:\n%s", stderr)
		}
		if !strings.Contains(stdout, "T-1") {
			t.Errorf("stdout %q, want the step's row", stdout)
		}
		if n := strings.Count(readOr(t, filepath.Join(fake, "calls")), "x"); n != 1 {
			t.Errorf("%d sessions ran, want 1", n)
		}
		raw, _, err := plugRun(t, bin, env, "--repo", repo, "log", "--raw")
		if err != nil {
			t.Fatal(err)
		}
		var e struct {
			Step, Outcome, Error, Session string
			Attempt                       int
		}
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], `"outcome":"started"`) || json.Unmarshal([]byte(lines[1]), &e) != nil {
			t.Fatalf("run log %q, want a start line and one ending JSON line", raw)
		}
		if e.Step != "plan" || e.Attempt != 1 || e.Outcome != "stuck" || e.Session != "s7" || !strings.Contains(e.Error, "429: You've hit your 5-hour limit") {
			t.Errorf("entry %+v, want plan attempt 1 of session s7, stuck, naming the 429", e)
		}
	})
}
