package state

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// specRound is one round of the spec loop on T-7's claim branch: the item
// edited (as sf-revise-item rewrites it), then the spec judge's fail at the
// new blob. It returns the blob the verdict judged.
func (r *repo) specRound(n int, findings ...string) string {
	r.t.Helper()
	r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1")+fmt.Sprintf("\nRevision %d.\n", n))
	sha := r.out("hash-object", specItem)
	r.onBranch(specPath, specVerdict("fail", sha, findings...))
	return sha
}

// testsRound is one round of the tests loop on builtRepo's branch: for every
// round but the first a fix to the code that deletes the verdict, as the
// build does (D-017 §6), then the tests judge's verdict at the new head. It
// returns the commit the verdict judged.
func (r *repo) testsRound(n int, v string, findings ...string) string {
	r.t.Helper()
	if n > 1 {
		r.write("x.go", fmt.Sprintf("package x\n\nfunc X() int { return %d }\n", n))
		if err := os.Remove(filepath.Join(r.dir, testsPath)); err != nil {
			r.t.Fatal(err)
		}
		r.commit(fmt.Sprintf("fix round %d", n))
	}
	head := r.out("rev-parse", "HEAD")
	r.write(testsPath, testsVerdict(v, head, findings...))
	r.git("add", testsPath)
	r.git("commit", "-qm", "docs(T-7): tests judged")
	return head
}

