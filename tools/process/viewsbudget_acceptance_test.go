package process

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"
)

// T-137's acceptance test, written before the build from the item and its
// plan: the budget of the architecture views, in bytes. A section is
// measured as a brief cuts it (D-260): from its ## line to the next heading
// of level 1 or 2 outside a fence, trailing blanks trimmed. A section or a
// row that needs more is a decision that raises the number.
const (
	t137SectionMax = 12000 // a ## section of a view
	t137RowMax     = 600   // a row of the package map, without its newline
	t137DevView    = "docs/architecture/development-view.md"
)

var t137Views = []string{t137DevView, "docs/architecture/logical-view.md", "docs/architecture/process-view.md"}

var (
	t137Heading   = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)[ \t#]*$`)
	t137Fence     = regexp.MustCompile("^(`{3,}|~{3,})")
	t137Delimiter = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	t137Backticks = regexp.MustCompile("`([^`]+)`")
)

type t137Section struct{ name, text string }

// t137Sections is every ## section of doc, in order, two of one name both.
// A fence left open is an error: it would hide every heading after it.
func t137Sections(doc string) ([]t137Section, error) {
	var out []t137Section
	var name string
	var body strings.Builder
	open := false
	flush := func() {
		if open {
			out = append(out, t137Section{name, strings.TrimRight(body.String(), " \t\r\n")})
		}
		body.Reset()
		open = false
	}
	fence := ""
	for _, line := range strings.SplitAfter(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
		} else if f := t137Fence.FindString(trimmed); f != "" {
			fence = f
		} else if m := t137Heading.FindStringSubmatch(strings.TrimRight(line, "\r\n")); m != nil && len(m[1]) <= 2 {
			flush()
			open, name = len(m[1]) == 2, m[2]
		}
		if open {
			body.WriteString(line)
		}
	}
	flush()
	if fence != "" {
		return nil, fmt.Errorf("a %s fence is never closed", fence)
	}
	return out, nil
}

// t137SectionProblems names each ## section of the view at path that is over
// the section budget.
func t137SectionProblems(path, doc string) []string {
	secs, err := t137Sections(doc)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", path, err)}
	}
	if len(secs) == 0 {
		return []string{path + " has no ## section to measure"}
	}
	var out []string
	for _, s := range secs {
		if n := len(s.text); n > t137SectionMax {
			out = append(out, fmt.Sprintf("%s: section %q is %d bytes, over %d: move its detail to the doc comment of the code it describes, or to a scenario", path, s.name, n, t137SectionMax))
		}
	}
	return out
}

// t137RowProblems names the packages of each package map row of the
// development view that is over the row budget. A row is any line of a table
// after its header and delimiter, up to a blank line.
func t137RowProblems(doc string) []string {
	secs, err := t137Sections(doc)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", t137DevView, err)}
	}
	var out []string
	rows := 0
	for _, s := range secs {
		if s.name != "Package map" {
			continue
		}
		inTable := false
		for _, line := range strings.Split(s.text, "\n") {
			switch {
			case strings.TrimSpace(line) == "":
				inTable = false
			case !inTable:
				inTable = strings.Contains(line, "|") && t137Delimiter.MatchString(line)
			default:
				rows++
				if len(line) <= t137RowMax {
					continue
				}
				cell, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
				var names []string
				for _, m := range t137Backticks.FindAllStringSubmatch(cell, -1) {
					names = append(names, m[1])
				}
				if len(names) == 0 {
					names = []string{fmt.Sprintf("(no package named: %.60q)", line)}
				}
				out = append(out, fmt.Sprintf("%s: the package map row of %s is %d bytes, over %d: move its detail to the package's doc comments", t137DevView, strings.Join(names, ", "), len(line), t137RowMax))
			}
		}
	}
	if rows == 0 {
		return []string{t137DevView + " has no ## Package map with rows to measure"}
	}
	return out
}

// t137Pad is s filled with fill to exactly n bytes.
func t137Pad(t *testing.T, s, fill string, n int) string {
	t.Helper()
	if left := n - len(s); left < 0 || left%len(fill) != 0 {
		t.Fatalf("cannot fill %d bytes to %d with %q", len(s), n, fill)
	}
	return s + strings.Repeat(fill, (n-len(s))/len(fill))
}

// t137Expect holds problems to one per entry of want, in order, each holding
// all of its entry's strings.
func t137Expect(t *testing.T, problems []string, want ...[]string) {
	t.Helper()
	if len(problems) != len(want) {
		t.Fatalf("%d problems, want %d:\n%s", len(problems), len(want), strings.Join(problems, "\n"))
	}
	for i, parts := range want {
		for _, p := range parts {
			if !strings.Contains(problems[i], p) {
				t.Errorf("problem %q does not name %q", problems[i], p)
			}
		}
	}
}

