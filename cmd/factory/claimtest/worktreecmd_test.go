package claimtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// worktreeCmdYAML is an adapter's commands: block holding the given lines
// as block scalars, so a line may hold any quote.
func worktreeCmdYAML(cmds map[string]string) string {
	s := "commands:\n"
	for name, line := range cmds {
		s += "  " + name + ": |-\n    " + line + "\n"
	}
	return s
}

// setAdapter commits and pushes a new adapter on w's base.
func setAdapter(t *testing.T, w, yaml string) {
	t.Helper()
	toolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+yaml, 0o644)
	toolsGit(t, w, "commit", "-qam", "adapter")
	toolsGit(t, w, "push", "-q", "origin", "main")
}

func lineCount(t *testing.T, p string) int {
	t.Helper()
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}

func TestClaimWorktreeCommand(t *testing.T) {
	t.Parallel()
	const branch = "feat/T-1-a-feature"
	items := map[string]string{"T-1": claimItem("T-1", "A feature", "pending", "feature")}

	t.Run("T-058 AC-1: claim runs commands.worktree once in the worktree it makes, FACTORY_SOURCE the checkout, so a linked .venv resolves to the checkout's", func(t *testing.T) {
		tmp := t.TempDir()
		ran := filepath.Join(tmp, "ran")
		w, _ := claimRepo(t, worktreeCmdYAML(map[string]string{
			"worktree": `ln -s {source}/.venv .venv && printf '%s\n' "$FACTORY_SOURCE" "$(pwd -P)" >> '` + ran + `'`,
		}), items)
		toolsWrite(t, w, ".gitignore", ".venv/\n", 0o644)
		toolsGit(t, w, "add", ".gitignore")
		toolsGit(t, w, "commit", "-qm", "ignore .venv")
		toolsGit(t, w, "push", "-q", "origin", "main")
		toolsWrite(t, w, ".venv/bin/python", "#!/bin/sh\n", 0o755)

		out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1")
		if err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		wt := filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
		got, err := filepath.EvalSymlinks(filepath.Join(wt, ".venv"))
		if err != nil {
			t.Fatalf("%s/.venv does not resolve: %v\n%s%s", wt, err, out, errs)
		}
		if !claimSame(got, filepath.Join(w, ".venv")) {
			t.Errorf("%s/.venv resolves to %s, want the checkout's %s/.venv", wt, got, w)
		}
		if br := claimGit(wt, "symbolic-ref", "--short", "HEAD"); br != branch {
			t.Errorf("the worktree is on %q, want %s", br, branch)
		}
		b, err := os.ReadFile(ran)
		if err != nil {
			t.Fatalf("the command left no record: %v", err)
		}
		lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
		if len(lines) != 2 {
			t.Fatalf("the command left %d lines (record %q), want 2: one run", len(lines), b)
		}
		if !filepath.IsAbs(lines[0]) || !claimSame(lines[0], w) {
			t.Errorf("FACTORY_SOURCE was %q, want the checkout %s, absolute", lines[0], w)
		}
		if !claimSame(lines[1], wt) {
			t.Errorf("the command ran in %q, want the worktree %s", lines[1], wt)
		}
	})

	t.Run("T-058 AC-4: a failing commands.worktree fails the claim with the command and its last lines, and leaves no worktree or branch; the next claim runs it again", func(t *testing.T) {
		tmp := t.TempDir()
		w, _ := claimRepo(t, worktreeCmdYAML(map[string]string{
			"worktree": "echo first; echo last-line; exit 3",
		}), items)
		before := claimCheckout(w)
		out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1")
		if err == nil {
			t.Fatalf("factory claim exited 0 with a failing worktree command\n%s%s", out, errs)
		}
		for _, want := range []string{"commands.worktree", "echo first; echo last-line; exit 3", "exit status 3", "last-line"} {
			if !strings.Contains(errs, want) {
				t.Errorf("stderr lacks %q:\n%s", want, errs)
			}
		}
		wt := filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
		if _, err := os.Lstat(wt); err == nil {
			t.Errorf("%s is left behind", wt)
		}
		if claimRegistered(w, wt) || claimWorktrees(w) != 1 {
			t.Errorf("git still lists a worktree for T-1:\n%s", claimGit(w, "worktree", "list"))
		}
		if claimGit(w, "branch", "--list", branch) != "" {
			t.Errorf("the local branch %s is left behind", branch)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+branch) != "" {
			t.Errorf("origin holds %s after a failed claim", branch)
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("the checkout changed: %q, want %q", after, before)
		}

		count := filepath.Join(tmp, "count")
		setAdapter(t, w, worktreeCmdYAML(map[string]string{"worktree": "echo x >> '" + count + "'"}))
		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("the second claim: %v\n%s%s", err, out, errs)
		}
		if n := lineCount(t, count); n != 1 {
			t.Errorf("the second claim ran the command %d times, want 1", n)
		}
		if !claimRegistered(w, wt) || claimGit(w, "ls-remote", "origin", "refs/heads/"+branch) == "" {
			t.Errorf("the second claim left no worktree or pushed branch")
		}
	})

	t.Run("T-058 AC-5: with no commands.worktree claim makes and reuses the worktree as before and runs no command", func(t *testing.T) {
		tmp := t.TempDir()
		gate := filepath.Join(tmp, "gate")
		w, _ := claimRepo(t, worktreeCmdYAML(map[string]string{"gate": "echo x >> '" + gate + "'"}), items)
		wt := filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
		for i := 0; i < 2; i++ {
			if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
				t.Fatalf("claim %d: %v\n%s%s", i+1, err, out, errs)
			}
			if !claimRegistered(w, wt) || claimGit(wt, "symbolic-ref", "--short", "HEAD") != branch {
				t.Fatalf("after claim %d the worktree is not %s on %s", i+1, wt, branch)
			}
		}
		if _, err := os.Stat(gate); err == nil {
			t.Errorf("a command ran: %s exists", gate)
		}
		if st := claimGit(wt, "status", "--porcelain", "--untracked-files=all"); st != "" {
			t.Errorf("the worktree holds more than the branch: %q", st)
		}
	})
}
