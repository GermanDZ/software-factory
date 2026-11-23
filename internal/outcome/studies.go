package outcome

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/product"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Study is what became of one study's findings (T-081): the findings its
// report on the base lists, how many an item on the base names (taken),
// how many of the rest the report marks declined, and how many are
// neither, so Taken + Declined + Neither == Findings; then the base's
// items naming one of them, and how many of those are done, parked and
// reworked (a fix commit naming the item after its merge, D-025).
type Study struct {
	Date     string `json:"date"`
	Report   string `json:"report"`
	Findings int    `json:"findings"`
	Taken    int    `json:"taken"`
	Declined int    `json:"declined"`
	Neither  int    `json:"neither"`
	Items    int    `json:"items"`
	Done     int    `json:"done"`
	Parked   int    `json:"parked"`
	Reworked int    `json:"reworked"`
}

// Stray is an item whose finding counts for no study: one only on a
// branch, or one naming a finding no report on the base holds.
type Stray struct {
	Item    string `json:"item"`
	Finding string `json:"finding"`
	Reason  string `json:"reason"`
}

// The reasons a Stray gives.
const (
	StrayNotOnBase = "not on the base"
	StrayNoFinding = "names no finding of the base's reports"
)

// studyDateRe is a study's directory name, as the runner names it.
var studyDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// findingKey is an item's finding with its F-n by its whole number, so
// 2026-12-01/F-03 and 2026-12-01/F-3 are one key; "" when it is none.
func findingKey(f string) string {
	m := items.FindingRe.FindStringSubmatch(f)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return ""
	}
	return m[1] + "/F-" + strconv.Itoa(n)
}

// Studies reads every study report on the base, <product.dir>/studies/<date>/report.md
// at the engine's base, and counts its findings against the items the
// base holds and the rows (T-081). With no product: in the adapter, or no
// report on the base, it returns nothing, strays included, so the report
// prints what it printed before. Items are read at the base only: an
// item only a branch names a finding for is a stray, as is a base item
// whose finding no report holds; neither counts for a study. Findings are
// read by product.Findings: headings and the declined: prefix, never what
// they say (D-001).
func Studies(e *state.Engine, rows []Row) ([]Study, []Stray, error) {
	if e.Adapter.Product == nil {
		return nil, nil, nil
	}
	base := e.Adapter.Base
	dir := strings.TrimSuffix(e.Adapter.Product.Dir, "/") + "/studies"
	// Each directory under <dir>/studies at the base, by its full path;
	// none when the directory is not there.
	ls, err := git(e.Root, "ls-tree", "-d", "--name-only", "-z", base, "--", dir+"/")
	if err != nil {
		return nil, nil, err
	}
	reworked := map[string]bool{}
	for _, r := range rows {
		if len(r.Reworked) > 0 {
			reworked[r.ID] = true
		}
	}
	var dates []string
	for _, name := range strings.Split(ls, "\x00") {
		name = strings.TrimPrefix(name, dir+"/")
		if studyDateRe.MatchString(name) {
			dates = append(dates, name)
		}
	}
	sort.Strings(dates)

	// Every finding of every report: key → declined.
	type found struct {
		study    int
		declined bool
	}
	all := map[string]found{}
	var studies []Study
	for _, d := range dates {
		path := dir + "/" + d + "/report.md"
		b, ok := e.Show(base, path)
		if !ok {
			continue
		}
		s := Study{Date: d, Report: path}
		for _, f := range product.Findings(b) {
			all[d+"/"+f.ID] = found{len(studies), f.Declined}
			s.Findings++
		}
		studies = append(studies, s)
	}
	if len(studies) == 0 {
		return nil, nil, nil
	}

	ids := make([]string, 0, len(e.BaseItems))
	for id := range e.BaseItems {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var strays []Stray
	taken := map[string]bool{}
	for _, id := range ids {
		it := e.BaseItems[id]
		if it.Finding == "" {
			continue
		}
		key := findingKey(it.Finding)
		f, ok := all[key]
		if !ok {
			strays = append(strays, Stray{Item: id, Finding: it.Finding, Reason: StrayNoFinding})
			continue
		}
		taken[key] = true
		s := &studies[f.study]
		s.Items++
		switch it.Status {
		case "done":
			s.Done++
		case "parked":
			s.Parked++
		}
		if reworked[id] {
			s.Reworked++
		}
	}
	for key, f := range all {
		s := &studies[f.study]
		switch {
		case taken[key]:
			s.Taken++
		case f.declined:
			s.Declined++
		default:
			s.Neither++
		}
	}

	// An item whose finding only a branch holds: an unmerged filing, or a
	// branch's own edit to the base's item.
	ids = ids[:0]
	for id := range e.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		f := e.Items[id].Finding
		if f == "" {
			continue
		}
		if b, ok := e.BaseItems[id]; ok && b.Finding == f {
			continue
		}
		strays = append(strays, Stray{Item: id, Finding: f, Reason: StrayNotOnBase})
	}
	sort.SliceStable(strays, func(i, j int) bool { return strays[i].Item < strays[j].Item })
	return studies, strays, nil
}
