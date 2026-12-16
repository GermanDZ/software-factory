package factorytest

import (
	"path/filepath"
	"testing"
)

// GroupShipRepo is a clone whose origin's main sets item_base (field
// group, ref origin/integration/{value}) and holds T-1 in group
// billing-export, claimed by Factory claim, which made the group's branch
// from main; T-1's worktree holds a test naming AC-1, committed, and a
// passing tests verdict (T-140).
func GroupShipRepo(t *testing.T) (w, wt, branch string) {
	t.Helper()
	it := "---\nid: T-1\ntitle: \"Ship it\"\nstatus: pending\nkind: feature\npriority: high\ngroup: billing-export\nacceptance: [\"AC-1 x\"]\n---\n\n# T-1\n"
	w, _ = ClaimRepo(t, "commands:\n  gate: \"true\"\n  test: sh {paths}\nitem_base:\n  field: group\n  ref: \"origin/integration/{value}\"\n  pattern: '^[a-z0-9-]+$'\n", map[string]string{"T-1": it})
	if out, errs, err := ToolsRun(Bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	ToolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: x\nexit 0\n", 0o644)
	ToolsGit(t, wt, "add", "-A")
	ToolsGit(t, wt, "commit", "-qm", "work")
	ShipVerdict(t, wt, "pass")
	return w, wt, branch
}

// GroupCommit commits file on ref's tip in clone w, detached, and pushes
// it to origin's branch, then puts w back on main.
func GroupCommit(t *testing.T, w, branch, file string) string {
	t.Helper()
	ToolsGit(t, w, "fetch", "-q", "origin")
	ToolsGit(t, w, "switch", "-q", "--detach", "origin/"+branch)
	ToolsWrite(t, w, file, file+"\n", 0o644)
	ToolsGit(t, w, "add", "-A")
	ToolsGit(t, w, "commit", "-qm", "on "+branch)
	sha := ClaimGit(w, "rev-parse", "HEAD")
	ToolsGit(t, w, "push", "-q", "origin", "HEAD:refs/heads/"+branch)
	ToolsGit(t, w, "switch", "-q", "main")
	ToolsGit(t, w, "fetch", "-q", "origin")
	return sha
}
