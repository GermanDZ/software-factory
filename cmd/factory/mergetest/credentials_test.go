package mergetest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvidenceHoldsNoCredentials(t *testing.T) {
	t.Parallel()
	t.Run("BUG-033 AC-2: the test commands factory evidence runs on the branch and on the base print an empty GH_TOKEN and SSH_AUTH_SOCK", func(t *testing.T) {
		t.Parallel()
		log := filepath.Join(t.TempDir(), "log")
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "b/two_test.go": "# T-1 AC-2\n", "c/x_test.go": "# T-1 AC-3\n"}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: 'echo \"gh=[$GH_TOKEN] ssh=[$SSH_AUTH_SOCK] mark=[$SHIP_MARK]\" >> \"$SHIP_LOG\"'\n", files)
		env := []string{"SHIP_LOG=" + log, "GH_TOKEN=secret-gh", "SSH_AUTH_SOCK=/secret/agent.sock", "SHIP_MARK=kept"}
		out, errs, code := shipRun(t, w, env, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Fatalf("factory evidence exited %d:\n%s%s", code, out, errs)
		}
		got, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		// Once on the head and once on the base (T-017).
		if want := "gh=[] ssh=[] mark=[kept]\ngh=[] ssh=[] mark=[kept]\n"; string(got) != want {
			t.Errorf("the test command saw %q, want %q on the head and on the base", got, want)
		}
	})
}
