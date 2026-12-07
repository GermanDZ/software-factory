package claimtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// The helpers here are prefixed nextid*, so they sit beside the other test
// files' without clashing; they reuse toolsGit, toolsWrite and toolsRun.

// nextidItem is a work item file that parses, for id.
func nextidItem(id string) string {
	return "---\nid: " + id + "\ntitle: x\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n"
}

// nextidCommit writes path in dir, commits it and, when push is set, pushes
// the current branch.
func nextidCommit(t *testing.T, dir, path, body string, push bool) {
	t.Helper()
	toolsWrite(t, dir, path, body, 0o644)
	toolsGit(t, dir, "add", "--", path)
	toolsGit(t, dir, "commit", "-qm", "add "+path)
	if push {
		toolsGit(t, dir, "push", "-q", "origin", "HEAD")
	}
}

// nextidClone clones origin into dir with a commit identity.
func nextidClone(t *testing.T, origin, dir string) {
	t.Helper()
	toolsGit(t, filepath.Dir(dir), "clone", "-q", origin, dir)
	toolsGit(t, dir, "config", "user.email", "t@example.com")
	toolsGit(t, dir, "config", "user.name", "t")
}

// nextidRun is factory --offline next-id <args> in dir: stdout, stderr, error.
func nextidRun(dir string, args ...string) (string, string, error) {
	return toolsRun(bin, dir, append([]string{"--offline", "next-id"}, args...)...)
}

