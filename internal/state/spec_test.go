package state

import (
	"fmt"
	"testing"
)

const (
	specItem    = "docs/work-items/T-7.md"
	specBug     = "docs/work-items/BUG-7.md"
	specPath    = "docs/work-items/T-7/judgments/spec.md"
	specBugPath = "docs/work-items/BUG-7/judgments/spec.md"
)

func specVerdict(v, sha string, findings ...string) string {
	s := "---\njudge: spec\nverdict: " + v + "\nsha: " + sha + "\n---\n\n| Rubric point | Holds |\n|---|---|\n| testable from outside | see findings |\n\n## Findings\n\n"
	for _, f := range findings {
		s += "- " + f + "\n"
	}
	return s
}

// specRepo files a feature T-7 and a bug BUG-7 on the base, both with
// criteria, no branch and no plan.
func specRepo(t *testing.T) *repo {
	r := newRepo(t)
	r.write(specItem, item("T-7", "pending", "feature", "", "AC-1"))
	r.write(specBug, item("BUG-7", "pending", "bug", "", "AC-1"))
	r.commit("file")
	r.git("push", "-q", "origin", "main")
	return r
}

// onBase commits a file on main and pushes it.
func (r *repo) onBase(path, body string) {
	r.t.Helper()
	r.write(path, body)
	r.commit("base " + path)
	r.git("push", "-q", "origin", "main")
}

// claimT7 makes and pushes T-7's claim branch, its status edited as a claim
// edits it, and leaves the clone on it.
func (r *repo) claimT7() {
	r.t.Helper()
	r.git("switch", "-q", "-c", "feat/T-7-x")
	r.write(specItem, item("T-7", "in-progress", "feature", "", "AC-1"))
	r.commit("claim")
	r.git("push", "-q", "-u", "origin", "feat/T-7-x")
}

func (r *repo) onBranch(path, body string) {
	r.t.Helper()
	r.write(path, body)
	r.commit("edit " + path)
	r.git("push", "-q")
}

