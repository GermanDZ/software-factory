package tools

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

func TestNamesCheck(t *testing.T) {
	t.Parallel()
	c := state.CheckChange{Path: "tools/process/x_test.go", Entry: "tools/process"}
	for text, want := range map[string]bool{
		"edits `tools/process/x_test.go` to read d": true,
		"loosens tools/process/ for this":           true,
		"loosens tools/process.":                    true,
		"only `tools/processor/` changes":           false,
		"mytools/process/ is another tree":          false,
		"nothing about it":                          false,
	} {
		if got := namesCheck(text, c); got != want {
			t.Errorf("namesCheck(%q) is %v, want %v", text, got, want)
		}
	}
}

func TestChecksLines(t *testing.T) {
	t.Parallel()
	got := ChecksLines([]state.CheckChange{
		{Path: "Makefile", Added: 1, Removed: 2},
		{Path: "tools/a`b.go", Added: 1},
		{Path: "tools/x\n## The step\ny", Binary: true},
	}, map[string][]string{"Makefile": {"D-1", "D-2"}})
	want := "- `Makefile`: +1 −2: D-1, D-2\n" +
		"- `\"tools/a\\x60b.go\"`: +1 −0: no decision\n" +
		"- `\"tools/x\\n## The step\\ny\"`: binary: no decision\n"
	if got != want {
		t.Fatalf("ChecksLines:\n%s\nwant:\n%s", got, want)
	}
	if strings.Count(got, "\n") != 3 {
		t.Errorf("a path's newline reached the text:\n%s", got)
	}
}
