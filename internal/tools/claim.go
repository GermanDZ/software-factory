package tools

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// claim is the built-in claim <ID> (D-018 §4): the item's branch, made from
// the base, pushed with status: in-progress, in the item's worktree. The
// push is the lock: the branch's name follows from the item, so a second
// clone claiming the same item pushes the same name and is refused.
type claim struct{}

func (claim) Name() string   { return "claim" }
func (claim) Source() Source { return BuiltIn }

// branchTypes are the kinds claim knows and the type each branch takes.
var branchTypes = map[string]string{"feature": "feat", "bug": "fix", "chore": "chore"}

// nonSlug is a run of what a slug does not hold.
var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// ClaimBranch is the branch claim makes for it: <type>/<ID>-<slug>, the type
// from the kind (feature feat, bug fix, chore chore), the slug the title
// lowercased with every run of other characters one '-', at most 40
// characters, '-' trimmed from both ends; <type>/<ID> when that is empty.
func ClaimBranch(it items.Item) (string, error) {
	typ, ok := branchTypes[it.Kind]
	if !ok {
		return "", fmt.Errorf("%s is of kind %q; claim names a branch for feature (feat/), bug (fix/) and chore (chore/) only; a repository with other kinds overrides claim in its adapter's tools:", it.ID, it.Kind)
	}
	slug := nonSlug.ReplaceAllString(strings.ToLower(it.Title), "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 40 {
		slug = strings.Trim(slug[:40], "-")
	}
	if slug == "" {
		return typ + "/" + it.ID, nil
	}
	return typ + "/" + it.ID + "-" + slug, nil
}

// Run fetches the base's remote and reads the item again, so a branch
// another clone pushed a moment ago is seen. When a branch claims the item
// it says which and changes nothing, but pushes one that exists only here
// (an interrupted claim). Otherwise it makes the branch in the item's
// worktree (adding the worktree, or switching the runner's detached one
// onto it), sets status: in-progress, commits that one file as
// docs(<ID>): claim, and pushes with -u. Only fetch and worktree add run
// in the main worktree; it is never switched, reset or committed in.
func (claim) Run(env Env) error {
	id := env.Vars.ID
	a := *env.Engine.Adapter
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("base %s is not a remote-tracking branch; claim pushes to the base's remote", a.Base)
	}
	if _, err := git(env.Root, "fetch", "--quiet", remote); err != nil {
		return err
	}
	e, err := state.New(env.Root, &a, nil)
	if err != nil {
		return err
	}
	s, err := e.Of(id)
	if err != nil {
		return err
	}
	wt := a.WorktreePath(env.Root, id)

	if _, branch := e.Ref(id); branch != "" {
		if !safe.MatchString(branch) {
			return fmt.Errorf("%s is claimed by branch %q, which claim will not hand to git", id, branch)
		}
		at := "none"
		if isDir(wt) {
			at = wt
		}
		if !hasRef(env.Root, "refs/remotes/"+remote+"/"+branch) {
			if _, err := git(env.Root, "push", "--quiet", "-u", remote, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
				return fmt.Errorf("%s exists only in this clone and could not be pushed: %w", branch, err)
			}
			fmt.Fprintf(env.Stdout, "pushed %s, which this clone held and %s did not: an interrupted claim\n", branch, remote)
		}
		_, err := fmt.Fprintf(env.Stdout, "claimed: %s (%s), worktree %s\n", branch, s.State, at)
		return err
	}

	switch s.State {
	case state.Done, state.Parked:
		return fmt.Errorf("%s is %s; claim starts only an item still to do", id, s.State)
	}
	it, ok := e.Items[id]
	if !ok {
		return fmt.Errorf("no work item %s in %s", id, a.ItemsDir)
	}
	branch, err := ClaimBranch(it)
	if err != nil {
		return err
	}

	if isDir(wt) {
		if err := detachedWorktree(env.Root, wt); err != nil {
			return err
		}
		if _, err := git(wt, "switch", "--quiet", "--no-track", "-c", branch, a.Base); err != nil {
			return err
		}
	} else if wt, err = Worktree(env.Root, &a, id, branch); err != nil {
		return err
	}

	rel := path.Join(a.ItemsDir, id+".md")
	changed, err := setStatus(filepath.Join(wt, filepath.FromSlash(rel)), "in-progress")
	if err != nil {
		return err
	}
	if changed {
		if _, err := git(wt, "commit", "--quiet", "-m", "docs("+id+"): claim", "--", rel); err != nil {
			return err
		}
	}
	if _, err := git(wt, "push", "--quiet", "-u", remote, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
		return fmt.Errorf("pushing %s was refused; another clone may have claimed %s first (fetch, then run factory claim %s again to see who): %w", branch, id, id, err)
	}

	now := "unknown"
	if e2, err := state.New(env.Root, &a, nil); err == nil {
		if s2, err := e2.Of(id); err == nil {
			now = string(s2.State)
		}
	}
	_, err = fmt.Fprintf(env.Stdout, "claimed %s on %s, worktree %s; state %s\n", id, branch, wt, now)
	return err
}

// detachedWorktree checks that wt is a worktree git has registered for the
// repository at root and that its HEAD is detached, as the runner leaves
// it; claim switches only such a worktree onto the item's branch.
func detachedWorktree(root, wt string) error {
	if ok, err := registered(root, wt); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("%s exists but is not a worktree of %s; move it aside", wt, root)
	}
	if out, err := git(wt, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		return fmt.Errorf("the worktree %s is on branch %s; claim switches only a detached one", wt, strings.TrimSpace(string(out)))
	}
	return nil
}

// registered reports whether wt is a worktree git lists for the repository
// at root.
func registered(root, wt string) (bool, error) {
	list, err := worktrees(root)
	if err != nil {
		return false, err
	}
	for _, p := range list {
		if samePath(p, wt) {
			return true, nil
		}
	}
	return false, nil
}

// samePath reports whether a and b are the same directory, symlinks
// resolved (macOS's /var is /private/var).
func samePath(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}
