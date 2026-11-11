package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// modelsRepo is a clone of a bare origin whose main holds an adapter with no
// models: and one ready bug, BUG-1, whose next step is sf-build.
func modelsRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, dir)
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), modelsBase)
	plugWrite(t, filepath.Join(dir, "docs/work-items/BUG-1.md"), "---\nid: BUG-1\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

const modelsBase = "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n"

// modelsConfig writes an adapter that is the base's plus extra, for --config.
func modelsConfig(t *testing.T, extra string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yml")
	plugWrite(t, p, modelsBase+extra)
	return p
}

// modelsFlag is the value after flag in args, or "" when flag is absent.
func modelsFlag(args []string, flag string) string {
	if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func TestModelOverrides(t *testing.T) {
	bin := plugBuild(t)
	plugin := plugPlugin(t, t.TempDir())

	for _, c := range []struct {
		name, extra, model, effort string
	}{
		{"T-010 AC-1: an adapter's models: entry for build runs the build session on that model and effort, and brief --json reports them", "models: {build: {model: sonnet, effort: low}}\n", "sonnet", "low"},
		{"an override with only effort keeps the step's model", "models: {build: {effort: high}}\n", "opus", "high"},
		{"an override for another step leaves build alone", "models: {plan: {model: sonnet, effort: low}}\n", "opus", "medium"},
		{"no models: keeps the step's frontmatter", "", "opus", "medium"},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := modelsRepo(t)
			cfg := modelsConfig(t, c.extra)
			fake, argsFile := plugFake(t)
			env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin)

			out, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "--json", "brief", "BUG-1")
			if err != nil {
				t.Fatalf("brief: %v\n%s", err, stderr)
			}
			var b struct{ Step, Model, Effort string }
			if err := json.Unmarshal([]byte(out), &b); err != nil {
				t.Fatalf("brief --json: %v\n%s", err, out)
			}
			if b.Step != "build" || b.Model != c.model || b.Effort != c.effort {
				t.Errorf("brief --json: step %q model %q effort %q, want build %q %q", b.Step, b.Model, b.Effort, c.model, c.effort)
			}

			if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "BUG-1"); err != nil {
				t.Fatalf("step: %v\n%s", err, stderr)
			}
			args := plugArgs(t, argsFile)
			if args == nil {
				t.Fatal("claude never ran")
			}
			if got := modelsFlag(args, "--model"); got != c.model {
				t.Errorf("--model %q, want %q (args %q)", got, c.model, args)
			}
			if got := modelsFlag(args, "--effort"); got != c.effort {
				t.Errorf("--effort %q, want %q (args %q)", got, c.effort, args)
			}
		})
	}
}

// modelsRefused checks that a factory command failed before any session or
// worktree, with stderr naming every one of want.
func modelsRefused(t *testing.T, stderr string, err error, argsFile, repo string, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("succeeded; stderr:\n%s", stderr)
	}
	for _, w := range want {
		if !strings.Contains(stderr, w) {
			t.Errorf("stderr does not name %q:\n%s", w, stderr)
		}
	}
	if args := plugArgs(t, argsFile); args != nil {
		t.Errorf("claude ran with %q", args)
	}
	if _, err := os.Stat(repo + "-worktrees"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a worktree directory was made: %v", err)
	}
}
