package product

import (
	"regexp"
	"strconv"
	"strings"
)

// reportExpectationRe is an expectation's cell in a study's report: E-n,
// compared by its whole number as Load compares a journey's (E-01 is E-1).
var reportExpectationRe = regexp.MustCompile(`^E-(\d+)$`)

// ReportMissing is every journey, persona and expectation of p that no
// table row of a study's report keys, written "J-01 owner E-2", in the
// order of the journeys, then each journey's personas, then its
// expectations, each named by the id Load gives it (T-080, D-140 §7). A row is a line starting with "|" whose
// first three cells, trimmed of spaces, backticks and emphasis, are a journey's id, one of its personas and
// one of its expectations' ids; any other line, the header and the
// separator included, is passed over. It reads no other cell and no
// finding: it says whether the rows are there, never what they say (D-001).
func ReportMissing(report []byte, p Product) []string {
	have := map[string]bool{}
	for _, line := range strings.Split(string(report), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.TrimPrefix(line, "|"), "|")
		if len(cells) < 3 {
			continue
		}
		have[rowKey(cell(cells[0]), cell(cells[1]), cell(cells[2]))] = true
	}
	var missing []string
	for _, j := range p.Journeys {
		for _, persona := range j.Personas {
			for _, x := range j.Expectations {
				if !have[rowKey(j.ID, persona, x.ID)] {
					missing = append(missing, j.ID+" "+persona+" "+x.ID)
				}
			}
		}
	}
	return missing
}

// cell is a key cell's text without spaces, code marks or emphasis, so
// `J-01` and **E-1** key as J-01 and E-1.
func cell(c string) string {
	return strings.Trim(strings.TrimSpace(c), "`*_ ")
}

// rowKey keys a row by its journey, its persona and its expectation's
// whole number, so E-01 and E-1 are one key on either side.
func rowKey(journey, persona, expectation string) string {
	if m := reportExpectationRe.FindStringSubmatch(expectation); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			expectation = "E-" + strconv.Itoa(n)
		}
	}
	return journey + " " + persona + " " + expectation
}

// Finding is one finding of a study's report: its id, F-n by its whole
// number, and whether a line in its block marks it declined (T-081).
type Finding struct {
	ID       string `json:"id"`
	Declined bool   `json:"declined"`
}

// findingHeadRe is a finding's heading text once trimmed: F-n, then the
// end, a colon or a space.
var findingHeadRe = regexp.MustCompile(`^F-(\d+)(?:$|[:\s])`)

// headingRe is a Markdown heading: at most three spaces, one to six #, then
// a space or the end; its level and its text.
var headingRe = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$`)

// listMarkRe is a list mark or quote at a line's start: -, *, +, >, or 1.
var listMarkRe = regexp.MustCompile(`^(?:[-*+>]|\d+[.)])\s+`)

// unmark drops code marks and emphasis, and a heading's closing #s.
func unmark(s string) string {
	s = strings.NewReplacer("`", "", "*", "").Replace(s)
	s = strings.TrimRight(strings.TrimSpace(s), "#")
	return strings.Trim(s, "_ \t")
}

// Findings are the report's findings in their order: each "### F-n"
// heading inside the "## Findings" section (its text starting with the
// word Findings), up to the next heading of level one or two, outside code
// fences and indented blocks, so a quoted template is no finding. A
// finding is declined when a line in its block, trimmed of a list mark and
// emphasis, starts "declined:" in any case. A second heading of the same
// number joins the first. It reads headings and that one prefix only,
// never the finding's text or the reason (D-001, T-081).
func Findings(report []byte) []Finding {
	var out []Finding
	at := map[string]int{}
	in, fenced, cur := false, false, -1
	for _, line := range strings.Split(strings.ReplaceAll(string(report), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced || strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") {
			continue
		}
		if h := headingRe.FindStringSubmatch(line); h != nil {
			level, text := len(h[1]), unmark(h[2])
			switch {
			case level <= 2:
				in = text == "Findings" || strings.HasPrefix(text, "Findings ")
				cur = -1
			case level == 3 && in:
				cur = -1
				m := findingHeadRe.FindStringSubmatch(text)
				if m == nil {
					continue
				}
				n, err := strconv.Atoi(m[1])
				if err != nil {
					continue
				}
				id := "F-" + strconv.Itoa(n)
				i, ok := at[id]
				if !ok {
					i = len(out)
					at[id] = i
					out = append(out, Finding{ID: id})
				}
				cur = i
			}
			continue
		}
		if !in || cur < 0 {
			continue
		}
		if strings.HasPrefix(strings.ToLower(unmark(listMarkRe.ReplaceAllString(t, ""))), "declined:") {
			out[cur].Declined = true
		}
	}
	return out
}