func TestJudgeRounds(t *testing.T) {
	t.Parallel()
	t.Run("T-055 AC-1: three spec fails at three item shas read needs-owner with a note naming the rounds; two read unready", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		var shas []string
		for n := 1; n <= 2; n++ {
			shas = append(shas, r.specRound(n, fmt.Sprintf("AC-1 is vague, round %d", n)))
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Unready || s.Next != "sf-revise-item" || len(s.Rounds) != 0 {
			t.Fatalf("two rounds: %+v", s)
		}
		// The judge rerun at the same blob, with a new body: not a round.
		r.onBranch(specPath, specVerdict("fail", shas[1], "AC-1 is vague, rerun"))
		if s := r.state(r.parsed(""), "T-7"); s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("a rerun at the same sha counted as a round: %+v", s)
		}
		shas = append(shas, r.specRound(3, "AC-1 is vague, round 3"))
		s := r.state(r.parsed(""), "T-7")
		if s.State != NeedsOwner || s.Next != "sf-judge-owner" || !hasNote(s, "the spec judge failed it in 3 rounds") || !slices.Contains(s.Notes, "AC-1 is vague, round 3") {
			t.Fatalf("three rounds: %+v", s)
		}
		for _, sha := range shas {
			if !hasNote(s, sha[:7]) {
				t.Fatalf("the note does not name round %s: %q", sha[:7], s.Notes)
			}
		}
		if len(s.Rounds) != 3 || s.Rounds[0].Subject != shas[0] || s.Rounds[2].Judge != "spec" || !slices.Equal(s.Rounds[1].Findings, []string{"AC-1 is vague, rerun"}) {
			t.Fatalf("rounds: %+v", s.Rounds)
		}
		// Without the owner judge it is the owner's, as every needs-owner is.
		if s := r.state(r.parsed("judges: [questions, tests, spec]\n"), "T-7"); s.State != NeedsOwner || s.Next != "owner" {
			t.Fatalf("no owner judge: %+v", s)
		}
	})

	t.Run("T-055 AC-1: an unclaimed item whose spec fails are on the base counts them there", func(t *testing.T) {
		r := specRepo(t)
		for n := 1; n <= 3; n++ {
			r.onBase(specItem, item("T-7", "pending", "feature", "", "AC-1")+fmt.Sprintf("\nRevision %d.\n", n))
			r.onBase(specPath, specVerdict("fail", r.out("hash-object", specItem), "vague"))
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || len(s.Rounds) != 3 || s.Branch != "" {
			t.Fatalf("three rounds on the base: %+v", s)
		}
	})

	t.Run("T-055 AC-2: three tests fails at three commits read needs-owner; two, or fail fail pass fail, read refuted", func(t *testing.T) {
		r := builtRepo(t)
		var heads []string
		for n := 1; n <= 2; n++ {
			heads = append(heads, r.testsRound(n, "fail", fmt.Sprintf("x_test.go:6: asserts nothing, round %d", n)))
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("two rounds: %+v", s)
		}
		heads = append(heads, r.testsRound(3, "fail", "x_test.go:6: asserts nothing, round 3"))
		s := r.state(r.parsed(""), "T-7")
		if s.State != NeedsOwner || s.Next != "sf-judge-owner" || !hasNote(s, "the tests judge failed it in 3 rounds") || !slices.Contains(s.Notes, "x_test.go:6: asserts nothing, round 3") {
			t.Fatalf("three rounds: %+v", s)
		}
		for i, h := range heads {
			if !hasNote(s, h[:7]) || s.Rounds[i].Subject != h {
				t.Fatalf("round %d at %s not named: %q, %+v", i+1, h[:7], s.Notes, s.Rounds)
			}
		}

		r = builtRepo(t)
		r.testsRound(1, "fail", "a")
		r.testsRound(2, "fail", "b")
		r.testsRound(3, "pass")
		r.testsRound(4, "fail", "c")
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || s.Next != "sf-build" || len(s.Rounds) != 0 {
			t.Fatalf("fail, fail, pass, fail: %+v", s)
		}
	})

	t.Run("T-055 AC-4: judge_rounds 5 waits for five rounds, and 0 never sends the item to needs-owner", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		for n := 1; n <= 3; n++ {
			r.specRound(n, "vague")
		}
		if s := r.state(r.parsed("judge_rounds: 5\n"), "T-7"); s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("spec, three of five: %+v", s)
		}
		for n := 4; n <= 5; n++ {
			r.specRound(n, "vague")
		}
		if s := r.state(r.parsed("judge_rounds: 5\n"), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || len(s.Rounds) != 5 {
			t.Fatalf("spec, five of five: %+v", s)
		}
		if s := r.state(r.parsed("judge_rounds: 0\n"), "T-7"); s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("spec, no limit: %+v", s)
		}

		r = builtRepo(t)
		for n := 1; n <= 3; n++ {
			r.testsRound(n, "fail", "asserts nothing")
		}
		if s := r.state(r.parsed("judge_rounds: 5\n"), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("tests, three of five: %+v", s)
		}
		for n := 4; n <= 5; n++ {
			r.testsRound(n, "fail", "asserts nothing")
		}
		if s := r.state(r.parsed("judge_rounds: 5\n"), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" {
			t.Fatalf("tests, five of five: %+v", s)
		}
		if s := r.state(r.parsed("judge_rounds: 0\n"), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("tests, no limit: %+v", s)
		}
	})

	t.Run("T-055 AC-5: an owner answered restarts the count, also once stale; a person after the rounds reads needs-person", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		var last string
		for n := 1; n <= 3; n++ {
			last = r.specRound(n, "vague")
		}
		r.onBranch(ownerPath, itemOwnerVerdict("answered", last, "rewrite AC-1 as a command and its output"))
		if s := r.state(r.parsed(""), "T-7"); s.State != Unready || s.Next != "sf-revise-item" || len(s.Rounds) != 0 {
			t.Fatalf("spec, answered: %+v", s)
		}
		// Two more rounds edit the item, so the answer is stale: still counted from it.
		for n := 4; n <= 5; n++ {
			r.specRound(n, "vague")
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("spec, two rounds after the answer: %+v", s)
		}
		r.specRound(6, "vague")
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || len(s.Rounds) != 3 {
			t.Fatalf("spec, three rounds after the answer: %+v", s)
		}
		// A person verdict after the last round passes it to a person.
		r.onBranch(ownerPath, itemOwnerVerdict("person", r.out("hash-object", specItem), "it needs a deploy"))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsPerson || s.Next != "person" || !slices.Contains(s.Notes, "it needs a deploy") {
			t.Fatalf("spec, person: %+v", s)
		}

		r = builtRepo(t)
		for n := 1; n <= 3; n++ {
			last = r.testsRound(n, "fail", "asserts nothing")
		}
		r.write(ownerPath, itemOwnerVerdict("answered", last, "D-9 says how to assert it"))
		r.commit("docs(T-7): owner judged")
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("tests, answered: %+v", s)
		}
		for n := 4; n <= 5; n++ {
			r.testsRound(n, "fail", "asserts nothing")
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("tests, two rounds after the answer: %+v", s)
		}
		r.testsRound(6, "fail", "asserts nothing")
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" || !strings.Contains(strings.Join(s.Notes, "\n"), "in 3 rounds") {
			t.Fatalf("tests, three rounds after the answer: %+v", s)
		}
	})
}