func TestSpecJudge(t *testing.T) {
	t.Parallel()
	t.Run("T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build", func(t *testing.T) {
		r := specRepo(t)
		for _, id := range []string{"T-7", "BUG-7"} {
			s := r.state(r.parsed(""), id)
			if s.State != Ready || s.Next != "sf-judge-spec" || !hasNote(s, "no spec verdict at the item's sha") {
				t.Fatalf("%s with no verdict: %+v", id, s)
			}
		}

		// A verdict at an older blob of the item is stale: it counts as none.
		old := r.out("hash-object", specItem)
		r.write(specItem, item("T-7", "pending", "feature", "", "AC-1", "AC-2"))
		r.commit("edit the criteria")
		r.onBase(specPath, specVerdict("pass", old))
		if s := r.state(r.parsed(""), "T-7"); s.State != Ready || s.Next != "sf-judge-spec" || !hasNote(s, "stale") {
			t.Fatalf("stale pass: %+v", s)
		}

		// A sha too short to pin anything, a verdict no judge writes, and a
		// file that does not parse all count as none and never fail the engine.
		cur := r.out("hash-object", specItem)
		for _, body := range []string{specVerdict("pass", cur[:6]), specVerdict("maybe", cur), "---\nverdict: [pass\n---\n"} {
			r.onBase(specPath, body)
			s, err := r.parsed("").Of("T-7")
			if err != nil || s.State != Ready || s.Next != "sf-judge-spec" {
				t.Fatalf("verdict %q: %+v, %v", body, s, err)
			}
		}

		// An adapter that does not run the spec judge keeps the usual route.
		for _, yml := range []string{"judges: [questions, tests]\n", "judges: []\n"} {
			e := r.parsed(yml)
			if s := r.state(e, "T-7"); s.State != Ready || s.Next != "sf-plan" || hasNote(s, "spec") {
				t.Fatalf("%sT-7: %+v", yml, s)
			}
			if s := r.state(e, "BUG-7"); s.State != Ready || s.Next != "sf-build" {
				t.Fatalf("%sBUG-7: %+v", yml, s)
			}
		}

		// A claimed item with no verdict on its branch is owed the judge too.
		r.claimT7()
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" || s.Branch != "feat/T-7-x" || !hasNote(s, "no spec verdict") {
			t.Fatalf("claimed, no verdict: %+v", s)
		}
	})

	t.Run("T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale", func(t *testing.T) {
		r := specRepo(t)
		r.onBase(specPath, specVerdict("pass", r.out("hash-object", specItem)))
		r.onBase(specBugPath, specVerdict("pass", r.out("hash-object", specBug)))
		if s := r.state(r.parsed(""), "T-7"); s.State != Ready || s.Next != "sf-plan" || !hasNote(s, "the spec judge passed") {
			t.Fatalf("T-7 passed on the base: %+v", s)
		}
		if s := r.state(r.parsed(""), "BUG-7"); s.State != Ready || s.Next != "sf-build" {
			t.Fatalf("BUG-7 passed on the base: %+v", s)
		}

		// The claim edits the status, so the base's verdict is stale on the branch.
		r.claimT7()
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" || !hasNote(s, "stale") {
			t.Fatalf("claimed after a pass at the base's blob: %+v", s)
		}
		r.onBranch(specPath, specVerdict("PASS", r.out("hash-object", specItem)))
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-plan" {
			t.Fatalf("claimed, pass at the branch's blob: %+v", s)
		}

		// An edit to the item's criteria makes the pass stale.
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" || !hasNote(s, "stale") {
			t.Fatalf("pass, then the item edited: %+v", s)
		}

		// owner at the current blob goes to the owner, when no owner judge
		// runs (with one, T-031 sends it there).
		r.onBranch(specPath, specVerdict("owner", r.out("hash-object", specItem), "scope: AC-2 contradicts docs/vision.md's scope (D-005 §3, the vision's scope)"))
		s := r.state(r.parsed("judges: [questions, tests, spec]\n"), "T-7")
		if s.State != NeedsOwner || s.Next != "owner" || !hasNote(s, "contradicts docs/vision.md") {
			t.Fatalf("owner verdict: %+v", s)
		}
	})

	t.Run("T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next", func(t *testing.T) {
		r := specRepo(t)
		two := []string{"AC-1: not testable from outside; say what the user sees", "scope: nothing says what is out"}

		// On the base, with no branch.
		r.onBase(specPath, specVerdict("fail", r.out("hash-object", specItem), two...))
		s := r.state(r.parsed(""), "T-7")
		if s.State != Unready || s.Next != "sf-revise-item" || s.Branch != "" || !hasNote(s, "the spec judge failed the item") || !hasNote(s, two[0]) || !hasNote(s, two[1]) {
			t.Fatalf("fail on the base: %+v", s)
		}

		// On a claimed branch.
		r.claimT7()
		r.onBranch(specPath, specVerdict("fail", r.out("hash-object", specItem), two...))
		s = r.state(r.parsed(""), "T-7")
		if s.State != Unready || s.Next != "sf-revise-item" || s.Branch != "feat/T-7-x" || !hasNote(s, two[0]) || !hasNote(s, two[1]) {
			t.Fatalf("fail on the branch: %+v", s)
		}

		// Eleven findings: ten notes, then a line naming the file.
		var eleven []string
		for i := 1; i <= 11; i++ {
			eleven = append(eleven, fmt.Sprintf("finding %d", i))
		}
		r.onBranch(specPath, specVerdict("fail", r.out("hash-object", specItem), eleven...))
		s = r.state(r.parsed(""), "T-7")
		if s.State != Unready || !hasNote(s, "finding 10") || hasNote(s, "finding 11") || !hasNote(s, "1 more finding in "+specPath) {
			t.Fatalf("eleven findings: %+v", s.Notes)
		}

		// The rewrite makes the verdict stale: the judge is owed again.
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1 the user sees X"))
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" || !hasNote(s, "stale") {
			t.Fatalf("fail, then the item rewritten: %+v", s)
		}

		// An item with no criteria still goes to the owner, verdict or not.
		r.git("switch", "-q", "main")
		r.onBase(specBug, item("BUG-7", "pending", "feature", ""))
		if s := r.state(r.parsed(""), "BUG-7"); s.State != Unready || s.Next != "owner" {
			t.Fatalf("no criteria: %+v", s)
		}
	})
}
