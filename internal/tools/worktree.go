package tools

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// Worktree is item id's own worktree, at a.WorktreePath(root, id), with
// root the main worktree. It is reused as it is when it exists. Otherwise
// it is added from root:
//   - detached at the base when branch is "" (no branch claims the item;
//     the session claims it there);
//   - on branch when it exists locally;
//   - tracking <remote>/<branch> when only the base's remote has it;
//   - on a new branch from the base, with no upstream, when neither has it
//     (claim pushes it with -u).
//
// The runner and claim both make the item's worktree here, so there is one
// way to do it. Nothing else in root changes.
func Worktree(root string, a *adapter.Adapter, id, branch string) (string, error) {
	if !IDRe.MatchString(id) {
		return "", fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
	}
	if branch != "" && !safe.MatchString(branch) {
		return "", fmt.Errorf("branch %q is not a name claim or the runner will hand to git", branch)
	}
	path := a.WorktreePath(root, id)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	args := []string{"worktree", "add", "--detach", path, a.Base}
	if branch != "" {
		remote := remoteOf(a.Base)
		switch {
		case hasRef(root, "refs/heads/"+branch):
			args = []string{"worktree", "add", path, branch}
		case remote != "" && hasRef(root, "refs/remotes/"+remote+"/"+branch):
			args = []string{"worktree", "add", "--track", "-b", branch, path, "refs/remotes/" + remote + "/" + branch}
		default:
			args = []string{"worktree", "add", "--no-track", "-b", branch, path, a.Base}
		}
	}
	if _, err := git(root, args...); err != nil {
		return "", err
	}
	return path, nil
}

// hasRef reports whether the full ref exists in dir's repository.
func hasRef(dir, ref string) bool {
	_, err := git(dir, "show-ref", "--verify", "--quiet", ref)
	return err == nil
}
