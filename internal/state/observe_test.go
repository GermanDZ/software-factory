package state

import (
	"fmt"
	"testing"
)

// noteHolds says whether any of s's notes carries text.
func noteHolds(s State, text string) bool { return hasNote(s, text) }

func TestObservedTestsJudge(t *testing.T) {
	t.Parallel()
	judge := func(r *repo, body string) {
		r.write(testsPath, body)
		r.git("add", testsPath)
		r.git("commit", "-qm", "docs(T-7): tests judged")
	}
	const finding = "x_test.go:6: the subtest asserts nothing; observed finding"

	t.Run("T-050 AC-1: under observe: [tests] a built item with no verdict owes the judge; a current pass or fail reads verified, next sf-ship", func(t *testing.T) {
		r := builtRepo(t)
		obs := "observe: [tests]\n"
		if s := r.state(r.parsed(obs), "T-7"); s.State != Built || s.Next != "sf-judge-tests" {
			t.Fatalf("observed, no verdict: %+v", s)
		}
		old := r.out("rev-parse", "HEAD")
		judge(r, testsVerdict("fail", old, finding))
		s := r.state(r.parsed(obs), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "observed: it routes as a pass") || noteHolds(s, finding) {
			t.Fatalf("observed fail: %+v", s)
		}
		judge(r, testsVerdict("pass", old))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "observed") {
			t.Fatalf("observed pass: %+v", s)
		}

		// A stale verdict still owes the judge, observed or not.
		r.write("x.go", "package x\n\nfunc X() int { return 3 }\n")
		r.commit("fix(x): more (T-7)")
		judge(r, testsVerdict("fail", old, finding))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "stale") {
			t.Fatalf("observed, stale fail: %+v", s)
		}
		// A value the judge never writes still counts as none.
		judge(r, testsVerdict("owner", r.out("rev-parse", "HEAD")))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Built || s.Next != "sf-judge-tests" {
			t.Fatalf("observed owner verdict: %+v", s)
		}
	})

	t.Run("T-050 AC-1: an observed fail at the judge_rounds-th round is still verified, and an open pull request pr named with the observed cover line reads shipped", func(t *testing.T) {
		r := builtRepo(t)
		var head string
		for n := 1; n <= 3; n++ {
			head = r.testsRound(n, "fail", fmt.Sprintf("x.go:3: round %d; %s", n, finding))
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner {
			t.Fatalf("enforced, three rounds: %+v", s)
		}
		s := r.state(r.parsed("observe: [tests]\n"), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || len(s.Rounds) != 0 || noteHolds(s, finding) {
			t.Fatalf("observed, three rounds: %+v", s)
		}

		r.git("push", "-q")
		body := prBody("No tests verdict covers it.")
		if s := r.state(r.parsedPR("observe: [tests]\n", &body), "T-7"); s.State != Verified || s.Next != "sf-ship" {
			t.Fatalf("observed fail, pull request not updated: %+v", s)
		}
		body = prBody(ObservedCoversHead(head, "fail", r.codeHead()) + ".")
		if s := r.state(r.parsedPR("observe: [tests]\n", &body), "T-7"); s.State != Shipped {
			t.Fatalf("observed fail, pull request names the head: %+v", s)
		}
		// Enforced, the same body is refuted: the cover line does not let a fail on.
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State == Shipped || s.State == Verified {
			t.Fatalf("enforced fail read as covered: %+v", s)
		}
	})
}

func TestObservedSpecJudge(t *testing.T) {
	t.Parallel()
	const finding = "AC-1 is vague: observed spec finding"
	t.Run("T-050 AC-2: under observe: [spec] a current spec fail reads ready with the usual next on the base, claimed on a branch, its findings in no note", func(t *testing.T) {
		r := specRepo(t)
		r.onBase(specPath, specVerdict("fail", r.out("hash-object", specItem), finding))
		r.onBase(specBugPath, specVerdict("fail", r.out("hash-object", specBug), finding))
		obs := "observe: [spec]\n"
		if s := r.state(r.parsed(obs), "T-7"); s.State != Ready || s.Next != "sf-plan" || noteHolds(s, finding) || !hasNote(s, "observed") {
			t.Fatalf("T-7 observed fail on the base: %+v", s)
		}
		if s := r.state(r.parsed(obs), "BUG-7"); s.State != Ready || s.Next != "sf-build" || noteHolds(s, finding) {
			t.Fatalf("BUG-7 observed fail on the base: %+v", s)
		}

		r.claimT7()
		r.onBranch(specPath, specVerdict("fail", r.out("hash-object", specItem), finding))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Claimed || s.Next != "sf-plan" || noteHolds(s, finding) {
			t.Fatalf("claimed, observed fail: %+v", s)
		}
		r.onBranch(specPath, specVerdict("owner", r.out("hash-object", specItem), finding))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Claimed || s.Next != "sf-plan" || noteHolds(s, finding) {
			t.Fatalf("claimed, observed owner: %+v", s)
		}
		// A stale verdict still owes the judge.
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		if s := r.state(r.parsed(obs), "T-7"); s.State != Claimed || s.Next != "sf-judge-spec" {
			t.Fatalf("claimed, stale observed verdict: %+v", s)
		}
	})

	t.Run("T-050 AC-2: three observed spec fails in a row do not reach needs-owner", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		for n := 1; n <= 3; n++ {
			r.specRound(n, fmt.Sprintf("round %d: %s", n, finding))
		}
		if s := r.state(r.parsed("observe: [spec]\n"), "T-7"); s.State != Claimed || s.Next != "sf-plan" || len(s.Rounds) != 0 {
			t.Fatalf("observed, three rounds: %+v", s)
		}
	})
}

