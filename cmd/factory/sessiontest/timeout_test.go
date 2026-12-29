package sessiontest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// timeoutFake writes a fake claude into a new directory from body, after a
// line that drains the prompt and records the call (with the worktree's
// name) in <dir>/calls.
func timeoutFake(t *testing.T, body string) string {
	t.Helper()
	fake := t.TempDir()
	script := "#!/bin/sh\ncat > /dev/null\nbasename \"$PWD\" >> '" + fake + "/calls'\n" + strings.ReplaceAll(body, "$FAKE", fake)
	if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return fake
}

// timeoutRepo is plugRun's fixture with the adapter at cfg holding session.
func timeoutRepo(t *testing.T, fake, session string) (repo, cfg string, env []string) {
	t.Helper()
	repo = plugRepo(t)
	cfg = filepath.Join(t.TempDir(), "factory.yml")
	plugWrite(t, cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: "+session+"\njudges: [questions, tests]\n")
	env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	return repo, cfg, env
}

// endings is the run log's ending lines (start lines left out).
func endings(t *testing.T, env []string, repo string) []struct {
	Item, Step, Outcome, Error, Session string
	Attempt                             int
} {
	t.Helper()
	raw, _, err := plugRun(t, bin, env, "--repo", repo, "log", "--raw")
	if err != nil {
		t.Fatal(err)
	}
	var out []struct {
		Item, Step, Outcome, Error, Session string
		Attempt                             int
	}
	for _, l := range strings.Split(strings.TrimSpace(raw), "\n") {
		if strings.Contains(l, `"outcome":"started"`) {
			continue
		}
		var e struct {
			Item, Step, Outcome, Error, Session string
			Attempt                             int
		}
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatalf("run log line %q: %v", l, err)
		}
		out = append(out, e)
	}
	return out
}

// gone reports whether pid is gone within wait: a killed process can be a
// zombie for a moment, which kill -0 still finds.
func gone(pid int, wait time.Duration) bool {
	for end := time.Now().Add(wait); ; time.Sleep(50 * time.Millisecond) {
		if syscall.Kill(pid, 0) != nil {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

// sessionStart is the time on the run log's first start line.
func sessionStart(t *testing.T, env []string, repo string) time.Time {
	t.Helper()
	raw, _, err := plugRun(t, bin, env, "--repo", repo, "log", "--raw")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(raw, "\n") {
		var e struct {
			Time    time.Time
			Outcome string
		}
		if json.Unmarshal([]byte(l), &e) == nil && e.Outcome == "started" {
			return e.Time
		}
	}
	t.Fatalf("no start line in the run log %q", raw)
	return time.Time{}
}

func readPID(t *testing.T, path string) int {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(readOr(t, path)))
	if err != nil {
		t.Fatalf("no child pid in %s: %v", path, err)
	}
	return pid
}

func TestASessionPastItsTimeout(t *testing.T) {
	t.Parallel()
	t.Run("T-110 AC-1: with session.timeout 2s, factory step on a session that does not return comes back within ten seconds, logs it stuck saying it timed out after 2s, and leaves none of its processes running", func(t *testing.T) {
		// A child in the background, and a shell that ignores SIGTERM, so
		// only the group's kill ends it.
		fake := timeoutFake(t, "sleep 300 &\necho $! > '$FAKE/child'\ntrap '' TERM\nsleep 300\n")
		repo, cfg, env := timeoutRepo(t, fake, "{timeout: 2s, retries: 1}")

		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
		returned := time.Now()
		if err != nil {
			t.Fatalf("factory step: %v\n%s", err, stderr)
		}
		// Timed from the session's start line, not from the command's:
		// the fixture's claim and git setup under a loaded test run are
		// not what the limit bounds.
		if took := returned.Sub(sessionStart(t, env, repo)); took > 10*time.Second {
			t.Errorf("factory step came back %s after the session started, want at most 10s", took)
		}
		child := readPID(t, filepath.Join(fake, "child"))
		if !gone(child, 3*time.Second) {
			_ = syscall.Kill(child, syscall.SIGKILL)
			t.Errorf("the session's child %d is still running", child)
		}
		es := endings(t, env, repo)
		if len(es) != 1 || es[0].Attempt != 1 || es[0].Outcome != "stuck" || !strings.Contains(es[0].Error, "the session timed out after 2s") {
			t.Errorf("run log endings %+v, want one stuck attempt saying the session timed out after 2s", es)
		}
	})
}

const timeoutOK = `echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"

// limitShown runs factory step under session and checks the attempt's
// progress line holds want, and not not when it is set.
func limitShown(t *testing.T, session, want, not string) {
	t.Helper()
	t.Parallel()
	fake := timeoutFake(t, timeoutOK)
	repo, cfg, env := timeoutRepo(t, fake, session)
	_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
	if err != nil {
		t.Fatalf("factory step: %v\n%s", err, stderr)
	}
	var line string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.Contains(l, "attempt 1, in ") {
			line = l
		}
	}
	if !strings.Contains(line, want) || (not != "" && strings.Contains(line, not)) {
		t.Errorf("the attempt's progress line %q, want %q in it (and not %q); stderr:\n%s", line, want, not, stderr)
	}
}

// limitRefused runs factory step under session and checks it is refused,
// naming session.timeout, before any session runs.
func limitRefused(t *testing.T, session string) {
	t.Helper()
	t.Parallel()
	fake := timeoutFake(t, timeoutOK)
	repo, cfg, env := timeoutRepo(t, fake, session)
	_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
	if err == nil {
		t.Errorf("factory step exited 0 on session %s\n%s", session, stderr)
	}
	if !strings.Contains(stderr, "session.timeout") {
		t.Errorf("stderr does not name session.timeout:\n%s", stderr)
	}
	if calls := readOr(t, filepath.Join(fake, "calls")); calls != "" {
		t.Errorf("a session ran: %q", calls)
	}
}

func TestTheSessionLimitIsShown(t *testing.T) {
	t.Parallel()
	t.Run("T-110 AC-2: an adapter with no session.timeout runs the session with a limit of 2h0m0s, named on the progress line", func(t *testing.T) {
		limitShown(t, "{retries: 1}", "limit 2h0m0s", "")
	})
	t.Run("T-110 AC-2: session.timeout 0 runs the session with no time limit, named on the progress line", func(t *testing.T) {
		limitShown(t, "{timeout: 0, retries: 1}", "no time limit", "limit ")
	})
	t.Run("T-110 AC-2: session.timeout -1s is refused naming session.timeout", func(t *testing.T) {
		limitRefused(t, "{timeout: -1s}")
	})
	t.Run("T-110 AC-2: a session.timeout that is not a duration is refused naming session.timeout", func(t *testing.T) {
		limitRefused(t, "{timeout: soon}")
	})
	t.Run("T-110 AC-2: a session.timeout given as a bare number is refused naming session.timeout", func(t *testing.T) {
		limitRefused(t, "{timeout: 7200}")
	})
}

func TestATimedOutSessionIsNotResumed(t *testing.T) {
	t.Parallel()
	t.Run("T-110 AC-3: a session that timed out after printing a session id is not resumed: the step ends stuck after one attempt", func(t *testing.T) {
		t.Parallel()
		fake := timeoutFake(t, `echo '{"session_id":"s9","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'`+"\nsleep 300\n")
		repo, cfg, env := timeoutRepo(t, fake, "{timeout: 2s, retries: 3}")
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("factory step: %v\n%s", err, stderr)
		}
		if n := strings.Count(readOr(t, filepath.Join(fake, "calls")), "\n"); n != 1 {
			t.Errorf("%d sessions ran, want 1", n)
		}
		es := endings(t, env, repo)
		if len(es) != 1 || es[0].Outcome != "stuck" || es[0].Session != "s9" || !strings.Contains(es[0].Error, "timed out after 2s") {
			t.Errorf("run log endings %+v, want one stuck attempt of s9 that timed out", es)
		}
	})
	t.Run("T-110 AC-3: factory run goes on with other items after a session that timed out", func(t *testing.T) {
		t.Parallel()
		fake := timeoutFake(t, "if [ \"$(basename \"$PWD\")\" = T-1 ]; then sleep 300; fi\n"+
			`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'`+"\n")
		repo, cfg, env := timeoutRepo(t, fake, "{timeout: 2s, retries: 3}")
		plugWrite(t, filepath.Join(repo, "docs/work-items/T-2.md"), "---\nid: T-2\ntitle: another feature\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "T-2")
		plugGit(t, repo, "push", "-q", "origin", "main")

		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "run", "--max", "4")
		if err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		if calls := readOr(t, filepath.Join(fake, "calls")); calls != "T-1\nT-2\n" {
			t.Errorf("sessions ran in %q, want T-1 then T-2", calls)
		}
		es := endings(t, env, repo)
		if len(es) != 2 || es[0].Item != "T-1" || es[0].Outcome != "stuck" || !strings.Contains(es[0].Error, "timed out after 2s") || es[1].Item != "T-2" {
			t.Errorf("run log endings %+v, want T-1 stuck on the timeout, then T-2", es)
		}
	})
}

