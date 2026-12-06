package state

import (
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

func TestTryAlso(t *testing.T) {
	t.Parallel()
	done := func(id string, acs ...string) items.Item {
		return items.Item{ID: id, Status: "done", Acceptance: acs}
	}
	base := map[string]items.Item{
		"T-1": done("T-1", "AC-1 x", "AC-2 [tried] try it"),
		"T-2": done("T-2", "AC-1 x", "AC-3 [tried] try it"),
		"T-3": done("T-3", "AC-1 [tried] try it"),
		"T-4": {ID: "T-4", Status: "in-progress", Acceptance: []string{"AC-1 [tried] try it"}},
		"T-5": done("T-5", "AC-1 [tried] try it"),
	}
	path := func(id, ac string) string { return "d/" + id + "/tried/" + ac + ".md" }
	type rec struct {
		r    TriedRecord
		ok   bool
		note string
	}
	for _, c := range []struct {
		name    string
		records map[string]rec
		closed  map[string]string // key -> the path of the record that closes it
		notes   map[string][]string
	}{
		{"no also: each closes its own", map[string]rec{"T-1/AC-2": {TriedRecord{Verdict: "accepted"}, true, ""}},
			map[string]string{"T-1/AC-2": "d/T-1/tried/AC-2.md"}, nil},
		{"also closes another open try", map[string]rec{"T-1/AC-2": {TriedRecord{Verdict: "accepted", Also: []string{"T-2/AC-3", "T-3/AC-1"}}, true, ""}},
			map[string]string{"T-1/AC-2": "d/T-1/tried/AC-2.md", "T-2/AC-3": "d/T-1/tried/AC-2.md", "T-3/AC-1": "d/T-1/tried/AC-2.md"}, nil},
		{"bad entries: self, unmarked, not done, unknown, malformed, already closed", map[string]rec{
			"T-1/AC-2": {TriedRecord{Verdict: "accepted", Also: []string{"T-1/AC-2", "T-2/AC-1", "T-4/AC-1", "T-9/AC-1", "T-2 AC-3", "T-5/AC-1"}}, true, ""},
			"T-5/AC-1": {TriedRecord{Verdict: "rejected", Bug: "BUG-1"}, true, ""}},
			map[string]string{"T-1/AC-2": "d/T-1/tried/AC-2.md", "T-5/AC-1": "d/T-5/tried/AC-1.md"},
			map[string][]string{"T-1": {
				"d/T-1/tried/AC-2.md also names T-1/AC-2, which is not an open [tried] criterion, so it closes nothing there",
				"d/T-1/tried/AC-2.md also names T-2/AC-1, which is not an open [tried] criterion, so it closes nothing there",
				"d/T-1/tried/AC-2.md also names T-4/AC-1, which is not an open [tried] criterion, so it closes nothing there",
				"d/T-1/tried/AC-2.md also names T-9/AC-1, which is not an open [tried] criterion, so it closes nothing there",
				"d/T-1/tried/AC-2.md also names T-2 AC-3, which is not an open [tried] criterion, so it closes nothing there",
				"d/T-1/tried/AC-2.md also names T-5/AC-1, which is not an open [tried] criterion, so it closes nothing there",
			}}},
		{"a record that closes nothing closes no also", map[string]rec{"T-1/AC-2": {TriedRecord{}, false, "d/T-1/tried/AC-2.md does not parse"}},
			map[string]string{}, nil},
		{"two records naming one try: the first in id order wins", map[string]rec{
			"T-1/AC-2": {TriedRecord{Verdict: "accepted", Also: []string{"T-3/AC-1"}}, true, ""},
			"T-2/AC-3": {TriedRecord{Verdict: "rejected", Also: []string{"T-3/AC-1"}}, true, ""}},
			map[string]string{"T-1/AC-2": "d/T-1/tried/AC-2.md", "T-2/AC-3": "d/T-2/tried/AC-3.md", "T-3/AC-1": "d/T-1/tried/AC-2.md"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			x := buildTryIndex(base, func(id, ac string) (TriedRecord, bool, string) {
				r := c.records[id+"/"+ac]
				return r.r, r.ok, r.note
			}, path)
			got := map[string]string{}
			for k, b := range x.closer {
				got[k] = b.Path
			}
			if !reflect.DeepEqual(got, c.closed) {
				t.Errorf("closed %v, want %v", got, c.closed)
			}
			if len(x.notes) != 0 || len(c.notes) != 0 {
				if !reflect.DeepEqual(x.notes, c.notes) {
					t.Errorf("notes %v, want %v", x.notes, c.notes)
				}
			}
			if c.name == "a record that closes nothing closes no also" && x.own["T-1/AC-2"] != "d/T-1/tried/AC-2.md does not parse" {
				t.Errorf("the record's own note is lost: %v", x.own)
			}
		})
	}
}

func TestTryAlsoRecords(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1", "AC-2 [tried]"))
	r.write("docs/work-items/T-2.md", item("T-2", "done", "feature", "", "AC-1 [tried]"))
	r.write("docs/work-items/T-3.md", item("T-3", "pending", "feature", "", "AC-1 [tried]"))
	r.write("docs/work-items/T-4.md", item("T-4", "done", "feature", "", "AC-1 [tried]"))
	// A scalar also is one entry, not a record that does not parse.
	r.write("docs/work-items/T-1/tried/AC-2.md", "---\nverdict: accepted\nalso: T-2/AC-1\n---\n")
	// A record of an item the base does not hold done is still read.
	r.write("docs/work-items/T-3/tried/AC-1.md", "---\nverdict: accepted\n---\n")
	// A mapping is no entry: the record still closes its own, with a note.
	r.write("docs/work-items/T-4/tried/AC-1.md", "---\nverdict: accepted\nalso: {T-2: AC-1}\n---\n")
	r.commit("records")
	r.git("push", "-q", "origin", "main")
	e := r.engine(nil)
	for _, k := range [][2]string{{"T-1", "AC-2"}, {"T-2", "AC-1"}, {"T-3", "AC-1"}, {"T-4", "AC-1"}} {
		if by, ok := e.TriedFor(k[0], k[1]); !ok || by.Record.Verdict != "accepted" {
			t.Errorf("%s %s is not closed: %+v %v", k[0], k[1], by, ok)
		}
	}
	if by, _ := e.TriedFor("T-2", "AC-1"); by.Path != "docs/work-items/T-1/tried/AC-2.md" {
		t.Errorf("T-2 AC-1 closed by %q, want T-1's record", by.Path)
	}
	if n := e.TriedNotes("T-4"); len(n) != 1 || !strings.Contains(n[0], "also names (not a list)") {
		t.Errorf("T-4's notes %v, want one naming the mapping", n)
	}
}
