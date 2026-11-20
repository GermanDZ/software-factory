package state

import (
	"slices"
	"strings"
)

// ChangedPaths lists the paths ref changes against its merge-base with the
// base (git diff --name-only <base>...<ref>, D-039 §1), sorted, for the
// review rules a diff triggers (T-045). ref is read in e.Root.
func (e *Engine) ChangedPaths(ref string) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	out, err := git(e.Root, "diff", "--name-only", "-z", "--no-renames", e.Adapter.Base+"..."+ref, "--")
	if err != nil {
		return nil, err
	}
	return nulList(out), nil
}

// ChangedPathsSince lists the paths ref's own first-parent, non-merge
// commits since sha change outside items_dir, sorted and unique: what the
// ship reviews after a tests verdict (D-039 §2).
func (e *Engine) ChangedPathsSince(sha, ref string) ([]string, error) {
	out, err := git(e.Root, "log", "--first-parent", "--no-merges", "--name-only", "-z", "--format=", "--no-renames", sha+".."+ref, "--", ".", ":(exclude)"+e.Adapter.ItemsDir)
	if err != nil {
		return nil, err
	}
	return nulList(out), nil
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
