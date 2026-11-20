package factorytest

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// NewRepo is a clone of a bare origin whose main holds the adapter (with
// decisions as given), T-1 and, when template is not "", the items
// directory's _TEMPLATE.md.
func NewRepo(t *testing.T, decisions, template string) string {
	t.Helper()
	root := t.TempDir()
	_, dir := gitfixture.Copy(t, root, "main", "o.git", "w")
	ToolsWrite(t, dir, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: "+decisions+"\ntest_globs: [\"*_test.go\"]\n", 0o644)
	ToolsWrite(t, dir, "docs/work-items/T-1.md", "---\nid: T-1\ntitle: The first thing\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n", 0o644)
	if template != "" {
		ToolsWrite(t, dir, "docs/work-items/_TEMPLATE.md", template, 0o644)
	}
	ToolsGit(t, dir, "add", "-A")
	ToolsGit(t, dir, "commit", "-qm", "init")
	ToolsGit(t, dir, "push", "-q", "origin", "main")
	return dir
}