// TestAnInterruptReachesTheSession guards the session's process group: the
// session no longer shares the terminal's group, so a SIGINT to factory
// alone must still end it.
func TestAnInterruptReachesTheSession(t *testing.T) {
	t.Parallel()
	fake := timeoutFake(t, "sleep 300 &\necho $! > '$FAKE/child.tmp'\nmv '$FAKE/child.tmp' '$FAKE/child'\nsleep 300\n")
	repo, cfg, env := timeoutRepo(t, fake, "{retries: 1}")
	cmd := exec.Command(bin, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
	cmd.Dir, cmd.Env = t.TempDir(), env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	childFile := filepath.Join(fake, "child")
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if _, err := os.Stat(childFile); err == nil {
			break
		}
		if time.Now().After(end) {
			_ = cmd.Process.Kill()
			t.Fatalf("the session never started\n%s", stderr.String())
		}
	}
	child := readPID(t, childFile)
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		t.Errorf("factory step still running 10s after SIGINT\n%s", stderr.String())
	}
	if !gone(child, 3*time.Second) {
		_ = syscall.Kill(child, syscall.SIGKILL)
		t.Errorf("the session's child %d is still running after SIGINT to factory", child)
	}
	// The step stops there: the attempt is logged stuck and the after
	// tools (the plan's push) do not run on an interrupted session.
	if cmd.ProcessState == nil || cmd.ProcessState.Success() {
		t.Errorf("factory step exited 0 after SIGINT\n%s", stderr.String())
	}
	raw, _, err := plugRun(t, bin, env, "--repo", repo, "log", "--raw")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, `"outcome":"stuck"`) || !strings.Contains(raw, "received interrupt") || strings.Contains(raw, `"name":"push"`) {
		t.Errorf("run log %s, want a stuck line naming the interrupt and no push", raw)
	}
}
