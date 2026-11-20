package state

import "testing"

func TestSeverity(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ line, want string }{
		{"Important: a.go:1: fails; fix it", "Important"},
		{"Nit: a.go:1: name it", "Nit"},
		{"Pre-existing: b.go:2: nil map; init it", "Pre-existing"},
		{"nit: a.go:1: lower case", "Nit"},
		{"PRE-EXISTING: b.go:2: upper case", "Pre-existing"},
		{"**Nit**: a.go:1: bold", "Nit"},
		{"**Pre-existing:** b.go:2: bold with the colon inside", "Pre-existing"},
		{"Nit a.go:1: no colon", "Important"},
		{"[Nit] a.go:1: bracket", "Important"},
		{"Nitpick: a.go:1: another word", "Important"},
		{"a.go:1: no severity", "Important"},
		{"", "Important"},
	} {
		if got := Severity(c.line); got != c.want {
			t.Errorf("Severity(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestRefutedNotes(t *testing.T) {
	t.Parallel()
	got := refutedNotes([]string{"Nit: a.go:1: name it"}, "abc1234", "docs/work-items/T-1")
	want := []string{
		"the tests judge refuted the branch at abc1234; it names no Important finding, though only one fails a verdict (D-079 §3): fix or leave the lines below, and the deleted verdict sends the item back to the judge",
		"its Nit and Pre-existing findings: fix each, or leave it under ## Not checked in docs/work-items/T-1/ship-notes.md with its reason:",
		"Nit: a.go:1: name it",
	}
	if len(got) != len(want) {
		t.Fatalf("refutedNotes = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("note %d = %q, want %q", i, got[i], want[i])
		}
	}
}
