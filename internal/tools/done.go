package tools

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// done is the built-in done <ID> (D-018 §6): status: done in the item on
// its branch, committed as docs(<ID>): done in the item's own worktree. It
// never pushes; the ship step does after the gate.
type done struct{}

func (done) Name() string   { return "done" }
func (done) Source() Source { return BuiltIn }

func (done) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "commits status: done in the item on its branch, in its worktree, and pushes nothing"}
}

// Run commits status: done only in itemWorktree's worktree, and only when
// the item's file there has no uncommitted change. An item already done is
// reported and nothing is committed.
func (done) Run(env Env) error {
	id := env.Vars.ID
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	// The worktree's own file of the item, <ID>.md or <ID>-<slug>.md
	// (T-141, D-208): none or two is an error, and nothing is committed.
	dir := env.Engine.Adapter.ItemsDir
	fs, err := items.FileIn(filepath.Join(wt, filepath.FromSlash(dir)), id)
	if err != nil {
		return err
	}
	if len(fs) != 1 {
		if len(fs) == 0 {
			return fmt.Errorf("no file for %s in %s", id, filepath.Join(wt, filepath.FromSlash(dir)))
		}
		return items.Duplicate(id, fs)
	}
	rel := path.Join(dir, filepath.Base(fs[0]))
	if err := clean(wt, rel); err != nil {
		return err
	}
	changed, err := setStatus(filepath.Join(wt, filepath.FromSlash(rel)), "done")
	if err != nil {
		return err
	}
	if !changed {
		_, err := fmt.Fprintf(env.Stdout, "%s is already done on %s; nothing committed\n", id, env.Vars.Branch)
		return err
	}
	if _, err := git(wt, "commit", "--quiet", "-m", "docs("+id+"): done", "--", rel); err != nil {
		return err
	}
	_, err = fmt.Fprintf(env.Stdout, "done: %s on %s, committed in %s; not pushed\n", id, env.Vars.Branch, wt)
	return err
}

// itemWorktree is the item's own worktree when a tool that commits may
// write there: a branch claims the item, its worktree exists at
// WorktreePath, git has it registered for this repository, and it is on
// that branch. Anything else is an error, and nothing has changed.
func itemWorktree(env Env) (string, error) {
	id, branch := env.Vars.ID, env.Vars.Branch
	if branch == "" {
		return "", fmt.Errorf("no branch claims %s; run factory claim %s first", id, id)
	}
	wt := env.Engine.Adapter.WorktreePath(env.Root, id)
	if !isDir(wt) {
		return "", fmt.Errorf("%s has no worktree at %s; it commits only in the item's own worktree", id, wt)
	}
	if env.wts != nil {
		// The run's one worktree list: its registration and its branch.
		w, ok := registeredIn(env.wts, env.Root, wt)
		if !ok {
			return "", fmt.Errorf("%s is not a worktree of %s; it commits only in the item's own worktree", wt, env.Root)
		}
		on, isBranch := strings.CutPrefix(w.Branch, "refs/heads/")
		if !isBranch {
			return "", fmt.Errorf("the worktree %s is not on a branch, and %s is on %s", wt, id, branch)
		}
		if on != branch {
			return "", fmt.Errorf("the worktree %s is on %s, and %s is on %s", wt, on, id, branch)
		}
		return wt, nil
	}
	if ok, err := registered(env.Root, wt); err != nil {
		return "", err
	} else if !ok {
		return "", fmt.Errorf("%s is not a worktree of %s; it commits only in the item's own worktree", wt, env.Root)
	}
	out, err := git(wt, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("the worktree %s is not on a branch, and %s is on %s", wt, id, branch)
	}
	if on := strings.TrimSpace(string(out)); on != branch {
		return "", fmt.Errorf("the worktree %s is on %s, and %s is on %s", wt, on, id, branch)
	}
	return wt, nil
}
