package adapter

import "testing"

func TestWorktreePath(t *testing.T) {
	t.Parallel()
	t.Run("T-053 AC-2: without {id}, session.worktrees is the directory the item's worktree goes in, default ../<repo>-worktrees", func(t *testing.T) {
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
	})
	t.Run("T-053 AC-1: with {id}, session.worktrees is the item's worktree itself", func(t *testing.T) {
		a := &Adapter{}
		a.Session.Worktrees = "../repo-{id}"
		if got := a.WorktreePath("/r/repo", "T-7"); got != "/r/repo-T-7" {
			t.Errorf("../repo-{id} gives %q", got)
		}
		a.Session.Worktrees = "/abs/{id}-wt"
		if got := a.WorktreePath("/r/repo", "BUG-2"); got != "/abs/BUG-2-wt" {
			t.Errorf("/abs/{id}-wt gives %q", got)
		}
	})
}
