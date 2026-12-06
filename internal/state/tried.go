package state

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/items"
)

// Try is a person's queue row for a criterion marked [tried] of an item
// done on the base, with no record closing it there (T-037, D-085, D-088).
// It is a row of its own beside the done item, like a decision row: Of
// never returns it, so factory state <ID> keeps reading done.
const Try Name = "try"

// TriedRecord is a person's try of one marked criterion,
// <items_dir>/<ID>/tried/<AC-n>.md on the base (D-087).
type TriedRecord struct {
	Verdict string `yaml:"verdict"` // accepted or rejected
	By      string `yaml:"by"`
	Date    string `yaml:"date"`
	Bug     string `yaml:"bug"` // the bug a rejection filed
	// Also are other items' criteria the same try answers, each
	// <ID>/<AC-n>: the record closes each that is an open [tried] criterion
	// of an item done on the base, with the same verdict (T-091, D-167).
	Also AlsoList `yaml:"also"`
	Body string   `yaml:"-"` // the person's sentence
}

// AlsoList is a record's also: a list of <ID>/<AC-n>, or one written as a
// scalar. Anything else is one entry, "(not a list)", which closes nothing
// and is a note, so a bad also never stops the record closing its own
// criterion (T-091).
type AlsoList []string

// UnmarshalYAML reads a scalar or a sequence of scalars.
func (l *AlsoList) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Tag != "!!null" && strings.TrimSpace(n.Value) != "" {
			*l = AlsoList{n.Value}
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				*l = append(*l, c.Value)
			} else {
				*l = append(*l, "(not a list)")
			}
		}
	default:
		*l = AlsoList{"(not a list)"}
	}
	return nil
}

// TriedPath is where the record of id's criterion ac lives.
func (e *Engine) TriedPath(id, ac string) string {
	return e.Adapter.ItemsDir + "/" + id + "/tried/" + ac + ".md"
}

// Tried reads the record of id's criterion ac at the base. ok is false
// when there is none, or when it does not parse or names a verdict other
// than accepted or rejected; then note says why (it closes nothing).
func (e *Engine) Tried(id, ac string) (r TriedRecord, ok bool, note string) {
	path := e.TriedPath(id, ac)
	b, found := e.Show(e.Adapter.Base, path)
	if !found {
		return TriedRecord{}, false, ""
	}
	body, err := items.Frontmatter(b, &r)
	if err != nil {
		return TriedRecord{}, false, path + " does not parse, so it closes nothing: " + err.Error()
	}
	if r.Verdict != "accepted" && r.Verdict != "rejected" {
		return TriedRecord{}, false, path + " has verdict " + r.Verdict + ", neither accepted nor rejected, so it closes nothing"
	}
	r.Body = string(body)
	return r, true, ""
}

// TriedBy is the record that closes a marked criterion: its own, or
// another item's whose also names it (T-091).
type TriedBy struct {
	Record TriedRecord
	Path   string
}

// tryIndex is every marked criterion of the items done on the base, read
// once per engine: which record closes each (keyed <ID>/<AC-n>), each
// criterion's own record's note when it closes nothing, and the notes for a
// record's also entries that close nothing, keyed by the record's item.
type tryIndex struct {
	closer map[string]TriedBy
	own    map[string]string
	notes  map[string][]string
}

var alsoRe = regexp.MustCompile(`^(\S+)/(AC-\d+)$`)

// buildTryIndex reads each marked criterion's own record with read, then
// lets each record that closes its own close the also entries that name an
// open [tried] criterion: one of an item done in base, marked, not the
// record's own, with no record of its own. A record earlier in id, then
// criterion, order wins a criterion two records name. Any other entry
// closes nothing and is a note on the record's item (D-167).
func buildTryIndex(base map[string]items.Item, read func(id, ac string) (TriedRecord, bool, string), path func(id, ac string) string) tryIndex {
	x := tryIndex{closer: map[string]TriedBy{}, own: map[string]string{}}
	marked := map[string]bool{}
	var keys []string
	ids := make([]string, 0, len(base))
	for id, it := range base {
		if it.Status == "done" && len(it.Tried()) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, ac := range base[id].Tried() {
			k := id + "/" + ac
			marked[k] = true
			keys = append(keys, k)
			r, ok, note := read(id, ac)
			if ok {
				x.closer[k] = TriedBy{r, path(id, ac)}
			} else if note != "" {
				x.own[k] = note
			}
		}
	}
	owned := map[string]bool{}
	for k := range x.closer {
		owned[k] = true
	}
	for _, k := range keys {
		if !owned[k] {
			continue
		}
		by := x.closer[k]
		for _, entry := range by.Record.Also {
			entry = strings.TrimSpace(entry)
			if !alsoRe.MatchString(entry) || !marked[entry] || entry == k || owned[entry] {
				id, _, _ := strings.Cut(k, "/")
				if x.notes == nil {
					x.notes = map[string][]string{}
				}
				x.notes[id] = append(x.notes[id], by.Path+" also names "+entry+", which is not an open [tried] criterion, so it closes nothing there")
				continue
			}
			if _, done := x.closer[entry]; !done {
				x.closer[entry] = by
			}
		}
	}
	return x
}

// tryIndex reads the base's try records once per engine (T-091).
func (e *Engine) tryIndex() *tryIndex {
	if e.tries == nil {
		x := buildTryIndex(e.BaseItems, e.Tried, e.TriedPath)
		e.tries = &x
	}
	return e.tries
}

// TriedFor is the record that closes id's criterion ac at the base: its
// own, or another's whose also names it (T-091, D-167). A criterion the
// index does not hold (its item not done on the base, or not marked there)
// is answered by its own record alone, as Tried reads it. ok is false when
// none closes it.
func (e *Engine) TriedFor(id, ac string) (TriedBy, bool) {
	if by, ok := e.tryIndex().closer[id+"/"+ac]; ok {
		return by, true
	}
	if r, ok, _ := e.Tried(id, ac); ok {
		return TriedBy{r, e.TriedPath(id, ac)}, true
	}
	return TriedBy{}, false
}

// TriedNotes are the notes for id's records' also entries that close
// nothing, for its done row (T-091).
func (e *Engine) TriedNotes(id string) []string {
	return e.tryIndex().notes[id]
}

// tryRows is one Try row per marked criterion of each item done on the
// base that no record at the base closes, in id order then the criteria's.
func (e *Engine) tryRows() []State {
	ids := make([]string, 0, len(e.BaseItems))
	for id, it := range e.BaseItems {
		if it.Status == "done" && len(it.Tried()) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var out []State
	for _, id := range ids {
		it := e.BaseItems[id]
		var since *time.Time
		dated := false
		for _, line := range it.Acceptance {
			m := items.TriedRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			if _, closed := e.TriedFor(id, m[1]); closed {
				continue
			}
			note := e.tryIndex().own[id+"/"+m[1]]
			if !dated {
				since, dated = e.doneSince(id), true
			}
			s := State{ID: id, Title: it.Title, State: Try, Next: nextStep[Try], Tried: []string{m[1]}, Criterion: line, Priority: it.Priority, WaitingSince: since}
			if note != "" {
				s.Notes = append(s.Notes, note)
			}
			out = append(out, s)
		}
	}
	return out
}
