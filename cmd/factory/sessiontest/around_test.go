package sessiontest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// aroundFake is a fake claude that keeps its stdin, the branch it runs on
// and origin's refs in the directory it was written to, and reports no
// session id, so one attempt runs.
func aroundFake(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat > '" + dir + "/prompt'\ngit branch --show-current > '" + dir + "/branch'\ngit ls-remote origin > '" + dir + "/remote'\n" +
		`echo '{"session_id":"","total_cost_usd":0.1,"num_turns":2,"is_error":false,"result":"ok"}'` + "\n"
	plugWrite(t, filepath.Join(dir, "claude"), script)
	if err := os.Chmod(filepath.Join(dir, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readOr(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestToolsAroundTheSession(t *testing.T) {
	t.Parallel()
	// The plan step on a ready feature, the spec judge left out so plan is
	// what a person would run next; claim commits, so the clone has a name.
	setup := func(t *testing.T) (repo, fake string, env []string) {
		repo = plugRepo(t)
		plugGit(t, repo, "config", "user.name", "t")
		plugGit(t, repo, "config", "user.email", "t@example.com")
		fake = aroundFake(t)
		plugin := plugPlugin(t, t.TempDir())
		env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin)
		return repo, fake, env
	}

	t.Run("T-014 AC-8: factory step on a ready item with no branch claims before the plan session; the hand-run skill still shows the claim", func(t *testing.T) {
		repo, fake, env := setup(t)
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		plugWrite(t, cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\njudges: [questions, tests]\n")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("factory step: %v\n%s", err, stderr)
		}
		const branch = "feat/T-1-a-feature"
		if got := strings.TrimSpace(readOr(t, filepath.Join(fake, "branch"))); got != branch {
			t.Errorf("the plan session ran on %q, want %q, claimed before it\n%s", got, branch, stderr)
		}
		if !strings.Contains(readOr(t, filepath.Join(fake, "remote")), "refs/heads/"+branch) {
			t.Errorf("origin held no %s when the session started", branch)
		}
		p := readOr(t, filepath.Join(fake, "prompt"))
		if !strings.HasPrefix(p, "# sf-plan T-1") || !strings.Contains(p, "- Branch: `"+branch+"`") {
			t.Errorf("the plan brief does not say the branch exists:\n%.600s", p)
		}
		if !strings.Contains(stderr, "tool claim ok") || !strings.Contains(stdout, "plan") {
			t.Errorf("stdout %q, stderr %q: want the report and the claim's run", stdout, stderr)
		}
		skill, err := os.ReadFile(filepath.Join("..", "..", "..", "skills", "sf-plan", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(skill), "factory claim $0") {
			t.Error("skills/sf-plan/SKILL.md no longer shows factory claim $0")
		}
	})

	t.Run("T-014 AC-2: factory step whose before tool fails prints the tool and its error, exits non-zero, and logs it stuck with no session", func(t *testing.T) {
		repo, fake, env := setup(t)
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		plugWrite(t, cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\njudges: [questions, tests]\ntools:\n  claim: \"echo nope >&2; exit 3\"\n")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "T-1")
		if err == nil {
			t.Fatalf("factory step exited 0 after a failing claim\n%s", stderr)
		}
		if !strings.Contains(stderr, "factory: tool claim: exit status 3: nope") {
			t.Errorf("stderr does not name the tool and its error:\n%s", stderr)
		}
		if !strings.Contains(stdout, "T-1") {
			t.Errorf("stdout %q, want the step's row", stdout)
		}
		if readOr(t, filepath.Join(fake, "prompt")) != "" {
			t.Error("a session started after the claim failed")
		}
		raw, _, err := plugRun(t, bin, env, "--repo", repo, "log", "--raw")
		if err != nil {
			t.Fatal(err)
		}
		var e struct {
			Outcome string `json:"outcome"`
			Turns   int    `json:"turns"`
			Error   string `json:"error"`
			Tools   []struct {
				Name, Result string
			} `json:"tools"`
		}
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) != 1 || json.Unmarshal([]byte(lines[0]), &e) != nil {
			t.Fatalf("run log %q, want one JSON line", raw)
		}
		if e.Outcome != "stuck" || e.Turns != 0 || !strings.Contains(e.Error, "tool claim") || len(e.Tools) != 1 || e.Tools[0].Name != "claim" || e.Tools[0].Result != "failed" {
			t.Errorf("entry %+v, want stuck, 0 turns, claim failed", e)
		}
	})
}
