package sessiontest

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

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
		if err := testbin.WriteFile(copied, b, 0o755); err != nil {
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
