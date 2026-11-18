package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
)

// The helpers here are prefixed new*, so they sit beside the other test
// files' without clashing; they reuse toolsGit, toolsWrite, toolsRead and
// toolsRun.

// newRepo is a clone of a bare origin whose main holds the adapter (with
// decisions as given), T-1 and, when template is not "", the items
// directory's _TEMPLATE.md.
func newRepo(t *testing.T, decisions, template string) string {
	t.Helper()
	root := t.TempDir()
	origin, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	toolsGit(t, root, "clone", "-q", origin, dir)
	toolsGit(t, dir, "config", "user.email", "t@example.com")
	toolsGit(t, dir, "config", "user.name", "t")
	toolsWrite(t, dir, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: "+decisions+"\ntest_globs: [\"*_test.go\"]\n", 0o644)
	toolsWrite(t, dir, "docs/work-items/T-1.md", "---\nid: T-1\ntitle: The first thing\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n", 0o644)
	if template != "" {
		toolsWrite(t, dir, "docs/work-items/_TEMPLATE.md", template, 0o644)
	}
	toolsGit(t, dir, "add", "-A")
	toolsGit(t, dir, "commit", "-qm", "init")
	toolsGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

// newRun is factory --offline new <args> in dir: stdout, stderr, error.
func newRun(dir string, args ...string) (string, string, error) {
	return toolsRun(bin, dir, append([]string{"--offline", "new"}, args...)...)
}

// newStatus is git status --porcelain in dir, untracked files listed one by one.
func newStatus(t *testing.T, dir string) string {
	t.Helper()
	out, _, err := toolsRun("git", dir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestNew(t *testing.T) {
	t.Parallel()
	t.Run("T-012 AC-3: new writes an item, a plan and a decision from their templates with the id and frontmatter filled, and refuses to overwrite", func(t *testing.T) {
		// The base's template, not the built-in one: its own section, and
		// T-000 where the id goes.
		template := "---\nid: T-000\ntitle: One line\nstatus: done\nkind: feature\npriority: medium\nacceptance:\n  - \"AC-1 x\"\n---\n\n<!-- Copy to docs/work-items/T-000.md -->\n\n# T-000: title\n\n## Fixture section\n\nSee XT-000 and T-0001.\n"
		dir := newRepo(t, "docs/decisions", template)
		head, _, _ := toolsRun("git", dir, "rev-parse", "HEAD")
		wt := filepath.Join(filepath.Dir(dir), "scratch")
		toolsGit(t, dir, "worktree", "add", "-q", "--detach", wt, "main")

		cases := []struct {
			dir  string
			args []string
			path string
		}{
			{dir, []string{"item", "T-9", "A thing: with a colon"}, "docs/work-items/T-9.md"},
			{dir, []string{"plan", "T-1"}, "docs/work-items/T-1/plan.md"},
			// Run from a second worktree, it writes there, not in the main one.
			{wt, []string{"decision", "D-3", "Tools write files"}, "docs/decisions/D-3.md"},
		}
		written := map[string]string{}
		for _, c := range cases {
			out, errs, err := newRun(c.dir, c.args...)
			p := filepath.Join(c.dir, c.path)
			// The path printed is the checkout's toplevel, symlinks resolved.
			got, _ := filepath.EvalSymlinks(strings.TrimSpace(out))
			want, _ := filepath.EvalSymlinks(p)
			if err != nil || got != want || want == "" {
				t.Fatalf("factory new %q: %v, stdout %q, want the path %s\n%s", c.args, err, out, p, errs)
			}
			written[c.path] = toolsRead(t, p)
		}
		if _, err := os.Stat(filepath.Join(dir, "docs/decisions/D-3.md")); err == nil {
			t.Error("new decision run in the scratch worktree wrote into the main worktree")
		}

		item := written["docs/work-items/T-9.md"]
		it, err := items.Parse([]byte(item))
		if err != nil {
			t.Fatalf("the new item does not parse: %v\n%s", err, item)
		}
		if it.ID != "T-9" || it.Title != "A thing: with a colon" || it.Status != "pending" || it.Kind != "feature" {
			t.Errorf("the new item's frontmatter is %+v, want id T-9, the title, status pending, the template's kind\n%s", it, item)
		}
		for _, want := range []string{"\n# T-9: A thing: with a colon\n", "## Fixture section", "docs/work-items/T-9.md", "See XT-000 and T-0001."} {
			if !strings.Contains(item, want) {
				t.Errorf("the new item lacks %q (from the base's template, the id replaced as a whole word only)\n%s", want, item)
			}
		}

		plan := written["docs/work-items/T-1/plan.md"]
		if !strings.HasPrefix(plan, "# T-1 plan: The first thing\n") {
			t.Errorf("the plan's heading is not the item's: %q", plan)
		}
		for _, sec := range []string{"Owner questions", "Answers taken", "Facts", "Stages", "Decisions to record", "Verification", "For the build session"} {
			if !strings.Contains(plan, "\n## "+sec+"\n") {
				t.Errorf("the plan lacks the section ## %s\n%s", sec, plan)
			}
		}

		dec := written["docs/decisions/D-3.md"]
		today := time.Now().Format("2006-01-02")
		for _, want := range []string{"# D-3 — Tools write files\n", "**Date**: " + today, "**status**: proposed", "**Accepted by**: nobody yet.", "**Context**:", "**Decision**:", "**Consequences**:", "**Supersedes**:"} {
			if !strings.Contains(dec, want) {
				t.Errorf("the decision lacks %q\n%s", want, dec)
			}
		}

		// It never commits: HEAD is where it was and the files are untracked.
		if got, _, _ := toolsRun("git", dir, "rev-parse", "HEAD"); got != head || head == "" {
			t.Errorf("HEAD moved from %q to %q", head, got)
		}
		if st := newStatus(t, dir); st != "?? docs/work-items/T-1/plan.md\n?? docs/work-items/T-9.md\n" {
			t.Errorf("git status after new is %q, want the two new files untracked", st)
		}

		// A second run refuses and leaves the bytes as they were.
		for _, c := range cases {
			p := filepath.Join(c.dir, c.path)
			toolsWrite(t, c.dir, c.path, written[c.path]+"edited\n", 0o644)
			out, errs, err := newRun(c.dir, c.args...)
			if err == nil || out != "" || !strings.Contains(errs, "factory: tool new:") {
				t.Errorf("factory new %q a second time: %v, stdout %q, stderr %q; want exit 1", c.args, err, out, errs)
			}
			if got := toolsRead(t, p); got != written[c.path]+"edited\n" {
				t.Errorf("factory new %q a second time changed %s:\n%s", c.args, c.path, got)
			}
		}

		// Refused before anything is written.
		before := newStatus(t, dir)
		for _, args := range [][]string{
			{"item", "T-1"},           // an item the engine knows
			{"plan", "T-99"},          // an item it does not
			{"item", "t-9"},           // not an id
			{"decision", "T-4"},       // not a decision id
			{"story", "T-4"},          // not a kind
			{"item"},                  // no id
			{"item", "T-4", "a", "b"}, // too many
			{"item", "T-4", "two\nlines"},
		} {
			out, errs, err := newRun(dir, args...)
			if err == nil || out != "" || !strings.Contains(errs, "factory: tool new:") {
				t.Errorf("factory new %q: %v, stdout %q, stderr %q; want exit 1", args, err, out, errs)
			}
		}
		if after := newStatus(t, dir); after != before {
			t.Errorf("a refused new wrote something: git status went from %q to %q", before, after)
		}
		if _, err := os.Stat(filepath.Join(dir, "docs/work-items/T-99")); err == nil {
			t.Error("new plan T-99 made the plan's directory")
		}
	})

	t.Run("without a template on the base, new item uses the built-in one; a decisions file or none refuses new decision", func(t *testing.T) {
		dir := newRepo(t, "docs/decisions.md", "")
		out, errs, err := newRun(dir, "item", "T-9")
		if err != nil {
			t.Fatalf("factory new item T-9: %v\n%s%s", err, out, errs)
		}
		item := toolsRead(t, filepath.Join(dir, "docs/work-items/T-9.md"))
		it, err := items.Parse([]byte(item))
		if err != nil || it.ID != "T-9" || it.Status != "pending" {
			t.Errorf("the built-in template gave %+v (%v)\n%s", it, err, item)
		}
		for _, want := range []string{"\n# T-9: ", "## Why", "## Scope"} {
			if !strings.Contains(item, want) {
				t.Errorf("the built-in template's item lacks %q\n%s", want, item)
			}
		}

		out, errs, err = newRun(dir, "decision", "D-3")
		if err == nil || out != "" || !strings.Contains(errs, "## D-NNN") {
			t.Errorf("factory new decision with decisions a file: %v, stdout %q, stderr %q; want exit 1 naming the heading to add", err, out, errs)
		}
		if _, err := os.Stat(filepath.Join(dir, "docs/decisions.md")); err == nil {
			t.Error("new decision wrote the decisions file")
		}

		none := newRepo(t, "\"\"", "")
		if out, errs, err := newRun(none, "decision", "D-3"); err == nil || out != "" {
			t.Errorf("factory new decision with no decisions set: %v, stdout %q, stderr %q; want exit 1", err, out, errs)
		}
	})
}
