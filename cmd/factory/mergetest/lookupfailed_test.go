package mergetest

import (
	"os"
	"strings"
	"testing"
)

// pushedVerified is a shipPRRepo whose verified T-1 is pushed: an online
// read asks the forge for its branch's pull request.
func pushedVerified(t *testing.T) (w string) {
	t.Helper()
	w, wt, _ := shipPRRepo(t, "")
	toolsGit(t, wt, "push", "-q")
	return w
}

func TestLookupFailedHasNoNextStep(t *testing.T) {
	t.Parallel()

	t.Run("BUG-041 AC-1: with gh failing, factory state prints the pull request lookup failed note and no next step, and factory next does not name the item", func(t *testing.T) {
		t.Parallel()
		w := pushedVerified(t)
		env, logFile := failingGH(t)
		out, errs, code := shipRun(t, w, env, "state", "T-1")
		if code != 0 {
			t.Fatalf("factory state exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "pull request lookup failed") {
			t.Errorf("factory state T-1 lacks the lookup failed note:\n%s", out)
		}
		if strings.Contains(out, "sf-") {
			t.Errorf("factory state T-1 names a session's step:\n%s", out)
		}
		row := statusRow(t, w, env, "status")
		if f := strings.Fields(row); len(f) < 3 || f[2] != "none" {
			t.Errorf("T-1's status row does not read next none:\n%s", row)
		}
		if log := shipRead(t, logFile); !strings.Contains(log, "pr list") {
			t.Errorf("the forge was not asked for the branch's pull request:\n%s", log)
		}
		out, errs, code = shipRun(t, w, env, "next")
		if code == 0 || strings.Contains(out+errs, "T-1") {
			t.Errorf("factory next named T-1 (exit %d):\n%s%s", code, out, errs)
		}
	})

	t.Run("BUG-041 AC-2: factory run with gh failing starts no session on an item with a pushed branch and says the forge could not be read", func(t *testing.T) {
		t.Parallel()
		w := pushedVerified(t)
		env, _ := failingGH(t)
		fake, argsFile := plugFake(t)
		// The fake claude first, then the failing gh, then the test's PATH.
		extra := []string{"FACTORY_PLUGIN_DIR=" + plugPlugin(t, t.TempDir())}
		for _, kv := range env {
			if p, ok := strings.CutPrefix(kv, "PATH="); ok {
				kv = "PATH=" + fake + string(os.PathListSeparator) + p
			}
			extra = append(extra, kv)
		}
		stdout, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake, extra...), "--repo", w, "run", "--max", "2")
		if err != nil {
			t.Errorf("factory run: %v\n%s%s", err, stdout, stderr)
		}
		if _, err := os.Stat(argsFile); err == nil {
			t.Errorf("factory run started a session: %s\n%s%s", shipRead(t, argsFile), stdout, stderr)
		}
		if !strings.Contains(stdout+stderr, "T-1 waits: the forge could not be read") {
			t.Errorf("factory run does not say the forge could not be read for T-1:\n%s%s", stdout, stderr)
		}
	})

	t.Run("BUG-041 AC-3: with --offline, an item with a pushed branch reads its branch's state and next step, and gh is not run", func(t *testing.T) {
		t.Parallel()
		w := pushedVerified(t)
		env, logFile := failingGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "state", "T-1")
		if code != 0 {
			t.Fatalf("factory --offline state exited %d:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"verified", "sf-ship"} {
			if !strings.Contains(out, want) {
				t.Errorf("factory --offline state T-1 lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "lookup failed") {
			t.Errorf("factory --offline state T-1 notes a lookup:\n%s", out)
		}
		row := statusRow(t, w, env, "--offline", "status")
		if f := strings.Fields(row); len(f) < 3 || f[1] != "verified" || f[2] != "sf-ship" {
			t.Errorf("T-1's offline row does not read verified, next sf-ship:\n%s", row)
		}
		if _, err := os.Stat(logFile); err == nil {
			t.Errorf("--offline ran gh:\n%s", shipRead(t, logFile))
		}
	})
}
