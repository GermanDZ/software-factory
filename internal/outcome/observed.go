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
		// The merged head is the merge's second parent, or the commit
		// itself with one (a squash, a rebase, a fast-forward); its work
		// is read against the merge's first parent.
		head, first := r.Merge, ""
		if p, err := git(e.Root, "rev-parse", "--verify", "--quiet", r.Merge+"^2"); err == nil && strings.TrimSpace(p) != "" {
			head = strings.TrimSpace(p)
		}
		if f, err := git(e.Root, "rev-parse", "--verify", "--quiet", r.Merge+"^1"); err == nil {
			first = strings.TrimSpace(f)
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
			sha := strings.ToLower(strings.TrimSpace(v.SHA))
			switch {
			case j == "spec":
				holds = e.SpecCurrent(v.SHA, head, r.ID)
			case !e.IsCommit(sha):
			case first == "" || ancestor(e.Root, sha, first):
				// The judged commit is already on the base's line (a
				// fast-forward): the branch's own work since it is the
				// tree's change, so only an unchanged tree holds.
				holds = e.WorkUnchangedSince(sha, head)
			default:
				holds = e.OwnWorkUnchangedAgainst(sha, head, first)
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

// ancestor says whether commit a is an ancestor of b; a and b are hex
// shas the caller checked, never a verdict's text as written.
func ancestor(dir, a, b string) bool {
	_, err := git(dir, "merge-base", "--is-ancestor", a, b)
	return err == nil
}
