package state

import (
	"fmt"

	"sort"
	"strconv"
	"strings"
)

// CheckChange is a path the adapter names under checks that a branch
// changes against its merge-base with the base (T-044, D-117).
type CheckChange struct {
	Path string
	// Entry is the checks entry, as the adapter keeps it, that Path matched.
	Entry          string
	Added, Removed int
	// Binary: git counts no lines for the file.
	Binary bool
}

// Counts is the change's size as the reports print it: "+A −R", or
// "binary".
func (c CheckChange) Counts() string {
	if c.Binary {
		return "binary"
	}
	return fmt.Sprintf("+%d −%d", c.Added, c.Removed)
}

// ChecksChanged lists the paths under the adapter's checks that ref
// changes against its merge-base with the base, sorted by path: the
// merge-base diff of hasWork (D-028), so a merge of the base brings
// nothing in. With no checks it runs no git and returns nil. ref is read
// in e.Root, so a worktree's head is passed as its full sha.
func (e *Engine) ChecksChanged(ref string) ([]CheckChange, error) {
	spec := e.Adapter.ChecksPathspec()
	if spec == nil || ref == "" {
		return nil, nil
	}
	out, err := git(e.Root, append([]string{"diff", "--no-renames", "--numstat", "-z", e.Adapter.Base + "..." + ref}, spec...)...)
	if err != nil {
		return nil, err
	}
	list := parseNumstat(out)
	for i := range list {
		list[i].Entry = e.Adapter.ChecksEntry(list[i].Path)
	}
	return list, nil
}

// parseNumstat reads git diff --numstat -z's records, sorted by path.
func parseNumstat(out []byte) []CheckChange {
	var list []CheckChange
	for _, rec := range strings.Split(string(out), "\x00") {
		f := strings.SplitN(rec, "\t", 3)
		if len(f) != 3 {
			continue
		}
		c := CheckChange{Path: f[2]}
		if f[0] == "-" && f[1] == "-" {
			c.Binary = true
		} else {
			c.Added, _ = strconv.Atoi(f[0])
			c.Removed, _ = strconv.Atoi(f[1])
		}
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	return list
}
