package sessiontest

import (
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
		if _, seen := flagArgs(args, "--settings"); seen {
			t.Errorf("--settings given; args %q", args)
		}
		for _, a := range args {
			if strings.Contains(a, "curl") || strings.Contains(a, "settings.json") {
				t.Errorf("an argument names the branch's settings: %q", a)
			}
		}
	})

	t.Run("T-125 AC-3: the worktree's CLAUDE.md is named for loading with --append-system-prompt-file", func(t *testing.T) {
		t.Parallel()
		repo := settingsRepo(t)
		args := settingsArgs(t, repo)
		files, _ := flagArgs(args, "--append-system-prompt-file")
		if len(files) != 1 {
			t.Fatalf("--append-system-prompt-file %q, want one; args %q", files, args)
		}
		if filepath.Base(files[0]) != "CLAUDE.md" || !filepath.IsAbs(files[0]) {
			t.Errorf("--append-system-prompt-file %q, want an absolute path to a CLAUDE.md", files[0])
		}
		real, err := filepath.EvalSymlinks(repo) // the runner resolves its own paths
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(files[0], real) {
			t.Errorf("--append-system-prompt-file %q is not in the repository's clone or worktrees (%s)", files[0], repo)
		}
		b, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "RULES-OF-THIS-REPO") {
			t.Errorf("%s holds %q, not the repository's CLAUDE.md", files[0], b)
		}
	})

	t.Run("T-125 AC-3: with no CLAUDE.md in the worktree, no file is named for loading", func(t *testing.T) {
		t.Parallel()
		args := settingsArgs(t, plugRepo(t))
		if files, seen := flagArgs(args, "--append-system-prompt-file"); seen {
			t.Errorf("--append-system-prompt-file %q with no CLAUDE.md", files)
		}
	})

	t.Run("T-125 AC-3: a CLAUDE.md that is a link is not named for loading", func(t *testing.T) {
		t.Parallel()
		repo := plugRepo(t)
		secret := filepath.Join(t.TempDir(), "secret")
		plugWrite(t, secret, "OPERATOR-SECRET\n")
		if err := os.Symlink(secret, filepath.Join(repo, "CLAUDE.md")); err != nil {
			t.Fatal(err)
		}
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "a linked CLAUDE.md")
		plugGit(t, repo, "push", "-q", "origin", "main")
		args := settingsArgs(t, repo)
		if files, seen := flagArgs(args, "--append-system-prompt-file"); seen {
			t.Errorf("--append-system-prompt-file %q for a link", files)
		}
	})
}
