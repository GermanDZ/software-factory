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
