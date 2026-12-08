package tools

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// sweep is the built-in sweep: for each item done on the base, it removes
// the item's worktree, its local and origin item branches and its local and
// origin docs/<ID>-file branches, all of them or none (T-088, D-159). An
// item is swept only when every tip is an ancestor of the base and the
// worktree holds no uncommitted change; it never forces.
type sweep struct{}

func (sweep) Name() string   { return "sweep" }
func (sweep) Source() Source { return BuiltIn }
func (sweep) Args() Args {
	return Args{Check: checkNoArgs("sweep"), Usage: "",
		Summary: "removes the worktree and the merged branches, local and on the origin, of every item done on the base"}
}

// checkNoArgs refuses any argument; the tool names no item.
func checkNoArgs(name string) func([]string) (string, error) {
	return func(args []string) (string, error) {
		if len(args) != 0 {
			return "", fmt.Errorf("%s takes no arguments", name)
		}
		return "", nil
	}
}

// The parts of an item a sweep removes, in the order its line names them.
const (
	partWorktree     = "worktree"
	partBranch       = "branch"
	partOrigin       = "origin branch"
	partFiling       = "filing branch"
	partOriginFiling = "origin filing branch"
)

// sweepRef is one branch of an item: its short name, the full ref the
// clone holds it as, its tip, and its part.
type sweepRef struct {
	part, name, ref, tip string
}

func (sweep) Run(env Env) error {
	a := env.Engine.Adapter
	base := a.Base
	remote := remoteOf(base)
	if remote == "" {
		fmt.Fprintf(env.Stderr, "factory: sweep: base %s names no remote; sweeping local refs only\n", base)
	} else if _, err := git(env.Root, "fetch", "--quiet", "--prune", remote); err != nil {
		fmt.Fprintf(env.Stderr, "factory: sweep: %v; sweeping what this clone has\n", err)
	}
	if _, err := git(env.Root, "worktree", "prune"); err != nil {
		return err
	}
	refsOut, err := git(env.Root, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads", "refs/remotes")
	if err != nil {
		return err
	}
	tips := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(refsOut)), "\n") {
		if ref, sha, ok := strings.Cut(l, " "); ok {
			tips[ref] = sha
		}
	}
	wts, err := listWorktrees(env.Root)
	if err != nil {
		return err
	}

	var done []items.Item
	for _, it := range env.Engine.BaseItems {
		if it.Status == "done" {
			done = append(done, it)
		}
	}
	items.Sort(done, []string{"id"})
	failed := 0
	for _, it := range done {
		if !sweepOne(env, it.ID, base, remote, tips, wts) {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("sweep: %d item(s) not swept whole", failed)
	}
	return nil
}

// itemBranch is a branch name claim gives an item: <feat|fix|chore>/<ID>,
// or that followed by '-' and a slug; the id a whole segment.
func itemBranch(id string) *regexp.Regexp {
	return regexp.MustCompile(`^(feat|fix|chore)/` + regexp.QuoteMeta(id) + `(-.*)?$`)
}

// sweepRefs are the item's branches the clone holds, in the swept line's
// order.
func sweepRefs(id, remote string, tips map[string]string) []sweepRef {
	re := itemBranch(id)
	filing := "docs/" + id + "-file"
	var out []sweepRef
	add := func(part, prefix string, match func(string) bool) {
		for ref, sha := range tips {
			name, ok := strings.CutPrefix(ref, prefix)
			if ok && match(name) {
				out = append(out, sweepRef{part: part, name: name, ref: ref, tip: sha})
			}
		}
	}
	isFiling := func(n string) bool { return n == filing }
	remotePrefix := "refs/remotes/" + remote + "/"
	add(partBranch, "refs/heads/", re.MatchString)
	if remote != "" {
		add(partOrigin, remotePrefix, re.MatchString)
	}
	add(partFiling, "refs/heads/", isFiling)
	if remote != "" {
		add(partOriginFiling, remotePrefix, isFiling)
	}
	return out
}

