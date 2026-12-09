package statustest

import (
	"os"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// prFakeGH is a forge on which every branch's pull request is in the
// state $PR_STATE names.
const prFakeGH = `#!/bin/sh
case "$1 $2" in
"pr list") echo '[{"number":7,"state":"'"$PR_STATE"'","url":"https://forge.test/pr/7","body":"","isDraft":false}]' ;;
"repo view") echo https://forge.test/o/r ;;
*) exit 1 ;;
esac
`

// depItem is a bug item that depends on the ids given.
func depItem(id, status string, deps ...string) string {
	return "---\nid: " + id + "\ntitle: \"" + id + "\"\nstatus: " + status + "\nkind: bug\npriority: high\ndepends_on: [" + strings.Join(deps, ", ") + "]\nacceptance: [\"AC-1 x\"]\n---\n\n# " + id + "\n"
}

// depRepo is a clone whose base holds T-1 pending and T-2 depending on
// it, with T-1's pushed branch saying done, as a ship's factory done
// leaves it before its pull request merges. It returns the clone, the
// branch, and the env of a gh on which that pull request is in prState.
func depRepo(t *testing.T, prState string) (w, branch string, env []string) {
	t.Helper()
	w, _ = factorytest.ClaimRepo(t, "forge: github\njudges: [questions, tests]\n", map[string]string{
		"T-1": depItem("T-1", "pending"),
		"T-2": depItem("T-2", "pending", "T-1"),
	})
	branch = "fix/T-1-dep"
	git := func(args ...string) {
		t.Helper()
		factorytest.ToolsGit(t, w, args...)
	}
	git("switch", "-q", "-c", branch)
	toolsWrite(t, w, "docs/work-items/T-1.md", depItem("T-1", "done"), 0o644)
	toolsWrite(t, w, "a/one_test.go", "package a\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "fix(T-1): done")
	git("push", "-q", "-u", "origin", branch)
	git("switch", "-q", "main")
	fake := factorytest.ToolsPathDir(t, map[string]string{"gh": prFakeGH})
	return w, branch, []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "PR_STATE=" + prState}
}

// depNote is the note an item carries while a dependency it waits on is
// done on its branch alone.
const depNote = "T-1 is done on its branch, not yet in origin/main"

// stateLine is factory state T-2's row, run with env and the flags given.
func stateLine(t *testing.T, w string, env []string, args ...string) string {
	t.Helper()
	return rowOf(forgeRun(t, w, env, append(args, "state", "T-2")...), "T-2")
}

func TestDependencyDoneOnTheBase(t *testing.T) {
	t.Parallel()

	t.Run("BUG-032 AC-1: a dependency done only on its pushed branch, its pull request open, leaves factory state of the item blocked, waiting on it", func(t *testing.T) {
		t.Parallel()
		w, _, env := depRepo(t, "OPEN")
		for _, run := range []struct {
			env  []string
			args []string
		}{{env, nil}, {nil, []string{"--offline"}}} {
			out := stateLine(t, w, run.env, run.args...)
			if f := strings.Fields(out); len(f) < 2 || f[0] != "T-2" || f[1] != "blocked" {
				t.Errorf("factory %v state T-2: want blocked:\n%s", run.args, out)
			}
			for _, want := range []string{"waits on: T-1", depNote} {
				if !strings.Contains(out, want) {
					t.Errorf("factory %v state T-2 lacks %q:\n%s", run.args, want, out)
				}
			}
		}
	})

	t.Run("BUG-032 AC-1: a dependency whose pull request was closed unmerged reads done, and the item stays blocked, saying the dependency is done only on its branch", func(t *testing.T) {
		t.Parallel()
		w, _, env := depRepo(t, "CLOSED")
		if row := rowOf(forgeRun(t, w, env, "state", "T-1"), "T-1"); !strings.HasPrefix(strings.Join(strings.Fields(row), " "), "T-1 done") {
			t.Fatalf("with its pull request closed, T-1 does not read done:\n%s", row)
		}
		out := stateLine(t, w, env)
		if f := strings.Fields(out); len(f) < 2 || f[1] != "blocked" {
			t.Errorf("state T-2: want blocked:\n%s", out)
		}
		for _, want := range []string{"waits on: T-1", depNote} {
			if !strings.Contains(out, want) {
				t.Errorf("state T-2 lacks %q:\n%s", want, out)
			}
		}
	})

	t.Run("BUG-032 AC-2: once the base holds the dependency done, factory state of the item reads ready", func(t *testing.T) {
		t.Parallel()
		w, branch, env := depRepo(t, "MERGED")
		factorytest.ToolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge "+branch, branch)
		factorytest.ToolsGit(t, w, "push", "-q", "origin", "main")
		for _, run := range []struct {
			env  []string
			args []string
		}{{env, nil}, {nil, []string{"--offline"}}} {
			out := stateLine(t, w, run.env, run.args...)
			if f := strings.Fields(out); len(f) < 2 || f[0] != "T-2" || f[1] != "ready" {
				t.Errorf("factory %v state T-2: want ready:\n%s", run.args, out)
			}
			if strings.Contains(out, "waits on") || strings.Contains(out, depNote) {
				t.Errorf("factory %v state T-2 still waits:\n%s", run.args, out)
			}
		}
	})
}
