package state

import (
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// SpecMismatch is the one kind of build stop that routes (T-070, D-116 §2):
// a build found that the item's criteria or scope do not match the code.
const SpecMismatch = "spec-mismatch"

// Stop is a build session's typed stop record, <items_dir>/<ID>/stop.md on
// the item's branch: frontmatter kind and sha (the item file's blob, as the
// spec verdict pins it, D-036 §3), the findings as the body's "- " lines.
// A build writes it; the engine only reads it (D-001).
type Stop struct {
	Kind string `yaml:"kind"`
	SHA  string `yaml:"sha"`
	Body string `yaml:"-"`
	// Note says why a stop that does not parse counts as none.
	Note string `yaml:"-"`
}

// Findings are the body's "- " and "* " lines, as a verdict's.
func (st Stop) Findings() []string { return Verdict{Body: st.Body}.Findings() }

// Stop reads id's build stop at ref. A missing file is false; so is one
// that does not parse, with Note saying why: it never fails the engine.
func (e *Engine) Stop(ref, id string) (Stop, bool) {
	path := e.stopPath(id)
	b, ok := e.Show(ref, path)
	if !ok {
		return Stop{}, false
	}
	var st Stop
	body, err := items.Frontmatter(b, &st)
	if err != nil {
		return Stop{Note: path + " does not parse, so the build stop counts as none: " + err.Error()}, false
	}
	st.Body = string(body)
	return st, true
}

func (e *Engine) stopPath(id string) string {
	return e.Adapter.ItemsDir + "/" + id + "/stop.md"
}

// stopped says whether a current spec-mismatch build stop routes id, read at
// ref (its branch): its sha is a prefix of the item file's blob there. Then
// the stop's findings are notes (findingNotes) and the item reads unready,
// next sf-revise-item. A stop of another kind, with a bad or stale sha, or
// that does not parse counts as none, with a note (T-070, D-116).
func (e *Engine) stopped(s *State, ref, id string) bool {
	st, ok := e.Stop(ref, id)
	if !ok {
		if st.Note != "" {
			s.Notes = append(s.Notes, st.Note)
		}
		return false
	}
	kind := strings.ToLower(strings.TrimSpace(st.Kind))
	sha := strings.ToLower(strings.TrimSpace(st.SHA))
	switch {
	case kind != SpecMismatch:
		s.Notes = append(s.Notes, "the build stop's kind "+strconv.Quote(st.Kind)+" is not "+SpecMismatch+": it counts as none")
		return false
	case !shaRe.MatchString(sha):
		s.Notes = append(s.Notes, "the build stop's sha "+strconv.Quote(st.SHA)+" is not 7 to 64 hex digits: it counts as none")
		return false
	case !e.current(sha, ref, e.Adapter.ItemsDir+"/"+id+".md"):
		s.Notes = append(s.Notes, "the build stop is stale: the item changed since the build stopped")
		return false
	}
	path := e.stopPath(id)
	s.Notes = append(s.Notes, "the build stopped: the item's criteria do not match the code; its findings:")
	f := st.Findings()
	if len(f) == 0 {
		f = []string{"in " + path}
	}
	s.Notes = append(s.Notes, findingNotes(f, path)...)
	return true
}
