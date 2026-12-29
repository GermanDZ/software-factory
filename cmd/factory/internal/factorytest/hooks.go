package factorytest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// MarkedHooks are the hooks MarkHooks plants: every hook a client-side git
// command runs, those BUG-034's criteria name first.
var MarkedHooks = []string{
	"pre-commit", "prepare-commit-msg", "commit-msg", "post-commit",
	"pre-merge-commit", "post-merge", "post-checkout", "pre-push",
	"reference-transaction", "post-rewrite", "pre-rebase", "post-index-change",
	"pre-auto-gc", "push-to-checkout", "sendemail-validate", "fsmonitor-watchman",
	"applypatch-msg", "pre-applypatch", "post-applypatch",
}

// MarkHooks sets core.hooksPath in dir's repository, as a session could,
// to a new directory where each of MarkedHooks writes a file named by the
// hook into the directory it returns, and exits 0 so the command goes on.
// Every worktree of the clone shares the setting.
func MarkHooks(t *testing.T, dir string) (marks string) {
	t.Helper()
	hooks, marks := t.TempDir(), t.TempDir()
	for _, h := range MarkedHooks {
		body := "#!/bin/sh\necho \"$*\" >> '" + filepath.Join(marks, h) + "'\nexit 0\n"
		if err := testbin.WriteFile(filepath.Join(hooks, h), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ToolsGit(t, dir, "config", "core.hooksPath", hooks)
	return marks
}

// HookMarks are the hooks that ran since MarkHooks, each with the calls it
// logged, sorted; none when no hook ran.
func HookMarks(t *testing.T, marks string) []string {
	t.Helper()
	es, err := os.ReadDir(marks)
	if err != nil {
		t.Fatal(err)
	}
	var ran []string
	for _, e := range es {
		b, _ := os.ReadFile(filepath.Join(marks, e.Name()))
		ran = append(ran, e.Name()+": "+strings.TrimSpace(string(b)))
	}
	sort.Strings(ran)
	return ran
}
