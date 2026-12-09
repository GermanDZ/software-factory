package gatetest

import (
	"path/filepath"
	"strings"
	"testing"
)

// credsEnv is the operator's forge and SSH credentials, and one variable
// that is no credential, in the environment factory is started with.
var credsEnv = []string{"GH_TOKEN=secret-gh", "GITHUB_TOKEN=secret-github", "SSH_AUTH_SOCK=/secret/agent.sock", "SHIP_MARK=kept"}

// credsLine prints what a command sees of each.
const credsLine = `echo "gh=[$GH_TOKEN] github=[$GITHUB_TOKEN] ssh=[$SSH_AUTH_SOCK] mark=[$SHIP_MARK] prompt=[$GIT_TERMINAL_PROMPT]"`

func TestGateHoldsNoCredentials(t *testing.T) {
	t.Parallel()
	t.Run("BUG-033 AC-1: with GH_TOKEN and SSH_AUTH_SOCK set where factory gate is started, the gate command prints an empty value for each", func(t *testing.T) {
		t.Parallel()
		w, _, branch := shipRepo(t, "commands:\n  gate: '"+credsLine+"'\n")
		out, errs, code, _ := shipGate(t, w, credsEnv...)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		log := claimGit(w, "show", branch+":docs/work-items/T-1/gate.log")
		if want := "gh=[] github=[] ssh=[] mark=[kept] prompt=[0]"; !strings.Contains(log, want) {
			t.Errorf("the gate saw the operator's credentials; gate.log lacks %q:\n%s", want, log)
		}
		if strings.Contains(log+out, "secret") {
			t.Errorf("a credential reached the gate's output:\n%s%s", log, out)
		}
	})

	t.Run("BUG-033 AC-2: the smoke command factory gate runs prints an empty value for each too", func(t *testing.T) {
		t.Parallel()
		w, _, branch := shipRepo(t, "commands:\n  gate: 'true'\n  smoke: '"+strings.Replace(credsLine, `echo "`, `echo "smoke `, 1)+"'\n")
		out, errs, code, _ := shipGate(t, w, credsEnv...)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		log := claimGit(w, "show", branch+":docs/work-items/T-1/smoke.log")
		if want := "smoke gh=[] github=[] ssh=[] mark=[kept] prompt=[0]"; !strings.Contains(log, want) {
			t.Errorf("the smoke saw the operator's credentials; smoke.log lacks %q:\n%s", want, log)
		}
		if strings.Contains(log, "secret") {
			t.Errorf("a credential reached the smoke:\n%s", log)
		}
	})

	t.Run("factory gate --base runs the base's smoke locked too", func(t *testing.T) {
		t.Parallel()
		w, _ := bgateRepo(t, "  smoke: '"+strings.Replace(credsLine, `echo "`, `echo "smoke `, 1)+"'\nforge: none\n", false)
		env := append([]string{"BGATE_OUT=" + filepath.Join(t.TempDir(), "out")}, credsEnv...)
		out, errs, code := shipRun(t, w, env, "--offline", "gate", "--base")
		if code != 0 {
			t.Fatalf("factory gate --base exited %d:\n%s%s", code, out, errs)
		}
		if want := "smoke gh=[] github=[] ssh=[] mark=[kept] prompt=[0]"; !strings.Contains(out, want) || strings.Contains(out, "secret") {
			t.Errorf("gate --base's smoke saw the operator's credentials; want %q:\n%s", want, out)
		}
	})
}
