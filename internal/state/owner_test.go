package state

import "testing"

const ownerPath = "docs/work-items/T-7/judgments/owner.md"

func itemOwnerVerdict(v, sha string, findings ...string) string {
	s := "---\njudge: owner\nverdict: " + v + "\nsha: " + sha + "\n---\n\n## Reasons\n\n"
	for _, f := range findings {
		s += "- " + f + "\n"
	}
	return s
}

// ownerQuestionsRepo is T-7 claimed on feat/T-7-x with a plan whose owner
// question the questions judge kept for the owner.
func ownerQuestionsRepo(t *testing.T) *repo {
	r := specRepo(t)
	r.claimT7()
	r.write(planPath, openPlan)
	r.commit("plan")
	r.git("push", "-q")
	r.onBranch(judgedPath, verdict("owner", r.out("hash-object", planPath)))
	return r
}

func TestOwnerJudgeItems(t *testing.T) {
	t.Parallel()
	t.Run("T-031 AC-8: a questions owner verdict goes to the owner judge, and an answered plan reads planned", func(t *testing.T) {
		r := ownerQuestionsRepo(t)
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" {
			t.Fatalf("kept for the owner: %+v", s)
		}
		// An answered verdict with the question still open: not finished.
		r.onBranch(ownerPath, itemOwnerVerdict("answered", r.out("hash-object", planPath)))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || !hasNote(s, "did not finish") {
			t.Fatalf("answered, still open: %+v", s)
		}
		// The judge answers the question in the plan.
		r.write(planPath, closedPlan)
		r.commit("answered")
		r.onBranch(ownerPath, itemOwnerVerdict("answered", r.out("hash-object", planPath)))
		if s := r.state(r.parsed(""), "T-7"); s.State != Planned || s.Next != "sf-build" {
			t.Fatalf("answered: %+v", s)
		}
	})

	t.Run("T-031 AC-9: a spec owner verdict goes to the owner judge, and an edit to the item sends it to the spec judge again", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		r.onBranch(specPath, specVerdict("owner", r.out("hash-object", specItem), "scope: AC-1 widens the vision's scope"))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || !hasNote(s, "widens the vision") {
			t.Fatalf("spec owner: %+v", s)
		}
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		if s := r.state(r.parsed(""), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" {
			t.Fatalf("item edited: %+v", s)
		}
	})

	t.Run("T-031 AC-10: a current person verdict reads needs-person with its findings, for an item and for a decision", func(t *testing.T) {
		r := ownerQuestionsRepo(t)
		r.onBranch(ownerPath, itemOwnerVerdict("person", r.out("hash-object", planPath), "deploying to production is a person's call"))
		s := r.state(r.parsed(""), "T-7")
		if s.State != NeedsPerson || s.Next != "person" || !hasNote(s, "deploying to production is a person's call") {
			t.Fatalf("item person: %+v", s)
		}
		// A stale person verdict counts as none: the owner judge is owed again.
		r.write(planPath, openPlan+"\nmore\n")
		r.commit("plan edited")
		r.onBranch(judgedPath, verdict("owner", r.out("hash-object", planPath)))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || !hasNote(s, "stale") {
			t.Fatalf("stale person: %+v", s)
		}

		// A spec owner item with a person verdict pinned to the item file.
		r2 := specRepo(t)
		r2.claimT7()
		r2.onBranch(specPath, specVerdict("owner", r2.out("hash-object", specItem), "x"))
		r2.onBranch(ownerPath, itemOwnerVerdict("person", r2.out("hash-object", specItem), "it sends mail to customers"))
		if s := r2.state(r2.parsed(""), "T-7"); s.State != NeedsPerson || s.Next != "person" || !hasNote(s, "sends mail") {
			t.Fatalf("spec person: %+v", s)
		}

		// A decision whose person verdict is on its judge branch.
		d := decRepo(t)
		sha := d.out("hash-object", decPath)
		d.git("switch", "-q", "-c", "docs/D-1-judge")
		d.write(decVerdict, ownerVerdict("person", sha, "it pays a vendor"))
		d.commit("docs(D-1): owner judged")
		d.git("push", "-q", "-u", "origin", "docs/D-1-judge")
		e := d.parsed(decYml)
		ds := decisionRowsOf(t, e)["D-1"]
		if ds.State != NeedsPerson || ds.Next != "person" || !hasNote(ds, "it pays a vendor") {
			t.Fatalf("decision person: %+v", ds)
		}
		if n, _ := e.NextReady(); n == nil || n.ID != "T-7" {
			t.Fatalf("next: %+v", n)
		}
	})
}
