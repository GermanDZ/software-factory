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

// Findings are the report's findings in their order: each "### F-n"
// heading inside "## Findings", up to the next heading of level one or
// two, outside code fences, so a quoted template is no finding. A
// finding is declined when a line in its block, trimmed of spaces, a list
// mark and emphasis, starts "declined:". A second heading of the same
// number joins the first. It reads headings and that one prefix only,
// never the finding's text or the reason (D-001, T-081).
func Findings(report []byte) []Finding {
	var out []Finding
	at := map[string]int{}
	in, fenced, cur := false, false, -1
	for _, line := range strings.Split(string(report), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ") || t == "#" || t == "##" {
			in = strings.TrimSpace(strings.TrimLeft(t, "#")) == "Findings"
			cur = -1
			continue
		}
		if !in {
			continue
		}
		if strings.HasPrefix(t, "### ") {
			cur = -1
			head := strings.Trim(strings.NewReplacer("`", "", "*", "").Replace(t[4:]), "_ ")
			m := findingHeadRe.FindStringSubmatch(head)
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
			continue
		}
		if strings.HasPrefix(t, "#") {
			cur = -1
			continue
		}
		if cur >= 0 && strings.HasPrefix(strings.ToLower(strings.TrimLeft(t, "-*_>` ")), "declined:") {
			out[cur].Declined = true
		}
	}
	return out
}
