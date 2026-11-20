package state

import (
	"path"
	"slices"
	"strings"
)

// ChangedPaths lists the paths ref changes against its merge-base with the
// base (git diff --name-only <base>...<ref>, D-039 §1), sorted, for the
// review rules a diff triggers (T-045). The adapter's bookkeeping paths
// are not the branch's work (D-109) and are left out. ref is read in
// e.Root.
func (e *Engine) ChangedPaths(ref string) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	out, err := git(e.Root, append([]string{"diff", "--name-only", "-z", "--no-renames", e.Adapter.Base + "..." + ref}, e.bookkeptOut(".")...)...)
	if err != nil {
		return nil, err
	}
	return nulList(out), nil
}

// ChangedPathsSince lists the paths ref's own first-parent, non-merge
// commits since sha change outside items_dir and the bookkeeping paths,
// sorted and unique: what the ship reviews after a tests verdict (D-039
// §2). A sha ref no longer holds (the branch was rebased) gives the whole
// branch, ChangedPaths, since sha..ref would hold the base's commits too.
func (e *Engine) ChangedPathsSince(sha, ref string) ([]string, error) {
	if _, err := git(e.Root, "merge-base", "--is-ancestor", sha, ref); err != nil {
		return e.ChangedPaths(ref)
	}
	out, err := git(e.Root, append([]string{"log", "--first-parent", "--no-merges", "--name-only", "-z", "--format=", "--no-renames", sha + ".." + ref}, e.Adapter.WorkPathspec()...)...)
	if err != nil {
		return nil, err
	}
	return nulList(out), nil
}

// bookkeptOut is the pathspec, "--" first, of the paths under first less
// the adapter's bookkeeping entries, each literal.
func (e *Engine) bookkeptOut(first string) []string {
	spec := []string{"--", first}
	for _, b := range e.Adapter.Bookkeeping {
		spec = append(spec, ":(exclude,literal)"+path.Clean(b))
	}
	return spec
}

func nulList(out []byte) []string {
	var list []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p = strings.TrimSpace(p); p != "" {
			list = append(list, p)
		}
	}
	slices.Sort(list)
	return slices.Compact(list)
}
