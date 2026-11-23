package product

import (
	"reflect"
	"slices"
	"testing"
)

func TestReportMissing(t *testing.T) {
	t.Parallel()
	p := Product{Journeys: []Journey{
		{ID: "J-01", Personas: []string{"owner", "reviewer"}, Expectations: []Expectation{{ID: "E-1"}, {ID: "E-02"}}},
		{ID: "J-02", Personas: []string{"owner"}, Expectations: []Expectation{{ID: "E-1"}}},
	}}
	all := []string{"J-01 owner E-1", "J-01 owner E-02", "J-01 reviewer E-1", "J-01 reviewer E-02", "J-02 owner E-1"}
	full := "## Expectations\n\n| Journey | Persona | Expectation | Kind | Walks | Data | Last study |\n|---|---|---|---|---|---|---|\n" +
		"| J-01 | owner | E-1 | outcome | met | x | new |\n| J-01 | owner | E-2 | experience | met | - | new |\n" +
		"| J-01 | reviewer | E-1 | outcome | met | x | new |\n| J-01 | reviewer | E-2 | experience | met | - | new |\n" +
		"| J-02 | owner | E-1 | experience | met | - | new |\n"
	for _, c := range []struct {
		name, report string
		want         []string
	}{
		{"every row", full, nil},
		{"nothing", "", all},
		{"only a header and a separator", "| Journey | Persona | Expectation |\n|---|---|---|\n", all},
		{"E-01 reads E-1, and spaces and extra cells are passed over", "|J-01|owner|E-01|\n|  J-01  |  owner | E-2 | a | b | c | d | e |\n", []string{"J-01 reviewer E-1", "J-01 reviewer E-02", "J-02 owner E-1"}},
		{"a row in another table counts by its keys alone", full[:len(full)-len("| J-02 | owner | E-1 | experience | met | - | new |\n")] + "\n## Seen once\n\n| J-02 | owner | E-1 |\n", nil},
		{"a missing persona", "| J-01 | owner | E-1 |\n| J-01 | owner | E-2 |\n| J-02 | owner | E-1 |\n", []string{"J-01 reviewer E-1", "J-01 reviewer E-02"}},
		{"a persona the journey does not name, or E-10, keys nothing", "| J-02 | reviewer | E-1 |\n| J-02 | owner | E-10 |\n| J-1 | owner | E-1 |\n", all},
		{"E-02 in the journey is keyed by E-2, and named as the journey spells it", "|J-01|owner|E-1|\n|J-01|owner|E-2|\n|J-01|reviewer|E-1|\n|J-01|reviewer|E-2|\n|J-02|owner|E-1|\n", nil},
		{"backticks and emphasis around a key are passed over", "| `J-01` | **owner** | `E-1` |\n| J-01 | owner | E-2 |\n| J-01 | reviewer | E-1 |\n| J-01 | reviewer | E-2 |\n| J-02 | owner | *E-1* |\n", nil},
		{"a line not starting with | is no row", "J-02 | owner | E-1 |\n", all},
	} {
		if got := ReportMissing([]byte(c.report), p); !slices.Equal(got, c.want) {
			t.Errorf("%s: missing %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFindings(t *testing.T) {
	t.Parallel()
	report := "# Study\n\n## What was walked\n\n### F-9: not a finding, before the section\n\n" +
		"## Findings\n\n### F-1: one\n\nText.\n\n### `F-02`: two\n\n- declined: not ours\n\n" +
		"### **F-3**\n\n```markdown\n### F-8: inside a fence\ndeclined: no\n```\n\nPlain text saying declined: elsewhere.\n\n" +
		"### F-4 four\n\n**Declined:** later\n\n### F-x: no number\n\ndeclined: orphan\n\n### F-1: again\n\n" +
		"## Seen once\n\n### F-7: a note\n\ndeclined: no\n"
	got := Findings([]byte(report))
	want := []Finding{{"F-1", false}, {"F-2", true}, {"F-3", false}, {"F-4", true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Findings = %+v, want %+v", got, want)
	}
	if got := Findings([]byte("## Expectations\n\n| J-01 | owner | E-1 |\n")); len(got) != 0 {
		t.Errorf("a report with no findings: %+v", got)
	}
}

func TestFindingsMarkdownForms(t *testing.T) {
	t.Parallel()
	report := "## **Findings** ##\n\n### F-1: one\n\n#### Evidence\n\nWalks.\n\n*Declined*: out of scope\n\n" +
		"### F-2: two\n\n+ declined: no\n\n### F-3: three\n\n1. declined: no\n\n" +
		"### F-4: four\n\n    ### F-9: an indented example\n    declined: not this\n\n#tag declined: no\n\n## Seen once\n"
	got := Findings([]byte(report))
	want := []Finding{{"F-1", true}, {"F-2", true}, {"F-3", true}, {"F-4", false}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Findings = %+v, want %+v", got, want)
	}
	if got := Findings([]byte("## Findings (2)\n\n### F-1: one\n")); len(got) != 1 {
		t.Errorf("## Findings (2): %+v", got)
	}
}
