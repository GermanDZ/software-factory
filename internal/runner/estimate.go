package runner

// Estimates (T-032, D-062): each open item's cost is the sum of the run
// log's median cost of each step on its pass path to done, for items of
// its kind; its due date places the queue, in the run's order, against the
// adapter's hourly and daily budgets from now. Arithmetic over the run
// log, never a grade and never state: factory status recomputes it every
// time (D-001, D-013).

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// ItemEstimate is one open item's estimate: a floor, not a forecast, since
// only the pass path is summed.
type ItemEstimate struct {
	CostUSD float64 `json:"cost_usd"`
	// Seconds sums the steps' median session seconds.
	Seconds float64 `json:"seconds"`
	// Due is when the last step would end, the queue placed against the
	// budgets from now.
	Due time.Time `json:"due"`
	// Steps is the pass path, by step name.
	Steps []string `json:"steps"`
	// AllKinds lists the steps whose median came from every kind, the
	// item's kind having no run of them (or none at all, counted $0).
	AllKinds []string `json:"all_kinds,omitempty"`
}

// PassPath is the steps from s to done for an item of kind, on the pass
// path only: no spec fail, refutation or send-back, and a plan with no
// questioned (D-062). A judge the adapter does not run is left out. ok is
// false for a state no step moves on (done, parked, needs-person, unready,
// a judged or decided decision).
func PassPath(s state.State, kind string, a *adapter.Adapter) (path []string, ok bool) {
	var plan []string
	if !slices.Contains(a.SkipPlanKinds, kind) {
		plan = []string{"plan"}
	}
	tail := []string{"build"}
	if a.Runs("tests") {
		tail = append(tail, "judge-tests")
	}
	tail = append(tail, "ship")
	cat := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	switch s.State {
	case state.Ready, state.Claimed:
		switch s.Next {
		case "sf-judge-spec", "sf-revise-item":
			return cat([]string{strings.TrimPrefix(s.Next, "sf-")}, plan, tail), true
		case "sf-build":
			return tail, true
		}
		return cat(plan, tail), true
	case state.Blocked, state.Filing:
		var spec []string
		if a.Runs("spec") {
			spec = []string{"judge-spec"}
		}
		return cat(spec, plan, tail), true
	case state.Questioned:
		return cat([]string{"judge-questions"}, tail), true
	case state.NeedsOwner:
		if a.Runs("owner") {
			return cat([]string{"judge-owner"}, tail), true
		}
		return nil, false
	case state.Planned, state.Building, state.Refuted, state.Commented:
		return tail, true
	case state.Built:
		return tail[1:], true
	case state.Verified, state.Conflicted:
		return []string{"ship"}, true
	case state.Shipped:
		return []string{}, true // waits on the merge: $0
	case state.Proposed:
		return []string{"judge-owner"}, true
	}
	return nil, false
}

// Estimates gives each item of list a step can move on its estimate,
// placing them in the run's order (in-flight items whose next is a
// session's first, then the rest in list's order) against the adapter's
// hourly and daily budgets from now: each step starts at the first time
// both windows, the run log's entries and the steps already placed in
// them, have room for its median cost, and ends after its median seconds.
// The account's usage is not read: status runs no outside command.
func Estimates(entries []Entry, list []state.State, kinds map[string]string, a *adapter.Adapter, now time.Time) map[string]*ItemEstimate {
	// A decision's runs are of the kind "decision": its id is no item's.
	kinds = maps.Clone(kinds)
	for _, e := range entries {
		if _, ok := kinds[e.Item]; !ok && isDecision(e.Item) {
			kinds[e.Item] = "decision"
		}
	}
	for _, s := range list {
		if isDecision(s.ID) {
			kinds[s.ID] = "decision"
		}
	}
	m := NewMedians(entries, kinds)
	var queue []state.State
	for _, s := range list {
		if s.Branch != "" && strings.HasPrefix(s.Next, "sf-") {
			queue = append(queue, s)
		}
	}
	for _, s := range list {
		if !(s.Branch != "" && strings.HasPrefix(s.Next, "sf-")) {
			queue = append(queue, s)
		}
	}
	placed := slices.Clone(entries)
	at := now
	out := map[string]*ItemEstimate{}
	for _, s := range queue {
		kind := kinds[s.ID]
		path, ok := PassPath(s, kind, a)
		if !ok {
			continue
		}
		est := &ItemEstimate{Steps: path}
		for _, step := range path {
			cost, secs, fromAll, _ := m.Of(kind, step)
			if fromAll {
				est.AllKinds = append(est.AllKinds, step)
			}
			est.CostUSD += cost
			est.Seconds += secs
			start, _ := windowOpen(placed, at, cost, a.Budget)
			placed = append(placed, Entry{Time: start, CostUSD: cost})
			at = start.Add(time.Duration(secs * float64(time.Second)))
		}
		est.Due = at
		out[s.ID] = est
	}
	return out
}

// KindsOf names each item the engine reads by its kind.
func KindsOf(e *state.Engine) map[string]string { return kindsOf(e) }

var decisionID = regexp.MustCompile(`^D-[0-9]+$`)

func isDecision(id string) bool { return decisionID.MatchString(id) }
