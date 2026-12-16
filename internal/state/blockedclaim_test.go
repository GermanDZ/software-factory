package state

import (
	"slices"
	"strings"
	"testing"
)

// blockedRepo files T-2, which depends on T-1, on its filing branch
// docs/T-2-file with no pull request, while T-1 is pending on the base.
func blockedRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
	r.commit("items")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", "docs/T-2-file", "main")
	r.write("docs/work-items/T-2.md", item("T-2", "pending", "feature", "T-1", "AC-1"))
	r.commit("file T-2")
	r.git("push", "-q", "-u", "origin", "docs/T-2-file")
	r.git("switch", "-q", "main")
	return r
}

// blockedOn fails unless s reads blocked, waiting on T-1 alone.
func blockedOn(t *testing.T, s State) {
	t.Helper()
	if s.State != Blocked || !slices.Equal(s.Waiting, []string{"T-1"}) {
		t.Fatalf("want blocked waiting on T-1: state %s, next %s, waiting %v, branch %q, notes %v", s.State, s.Next, s.Waiting, s.Branch, s.Notes)
	}
	// The runner starts a session only for a next that is a step.
	if strings.HasPrefix(s.Next, "sf-") {
		t.Fatalf("a blocked item is routed to %s", s.Next)
	}
}

func TestBlockedClaim(t *testing.T) {
	t.Parallel()

	t.Run("BUG-046 AC-1: an item its filing branch claims reads blocked while a dependency is not done on the base", func(t *testing.T) {
		t.Parallel()
		r := blockedRepo(t)
		e := r.parsed("")
		s := r.state(e, "T-2")
		blockedOn(t, s)
		if s.Branch != "docs/T-2-file" {
			t.Errorf("branch %q, want docs/T-2-file", s.Branch)
		}
		if s.Next == "sf-judge-spec" {
			t.Errorf("a blocked item is routed to %s", s.Next)
		}
	})

	t.Run("BUG-046 AC-2: an item claimed by a branch with its spec verdict and plan but no work reads blocked and next skips it", func(t *testing.T) {
		t.Parallel()
		r := blockedRepo(t)
		r.git("switch", "-q", "docs/T-2-file")
		r.write("docs/work-items/T-2.md", item("T-2", "in-progress", "feature", "T-1", "AC-1"))
		r.commit("claim")
		blob := r.out("rev-parse", "HEAD:docs/work-items/T-2.md")
		r.write("docs/work-items/T-2/judgments/spec.md", "---\njudge: spec\nverdict: pass\nsha: "+blob+"\n---\n\nFine.\n")
		r.write("docs/work-items/T-2/plan.md", closedPlan)
		r.commit("spec judged, planned")
		r.git("push", "-q")
		r.git("switch", "-q", "main")

		e := r.parsed("judges: [spec, questions, tests]\n")
		blockedOn(t, r.state(e, "T-2"))

		// T-1 is ready on the base, T-2 blocked: next offers T-1, never T-2.
		next, err := e.NextReady()
		if err != nil {
			t.Fatal(err)
		}
		if next == nil || next.ID != "T-1" {
			t.Fatalf("next = %+v, want T-1", next)
		}
		q, err := e.Queue()
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range q {
			if s.ID == "T-2" {
				t.Errorf("the queue offers blocked T-2: %+v", s)
			}
		}

		// Once T-1 is done on the base the same branch reads planned: only
		// the dependency held it.
		r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1"))
		r.commit("T-1 done")
		r.git("push", "-q", "origin", "main")
		if s := r.state(r.parsed("judges: [spec, questions, tests]\n"), "T-2"); s.State != Planned {
			t.Fatalf("dependency done: state %s, want planned", s.State)
		}
	})

	t.Run("BUG-046 AC-3: an item whose branch holds work keeps its state and still names what it waits on", func(t *testing.T) {
		t.Parallel()
		r := blockedRepo(t)
		r.git("switch", "-q", "docs/T-2-file")
		r.write("docs/work-items/T-2.md", item("T-2", "in-progress", "feature", "T-1", "AC-1"))
		r.write("docs/work-items/T-2/plan.md", closedPlan)
		r.write("t2.go", "package x\n")
		r.commit("build starts")
		r.git("push", "-q")
		r.git("switch", "-q", "main")

		s := r.state(r.parsed("judges: [spec, questions, tests]\n"), "T-2")
		if s.State != Building || !slices.Equal(s.Waiting, []string{"T-1"}) {
			t.Fatalf("work started: state %s, waiting %v, want building waiting on T-1", s.State, s.Waiting)
		}

		r.git("switch", "-q", "docs/T-2-file")
		r.write("t2_test.go", "package x\n// t.Run(\"T-2 AC-1: works\")\n")
		r.commit("build ends")
		r.git("push", "-q")
		r.git("switch", "-q", "main")
		s = r.state(r.parsed("judges: [spec, questions, tests]\n"), "T-2")
		if s.State != Built || !slices.Equal(s.Waiting, []string{"T-1"}) {
			t.Fatalf("work built: state %s, waiting %v, want built waiting on T-1", s.State, s.Waiting)
		}
	})

	t.Run("BUG-046 AC-4: once the dependency is done on the base, the filed item reads claimed for the spec judge", func(t *testing.T) {
		t.Parallel()
		r := blockedRepo(t)
		blockedOn(t, r.state(r.parsed(""), "T-2"))
		r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1"))
		r.commit("T-1 done")
		r.git("push", "-q", "origin", "main")
		s := r.state(r.parsed(""), "T-2")
		if s.State != Claimed || s.Next != "sf-judge-spec" || len(s.Waiting) != 0 {
			t.Fatalf("dependency done: state %s, next %s, waiting %v, want claimed, sf-judge-spec", s.State, s.Next, s.Waiting)
		}
	})

	t.Run("a build stop on an item whose dependency is not done reads blocked, then the stop once the dependency is done (D-206)", func(t *testing.T) {
		t.Parallel()
		r := blockedRepo(t)
		r.git("switch", "-q", "docs/T-2-file")
		r.write("docs/work-items/T-2.md", item("T-2", "in-progress", "feature", "T-1", "AC-1"))
		r.commit("claim")
		blob := r.out("hash-object", "docs/work-items/T-2.md")
		r.write("docs/work-items/T-2/stop.md", stopRecord("spec-mismatch", blob, "AC-1 needs code T-1 adds (x.go:3)"))
		r.commit("docs(T-2): build stopped")
		r.git("push", "-q")
		r.git("switch", "-q", "main")
		blockedOn(t, r.state(r.parsed("judges: [spec, questions, tests]\n"), "T-2"))

		r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1"))
		r.commit("T-1 done")
		r.git("push", "-q", "origin", "main")
		s := r.state(r.parsed("judges: [spec, questions, tests]\n"), "T-2")
		if s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("dependency done: state %s, next %s, want unready, sf-revise-item", s.State, s.Next)
		}
	})
}
