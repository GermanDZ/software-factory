package factorytest

import (
	"errors"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// PlugBuild returns the run's shared binary, <dir>/bin/factory
// (internal/testbin, T-144). <dir> holds no .claude-plugin, so the binary is
// outside any factory checkout.
func PlugBuild(t *testing.T) string {
	t.Helper()
	return testbin.Factory(t)
}

// PlugGit runs git in dir with an identity for that one command, since
// testgit's config holds none and refuses the host's (user.useConfigOnly,
// BUG-027). The -c reaches only this command: a clone the factory binary
// commits in later sets user.name and user.email in its own config.
func PlugGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func PlugWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// PlugRepo is a clone of a bare origin whose main holds an adapter and one
// ready feature, T-1. It is built once per test process and copied into
// each caller's directory (gitfixture.Built, T-123, D-158).
func PlugRepo(t *testing.T) string {
	t.Helper()
	root := gitfixture.Built(t, fixtureKey("PlugRepo", nil), func(tb testing.TB) string {
		return plugRepo(tb.(*testing.T))
	})
	return filepath.Join(root, "repo")
}

// plugRepo builds PlugRepo's fixture in a directory of t's and returns the
// directory.
func plugRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	// The factory binary commits in this clone (claim, a walk's record):
	// it needs an identity in its config, since testgit's refuses the
	// host's (BUG-027).
	gitfixture.Clone(t, up, dir, "--config", "user.name=t", "--config", "user.email=t@example.com")
	PlugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n")
	PlugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), "---\nid: T-1\ntitle: a feature\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
	PlugGit(t, dir, "add", "-A")
	PlugGit(t, dir, "commit", "-qm", "init")
	PlugGit(t, dir, "push", "-q", "origin", "main")
	return root
}

// PlugFake puts a fake claude in a new directory and returns the directory
// and the file it records its arguments in, one per line. It reports no
// session id, so the runner stops after one attempt.
func PlugFake(t *testing.T) (dir, argsFile string) {
	t.Helper()
	dir = t.TempDir()
	argsFile = filepath.Join(dir, "args")
	script := "#!/bin/sh\ncat > /dev/null\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\n" +
		`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"
	if err := testbin.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, argsFile
}

// PlugEnv is the child's environment: the test's, without anything that
// points at a plugin or a Claude Code configuration, with HOME set to home,
// the fake claude first on PATH, and extra added.
func PlugEnv(home, fake string, extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "HOME", "PATH", "FACTORY_PLUGIN_DIR", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_DIRS":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+home, "PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"))
	return append(env, extra...)
}

func PlugRun(t *testing.T, bin string, env []string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = env
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return o.String(), e.String(), err
}

// PlugPlugin makes dir a plugin directory: it holds .claude-plugin/plugin.json.
func PlugPlugin(t *testing.T, dir string) string {
	t.Helper()
	PlugWrite(t, filepath.Join(dir, ".claude-plugin", "plugin.json"), `{"name": "software-factory", "version": "0.1.0"}`)
	return dir
}

// PlugArgs returns the fake's recorded arguments, or nil when it never ran.
func PlugArgs(t *testing.T, argsFile string) []string {
	t.Helper()
	b, err := os.ReadFile(argsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}
