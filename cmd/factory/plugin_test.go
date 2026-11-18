package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// plugBuild builds the real binary into <tmp>/bin/factory. <tmp> holds no
// .claude-plugin, so the binary is outside any factory checkout.
func plugBuild(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin", "factory")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// plugGit runs git in dir with a local identity, since the child's HOME has
// no global config.
func plugGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func plugWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// plugRepo is a clone of a bare origin whose main holds an adapter and one
// ready feature, T-1.
func plugRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, dir)
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), "---\nid: T-1\ntitle: a feature\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

// plugFake puts a fake claude in a new directory and returns the directory
// and the file it records its arguments in, one per line. It reports no
// session id, so the runner stops after one attempt.
func plugFake(t *testing.T) (dir, argsFile string) {
	t.Helper()
	dir = t.TempDir()
	argsFile = filepath.Join(dir, "args")
	script := "#!/bin/sh\ncat > /dev/null\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\n" +
		`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, argsFile
}

// plugEnv is the child's environment: the test's, without anything that
// points at a plugin or a Claude Code configuration, with HOME set to home,
// the fake claude first on PATH, and extra added.
func plugEnv(home, fake string, extra ...string) []string {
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

func plugRun(t *testing.T, bin string, env []string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = env
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return o.String(), e.String(), err
}

// plugPlugin makes dir a plugin directory: it holds .claude-plugin/plugin.json.
func plugPlugin(t *testing.T, dir string) string {
	t.Helper()
	plugWrite(t, filepath.Join(dir, ".claude-plugin", "plugin.json"), `{"name": "software-factory", "version": "0.1.0"}`)
	return dir
}

type plugRecord struct {
	Scope       string `json:"scope"`
	InstallPath string `json:"installPath"`
	Version     string `json:"version"`
}

// plugInstall writes root/installed_plugins.json in the format Claude Code
// writes (version 2).
func plugInstall(t *testing.T, root string, plugins map[string][]plugRecord) {
	t.Helper()
	b, err := json.Marshal(map[string]any{"version": 2, "plugins": plugins})
	if err != nil {
		t.Fatal(err)
	}
	plugWrite(t, filepath.Join(root, "installed_plugins.json"), string(b))
}

// plugArgs returns the fake's recorded arguments, or nil when it never ran.
func plugArgs(t *testing.T, argsFile string) []string {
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

// plugPassed is the --plugin-dir the fake was given, or "" when none.
func plugPassed(t *testing.T, argsFile string) string {
	t.Helper()
	args := plugArgs(t, argsFile)
	if args == nil {
		t.Fatal("claude never ran")
	}
	if i := slices.Index(args, "--plugin-dir"); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func TestPluginDir(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)

	// step must fail before any worktree or session, naming the variable.
	refused := func(t *testing.T, env []string, argsFile, repo string) string {
		t.Helper()
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "step", "T-1")
		if err == nil {
			t.Fatalf("step succeeded with no plugin; stderr:\n%s", stderr)
		}
		if !strings.Contains(stderr, "FACTORY_PLUGIN_DIR") {
			t.Errorf("stderr does not name FACTORY_PLUGIN_DIR:\n%s", stderr)
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("claude ran with %q", args)
		}
		if _, err := os.Stat(repo + "-worktrees"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a worktree directory was made: %v", err)
		}
		return stderr
	}

	t.Run("T-005 AC-2: an installed binary passes the installed plugin, or fails before any session naming FACTORY_PLUGIN_DIR", func(t *testing.T) {
		t.Run("found in Claude Code's install record", func(t *testing.T) {
			home, repo := t.TempDir(), plugRepo(t)
			fake, argsFile := plugFake(t)
			installed := plugPlugin(t, filepath.Join(home, ".claude/plugins/cache/software-factory/software-factory/0.1.0"))
			plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
				"other@software-factory":            {{Scope: "user", InstallPath: plugPlugin(t, t.TempDir()), Version: "1"}},
				"software-factory@software-factory": {{Scope: "user", InstallPath: installed, Version: "0.1.0"}},
			})
			_, stderr, err := plugRun(t, bin, plugEnv(home, fake), "--repo", repo, "--offline", "step", "T-1")
			if err != nil {
				t.Fatalf("step: %v\n%s", err, stderr)
			}
			if got := plugPassed(t, argsFile); got != installed {
				t.Errorf("--plugin-dir %q, want the installed copy %q", got, installed)
			}
		})
		t.Run("not found", func(t *testing.T) {
			fake, argsFile := plugFake(t)
			refused(t, plugEnv(t.TempDir(), fake), argsFile, plugRepo(t))
		})
	})

	t.Run("CLAUDE_CODE_PLUGIN_CACHE_DIR wins over HOME", func(t *testing.T) {
		home, cache, repo := t.TempDir(), t.TempDir(), plugRepo(t)
		fake, argsFile := plugFake(t)
		plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: plugPlugin(t, t.TempDir())}},
		})
		want := plugPlugin(t, t.TempDir())
		plugInstall(t, cache, map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: want}},
		})
		_, stderr, err := plugRun(t, bin, plugEnv(home, fake, "CLAUDE_CODE_PLUGIN_CACHE_DIR="+cache), "--repo", repo, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := plugPassed(t, argsFile); got != want {
			t.Errorf("--plugin-dir %q, want %q", got, want)
		}
	})

	t.Run("CLAUDE_CONFIG_DIR moves the plugins root to its plugins directory", func(t *testing.T) {
		home, config, repo := t.TempDir(), t.TempDir(), plugRepo(t)
		fake, argsFile := plugFake(t)
		want := plugPlugin(t, t.TempDir())
		plugInstall(t, filepath.Join(config, "plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: want}},
		})
		_, stderr, err := plugRun(t, bin, plugEnv(home, fake, "CLAUDE_CONFIG_DIR="+config), "--repo", repo, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := plugPassed(t, argsFile); got != want {
			t.Errorf("--plugin-dir %q, want %q", got, want)
		}
	})

	t.Run("FACTORY_PLUGIN_DIR without plugin.json fails and names the variable", func(t *testing.T) {
		home := t.TempDir()
		fake, argsFile := plugFake(t)
		plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: plugPlugin(t, t.TempDir())}},
		})
		empty := t.TempDir()
		stderr := refused(t, plugEnv(home, fake, "FACTORY_PLUGIN_DIR="+empty), argsFile, plugRepo(t))
		if !strings.Contains(stderr, empty) {
			t.Errorf("stderr does not name the path %s:\n%s", empty, stderr)
		}
	})

	t.Run("FACTORY_PLUGIN_DIR wins over an installed plugin", func(t *testing.T) {
		home, repo := t.TempDir(), plugRepo(t)
		fake, argsFile := plugFake(t)
		plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: plugPlugin(t, t.TempDir())}},
		})
		want := plugPlugin(t, t.TempDir())
		_, stderr, err := plugRun(t, bin, plugEnv(home, fake, "FACTORY_PLUGIN_DIR="+want), "--repo", repo, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := plugPassed(t, argsFile); got != want {
			t.Errorf("--plugin-dir %q, want %q", got, want)
		}
	})

	t.Run("a binary in a checkout's bin passes the checkout over an installed plugin", func(t *testing.T) {
		home, repo := t.TempDir(), plugRepo(t)
		fake, argsFile := plugFake(t)
		plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: plugPlugin(t, t.TempDir())}},
		})
		checkout := plugPlugin(t, t.TempDir())
		b, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		copied := filepath.Join(checkout, "bin", "factory")
		if err := os.MkdirAll(filepath.Dir(copied), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(copied, b, 0o755); err != nil {
			t.Fatal(err)
		}
		want, err := filepath.EvalSymlinks(checkout) // the binary resolves its own path
		if err != nil {
			t.Fatal(err)
		}
		_, stderr, err := plugRun(t, copied, plugEnv(home, fake), "--repo", repo, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := plugPassed(t, argsFile); got != want {
			t.Errorf("--plugin-dir %q, want the checkout %q", got, want)
		}
	})

	t.Run("an install record whose path is gone is skipped for the next one", func(t *testing.T) {
		home, repo := t.TempDir(), plugRepo(t)
		fake, argsFile := plugFake(t)
		want := plugPlugin(t, t.TempDir())
		plugInstall(t, filepath.Join(home, ".claude/plugins"), map[string][]plugRecord{
			"software-factory@software-factory": {{Scope: "user", InstallPath: filepath.Join(home, "gone")}},
			"software-factory@a-fork":           {{Scope: "project", InstallPath: want}},
		})
		_, stderr, err := plugRun(t, bin, plugEnv(home, fake), "--repo", repo, "--offline", "step", "T-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := plugPassed(t, argsFile); got != want {
			t.Errorf("--plugin-dir %q, want %q", got, want)
		}
	})

	t.Run("an unreadable install record is not found, not a crash", func(t *testing.T) {
		home := t.TempDir()
		fake, argsFile := plugFake(t)
		plugWrite(t, filepath.Join(home, ".claude/plugins/installed_plugins.json"), "{not json")
		refused(t, plugEnv(home, fake), argsFile, plugRepo(t))
	})

	t.Run("run with no plugin fails before any session", func(t *testing.T) {
		fake, argsFile := plugFake(t)
		repo := plugRepo(t)
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake), "--repo", repo, "--offline", "run", "--max", "1")
		if err == nil || !strings.Contains(stderr, "FACTORY_PLUGIN_DIR") {
			t.Fatalf("run: err %v, stderr:\n%s", err, stderr)
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("claude ran with %q", args)
		}
	})

	t.Run("inception with no plugin fails before any session", func(t *testing.T) {
		fake, argsFile := plugFake(t)
		repo := plugRepo(t)
		brief := filepath.Join(t.TempDir(), "brief.md")
		plugWrite(t, brief, "# A product\n")
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake), "--repo", repo, "inception", brief)
		if err == nil || !strings.Contains(stderr, "FACTORY_PLUGIN_DIR") {
			t.Fatalf("inception: err %v, stderr:\n%s", err, stderr)
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("claude ran with %q", args)
		}
	})

	t.Run("file with no plugin fails before any session", func(t *testing.T) {
		fake, argsFile := plugFake(t)
		repo := plugRepo(t)
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake), "--repo", repo, "--offline", "file", "an idea")
		if err == nil || !strings.Contains(stderr, "FACTORY_PLUGIN_DIR") {
			t.Fatalf("file: err %v, stderr:\n%s", err, stderr)
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("claude ran with %q", args)
		}
	})

	t.Run("the read-only commands never look for the plugin", func(t *testing.T) {
		fake, argsFile := plugFake(t)
		repo := plugRepo(t)
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+t.TempDir()) // set, and wrong
		for _, args := range [][]string{{"status", "--all"}, {"state", "T-1"}, {"next"}, {"brief", "T-1"}} {
			stdout, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline"}, args...)...)
			if err != nil {
				t.Errorf("%v: %v\n%s", args, err, stderr)
			}
			if !strings.Contains(stdout, "T-1") {
				t.Errorf("%v printed no T-1:\n%s", args, stdout)
			}
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("claude ran with %q", args)
		}
	})
}
