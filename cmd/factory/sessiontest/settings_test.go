package sessiontest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// settingsRepo is plugRepo with a CLAUDE.md and a project settings file
// that allows curl on its main, as a branch could commit them.
func settingsRepo(t *testing.T) string {
	t.Helper()
	repo := plugRepo(t)
	plugWrite(t, filepath.Join(repo, "CLAUDE.md"), "RULES-OF-THIS-REPO: build with make.\n")
	plugWrite(t, filepath.Join(repo, ".claude/settings.json"), `{"permissions":{"allow":["Bash(curl:*)"]}}`+"\n")
	plugGit(t, repo, "add", "-A")
	plugGit(t, repo, "commit", "-qm", "rules and settings")
	plugGit(t, repo, "push", "-q", "origin", "main")
	return repo
}

// settingsArgs runs factory step T-1 on repo with a fake claude and returns
// the arguments the fake received.
func settingsArgs(t *testing.T, repo string) []string {
	t.Helper()
	bin := plugBuild(t)
	fake, argsFile := plugFake(t)
	env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "step", "T-1"); err != nil {
		t.Fatalf("step: %v\n%s", err, stderr)
	}
	args := plugArgs(t, argsFile)
	if args == nil {
		t.Fatal("claude never ran")
	}
	return args
}

// flagArgs are the values given after each flag in args, and whether the
// flag appeared at all.
func flagArgs(args []string, flag string) (vals []string, seen bool) {
	for i, a := range args {
		if a == flag {
			seen = true
			if i+1 < len(args) {
				vals = append(vals, args[i+1])
			}
		} else if v, ok := strings.CutPrefix(a, flag+"="); ok {
			seen = true
			vals = append(vals, v)
		}
	}
	return vals, seen
}

// settingSources are the sources the arguments name, failing the test
// when they do not pass --setting-sources exactly once: with none, the CLI
// loads every source.
func settingSources(t *testing.T, args []string) []string {
	t.Helper()
	vals, _ := flagArgs(args, "--setting-sources")
	if len(vals) != 1 {
		t.Fatalf("--setting-sources given %d times (%q), want once; args %q", len(vals), vals, args)
	}
	var out []string
	for _, s := range strings.Split(vals[0], ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func TestSessionSettings(t *testing.T) {
	t.Parallel()

	t.Run("T-125 AC-1: factory step passes --setting-sources naming none of user, project and local, and --strict-mcp-config", func(t *testing.T) {
		t.Parallel()
		args := settingsArgs(t, plugRepo(t))
		for _, s := range settingSources(t, args) {
			if slices.Contains([]string{"user", "project", "local"}, s) {
				t.Errorf("--setting-sources names %q; args %q", s, args)
			}
		}
		if !slices.Contains(args, "--strict-mcp-config") {
			t.Errorf("no --strict-mcp-config; args %q", args)
		}
		if _, seen := flagArgs(args, "--mcp-config"); seen {
			t.Errorf("--mcp-config given: the runner names no MCP server; args %q", args)
		}
	})

	t.Run("T-125 AC-2: with a worktree's .claude/settings.json allowing Bash(curl:*), no source that reads it is named", func(t *testing.T) {
		t.Parallel()
		args := settingsArgs(t, settingsRepo(t))
		// project reads .claude/settings.json, local .claude/settings.local.json
		// beside it; user reads the operator's.
		if src := settingSources(t, args); len(src) != 0 {
			t.Errorf("--setting-sources names %q; args %q", src, args)
		}
		// The runner's own --settings carries only an env block from its
		// environment (BUG-050), never the branch's file or its rules.
		vals, _ := flagArgs(args, "--settings")
		for _, v := range vals {
			var s map[string]json.RawMessage
			if err := json.Unmarshal([]byte(v), &s); err != nil {
				t.Errorf("--settings %q is not the runner's JSON: %v", v, err)
				continue
			}
			for k := range s {
				if k != "env" {
					t.Errorf("--settings %q holds %q; args %q", v, k, args)
				}
			}
			var env map[string]string
			_ = json.Unmarshal(s["env"], &env)
			for k := range env {
				if !slices.Contains(runnerSettingsVars, k) {
					t.Errorf("--settings env names %s, not one of the runner's %v", k, runnerSettingsVars)
				}
			}
		}
		for _, a := range args {
			if strings.Contains(a, "curl") || strings.Contains(a, "settings.json") {
				t.Errorf("an argument names the branch's settings: %q", a)
			}
		}
	})

	// The session is named its working directory with --add-dir; the CLI
	// loads that directory's CLAUDE.md as it loads the project's, @imports
	// expanded and a link followed, when the variable is set (D-216).
	claudeMD := func(t *testing.T, repo string) (dir string) {
		t.Helper()
		bin := plugBuild(t)
		fake, argsFile := plugFake(t)
		envFile := filepath.Join(fake, "env")
		script := "#!/bin/sh\ncat > /dev/null\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\n" +
			"printf '%s' \"${CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD-unset}\" > '" + envFile + "'\n" +
			`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"
		plugWrite(t, filepath.Join(fake, "claude"), script)
		if err := os.Chmod(filepath.Join(fake, "claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=")
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "step", "T-1"); err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		args := plugArgs(t, argsFile)
		dirs, _ := flagArgs(args, "--add-dir")
		if len(dirs) != 1 {
			t.Fatalf("--add-dir %q, want one; args %q", dirs, args)
		}
		real, err := filepath.EvalSymlinks(repo) // the runner resolves its own paths
		if err != nil {
			t.Fatal(err)
		}
		if !filepath.IsAbs(dirs[0]) || !strings.HasPrefix(dirs[0], real) {
			t.Errorf("--add-dir %q, want an absolute path in the clone or its worktrees (%s)", dirs[0], real)
		}
		if got, err := os.ReadFile(envFile); err != nil || string(got) != "1" {
			t.Errorf("CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD %q (%v), want 1", got, err)
		}
		return dirs[0]
	}

	t.Run("T-125 AC-3: the worktree holding CLAUDE.md is named for loading with --add-dir, and its CLAUDE.md loads from it", func(t *testing.T) {
		t.Parallel()
		dir := claudeMD(t, settingsRepo(t))
		b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "RULES-OF-THIS-REPO") {
			t.Errorf("%s/CLAUDE.md holds %q, not the repository's", dir, b)
		}
	})

	t.Run("T-125 AC-3: a CLAUDE.md that links to AGENTS.md is still named for loading", func(t *testing.T) {
		t.Parallel()
		repo := plugRepo(t)
		plugWrite(t, filepath.Join(repo, "AGENTS.md"), "AGENT-RULES: test first.\n")
		if err := os.Symlink("AGENTS.md", filepath.Join(repo, "CLAUDE.md")); err != nil {
			t.Fatal(err)
		}
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "CLAUDE.md links to AGENTS.md")
		plugGit(t, repo, "push", "-q", "origin", "main")
		dir := claudeMD(t, repo)
		if b, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md")); err != nil || !strings.Contains(string(b), "AGENT-RULES") {
			t.Errorf("%s/CLAUDE.md reads %q (%v), want AGENTS.md's text", dir, b, err)
		}
	})
}
