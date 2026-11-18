package runner

import (
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

func TestTheMedians(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }
	entries := []Entry{
		{Time: at(0), Item: "T-1", Step: "build", Attempt: 1, CostUSD: 1, Seconds: 10, Outcome: "retry"},
		{Time: at(1), Item: "T-1", Step: "build", Attempt: 2, CostUSD: 0.5, Seconds: 5, Outcome: "advanced"}, // one run: $1.50
		{Time: at(2), Item: "T-2", Step: "build", Attempt: 1, CostUSD: 4, Seconds: 40, Outcome: "advanced"},
		{Time: at(3), Item: "T-3", Step: "build", Attempt: 1, CostUSD: 0, Outcome: "stuck", APIStatus: 429}, // refused: left out
		{Time: at(4), Item: "T-3", Step: "build", Attempt: 1, CostUSD: 2, Seconds: 20, Outcome: "advanced"},
		{Time: at(5), Item: "-", Step: "wait", Attempt: 1, Outcome: "waited", Seconds: 900, Wait: &Wait{Reason: WaitBudget}},
		{Time: at(6), Item: "BUG-1", Step: "build", Attempt: 1, CostUSD: 1, Seconds: 30, Outcome: "advanced"},
		{Time: at(7), Item: "BUG-2", Step: "build", Attempt: 1, CostUSD: 3, Seconds: 50, Outcome: "advanced"},
		{Time: at(8), Item: "X-9", Step: "ship", Attempt: 1, CostUSD: 7, Seconds: 70, Outcome: "advanced"}, // no item: every kind only
	}
	kinds := map[string]string{"T-1": "feature", "T-2": "feature", "T-3": "feature", "BUG-1": "bug", "BUG-2": "bug"}
	m := NewMedians(entries, kinds)
	for _, c := range []struct {
		kind, step  string
		cost, secs  float64
		fromAll, ok bool
	}{
		{"feature", "build", 2, 20, false, true}, // odd: 1.5, 2, 4
		{"bug", "build", 2, 40, false, true},     // even: (1+3)/2
		{"chore", "build", 2, 30, true, true},    // every kind: $1, 1.5, 2, 3, 4; 15, 20, 30, 40, 50 s
		{"feature", "ship", 7, 70, true, true},
		{"feature", "plan", 0, 0, true, false},
	} {
		cost, secs, fromAll, ok := m.Of(c.kind, c.step)
		if cost != c.cost || secs != c.secs || fromAll != c.fromAll || ok != c.ok {
			t.Errorf("%s %s: %v %v %v %v, want %v %v %v %v", c.kind, c.step, cost, secs, fromAll, ok, c.cost, c.secs, c.fromAll, c.ok)
		}
	}
}

func TestTheDueDatesPlaceTheQueueAgainstTheBudgets(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	// A ship has cost $3 and ten minutes, two days ago.
	entries := []Entry{{Time: now.Add(-48 * time.Hour), Item: "T-8", Step: "ship", Attempt: 1, CostUSD: 3, Seconds: 600, Outcome: "advanced"}}
	kinds := map[string]string{"T-8": "feature", "T-1": "feature", "T-2": "feature"}
	list := []state.State{{ID: "T-2", State: state.Verified, Next: "sf-ship"}, {ID: "T-1", State: state.Verified, Next: "sf-ship", Branch: "feat/T-1-x"}, {ID: "T-5", State: state.Done}}
	a := &adapter.Adapter{Budget: adapter.Budget{HourlyUSD: 5}}
	a.Defaults()
	est := Estimates(entries, list, kinds, a, now)
	// T-1 is in flight: first, now to +10m. T-2's $3 has no room beside
	// T-1's until T-1's leaves the hour: +60m, then ten minutes.
	if e := est["T-1"]; e == nil || e.CostUSD != 3 || !e.Due.Equal(now.Add(10*time.Minute)) {
		t.Errorf("T-1 %+v, want $3 due at +10m", e)
	}
	if e := est["T-2"]; e == nil || !e.Due.Equal(now.Add(70*time.Minute)) {
		t.Errorf("T-2 %+v, want due at +70m", e)
	}
	if est["T-5"] != nil {
		t.Errorf("a done item has an estimate: %+v", est["T-5"])
	}
	t.Run("with no budget only the seconds count", func(t *testing.T) {
		a.Budget = adapter.Budget{}
		if e := Estimates(entries, list, kinds, a, now)["T-2"]; !e.Due.Equal(now.Add(20 * time.Minute)) {
			t.Errorf("T-2 due %v, want +20m", e.Due)
		}
	})
}

func TestThePassPath(t *testing.T) {
	t.Parallel()
	a := &adapter.Adapter{}
	a.Defaults()
	for _, c := range []struct {
		s    state.State
		kind string
		want []string
	}{
		{state.State{State: state.Ready, Next: "sf-judge-spec"}, "feature", []string{"judge-spec", "plan", "build", "judge-tests", "ship"}},
		{state.State{State: state.Ready, Next: "sf-plan"}, "feature", []string{"plan", "build", "judge-tests", "ship"}},
		{state.State{State: state.Claimed, Next: "sf-build"}, "bug", []string{"build", "judge-tests", "ship"}},
		{state.State{State: state.Questioned}, "feature", []string{"judge-questions", "build", "judge-tests", "ship"}},
		{state.State{State: state.Built}, "feature", []string{"judge-tests", "ship"}},
		{state.State{State: state.Conflicted}, "feature", []string{"ship"}},
		{state.State{State: state.Shipped}, "feature", []string{}},
		{state.State{State: state.Proposed}, "", []string{"judge-owner"}},
	} {
		got, ok := PassPath(c.s, c.kind, a)
		if !ok || len(got) != len(c.want) {
			t.Errorf("%s %s: %v, want %v", c.s.State, c.kind, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s %s: %v, want %v", c.s.State, c.kind, got, c.want)
			}
		}
	}
	for _, s := range []state.Name{state.Done, state.Parked, state.NeedsPerson, state.Unready} {
		if _, ok := PassPath(state.State{State: s}, "feature", a); ok {
			t.Errorf("%s has a pass path", s)
		}
	}
	a.Judges = []string{}
	if got, _ := PassPath(state.State{State: state.Built}, "feature", a); len(got) != 1 || got[0] != "ship" {
		t.Errorf("built with no tests judge: %v, want [ship]", got)
	}
}