func TestAcceptanceT137ViewsBudget(t *testing.T) {
	t.Parallel()

	t.Run("T-137 AC-1: a ## section of the development, logical or process view over 12,000 bytes fails, naming the file, the section and its size, and none is on this tree", func(t *testing.T) {
		for _, view := range t137Views {
			for _, p := range t137SectionProblems(view, readDoc(t, view)) {
				t.Error(p)
			}
		}

		for _, view := range t137Views {
			t.Run("the limit in "+view, func(t *testing.T) {
				doc := func(n int) string {
					return "# View\n\n## Before\n\nshort\n\n" + t137Pad(t, "## The long one\n\n", "x", n) + "\n\n## After\n\nshort\n"
				}
				t137Expect(t, t137SectionProblems(view, doc(12000)))
				t137Expect(t, t137SectionProblems(view, doc(12001)), []string{view, "The long one", "12001"})
			})
		}
		t.Run("the last section, and every section over", func(t *testing.T) {
			doc := t137Pad(t, "## One\n", "x", 12001) + "\n" + t137Pad(t, "## Two\n", "x", 13000) + "\n"
			t137Expect(t, t137SectionProblems("v.md", doc), []string{"v.md", "One", "12001"}, []string{"v.md", "Two", "13000"})
		})
		t.Run("bytes are counted, not characters", func(t *testing.T) {
			t137Expect(t, t137SectionProblems("v.md", t137Pad(t, "## Wide\n", "é", 12002)), []string{"Wide", "12002"})
		})
		t.Run("a ### part counts toward its ##", func(t *testing.T) {
			doc := "## Whole\n" + strings.Repeat("a", 7000) + "\n### Part\n" + strings.Repeat("b", 7000) + "\n"
			t137Expect(t, t137SectionProblems("v.md", doc), []string{"v.md", "Whole", "14019"})
		})
		t.Run("a ## line inside a fence starts no section", func(t *testing.T) {
			for _, fence := range []string{"```", "~~~", "````"} {
				doc := "## Fenced\n" + fence + "\n" + strings.Repeat("a", 7000) + "\n## not a heading\n" + strings.Repeat("b", 7000) + "\n" + fence + "\n"
				t137Expect(t, t137SectionProblems("v.md", doc), []string{"v.md", "Fenced"})
			}
		})
		t.Run("a view with nothing to measure fails", func(t *testing.T) {
			for _, doc := range []string{"", "# View\n\nprose\n", "## Open\n```\n## Hidden\n"} {
				t137Expect(t, t137SectionProblems("v.md", doc), []string{"v.md"})
			}
		})
		t.Run("a section is what a brief copies", func(t *testing.T) {
			for _, view := range t137Views {
				doc := readDoc(t, view)
				secs, err := t137Sections(doc)
				if err != nil {
					t.Fatalf("%s: %v", view, err)
				}
				seen := map[string]bool{}
				for _, s := range secs {
					// The brief finds the first of two headings of one name.
					if seen[s.name] {
						continue
					}
					seen[s.name] = true
					if cut, ok := brief.Heading([]byte(doc), s.name); !ok || cut != s.text {
						t.Errorf("%s: section %q measures %d bytes, a brief copies %d (found: %v)", view, s.name, len(s.text), len(cut), ok)
					}
				}
			}
		})
	})

	t.Run("T-137 AC-2: a row of the development view's package map over 600 bytes fails, naming the package, and none is on this tree", func(t *testing.T) {
		for _, p := range t137RowProblems(readDoc(t, t137DevView)) {
			t.Error(p)
		}

		const head = "# Development view\n\n## Package map\n\n| Package | Holds | Main types and functions |\n|---|---|---|\n"
		const short = "| `internal/short` | Little. | `Of` |\n"
		row := func(cell, fill string, n int) string {
			return t137Pad(t, "| "+cell+" | ", fill, n-2) + " |\n"
		}
		t.Run("the limit", func(t *testing.T) {
			t137Expect(t, t137RowProblems(head+short+row("`internal/long`", "x", 600)+short))
			got := t137RowProblems(head + short + row("`internal/long`", "x", 601) + short)
			t137Expect(t, got, []string{"internal/long", "601"})
			if strings.Contains(got[0], "internal/short") {
				t.Errorf("problem %q names a package whose row fits", got[0])
			}
		})
		t.Run("the first and the last row", func(t *testing.T) {
			doc := head + row("`internal/first`", "x", 700) + short + strings.TrimSuffix(row("`internal/last`", "x", 800), "\n")
			t137Expect(t, t137RowProblems(doc), []string{"internal/first", "700"}, []string{"internal/last", "800"})
		})
		t.Run("every package of a row that names several", func(t *testing.T) {
			t137Expect(t, t137RowProblems(head+row("`cmd/one`, `cmd/two`, `cmd/three`", "x", 601)), []string{"cmd/one", "cmd/two", "cmd/three"})
		})
		t.Run("bytes are counted, not characters", func(t *testing.T) {
			t137Expect(t, t137RowProblems(head+row("`a/b`", "é", 602)), []string{"a/b", "602"})
		})
		t.Run("a long row of another section is not a package's", func(t *testing.T) {
			other := "\n## Test layers\n\n| Layer | Where |\n|---|---|\n" + row("`internal/elsewhere`", "x", 900)
			t137Expect(t, t137RowProblems(head+short+other))
		})
		t.Run("a map with nothing to measure fails", func(t *testing.T) {
			for _, doc := range []string{"", "## Packages\n\n" + short, head, "## Package map\n\nprose\n"} {
				got := t137RowProblems(doc)
				t137Expect(t, got, []string{t137DevView, "Package map"})
			}
		})
	})
}