func TestNextID(t *testing.T) {
	t.Parallel()
	t.Run("T-012 AC-2: next-id counts the base, every local and remote branch's files and the worktrees, and two clones asking after one pushes get different ids", func(t *testing.T) {
		root := t.TempDir()
		origin, a, b := filepath.Join(root, "o.git"), filepath.Join(root, "a"), filepath.Join(root, "b")
		toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
		nextidClone(t, origin, a)
		toolsWrite(t, a, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\n", 0o644)
		toolsGit(t, a, "add", "-A")
		nextidCommit(t, a, "docs/work-items/T-001.md", nextidItem("T-001"), true)
		// A pushed branch whose name holds no id holds T-004.
		toolsGit(t, a, "switch", "-q", "-c", "docs/misc")
		nextidCommit(t, a, "docs/work-items/T-004.md", nextidItem("T-004"), true)
		// Another pushed branch holds D-009.
		toolsGit(t, a, "switch", "-q", "-c", "docs/decide", "main")
		nextidCommit(t, a, "docs/decisions/D-009.md", "# D-009 — x\n", true)
		toolsGit(t, a, "switch", "-q", "main")
		// Only clone A knows these: a local branch, never pushed, and an
		// uncommitted file in a second worktree.
		toolsGit(t, a, "branch", "feat/T-006-x")
		wt := filepath.Join(root, "a-scratch")
		toolsGit(t, a, "worktree", "add", "-q", "--detach", wt, "main")
		toolsWrite(t, wt, "docs/work-items/T-007.md", nextidItem("T-007"), 0o644)

		for prefix, want := range map[string]string{"T": "T-008\n", "D": "D-010\n", "BUG": "BUG-001\n"} {
			out, errs, err := nextidRun(a, prefix)
			if err != nil || out != want {
				t.Errorf("clone A: factory next-id %s printed %q (%v), want %q\n%s", prefix, out, err, want, errs)
			}
		}

		// A fresh clone has none of A's local state: it sees what origin holds.
		nextidClone(t, origin, b)
		out, errs, err := nextidRun(b, "T")
		if err != nil || out != "T-005\n" {
			t.Fatalf("clone B: factory next-id T printed %q (%v), want T-005\n%s", out, err, errs)
		}
		// A takes T-008 and pushes it; B asks again and gets another id.
		out, _, _ = nextidRun(a, "T")
		took := strings.TrimSpace(out)
		toolsGit(t, a, "switch", "-q", "-c", "docs/file-"+took, "main")
		nextidCommit(t, a, "docs/work-items/"+took+".md", nextidItem(took), true)
		out, errs, err = nextidRun(b, "T")
		if err != nil || out != "T-009\n" || strings.TrimSpace(out) == took {
			t.Errorf("clone B after A pushed %s: factory next-id T printed %q (%v), want T-009\n%s", took, out, err, errs)
		}

		// A prefix that is not one, or none, prints nothing on stdout.
		for _, args := range [][]string{{"t"}, {}, {"T", "D"}, {"T-1"}} {
			out, errs, err := nextidRun(a, args...)
			if err == nil || out != "" || !strings.Contains(errs, "factory: tool next-id:") {
				t.Errorf("factory next-id %q: %v, stdout %q, stderr %q; want exit 1 and nothing on stdout", args, err, out, errs)
			}
		}
	})

	t.Run("the widest id seen sets the padding; an id is a whole branch segment or the start of a file name", func(t *testing.T) {
		root := t.TempDir()
		origin, a := filepath.Join(root, "o.git"), filepath.Join(root, "a")
		toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
		nextidClone(t, origin, a)
		toolsWrite(t, a, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions.md\n", 0o644)
		toolsWrite(t, a, "docs/decisions.md", "# Decisions\n\n## D-0041 — x\n\nSee D-0099 and T-0500.\n", 0o644)
		toolsGit(t, a, "add", "-A")
		nextidCommit(t, a, "docs/work-items/T-0012.md", nextidItem("T-0012"), true)
		// Neither of these holds T-0500 as an id: a word in another
		// segment, and a file whose name does not start with it.
		toolsGit(t, a, "branch", "feat/xT-0500")
		toolsGit(t, a, "switch", "-q", "-c", "feat/T-12x")
		nextidCommit(t, a, "docs/work-items/notes-T-0500.md", "x\n", false)
		toolsGit(t, a, "switch", "-q", "main")
		for prefix, want := range map[string]string{"T": "T-0013\n", "D": "D-0042\n", "X": "X-001\n"} {
			out, errs, err := nextidRun(a, prefix)
			if err != nil || out != want {
				t.Errorf("factory next-id %s printed %q (%v), want %q\n%s", prefix, out, err, want, errs)
			}
		}
	})

	t.Run("an override or path tool named next-id gets the prefix as its argument, after the built-in's check", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  next-id: 'printf \"%s|%s|%s\\n\" \"$0\" \"$1\" \"$FACTORY_ID\" > got.txt'\n", "feat/T-2-x")
		if out, errs, err := nextidRun(dir, "BUG"); err != nil {
			t.Fatalf("factory next-id BUG with an override: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "got.txt")); got != "next-id|BUG|\n" {
			t.Errorf("the override's $0|$1|$FACTORY_ID were %q, want next-id|BUG|", got)
		}
		for _, bad := range []string{"T;touch pwned", "$(touch pwned)"} {
			if _, errs, err := nextidRun(dir, bad); err == nil || !strings.Contains(errs, "factory: tool next-id:") {
				t.Errorf("factory next-id %q ran the override: %v %q", bad, err, errs)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
			t.Fatal("a refused prefix ran as shell: pwned exists")
		}

		plain := toolsRepo(t, "", "feat/T-2-x")
		pathDir := toolsPathDir(t, map[string]string{"factory-tool-next-id": "#!/bin/sh\nprintf '%s|' \"$@\" > argv.txt\n"})
		if out, errs, err := toolsRunPath(bin, plain, pathDir, "--offline", "next-id", "D"); err != nil {
			t.Fatalf("factory next-id D with a path tool: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(plain, "argv.txt")); got != "D|" {
			t.Errorf("the path tool's argv was %q, want D|", got)
		}
	})

	t.Run("a tool run from inside an item's worktree resolves the main worktree, not one nested under it", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  envy: 'printf \"%s\\n\" \"$FACTORY_REPO\" > env.txt'\n", "feat/T-2-x")
		wt := filepath.Join(filepath.Dir(dir), "w-worktrees", "T-2")
		toolsGit(t, dir, "worktree", "add", "-q", wt, "feat/T-2-x")
		if out, errs, err := toolsRun(bin, wt, "--offline", "envy", "T-2"); err != nil {
			t.Fatalf("factory envy T-2 from the worktree: %v\n%s%s", err, out, errs)
		}
		got, _ := filepath.EvalSymlinks(strings.TrimSpace(toolsRead(t, filepath.Join(wt, "env.txt"))))
		main, _ := filepath.EvalSymlinks(dir)
		if got != main {
			t.Errorf("FACTORY_REPO is %q, want the main worktree %q", got, main)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "w-worktrees", "T-2-worktrees")); err == nil {
			t.Error("the tool looked for the item's worktree under the worktree itself")
		}
	})
}

// nextidBase makes an origin whose main holds the given files under
// docs/work-items and docs/decisions, and a clone of it with no other branch
// or worktree; it returns the clone.
func nextidBase(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	origin, a := filepath.Join(root, "o.git"), filepath.Join(root, "a")
	toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	nextidClone(t, origin, a)
	toolsWrite(t, a, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\n", 0o644)
	for _, f := range files {
		id := strings.TrimSuffix(f, ".md")
		if strings.HasPrefix(f, "D-") {
			toolsWrite(t, a, "docs/decisions/"+f, "# "+id+" — x\n", 0o644)
		} else {
			toolsWrite(t, a, "docs/work-items/"+f, nextidItem(id), 0o644)
		}
	}
	toolsGit(t, a, "add", "-A")
	toolsGit(t, a, "commit", "-qm", "base")
	toolsGit(t, a, "push", "-q", "origin", "HEAD")
	return a
}

// nextidWant runs factory next-id prefix in a clone whose base holds files,
// and no other branch or worktree, and fails unless it prints want alone.
func nextidWant(t *testing.T, prefix, want string, files ...string) {
	t.Helper()
	t.Parallel()
	a := nextidBase(t, files...)
	out, errs, err := nextidRun(a, prefix)
	if err != nil || out != want {
		t.Errorf("factory next-id %s beside %v printed %q (%v), want %q\n%s", prefix, files, out, err, want, errs)
	}
}

func TestNextIDWidth(t *testing.T) {
	t.Parallel()
	t.Run("BUG-031 AC-1: beside unpadded T-1 to T-6 next-id T prints T-7", func(t *testing.T) {
		nextidWant(t, "T", "T-7\n", "T-1.md", "T-2.md", "T-3.md", "T-4.md", "T-5.md", "T-6.md")
	})
	t.Run("BUG-031 AC-1: beside only D-1 next-id D prints D-2", func(t *testing.T) { nextidWant(t, "D", "D-2\n", "D-1.md", "T-001.md") })
	t.Run("BUG-031 AC-2: beside T-9 and T-12 next-id T prints T-13", func(t *testing.T) { nextidWant(t, "T", "T-13\n", "T-9.md", "T-12.md") })
	t.Run("BUG-031 AC-2: beside T-99 next-id T prints T-100", func(t *testing.T) { nextidWant(t, "T", "T-100\n", "T-99.md") })
	t.Run("BUG-031 AC-2: beside T-9 next-id T prints T-10", func(t *testing.T) { nextidWant(t, "T", "T-10\n", "T-9.md") })
	t.Run("BUG-031 AC-3: beside T-001 to T-006 next-id T prints T-007", func(t *testing.T) {
		nextidWant(t, "T", "T-007\n", "T-001.md", "T-002.md", "T-003.md", "T-004.md", "T-005.md", "T-006.md")
	})
	t.Run("BUG-031 AC-3: beside T-0012 next-id T prints T-0013", func(t *testing.T) { nextidWant(t, "T", "T-0013\n", "T-0012.md") })
	t.Run("BUG-031 AC-3: a prefix with no id taken prints BUG-001", func(t *testing.T) { nextidWant(t, "BUG", "BUG-001\n", "T-1.md", "D-1.md") })
	t.Run("BUG-031 AC-3: mixed widths take the widest, T-008 beside T-1 and T-007", func(t *testing.T) { nextidWant(t, "T", "T-008\n", "T-1.md", "T-007.md") })
	t.Run("BUG-031 AC-3: a branch segment or a one-file decisions log's heading sets the width as a file does", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		origin, a := filepath.Join(root, "o.git"), filepath.Join(root, "a")
		toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
		nextidClone(t, origin, a)
		toolsWrite(t, a, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions.md\n", 0o644)
		toolsWrite(t, a, "docs/decisions.md", "# Decisions\n\n## D-1 — x\n", 0o644)
		toolsGit(t, a, "add", "-A")
		nextidCommit(t, a, "docs/work-items/T-1.md", nextidItem("T-1"), true)
		toolsGit(t, a, "branch", "feat/T-007-x")
		for prefix, want := range map[string]string{"T": "T-008\n", "D": "D-2\n"} {
			if out, errs, err := nextidRun(a, prefix); err != nil || out != want {
				t.Errorf("factory next-id %s printed %q (%v), want %q\n%s", prefix, out, err, want, errs)
			}
		}
	})
}
