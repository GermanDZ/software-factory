package prtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestPRKeepsTheForgeCredentials(t *testing.T) {
	t.Parallel()
	t.Run("BUG-033 AC-3: factory pr, started with GH_TOKEN and SSH_AUTH_SOCK, still runs gh with the GH_TOKEN it was started with", func(t *testing.T) {
		t.Parallel()
		w, _, _ := shipPRRepo(t, "")
		tokens := filepath.Join(t.TempDir(), "tokens")
		// The fake gh, writing the GH_TOKEN it sees before it answers.
		fake := strings.Replace(factorytest.ShipFakeGH, "#!/bin/sh\n", "#!/bin/sh\necho \"gh=[$GH_TOKEN]\" >> \""+tokens+"\"\n", 1)
		d := toolsPathDir(t, map[string]string{"gh": fake})
		env, logFile, _ := shipGH(t)
		env = append(env, "PATH="+d+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_TOKEN=secret-gh", "SSH_AUTH_SOCK=/secret/agent.sock")
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") {
			t.Fatalf("gh was not asked to create the pull request:\n%s", calls)
		}
		got := shipRead(t, tokens)
		lines := strings.Split(strings.TrimSpace(got), "\n")
		for _, l := range lines {
			if l != "gh=[secret-gh]" {
				t.Errorf("a gh call factory pr made saw %q, want the operator's GH_TOKEN:\n%s", l, got)
			}
		}
	})
}
