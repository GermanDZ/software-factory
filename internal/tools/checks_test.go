package tools

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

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