func TestJudgeRoundsEdges(t *testing.T) {
	t.Parallel()
	t.Run("T-055 AC-1: a revise that goes back to an earlier version of the item is a new round", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		for _, n := range []int{1, 2, 1} {
			r.specRound(n, "vague")
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || len(s.Rounds) != 3 {
			t.Fatalf("A, B, A: %+v", s)
		}
	})

	t.Run("T-055 AC-2: a re-judge of the same code after a commit only in items_dir is not a new round", func(t *testing.T) {
		r := builtRepo(t)
		r.testsRound(1, "fail", "a")
		r.testsRound(2, "fail", "b")
		for i := 0; i < 2; i++ {
			if err := os.Remove(filepath.Join(r.dir, testsPath)); err != nil {
				t.Fatal(err)
			}
			r.write(planPath, closedPlan+fmt.Sprintf("\nNote %d.\n", i))
			r.commit("docs(T-7): plan note")
			r.write(testsPath, testsVerdict("fail", r.out("rev-parse", "HEAD"), "b again"))
			r.commit("docs(T-7): tests judged")
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || s.Next != "sf-build" {
			t.Fatalf("re-judged twice with no code change: %+v", s)
		}
	})

	t.Run("T-055 AC-5: deleting the owner person verdict puts the item back to needs-owner", func(t *testing.T) {
		r := specRepo(t)
		r.claimT7()
		for n := 1; n <= 3; n++ {
			r.specRound(n, "vague")
		}
		r.onBranch(ownerPath, itemOwnerVerdict("person", r.out("hash-object", specItem), "a deploy"))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsPerson {
			t.Fatalf("person: %+v", s)
		}
		r.git("rm", "-q", ownerPath)
		r.git("commit", "-qm", "a person deletes the verdict")
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner || s.Next != "sf-judge-owner" {
			t.Fatalf("person deleted: %+v", s)
		}
	})
}

func TestEarlierRounds(t *testing.T) {
	t.Parallel()
	t.Run("Earlier keeps a pass, collapses a rerun at the same subject, skips a deleted file and a verdict that is neither pass nor fail", func(t *testing.T) {
		r := builtRepo(t)
		e := r.parsed("")
		if rs, err := e.Earlier("HEAD", "T-7", "tests"); err != nil || len(rs) != 0 {
			t.Fatalf("no verdict yet: %+v, %v", rs, err)
		}
		one := r.testsRound(1, "pass", "Nit: x.go:1: a name")
		two := r.testsRound(2, "fail", "Important: x_test.go:6: asserts nothing")
		// A rerun at the same head with another body: the same round, its findings the later ones.
		r.write(testsPath, testsVerdict("fail", two, "Important: x_test.go:6: still asserts nothing"))
		r.commit("docs(T-7): tests judged again")
		rerun := r.out("rev-parse", "HEAD")
		r.write(testsPath, "---\njudge: tests\nverdict: owner\nsha: "+two+"\n---\n")
		r.commit("docs(T-7): a verdict the tests judge never writes")
		r.testsRound(3, "fail", "x") // deletes the verdict, then judges again
		if err := os.Remove(filepath.Join(r.dir, testsPath)); err != nil {
			t.Fatal(err)
		}
		r.commit("fix: verdict deleted")

		rs, err := e.Earlier("HEAD", "T-7", "tests")
		if err != nil {
			t.Fatal(err)
		}
		if len(rs) != 3 {
			t.Fatalf("want 3 rounds, got %+v", rs)
		}
		if rs[0].Subject != one || rs[0].Verdict != "pass" || !slices.Equal(rs[0].Findings, []string{"Nit: x.go:1: a name"}) {
			t.Errorf("round 1: %+v", rs[0])
		}
		if rs[1].Subject != two || rs[1].Verdict != "fail" || rs[1].Commit != rerun || !slices.Equal(rs[1].Findings, []string{"Important: x_test.go:6: still asserts nothing"}) {
			t.Errorf("round 2, rerun %s: %+v", rerun[:7], rs[1])
		}
		if rs[2].Verdict != "fail" || rs[2].Judge != "tests" {
			t.Errorf("round 3: %+v", rs[2])
		}
	})
}

func TestEarlierRoundsEdges(t *testing.T) {
	t.Parallel()
	t.Run("Earlier keeps a fail and the pass that followed it at the same code, and leaves out verdicts the base already holds", func(t *testing.T) {
		r := builtRepo(t)
		e := r.parsed("")
		fail := r.testsRound(1, "fail", "Important: T-7.md: status says more than the tests")
		// The build fixes only the item and deletes the verdict; the judge passes the same code.
		r.write("docs/work-items/T-7/plan.md", closedPlan+"\nA note.\n")
		if err := os.Remove(filepath.Join(r.dir, testsPath)); err != nil {
			t.Fatal(err)
		}
		r.commit("docs(T-7): fix the status")
		pass := r.out("rev-parse", "HEAD")
		r.write(testsPath, testsVerdict("pass", pass))
		r.commit("docs(T-7): tests judged")
		rs, err := e.Earlier("HEAD", "T-7", "tests")
		if err != nil {
			t.Fatal(err)
		}
		if len(rs) != 2 || rs[0].Subject != fail || rs[0].Verdict != "fail" || rs[1].Verdict != "pass" {
			t.Fatalf("a fail then a pass at the same code: %+v", rs)
		}

		// The branch, merged to the base, is an earlier stage: a new branch from the base has no earlier round.
		r.git("switch", "-q", "main")
		r.git("merge", "-q", "--no-ff", "-m", "merge stage 1", "feat/T-7-tested")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-7-stage-2")
		r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
		r.commit("stage 2")
		e = r.parsed("")
		if rs, err := e.Earlier("HEAD", "T-7", "tests"); err != nil || len(rs) != 0 {
			t.Fatalf("stage 1's verdicts, on the base, read as earlier rounds of stage 2: %+v, %v", rs, err)
		}
	})
}
