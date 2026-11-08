package adapter

import "testing"

func TestWorktreePath(t *testing.T) {
	a := &Adapter{}
	if got := a.WorktreePath("/r/repo", "T-7"); got != "/r/repo-worktrees/T-7" {
		t.Errorf("default worktree path %q", got)
	}
	a.Session.Worktrees = "wt"
	if got := a.WorktreePath("/r/repo", "T-7"); got != "/r/repo/wt/T-7" {
		t.Errorf("relative session.worktrees gives %q", got)
	}
	a.Session.Worktrees = "/abs"
	if got := a.WorktreePath("/r/repo", "T-7"); got != "/abs/T-7" {
		t.Errorf("absolute session.worktrees gives %q", got)
	}
}
