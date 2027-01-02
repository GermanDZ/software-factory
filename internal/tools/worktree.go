package tools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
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

// WorktreeNote says, for the reader of the brief for step of the item s is
// the state of, that the checkout dir is in is not on the item's branch, and
// how to get to its worktree: the path of the one this clone has, the
// command that makes it where claim would, or factory claim when no branch
// claims the item (BUG-059, D-293). It is "" on the item's branch, for a
// decision, for a step that does not work in the item's worktree (a
// discussion's reply has one of its own, a merge has none), and when git
// lists no worktree. It reads git and changes nothing.
func WorktreeNote(e *state.Engine, dir string, s state.State, step string) string {
	id := s.ID
	if e.IsDecision(id) || step == "discuss" || step == "merge" {
		return ""
	}
	dir, err := filepath.Abs(dir) // "." as the command gives it; git lists absolute paths
	if err != nil {
		return ""
	}
	list, err := listWorktrees(dir)
	if err != nil || len(list) == 0 {
		return ""
	}
	if f, err := e.For(id); err == nil {
		e = f // the item's own base, as the brief reads it (T-140)
	}
	_, branch := e.Ref(id)
	here := hereIn(list, dir)
	gone := "" // a worktree of the item git still lists, its directory not there
	locked := false
	at := ""
	path := e.Adapter.WorktreePath(list[0].Path, id)
	for _, w := range list {
		on := branch != "" && w.Branch == "refs/heads/"+branch
		switch {
		case on && w.Path == here:
			return ""
		case !isDir(w.Path):
			if on || samePath(w.Path, path) {
				gone, locked = w.Path, locked || w.Locked
			}
		case on:
			at = w.Path
		}
	}
	if here == "" {
		here = dir
	}
	note := fmt.Sprintf("worktree: this checkout (%s) is not %s's worktree: ", here, id)
	if branch == "" {
		if s.State == state.Done || s.State == state.Parked {
			return note + fmt.Sprintf("no branch claims %s, which is %s", id, s.State)
		}
		return note + fmt.Sprintf("no branch claims %s yet; factory claim %s makes its branch and its worktree", id, id)
	}
	if at != "" {
		return note + fmt.Sprintf("it is on branch %q, in %s; work there", branch, at)
	}
	note += fmt.Sprintf("branch %q claims it, and no worktree of this clone is on that branch. The session holding the claim may be working on it elsewhere: make sure it is not before you start. ", branch)
	if !safe.MatchString(branch) {
		return note + "The branch's name is not one factory will put in a command"
	}
	if _, err := os.Lstat(path); err == nil {
		return note + fmt.Sprintf("Its worktree's place, %s, is taken by something not on that branch", path)
	}
	if locked {
		return note + fmt.Sprintf("Its worktree %s is locked and its directory is not there, as on a disk not mounted", gone)
	}
	main := list[0].Path
	args := []string{"git", "-C", main, "worktree", "add"}
	if gone != "" {
		// git refuses a path or a branch it still lists, unless forced.
		args = append(args, "--force")
	}
	// The worktree is to hold what the brief was read from: origin's branch
	// (state.Engine reads no other remote's), or a local one ahead of it. A
	// local one left behind is moved up, which loses no commit.
	local, tracking := "refs/heads/"+branch, "refs/remotes/origin/"+branch
	switch {
	case !hasRef(main, local):
		args = append(args, "--track", "-b", branch, "--", path, tracking)
	case !hasRef(main, tracking) || ancestor(main, tracking, local):
		args = append(args, "--", path, branch)
	case ancestor(main, local, tracking):
		args = append(args, "--track", "-B", branch, "--", path, tracking)
	default:
		return note + fmt.Sprintf("This clone's %s has diverged from origin's: save what is on it and delete it first", branch)
	}
	for i, x := range args {
		args[i] = shellWord(x)
	}
	return note + "To make its worktree, run: " + strings.Join(args, " ")
}

// shellWord is s as one word of a shell's command line, quoted when the
// shell would read it as anything else.
func shellWord(s string) string {
	if safe.MatchString(strings.TrimLeft(s, "-")) || s == "--" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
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
