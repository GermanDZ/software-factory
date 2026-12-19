package outcome

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

func TestCountOrigins(t *testing.T) {
	t.Parallel()
	its := map[string]items.Item{
		"T-1": {ID: "T-1", Status: "done", Issue: 7},
		"T-2": {ID: "T-2", Status: "done", Finding: "2026-12-01/F-1"},
		"T-3": {ID: "T-3", Status: "done", Issue: 8, Finding: "2026-12-01/F-2"},
		"T-4": {ID: "T-4", Status: "done"},
		"T-5": {ID: "T-5", Status: "pending", Issue: 9},
	}
	rows := []Row{{ID: "T-1"}, {ID: "T-2"}, {ID: "T-3"}, {ID: "T-4"}, {ID: "T-9"}}
	got := CountOrigins(rows, its)
	want := Origins{Issue: 1, Finding: 2, Neither: 2}
	if got != want {
		t.Errorf("CountOrigins = %+v, want %+v (T-3 both: a finding; T-9 missing: neither; T-5 not a row)", got, want)
	}
	if got := CountOrigins(nil, its); got != (Origins{}) {
		t.Errorf("CountOrigins(no rows) = %+v, want zeros", got)
	}
}
