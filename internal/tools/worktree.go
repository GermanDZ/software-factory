package tools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// Worktree is item id's own worktree, at a.WorktreePath(main, id), where
// main is the main worktree of the repository root is in, so the runner
// started from a linked worktree places it where claim does (D-018 §2). It
// is reused as it is when it exists. Otherwise it is added from main:
//   - detached at the base when branch is "" (no branch claims the item;
//     the session claims it there);
//   - on branch when it exists locally;
//   - tracking <remote>/<branch> when only the base's remote has it;
//   - on a new branch from the base, with no upstream, when neither has it
//     (claim pushes it with -u).
//
// A worktree it makes is filled by the adapter's commands.worktree, when
// one is named: run once in it, with the main worktree's absolute path as
// FACTORY_SOURCE (RunCommand, D-081 §1). One it reuses is never filled
// again. When the command fails, the worktree, and a branch this call made
// for it, are removed, so the next call makes and fills it again; the
// error names the command and its output's last lines (T-058).
//
// The runner and claim both make the item's worktree here, so there is one
// way to do it; env is the environment factory was given. Nothing else in
// root changes.
func Worktree(root string, a *adapter.Adapter, env []string, id, branch string) (string, error) {
	if !IDRe.MatchString(id) {
		return "", fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
	}
	if branch != "" && !safe.MatchString(branch) {
		return "", fmt.Errorf("branch %q is not a name claim or the runner will hand to git", branch)
	}
	root, err := mainWorktree(root)
	if err != nil {
		return "", err
	}
	path := a.WorktreePath(root, id)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	// "--" before the path: a worktrees setting starting with '-' is a
	// path, never an option.
	args := []string{"worktree", "add", "--detach", "--", path, a.Base}
	made := false // this call makes the branch
	if branch != "" {
		remote := remoteOf(a.Base)
		switch {
		case hasRef(root, "refs/heads/"+branch):
			args = []string{"worktree", "add", "--", path, branch}
		case remote != "" && hasRef(root, "refs/remotes/"+remote+"/"+branch):
			args = []string{"worktree", "add", "--track", "-b", branch, "--", path, "refs/remotes/" + remote + "/" + branch}
			made = true
		default:
			args = []string{"worktree", "add", "--no-track", "-b", branch, "--", path, a.Base}
			made = true
		}
	}
	if _, err := git(root, args...); err != nil {
		return "", err
	}
	if a.Commands["worktree"] == "" {
		return path, nil
	}
	source, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if err := RunCommand(env, a, "worktree", source, path); err != nil {
		return "", errors.Join(err, unmake(root, path, branch, made))
	}
	return path, nil
}

// unmake removes the worktree Worktree just made at path, and branch when
// made, so a half-filled tree never reads as one to reuse (D-110 §2). A
// worktree the command locked takes a second --force; one git still will
// not remove has its directory removed, so the next call cannot reuse it,
// and the failure is returned.
func unmake(root, path, branch string, made bool) error {
	var errs []error
	if _, err := git(root, "worktree", "remove", "--force", "--force", "--", path); err != nil {
		errs = append(errs, fmt.Errorf("removing the worktree %s: %w", path, err))
		if err := os.RemoveAll(path); err != nil {
			errs = append(errs, err)
		}
	}
	if made {
		if _, err := git(root, "branch", "--quiet", "-D", branch); err != nil {
			errs = append(errs, fmt.Errorf("deleting the branch %s: %w", branch, err))
		}
	}
	return errors.Join(errs...)
}

// hasRef reports whether the full ref exists in dir's repository.
func hasRef(dir, ref string) bool {
	_, err := git(dir, "show-ref", "--verify", "--quiet", ref)
	return err == nil
}
