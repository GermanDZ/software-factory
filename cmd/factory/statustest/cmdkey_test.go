package statustest

import (
	"path/filepath"
	"strings"
	"testing"
)

// cmdKeyRepo is a clone whose T-1, a feature (cliAdapter skips its plan), is
// claimed by a pushed branch with work on it, so it reads building; and an
// adapter outside it, for --config, whose commands: map is commands.
func cmdKeyRepo(t *testing.T, commands string) (dir, cfg string) {
	t.Helper()
	dir = clone(t, map[string]string{"docs/work-items/T-1.md": item("T-1", "pending")})
	sh(t, dir, "git", "switch", "-q", "-c", cliClaim)
	write(t, dir, "docs/work-items/T-1.md", item("T-1", "in-progress"))
	write(t, dir, "work.go", "package work\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "T-1 work")
	sh(t, dir, "git", "push", "-q", "-u", "origin", cliClaim)
	sh(t, dir, "git", "switch", "-q", "main")
	tmp := t.TempDir()
	write(t, tmp, "factory.yml", cliAdapter+"commands:\n"+commands)
	return dir, filepath.Join(tmp, "factory.yml")
}

// undeclared is what a brief says where a step names a command the adapter
// does not declare (T-106).
func undeclared(name string) string {
	return "the `" + name + "` command (the adapter names none: say so in your report; to declare it, add a `" +
		name + ": <command>` line under `commands:` in `.claude/factory.yml`, the key `commands." + name + "`)"
}

func TestBriefNamesTheCommandKey(t *testing.T) {
	t.Parallel()

	t.Run("T-106 AC-1: on an adapter whose commands: map has no fast, factory brief for a building item names the key commands.fast, the adapter file and the line that declares it, and still says to report that the adapter names none", func(t *testing.T) {
		t.Parallel()
		dir, cfg := cmdKeyRepo(t, "  test: go test ./...\n")
		out := cliOK(t, dir, cfg, "brief", "T-1")
		if !strings.Contains(out, "- State: building") || !strings.Contains(out, "# sf-build T-1") {
			t.Fatalf("not a build brief for a building item:\n%s", out)
		}
		want := undeclared("fast")
		if !strings.Contains(out, want) {
			t.Errorf("the brief lacks %q:\n%s", want, out)
		}
		for _, part := range []string{"`commands.fast`", "`.claude/factory.yml`", "`fast: <command>` line under `commands:`", "the adapter names none: say so in your report"} {
			if !strings.Contains(out, part) {
				t.Errorf("the brief lacks %q", part)
			}
		}

		// With fast declared, the brief names the command and no key.
		dir, cfg = cmdKeyRepo(t, "  test: go test ./...\n  fast: make quick\n")
		out = cliOK(t, dir, cfg, "brief", "T-1")
		if !strings.Contains(out, "`make quick`") || strings.Contains(out, "commands.fast") {
			t.Errorf("with fast declared, the brief does not name it alone:\n%s", out)
		}
	})

	t.Run("T-106 AC-2: every command a step names through cmd gets the same: factory brief --step judge-tests on an adapter with no smoke names the key commands.smoke and the adapter file where it says the adapter names none", func(t *testing.T) {
		t.Parallel()
		dir, cfg := cmdKeyRepo(t, "  test: go test ./...\n")
		out := cliOK(t, dir, cfg, "brief", "T-1", "--step", "judge-tests")
		if !strings.Contains(out, "# sf-judge-tests T-1") {
			t.Fatalf("not a tests judge's brief:\n%s", out)
		}
		want := "Run the smoke command, " + undeclared("smoke") + ", from the worktree"
		if !strings.Contains(out, want) {
			t.Errorf("the brief lacks %q:\n%s", want, out)
		}

		// With smoke declared, the judge is told the command, and no key.
		dir, cfg = cmdKeyRepo(t, "  test: go test ./...\n  smoke: make smoke\n")
		out = cliOK(t, dir, cfg, "brief", "T-1", "--step", "judge-tests")
		if !strings.Contains(out, "Run the smoke command, `make smoke`, from the worktree") || strings.Contains(out, "commands.smoke") {
			t.Errorf("with smoke declared, the brief does not name it alone:\n%s", out)
		}
	})
}