// sweepItem sweeps one item whole or keeps it whole, printing one line when
// it has anything to sweep; it reports false only when a removal failed
// after every check passed.
func sweepOne(env Env, id, base, remote string, tips map[string]string, wts []worktreeEntry) bool {
	wt, hasWT := registeredIn(wts, env.Root, env.Engine.Adapter.WorktreePath(env.Root, id))
	refs := sweepRefs(id, remote, tips)
	if !hasWT && len(refs) == 0 {
		return true
	}
	kept := func(reason string) bool {
		fmt.Fprintf(env.Stdout, "kept %s: %s\n", id, reason)
		return true
	}
	if reason := sweepCheck(env, wt, hasWT, refs, base, wts); reason != "" {
		return kept(reason)
	}

	var removed []string
	note := func(part string) {
		for _, p := range removed {
			if p == part {
				return
			}
		}
		removed = append(removed, part)
	}
	fail := func(err error) bool {
		fmt.Fprintf(env.Stdout, "kept %s: %s (removed: %s)\n", id, firstLine(err.Error()), orNone(removed))
		return false
	}
	if hasWT {
		if _, err := git(env.Root, "worktree", "remove", "--", wt.Path); err != nil {
			return fail(err)
		}
		note(partWorktree)
	}
	for _, part := range []string{partBranch, partOrigin, partFiling, partOriginFiling} {
		for _, r := range refs {
			if r.part != part {
				continue
			}
			var err error
			if part == partOrigin || part == partOriginFiling {
				_, err = git(env.Root, deleteRemoteArgs(remote, r.name, r.tip)...)
			} else {
				_, err = git(env.Root, "branch", "--quiet", "-D", "--", r.name)
			}
			if err != nil {
				return fail(err)
			}
			note(part)
		}
	}
	fmt.Fprintf(env.Stdout, "swept %s: %s\n", id, strings.Join(removed, ", "))
	return true
}

// sweepCheck is the first reason to keep the item, or "" when it can go:
// the checkout factory runs in, an uncommitted change, a tip that is not an
// ancestor of the base, a branch checked out in another worktree.
func sweepCheck(env Env, wt worktreeEntry, hasWT bool, refs []sweepRef, base string, wts []worktreeEntry) string {
	if hasWT {
		if samePath(wt.Path, env.Here) {
			return "factory runs in it"
		}
		st, err := git(wt.Path, "status", "--porcelain", "--untracked-files=all")
		if err != nil {
			return "status not read: " + firstLine(err.Error())
		}
		if len(strings.TrimSpace(string(st))) > 0 {
			return "uncommitted changes"
		}
		head, err := git(wt.Path, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return "HEAD not read: " + firstLine(err.Error())
		}
		if !isAncestor(env.Root, strings.TrimSpace(string(head)), base) {
			return "branch not merged (" + wt.Path + " HEAD)"
		}
	}
	for _, r := range refs {
		if !isAncestor(env.Root, r.tip, base) {
			return "branch not merged (" + r.ref + ")"
		}
	}
	for _, r := range refs {
		if r.part != partBranch && r.part != partFiling {
			continue
		}
		for _, w := range wts {
			if w.Branch == r.ref && !(hasWT && samePath(w.Path, wt.Path)) {
				return "branch checked out in " + w.Path
			}
		}
	}
	return ""
}

// isAncestor reports whether the commit tip is in base's history.
func isAncestor(dir, tip, base string) bool {
	_, err := git(dir, "merge-base", "--is-ancestor", tip, base)
	return err == nil
}

// deleteRemoteArgs deletes branch on remote only while it still points at
// sha, the tip the sweep checked.
func deleteRemoteArgs(remote, branch, sha string) []string {
	ref := "refs/heads/" + branch
	return []string{"push", "--quiet", "--no-verify", "--force-with-lease=" + ref + ":" + sha, remote, ":" + ref}
}

func orNone(parts []string) string {
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, ", ")
}

// firstLine is s up to its first newline, trimmed.
func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(l)
}
