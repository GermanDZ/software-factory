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
)

// modelsRepo is a clone of a bare origin whose main holds an adapter with no
// models: and one ready bug, BUG-1, whose next step is sf-build.
func modelsRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, dir)
	// The factory binary commits in this clone (claim, a walk's record):
	// it needs an identity of its own, since testgit's config refuses the
	// host's (BUG-027).
	plugGit(t, dir, "config", "user.name", "t")
	plugGit(t, dir, "config", "user.email", "t@example.com")
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), modelsBase)
	plugWrite(t, filepath.Join(dir, "docs/work-items/BUG-1.md"), "---\nid: BUG-1\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

const modelsBase = "forge: none\njudges: [questions, tests]\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n"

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
	t.Parallel()
	bin := plugBuild(t)
	plugin := plugPlugin(t, t.TempDir())

	check := func(t *testing.T, extra, model, effort string) {
		t.Helper()
		repo := modelsRepo(t)
		cfg := modelsConfig(t, extra)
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
		if b.Step != "build" || b.Model != model || b.Effort != effort {
			t.Errorf("brief --json: step %q model %q effort %q, want build %q %q", b.Step, b.Model, b.Effort, model, effort)
		}

		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "step", "BUG-1"); err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		args := plugArgs(t, argsFile)
		if args == nil {
			t.Fatal("claude never ran")
		}
		if got := modelsFlag(args, "--model"); got != model {
			t.Errorf("--model %q, want %q (args %q)", got, model, args)
		}
		if got := modelsFlag(args, "--effort"); got != effort {
			t.Errorf("--effort %q, want %q (args %q)", got, effort, args)
		}
	}

	t.Run("T-010 AC-1: an adapter's models: entry for build runs the build session on that model and effort, and brief --json reports them", func(t *testing.T) {
		check(t, "models: {build: {model: sonnet, effort: low}}\n", "sonnet", "low")
	})
	t.Run("an override with only effort keeps the step's model", func(t *testing.T) {
		check(t, "models: {build: {effort: high}}\n", "opus", "high")
	})
	t.Run("an override for another step leaves build alone", func(t *testing.T) {
		check(t, "models: {plan: {model: sonnet, effort: low}}\n", "opus", "medium")
	})
	t.Run("no models: keeps the step's frontmatter", func(t *testing.T) {
		check(t, "", "opus", "medium")
	})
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

func TestJudgesAreNeverWeaker(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	plugin := plugPlugin(t, t.TempDir())

	t.Run("T-010 AC-2: an adapter that sets a judge's model below the step it judges is refused by factory step and factory run, naming both, before any session starts", func(t *testing.T) {
		for _, cmd := range [][]string{{"step", "BUG-1"}, {"run"}} {
			t.Run(cmd[0], func(t *testing.T) {
				repo := modelsRepo(t)
				cfg := modelsConfig(t, "models: {judge-tests: {model: sonnet}}\n")
				fake, argsFile := plugFake(t)
				env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin)
				_, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--config", cfg, "--offline"}, cmd...)...)
				modelsRefused(t, stderr, err, argsFile, repo, "judge-tests", "sonnet", "build", "opus")
			})
		}
	})

	t.Run("a models: key that names no step is refused, naming the steps there are", func(t *testing.T) {
		repo := modelsRepo(t)
		cfg := modelsConfig(t, "models: {bulid: {model: haiku}}\n")
		fake, argsFile := plugFake(t)
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin), "--repo", repo, "--config", cfg, "--offline", "step", "BUG-1")
		modelsRefused(t, stderr, err, argsFile, repo, "bulid", "build", "judge-tests")
	})

	t.Run("a judge above the work it judges runs", func(t *testing.T) {
		repo := modelsRepo(t)
		cfg := modelsConfig(t, "models: {build: {model: haiku}, judge-tests: {model: sonnet}}\n")
		fake, argsFile := plugFake(t)
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin), "--repo", repo, "--config", cfg, "--offline", "step", "BUG-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if got := modelsFlag(plugArgs(t, argsFile), "--model"); got != "haiku" {
			t.Errorf("--model %q, want haiku", got)
		}
	})

	t.Run("a full model id skips the check with a note", func(t *testing.T) {
		repo := modelsRepo(t)
		cfg := modelsConfig(t, "models: {judge-tests: {model: claude-haiku-5-5}}\n")
		fake, argsFile := plugFake(t)
		_, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin), "--repo", repo, "--config", cfg, "--offline", "step", "BUG-1")
		if err != nil {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if plugArgs(t, argsFile) == nil {
			t.Error("claude never ran")
		}
		if !strings.Contains(stderr, "claude-haiku-5-5") {
			t.Errorf("stderr has no note naming the unordered model:\n%s", stderr)
		}
	})
}
