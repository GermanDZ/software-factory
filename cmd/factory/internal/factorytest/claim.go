package factorytest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// ClaimItem is a work item file.
func ClaimItem(id, title, status, kind string) string {
	return "---\nid: " + id + "\ntitle: \"" + title + "\"\nstatus: " + status + "\nkind: " + kind + "\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# " + id + "\n"
}

// ClaimRepo is a bare origin and two clones of it, w and v. origin/main
// holds the adapter (with the tools: map given) and the items given.
func ClaimRepo(t *testing.T, toolsYAML string, its map[string]string) (w, v string) {
	t.Helper()
	files := map[string]string{}
	for id, body := range its {
		files[id+".md"] = body
	}
	return ClaimRepoFiles(t, toolsYAML, files)
}

// ClaimRepoFiles is ClaimRepo with the items' files by name under
// docs/work-items, so an item's file can be <ID>-<slug>.md (T-141).
//
// The fixture is built once per test process for each set of arguments and
// copied into each caller's directory (gitfixture.Built, T-123, D-158).
func ClaimRepoFiles(t *testing.T, toolsYAML string, files map[string]string) (w, v string) {
	t.Helper()
	root := gitfixture.Built(t, fixtureKey("ClaimRepoFiles", []string{toolsYAML}, files), func(tb testing.TB) string {
		return claimRepoFiles(tb.(*testing.T), toolsYAML, files)
	})
	return filepath.Join(root, "w"), filepath.Join(root, "v")
}

// claimRepoFiles builds ClaimRepoFiles' fixture in a directory of t's and
// returns the directory.
func claimRepoFiles(t *testing.T, toolsYAML string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "o.git")
	w, v := filepath.Join(root, "w"), filepath.Join(root, "v")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	for _, d := range []string{w} {
		ToolsGit(t, d, "config", "user.email", "t@example.com")
		ToolsGit(t, d, "config", "user.name", "t")
	}
	ToolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+toolsYAML, 0o644)
	for name, body := range files {
		ToolsWrite(t, w, "docs/work-items/"+name, body, 0o644)
	}
	ToolsGit(t, w, "add", "-A")
	ToolsGit(t, w, "commit", "-qm", "init")
	ToolsGit(t, w, "push", "-q", "origin", "main")
	gitfixture.Clone(t, origin, v)
	ToolsGit(t, v, "config", "user.email", "v@example.com")
	ToolsGit(t, v, "config", "user.name", "v")
	return root
}

// ClaimGit is git's trimmed stdout in dir, or "" when git fails.
func ClaimGit(dir string, args ...string) string {
	out, _, err := ToolsRun("git", dir, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// ClaimSame reports whether two paths are the same directory.
func ClaimSame(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ra == rb
}
