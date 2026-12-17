package state

import (
	"path"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// AcceptanceRecord is <items_dir>/<ID>/acceptance.md as the acceptance
// session wrote it (T-127): the paths of the tests it wrote before the
// build, and the commit on the branch that added the record.
type AcceptanceRecord struct {
	Tests  []string `yaml:"tests"`
	Commit string   `yaml:"-"`
}

// AcceptancePath is where an item's acceptance record lives.
func (e *Engine) AcceptancePath(id string) string {
	return e.Adapter.ItemsDir + "/" + id + "/acceptance.md"
}

// Acceptance reads id's acceptance record on ref at the oldest
// first-parent commit of ref, not on the base, that added it (a merge
// counted by its first parent), so a later edit of the record (by the
// build) cannot drop a path (D-219); only a first version that does not
// parse is read at ref instead. Tests are the files the entries held at
// that commit. A
// record with no such commit (on the base only, or none) or one that does
// not parse is none: ok is false, and note says why when there is one.
// It starts no git process unless ref holds the record.
func (e *Engine) Acceptance(ref, id string) (r AcceptanceRecord, ok bool, note string) {
	p := e.AcceptancePath(id)
	if ref == "" || !e.exists(ref, p) {
		return r, false, ""
	}
	// --diff-merges shows a diff, so --name-only, and only the sha lines.
	out, err := git(e.Root, "log", "--first-parent", "--diff-merges=first-parent", "--name-only", "--format=%H", "--diff-filter=A", ref, "--not", e.Adapter.Base, "--", p)
	var lines []string
	for _, l := range strings.Fields(string(out)) {
		if l != p {
			lines = append(lines, l)
		}
	}
	if err != nil || len(lines) == 0 {
		return r, false, p + " was not added on the branch, so it counts as none"
	}
	c := lines[len(lines)-1]
	b, okShow := e.Show(c, p)
	if !okShow {
		return r, false, p + " cannot be read at " + short(c) + ", so it counts as none"
	}
	if _, err := items.Frontmatter(b, &r); err != nil {
		// A first version that does not parse is mended by a later
		// commit: read the record at ref then, so a fix is ever seen.
		r = AcceptanceRecord{}
		tip, _ := e.Show(ref, p)
		if _, err2 := items.Frontmatter(tip, &r); err2 != nil {
			return AcceptanceRecord{}, false, p + " does not parse, so it counts as none: " + err.Error()
		}
	}
	var clean []string
	for _, t := range r.Tests {
		t = strings.TrimSpace(t)
		if t == "" || strings.HasPrefix(t, "/") || strings.HasPrefix(t, ":") {
			continue
		}
		t = path.Clean(t)
		if t == "." || t == ".." || strings.HasPrefix(t, "../") {
			continue
		}
		clean = append(clean, t)
	}
	r.Commit = c
	// Each entry, a directory included, is the files it held at the
	// record's commit: a file the build adds beside them is work.
	r.Tests = nil
	if len(clean) > 0 {
		args := []string{"ls-tree", "-r", "--name-only", "-z", c, "--"}
		for _, t := range clean {
			args = append(args, t) // ls-tree reads paths, not pathspecs
		}
		if out, err := git(e.Root, args...); err == nil {
			for _, f := range strings.Split(string(out), "\x00") {
				if f != "" {
					r.Tests = append(r.Tests, f)
				}
			}
		}
	}
	return r, true, ""
}

// acceptanceExclude is the pathspec that keeps id's acceptance tests out
// of hasWork on ref (D-219): only there, never in WorkPathspec,
// which the tests verdict's currency shares.
func (e *Engine) acceptanceExclude(ref, id string) []string {
	if id == "" {
		return nil
	}
	r, ok, _ := e.Acceptance(ref, id)
	if !ok {
		return nil
	}
	var out []string
	for _, t := range r.Tests {
		out = append(out, ":(exclude,literal)"+t)
	}
	return out
}

// acceptanceRoute is the next step of a planned item on ref under the
// adapter's acceptance_author (T-127): sf-acceptance for a feature whose
// branch holds no acceptance record, else "" (the usual next), with a note.
func (e *Engine) acceptanceRoute(s *State, kind, ref, id string) string {
	if !e.Adapter.AcceptanceAuthor || kind != "feature" {
		return ""
	}
	// A record the base holds was written by an earlier stage's merge.
	if e.exists(e.Adapter.Base, e.AcceptancePath(id)) {
		s.Notes = append(s.Notes, "acceptance tests written on "+adapter.Short(e.Adapter.Base))
		return ""
	}
	r, ok, note := e.Acceptance(ref, id)
	if note != "" {
		s.Notes = append(s.Notes, note)
	}
	if ok {
		s.Notes = append(s.Notes, "acceptance tests written at "+short(r.Commit))
		return ""
	}
	s.Notes = append(s.Notes, "acceptance tests not written yet")
	return "sf-acceptance"
}

// AcceptanceChanged lists the paths of id's acceptance record on ref that
// ref changes since the commit that added the record (T-127), sorted by
// path, a deleted test included; nil with no record. Its counts are git's,
// as ChecksChanged's; Entry is empty.
func (e *Engine) AcceptanceChanged(ref, id string) ([]CheckChange, error) {
	r, ok, _ := e.Acceptance(ref, id)
	if !ok || len(r.Tests) == 0 {
		return nil, nil
	}
	args := []string{"diff", "--no-renames", "--numstat", "-z", r.Commit, ref, "--"}
	for _, t := range r.Tests {
		args = append(args, ":(literal)"+t)
	}
	out, err := git(e.Root, args...)
	if err != nil {
		return nil, err
	}
	// No Entry: a decision names a changed acceptance test by its path.
	return parseNumstat(out), nil
}
