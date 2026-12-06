package state

import (
	"sort"
	"time"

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
	Body    string `yaml:"-"`   // the person's sentence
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
			_, closed, note := e.Tried(id, m[1])
			if closed {
				continue
			}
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
