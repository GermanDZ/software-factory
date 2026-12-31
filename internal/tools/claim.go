package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// claim is the built-in claim <ID> (D-018 §4): the item's branch, made from
// the base, pushed with status: in-progress, in the item's worktree. The
// push is the lock: the branch's name follows from the item, so a second
// clone claiming the same item pushes the same name and is refused; a push
// can fail for other reasons too (a bad push URL, a hook), which pushFailed
// tells apart by asking the origin.
type claim struct{}

func (claim) Name() string   { return "claim" }
func (claim) Source() Source { return BuiltIn }

func (claim) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "makes the item's branch and worktree from the base, marks it in progress and pushes the branch as the claim"}
}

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
		//lint:ignore ST1005 the message ends naming the adapter key tools:, as the operator reads it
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

// Run fetches the base's remote, the item's branches included whatever the
// clone's refspec (claimFetch), and reads the item again, so a branch
// another clone pushed a moment ago is seen. When a branch claims the item
// it says which and changes nothing, but pushes one that exists only here
// (an interrupted claim). Otherwise it makes the branch in the item's
// worktree (adding the worktree, or switching the runner's detached one
// onto it), sets status: in-progress, commits that one file as
// docs(<ID>): claim (an empty commit when the status already says so), and
// pushes with -u; a failed push removes the branch and worktree this run
// made, and names another clone only when the origin holds the branch. Only fetch,
// worktree add and remove, and branch -D of the branch it made run in the
// main worktree; it is never switched, reset or committed in.
func (claim) Run(env Env) error {
	id := env.Vars.ID
	a := *env.Engine.Adapter
	if a.Home != "" {
		a.Base = a.Home // the default base: the item's own is read below
	}
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("base %s is not a remote-tracking branch; claim pushes to the base's remote", a.Base)
	}
	// The item's group branch, by the field as the command read it: fetched
	// with the item's branches, so a --single-branch clone sees it (T-140).
	group, err := env.Engine.GroupRef(id)
	if err != nil {
		return fmt.Errorf("%s: %w: claim makes no branch for it", id, err)
	}
	groupBranch := strings.TrimPrefix(group, "refs/remotes/"+remote+"/")
	fetch := claimFetch(remote, id)
	if group != "" {
		fetch = append([]string{"-c", "remote." + remote + ".fetch=+refs/heads/" + groupBranch + "*:refs/remotes/" + remote + "/" + groupBranch + "*"}, fetch...)
	}
	// The group's ref is kept: every later command reads the item against
	// it, and one missing reads as no group branch (code review, T-140).
	// create_from's is dropped again, read only here.
	from := ""
	if group != "" && a.ItemBase.CreateFrom != "" {
		from = strings.TrimPrefix(adapter.Short(a.ItemBase.CreateFrom), remote+"/")
		fetch = append([]string{"-c", "remote." + remote + ".fetch=+refs/heads/" + from + ":refs/remotes/" + remote + "/" + from}, fetch...)
	}
	if _, err := git(env.Root, fetch...); err != nil {
		return err
	}
	defer dropUnmapped(env.Root, remote, id, from)
	e, err := state.New(env.Root, &a, nil)
	if err != nil {
		return err
	}
	if group, err = e.GroupRef(id); err != nil {
		return fmt.Errorf("%s: %w: claim makes no branch for it", id, err)
	}
	if group != "" && !hasRef(env.Root, group) {
		if err := makeGroup(env, &a, remote, group, id); err != nil {
			return err
		}
		if e, err = state.New(env.Root, &a, nil); err != nil {
			return err
		}
	}
	home, homeBase := e, e.Adapter.Base // a, which e.Adapter points to, is the item's below
	if e, err = e.For(id); err != nil {
		return err
	}
	a = *e.Adapter
	s, err := e.Of(id)
	if err != nil {
		return err
	}
	wt := a.WorktreePath(env.Root, id)

	if _, branch := e.Ref(id); branch != "" {
		if !safe.MatchString(branch) {
			return fmt.Errorf("%s is claimed by branch %q, which claim will not hand to git", id, branch)
		}
		local, tracking := "refs/heads/"+branch, "refs/remotes/"+remote+"/"+branch
		if hasRef(env.Root, local) && hasRef(env.Root, tracking) && !ancestor(env.Root, local, tracking) && !ancestor(env.Root, tracking, local) {
			return fmt.Errorf("%s is claimed on %s, and this clone's %s has diverged from it: another clone holds the claim. Delete the local branch (git branch -D %s) after saving anything on it, then run factory claim %s again", id, remote, branch, branch, id)
		}
		at := "none"
		if onBranch(wt, branch) {
			at = wt
		} else if isDir(wt) {
			at = "none (" + wt + " is not on it)"
		}
		if !hasRef(env.Root, tracking) {
			if _, err := git(env.Root, "push", "--quiet", "-u", remote, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
				return fmt.Errorf("%s exists only in this clone and could not be pushed: %w", branch, err)
			}
			fmt.Fprintf(env.Stdout, "pushed %s, which this clone held and %s did not: an interrupted claim\n", branch, remote)
		}
		_, err := fmt.Fprintf(env.Stdout, "claimed: %s (%s), worktree %s\n", branch, s.State, at)
		return err
	}

	// Claimed before its agreed change is merged, the branch would carry the
	// old text (T-150). This engine asks no forge, so a closed pull request
	// is asked of the command's.
	if p, ok := e.AgreedPending(id); ok {
		pr, err := env.Engine.PullRequest(p.Branch)
		if err != nil || pr == nil || pr.State == "OPEN" {
			if pr != nil {
				p.URL = pr.URL
			}
			return fmt.Errorf("%s waits for its agreed change in %s: merge or close it first", id, p.Where())
		}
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

	// The item's file as its base holds it, <ID>.md or <ID>-<slug>.md; a
	// group's branch that holds none takes the default branch's name
	// (T-141, D-208).
	rel, ok := e.ItemFile(a.Base, id)
	if !ok {
		rel = home.ItemPath(homeBase, id)
	}
	// undo puts back what this run made, so a claim that fails, a failed
	// push above all, leaves no branch or worktree that looks like a claim.
	// It runs every step and says which failed (T-108).
	var undo func() undone
	if isDir(wt) {
		if err := detachedWorktree(env.Root, wt); err != nil {
			return err
		}
		if err := clean(wt, rel); err != nil {
			return err
		}
		if _, err := git(wt, "switch", "--quiet", "--no-track", "-c", branch, a.Base); err != nil {
			return err
		}
		undo = func() undone {
			_, werr := git(wt, "switch", "--quiet", "--detach", a.Base)
			_, berr := git(env.Root, "branch", "--quiet", "-D", branch)
			return undone{branch: branch, detach: true, worktree: werr, deleted: berr}
		}
	} else {
		// undo deletes the branch and force-removes the worktree, so both
		// must be this run's own: refuse a local branch or a path that is
		// already there rather than adopt it and risk deleting someone's work.
		if hasRef(env.Root, "refs/heads/"+branch) {
			return fmt.Errorf("this clone already has a branch %s that no pushed claim names; claim will not adopt or delete it: push it, or delete it after saving anything on it, then run factory claim %s again", branch, id)
		}
		if _, err := os.Lstat(wt); err == nil {
			return fmt.Errorf("%s exists but is not a worktree claim can use; move it aside", wt)
		}
		if wt, err = Worktree(env.Root, &a, env.Environ, id, branch); err != nil {
			return err
		}
		undo = func() undone {
			_, werr := git(env.Root, "worktree", "remove", "--force", wt)
			_, berr := git(env.Root, "branch", "--quiet", "-D", branch)
			return undone{branch: branch, worktree: werr, deleted: berr}
		}
	}

	// A group's branch made before the item was filed holds no copy of
	// its file: the claim adds the default branch's (T-140, D-207 §6).
	file := filepath.Join(wt, filepath.FromSlash(rel))
	if _, err := os.Stat(file); os.IsNotExist(err) {
		body, ok := home.Show(homeBase, rel)
		if !ok {
			undo()
			return fmt.Errorf("%s is not on %s nor %s", rel, adapter.Short(a.Base), adapter.Short(homeBase))
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			undo()
			return err
		}
		if err := os.WriteFile(file, body, 0o644); err != nil {
			undo()
			return err
		}
		if _, err := git(wt, "add", "--", rel); err != nil {
			undo()
			return err
		}
	}
	changed, err := setStatus(file, "in-progress")
	if err != nil {
		undo() // its failures are not reported on this path (T-108's scope)
		return err
	}
	// The claim always holds a commit the base does not: a branch the base
	// has moved past reads as merged and claims nothing (D-020).
	// The pathspec keeps the commit to the item file, empty or not, whatever
	// else is staged in the worktree.
	commit := []string{"commit", "--quiet", "-m", "docs(" + id + "): claim", "--", rel}
	if !changed {
		commit = slices.Insert(commit, 2, "--allow-empty")
	}
	if _, err := git(wt, commit...); err != nil {
		undo() // its failures are not reported on this path (T-108's scope)
		return err
	}
	if _, err := git(wt, "push", "--quiet", "-u", remote, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
		return pushFailed(env.Root, wt, remote, branch, id, undo, err)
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

// makeGroup pushes create_from's commit (the adapter's base when unset) as
// the item's group branch on remote, never forced, and fetches it (T-140,
// D-207 §6). A push refused because another clone made the branch first is
// not a failure: the fetch brings the branch it made.
func makeGroup(env Env, a *adapter.Adapter, remote, group, id string) error {
	from := a.ItemBase.CreateFrom
	if from == "" {
		from = a.Base
	}
	full, err := adapter.ResolveBase(env.Root, from)
	if err != nil {
		return fmt.Errorf("%s: item_base.create_from: %w", id, err)
	}
	sha, err := git(env.Root, "rev-parse", "--verify", "--end-of-options", full+"^{commit}")
	if err != nil {
		return err
	}
	branch := strings.TrimPrefix(group, "refs/remotes/"+remote+"/")
	_, perr := git(env.Root, "push", "--quiet", remote, strings.TrimSpace(string(sha))+":refs/heads/"+branch)
	if _, err := git(env.Root, "fetch", "--quiet", remote, "+refs/heads/"+branch+":"+group); err != nil {
		if perr != nil {
			return fmt.Errorf("%s: making %s from %s: %w", id, adapter.Short(group), adapter.Short(full), perr)
		}
		return err
	}
	if perr == nil {
		fmt.Fprintf(env.Stdout, "made %s from %s and pushed it\n", adapter.Short(group), adapter.Short(full))
	}
	return nil
}

// claimTypes are the branch types process.md §3 allows; claim's fetch reads
// each one's branches for the item.
var claimTypes = []string{"feat", "fix", "chore", "docs"}

// claimFetch is claim's fetch of remote: the clone's own refspecs, and the
// origin's branches <type>/<id>* of every type into refs/remotes/<remote>/,
// so a clone whose refspec leaves them out (git clone --single-branch)
// still sees a branch another clone holds (T-107). One pattern per type
// reaches both <type>/<id> and <type>/<id>-<slug>; an exact source the
// origin lacks would fail the fetch. It also fetches a neighbour's
// (<type>/<id>5-…), which the engine tells apart, as in any full clone.
// The refspecs are given with -c for this one command: the clone's git
// config is never written, and the fetch stays one git start.
func claimFetch(remote, id string) []string {
	var args []string
	for _, typ := range claimTypes {
		b := typ + "/" + id + "*"
		args = append(args, "-c", "remote."+remote+".fetch=+refs/heads/"+b+":refs/remotes/"+remote+"/"+b)
	}
	return append(args, "fetch", "--quiet", "--prune", remote)
}

// dropUnmapped deletes, once claim has read them, the tracking refs
// claimFetch made that the clone's own remote.<remote>.fetch does not map:
// no later fetch would move or prune them, and a ref frozen at the commit
// claim saw would mislead status, sweep and the merge tools (T-107). A
// clone whose refspec maps them keeps them, as its own fetch would. It is
// best effort, like claim's undo: a git that fails leaves the refs.
func dropUnmapped(root, remote, id string, extra ...string) {
	out, _ := git(root, "config", "--get-all", "remote."+remote+".fetch")
	specs := strings.Fields(string(out))
	if slices.Contains(specs, "+refs/heads/*:refs/remotes/"+remote+"/*") && !slices.ContainsFunc(specs, func(s string) bool { return strings.HasPrefix(s, "^") }) {
		return
	}
	args := []string{"for-each-ref", "--format=%(refname)"}
	prefix := "refs/remotes/" + remote + "/"
	for _, typ := range claimTypes {
		args = append(args, prefix+typ+"/"+id+"*")
	}
	for _, b := range extra {
		if b != "" {
			args = append(args, prefix+b)
		}
	}
	refs, err := git(root, args...)
	if err != nil {
		return
	}
	var del strings.Builder
	for _, ref := range strings.Fields(string(refs)) {
		if b, ok := strings.CutPrefix(ref, prefix); ok && !refspecMaps(specs, "refs/heads/"+b, ref) {
			fmt.Fprintf(&del, "delete %s\n", ref)
		}
	}
	if del.Len() > 0 {
		_, _ = gitInput(root, []byte(del.String()), "update-ref", "--stdin")
	}
}

// refspecMaps reports whether fetch refspecs map the origin's src onto the
// local dst: a positive refspec ([+]<src>:<dst>, each side at most one '*')
// maps it and no negative one (^<src>) excludes it, as git fetch reads them.
func refspecMaps(specs []string, src, dst string) bool {
	mapped := false
	for _, sp := range specs {
		if neg, ok := strings.CutPrefix(sp, "^"); ok {
			if _, hit := refspecMatch(neg, src); hit {
				return false
			}
			continue
		}
		l, r, ok := strings.Cut(strings.TrimPrefix(sp, "+"), ":")
		if !ok {
			continue
		}
		if mid, hit := refspecMatch(l, src); hit && strings.Replace(r, "*", mid, 1) == dst {
			mapped = true
		}
	}
	return mapped
}

// refspecMatch reports whether a refspec side matches name, and what its
// '*' stands for there ("" when it has none).
func refspecMatch(pattern, name string) (string, bool) {
	pre, suf, glob := strings.Cut(pattern, "*")
	if !glob {
		return "", pattern == name
	}
	if len(name) < len(pre)+len(suf) || !strings.HasPrefix(name, pre) || !strings.HasSuffix(name, suf) {
		return "", false
	}
	return name[len(pre) : len(name)-len(suf)], true
}

// undone is what claim's undo did: the error of each of its two steps,
// nil for a step that put back what this run made.
type undone struct {
	branch   string
	detach   bool  // the runner's worktree, switched back to detached
	worktree error // removing the new worktree, or detaching the runner's
	deleted  error // deleting the branch
}

// clause says what undo put back and what it kept, with git's reason for
// each step that failed; ok is false when one did.
func (u undone) clause() (string, bool) {
	if u.worktree == nil && u.deleted == nil {
		return "this run's branch was deleted and its worktree put back", true
	}
	b := "this run's branch was deleted"
	if u.deleted != nil {
		b = fmt.Sprintf("this run's branch was kept, since deleting it failed (%v)", u.deleted)
	}
	w := "its worktree was put back"
	switch {
	case u.worktree != nil && u.detach:
		w = fmt.Sprintf("its worktree was kept on %s, since detaching it failed (%v)", u.branch, u.worktree)
	case u.worktree != nil:
		w = fmt.Sprintf("its worktree was kept, since removing it failed (%v)", u.worktree)
	}
	return b + ", and " + w, false
}

// pushFailed is claim's error when its push of the item's branch fails. It
// asks the origin, through its fetch URL, what it holds at the branch
// rather than parse git's push output, whose wording differs between
// versions and locales and reads "[remote rejected]" for a hook's refusal
// too (BUG-030, D-173). Every message carries git's reason.
//
// The origin at this clone's own commit is this clone's claim (the push
// landed, then failed on another push URL or after the update): nothing is
// undone. Otherwise undo puts back what this run made, and another clone is
// named only when the origin holds the branch at another commit. What undo
// could not put back is said as kept, with git's reason (T-108).
func pushFailed(root, wt, remote, branch, id string, undo func() undone, err error) error {
	mine := ""
	if out, herr := git(wt, "rev-parse", "HEAD"); herr == nil {
		mine = strings.TrimSpace(string(out))
	}
	theirs, lerr := remoteHead(root, remote, branch)
	if lerr == nil && theirs != "" && theirs == mine {
		return fmt.Errorf("pushing %s to %s failed, but %s holds this clone's claim of %s at %s, so the branch and worktree were kept; run factory claim %s again: %w", branch, remote, remote, id, mine, id, err)
	}
	back, ok := undo().clause()
	so := ", so " // the cleanup clause follows from the failed push only when it put everything back
	if !ok {
		so = "; "
	}
	switch {
	case lerr != nil:
		return fmt.Errorf("pushing %s to %s failed%s%s; whether %s holds %s could not be read (%v): %w", branch, remote, so, back, remote, branch, lerr, err)
	case theirs != "":
		return fmt.Errorf("pushing %s to %s failed: %s already holds %s, so another clone claimed %s first; %s (run factory claim %s again to see who holds it): %w", branch, remote, remote, branch, id, back, id, err)
	}
	return fmt.Errorf("pushing %s to %s failed%s%s: %w", branch, remote, so, back, err)
}

// remoteHead is the commit remote holds at refs/heads/<branch>, "" when it
// holds none. ls-remote matches its pattern against the ends of ref names,
// so only a line naming the ref exactly counts.
func remoteHead(root, remote, branch string) (string, error) {
	ref := "refs/heads/" + branch
	out, err := git(root, "ls-remote", remote, ref)
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(out), "\n") {
		if sha, name, ok := strings.Cut(strings.TrimSpace(l), "\t"); ok && name == ref {
			return sha, nil
		}
	}
	return "", nil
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

// registered reports whether wt is a linked worktree git lists for the
// repository at root: never the main worktree (the first entry), and never
// a symlink, which could lead to it.
func registered(root, wt string) (bool, error) {
	if fi, err := os.Lstat(wt); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	list, err := worktrees(root)
	if err != nil || len(list) == 0 {
		return false, err
	}
	if samePath(list[0], wt) || samePath(root, wt) {
		return false, nil
	}
	for _, p := range list[1:] {
		if samePath(p, wt) {
			return true, nil
		}
	}
	return false, nil
}

// registeredIn is registered read from a worktree list already taken: the
// linked worktree of list at wt, not a symlink, and not the main one.
func registeredIn(list []worktreeEntry, root, wt string) (worktreeEntry, bool) {
	if fi, err := os.Lstat(wt); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		return worktreeEntry{}, false
	}
	var paths []worktreeEntry // as worktrees lists them: bare ones left out
	for _, w := range list {
		if !w.Bare {
			paths = append(paths, w)
		}
	}
	if len(paths) == 0 || samePath(paths[0].Path, wt) || samePath(root, wt) {
		return worktreeEntry{}, false
	}
	for _, w := range paths[1:] {
		if samePath(w.Path, wt) {
			return w, true
		}
	}
	return worktreeEntry{}, false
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

// onBranch reports whether the directory wt is a checkout whose HEAD is
// branch.
func onBranch(wt, branch string) bool {
	if !isDir(wt) {
		return false
	}
	out, err := git(wt, "symbolic-ref", "--quiet", "--short", "HEAD")
	return err == nil && strings.TrimSpace(string(out)) == branch
}

// ancestor reports whether ref a is an ancestor of (or the same as) ref b.
func ancestor(dir, a, b string) bool {
	_, err := git(dir, "merge-base", "--is-ancestor", a, b)
	return err == nil
}

// clean refuses when the file rel in wt has changes not committed, so a
// tool's commit of it holds only the line the tool sets.
func clean(wt, rel string) error {
	out, err := git(wt, "status", "--porcelain", "--", rel)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("%s has uncommitted changes in %s; commit or discard them first", rel, wt)
	}
	return nil
}
