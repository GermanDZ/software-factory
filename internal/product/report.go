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