func TestNoObserveUnchanged(t *testing.T) {
	t.Parallel()
	const finding = "x_test.go:6: asserts nothing; unobserved"
	t.Run("T-050 AC-6: with no observe, or observe: [], a tests fail is refuted and a spec fail unready or owner needs-owner, findings in the notes", func(t *testing.T) {
		for _, yml := range []string{"", "observe: []\n"} {
			r := builtRepo(t)
			r.write(testsPath, testsVerdict("fail", r.out("rev-parse", "HEAD"), finding))
			r.commit("docs(T-7): tests judged")
			if s := r.state(r.parsed(yml), "T-7"); s.State != Refuted || s.Next != "sf-build" || !noteHolds(s, finding) {
				t.Fatalf("%q tests fail: %+v", yml, s)
			}

			sr := specRepo(t)
			sr.onBase(specPath, specVerdict("fail", sr.out("hash-object", specItem), finding))
			if s := sr.state(sr.parsed(yml), "T-7"); s.State != Unready || s.Next != "sf-revise-item" || !noteHolds(s, finding) {
				t.Fatalf("%q spec fail: %+v", yml, s)
			}
			sr.onBase(specPath, specVerdict("owner", sr.out("hash-object", specItem), finding))
			if s := sr.state(sr.parsed(yml), "T-7"); s.State != NeedsOwner || !noteHolds(s, finding) {
				t.Fatalf("%q spec owner: %+v", yml, s)
			}
			// An observe of one judge leaves the other enforced.
			other := map[string]string{"": "observe: [tests]\n", "observe: []\n": "observe: [tests]\n"}[yml]
			if s := sr.state(sr.parsed(other), "T-7"); s.State != NeedsOwner {
				t.Fatalf("observe: [tests], spec owner: %+v", s)
			}
		}
	})
}

func TestSpecCurrent(t *testing.T) {
	t.Parallel()
	t.Run("T-050 AC-3: a spec verdict holds past a done commit that edits only the frontmatter's status, and not past a body edit that looks like a status line", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1")+"\nstatus: one\n")
		sha := r.out("hash-object", specItem)
		r.onBranch(specItem, item("T-7", "done", "feature", "", "AC-1")+"\nstatus: one\n")
		e := r.parsed("")
		if !e.SpecCurrent(sha, "HEAD", "T-7") {
			t.Fatal("the verdict does not hold past the done commit")
		}
		if e.SpecCurrent("abcdef0", "HEAD", "T-7") || e.SpecCurrent("-x", "HEAD", "T-7") {
			t.Fatal("a verdict at another blob holds")
		}
		r.onBranch(specItem, item("T-7", "done", "feature", "", "AC-1")+"\nstatus: two\n")
		if r.parsed("").SpecCurrent(sha, "HEAD", "T-7") {
			t.Error("a body line that looks like a status line was skipped as the status edit")
		}
	})
}
