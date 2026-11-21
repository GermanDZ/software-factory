package outcome

import (
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Observed is how one observed judge's verdicts held on the items merged
// while the adapter at their merge observed it (T-050, D-126 §6): how many
// it failed and how many of those were reworked, how many it passed and how
// many of those were reworked.
type Observed struct {
	Judge          string `json:"judge"`
	Failed         int    `json:"failed"`
	FailedReworked int    `json:"failed_reworked"`
	Passed         int    `json:"passed"`
	PassedReworked int    `json:"passed_reworked"`
}

// ObservedRows counts, for each row, the judges the adapter at the row's
// merge commit observes: an adapter missing there, or one that does not
// parse, counts the row for no judge. The verdict counted is the one at
// the merge that holds at the merged head (the merge's second parent, else
// the merge): the tests verdict while the branch's own work is the judged
// one against the merge's first parent, the spec verdict by
// Engine.SpecCurrent. A pass or a fail counts; any other value, and a
// verdict that does not hold, does not. Judges come in
// adapter.ObservableJudges order, only those observed at some merge.
func ObservedRows(e *state.Engine, rows []Row) []Observed {
	counts := map[string]*Observed{}
	for _, r := range rows {
		b, ok := e.Show(r.Merge, adapter.DefaultPath)
		if !ok {
			continue
		}
		a, err := adapter.Parse(b, adapter.DefaultPath)
		if err != nil {
			continue
		}
		head, first := r.Merge, ""
		if p, err := git(e.Root, "rev-parse", "--verify", "--quiet", r.Merge+"^2"); err == nil && strings.TrimSpace(p) != "" {
			head = strings.TrimSpace(p)
			if f, err := git(e.Root, "rev-parse", r.Merge+"^1"); err == nil {
				first = strings.TrimSpace(f)
			}
		}
		for _, j := range adapter.ObservableJudges {
			if !a.Observes(j) {
				continue
			}
			o := counts[j]
			if o == nil {
				o = &Observed{Judge: j}
				counts[j] = o
			}
			v, ok := e.Verdict(r.Merge, r.ID, j)
			if !ok {
				continue
			}
			var holds bool
			switch {
			case j == "spec":
				holds = e.SpecCurrent(v.SHA, head, r.ID)
			case first != "":
				holds = e.OwnWorkUnchangedAgainst(v.SHA, head, first)
			default:
				// One parent (a fast-forward): the branch's own commits
				// are the base's, so only an unchanged tree holds.
				sha := strings.ToLower(strings.TrimSpace(v.SHA))
				holds = e.IsCommit(sha) && e.WorkUnchangedSince(sha, head)
			}
			if !holds {
				continue
			}
			rw := len(r.Reworked) > 0
			switch strings.ToLower(strings.TrimSpace(v.Verdict)) {
			case "fail":
				o.Failed++
				if rw {
					o.FailedReworked++
				}
			case "pass":
				o.Passed++
				if rw {
					o.PassedReworked++
				}
			}
		}
	}
	out := []Observed{}
	for _, j := range adapter.ObservableJudges {
		if o := counts[j]; o != nil {
			out = append(out, *o)
		}
	}
	return out
}
