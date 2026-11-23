package state

import (
	"fmt"
	"strings"
	"testing"
)

const stopPath = "docs/work-items/T-7/stop.md"

func stopRecord(kind, sha string, findings ...string) string {
	s := "---\nkind: " + kind + "\nsha: " + sha + "\n---\n\nThe build stopped.\n\n"
	for _, f := range findings {
		s += "- " + f + "\n"
	}
	return s
}

// itemBlob is the item file's blob in the worktree, as a build takes it.
func (r *repo) itemBlob() string {
	r.t.Helper()
	return strings.TrimSpace(r.out("hash-object", "docs/work-items/T-7.md"))
}

func hasNoteWith(s State, sub string) bool {
	for _, n := range s.Notes {
		if strings.Contains(n, sub) {
			return true
		}
	}
	return false
}

// claimedRepo: T-7 filed on the base and claimed on a pushed branch that
// holds nothing else.
func claimedRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
	r.commit("file")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", "feat/T-7-tested")
	r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
	r.commit("claim")
	r.git("push", "-q", "-u", "origin", "feat/T-7-tested")
	return r
}

func TestBuildStopRules(t *testing.T) {
	t.Parallel()
	stop := func(r *repo, body string) {
		r.write(stopPath, body)
		r.commit("docs(T-7): build stopped")
	}
	unready := func(t *testing.T, s State) {
		t.Helper()
		if s.State != Unready || s.Next != "sf-revise-item" {
			t.Fatalf("want unready, next sf-revise-item: %+v", s)
		}
	}

	t.Run("a current stop on a branch with only the claim reads unready, its findings the notes", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, stopRecord("spec-mismatch", r.itemBlob(), "AC-1 names an API that does not exist (x.go:3)"))
		s := r.state(r.engine(nil), "T-7")
		unready(t, s)
		if !hasNoteWith(s, "the build stopped") || !hasNoteWith(s, "x.go:3") || hasNoteWith(s, "The build stopped.") {
			t.Fatalf("notes: %q", s.Notes)
		}
		if len(s.Missing) != 0 {
			t.Fatalf("a stopped item lists missing criteria %v: its next step rewrites them", s.Missing)
		}
	})
	t.Run("a stop with an upper-case kind and sha still routes; one with no findings names the file", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, stopRecord(" Spec-Mismatch ", strings.ToUpper(r.itemBlob()[:12])))
		s := r.state(r.engine(nil), "T-7")
		unready(t, s)
		if !hasNoteWith(s, "in "+stopPath) {
			t.Fatalf("notes: %q", s.Notes)
		}
	})
	t.Run("more than ten findings: ten notes and a line naming the file", func(t *testing.T) {
		r := claimedRepo(t)
		var f []string
		for i := 1; i <= 12; i++ {
			f = append(f, fmt.Sprintf("finding %d", i))
		}
		stop(r, stopRecord("spec-mismatch", r.itemBlob(), f...))
		s := r.state(r.engine(nil), "T-7")
		unready(t, s)
		if !hasNoteWith(s, "finding 10") || hasNoteWith(s, "finding 11") || !hasNoteWith(s, "2 more findings in "+stopPath) {
			t.Fatalf("notes: %q", s.Notes)
		}
	})
	t.Run("a bad sha counts as none, with a note", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, stopRecord("spec-mismatch", "--output=x"))
		s := r.state(r.engine(nil), "T-7")
		if s.State != Claimed || !hasNoteWith(s, `the build stop's sha "--output=x" is not 7 to 64 hex digits`) {
			t.Fatalf("%+v", s)
		}
	})
	t.Run("a stop on a refuted branch reads unready", func(t *testing.T) {
		r := builtRepo(t)
		e := r.engine(nil)
		e.Adapter.Judges = []string{"tests"}
		r.write(testsPath, testsVerdict("fail", strings.TrimSpace(r.out("rev-parse", "HEAD")), "x_test.go:5: proves nothing"))
		r.commit("docs(T-7): tests judged")
		e = r.engine(nil)
		e.Adapter.Judges = []string{"tests"}
		if s := r.state(e, "T-7"); s.State != Refuted {
			t.Fatalf("before the stop: %+v", s)
		}
		stop(r, stopRecord("spec-mismatch", r.itemBlob(), "AC-1 contradicts X (x.go:3)"))
		e = r.engine(nil)
		e.Adapter.Judges = []string{"tests"}
		unready(t, r.state(e, "T-7"))
	})
	t.Run("a stop on a branch with an open pull request reads unready", func(t *testing.T) {
		r := builtRepo(t)
		stop(r, stopRecord("spec-mismatch", r.itemBlob(), "AC-1 contradicts X (x.go:3)"))
		r.git("push", "-q")
		s := r.state(r.engine(map[string]PR{"feat/T-7-tested": {State: "OPEN", URL: "https://example.com/pr/1"}}), "T-7")
		unready(t, s)
		if s.PR == "" {
			t.Fatalf("the pull request is not named: %+v", s)
		}
	})
	t.Run("status done on the branch with no open pull request still reads done", func(t *testing.T) {
		r := builtRepo(t)
		r.write("docs/work-items/T-7.md", item("T-7", "done", "feature", "", "AC-1"))
		r.write(stopPath, stopRecord("spec-mismatch", r.itemBlob(), "x"))
		r.commit("done")
		// A closed pull request keeps done; offline, a done only on the
		// branch reads as before ship (BUG-021).
		e := r.engine(map[string]PR{"feat/T-7-tested": {State: "CLOSED", URL: "https://example.com/pr/1"}})
		if s := r.state(e, "T-7"); s.State != Done {
			t.Fatalf("%+v", s)
		}
	})
}

func TestBuildStopCountRules(t *testing.T) {
	t.Parallel()
	n := 0
	stop := func(r *repo, sha string, findings ...string) {
		r.write(stopPath, stopRecord("spec-mismatch", sha, findings...))
		r.commit("docs(T-7): build stopped")
	}
	// revise edits the item's body only: the criteria stand.
	revise := func(r *repo) {
		n++
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1")+fmt.Sprintf("\nRevision %d.\n", n))
		r.commit("docs(T-7): criteria revised")
	}
	// eng runs the owner judge, as a repository's default adapter does.
	eng := func(r *repo) *Engine {
		e := r.engine(nil)
		e.Adapter.Judges = []string{"owner"}
		return e
	}
	want := func(t *testing.T, s State, state Name, next string, rounds int) {
		t.Helper()
		if s.State != state || s.Next != next || len(s.Rounds) != rounds {
			t.Fatalf("want %s, next %s, %d rounds: %+v", state, next, rounds, s)
		}
	}

	t.Run("a stop rewritten at the same item sha is one stop, its findings the later ones", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, r.itemBlob(), "first try")
		stop(r, r.itemBlob(), "second try")
		revise(r)
		stop(r, r.itemBlob(), "x")
		want(t, r.state(eng(r), "T-7"), Unready, "sf-revise-item", 0)
		revise(r)
		stop(r, r.itemBlob(), "x")
		s := r.state(eng(r), "T-7")
		want(t, s, NeedsOwner, "sf-judge-owner", 3)
		if f := s.Rounds[0].Findings; len(f) != 1 || f[0] != "second try" {
			t.Fatalf("the rerun did not replace the findings: %q", f)
		}
	})
	t.Run("a stop of another kind in the history is skipped and does not break the count", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, r.itemBlob())
		revise(r)
		r.write(stopPath, stopRecord("needs-access", r.itemBlob()))
		r.commit("docs(T-7): build stopped")
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), Unready, "sf-revise-item", 0)
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), NeedsOwner, "sf-judge-owner", 3)
	})
	t.Run("a stop whose sha was stale at its own commit does not count", func(t *testing.T) {
		r := claimedRepo(t)
		old := r.itemBlob()
		stop(r, old)
		revise(r)
		stop(r, old, "stale") // stale when written
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), Unready, "sf-revise-item", 0)
	})
	t.Run("an item that does not parse at a stop's commit starts the count again", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, r.itemBlob())
		r.write("docs/work-items/T-7.md", "---\nid: [T-7\n---\n")
		r.commit("broken")
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), Unready, "sf-revise-item", 0)
	})
	t.Run("a stop a merge of the base brings in does not count; nor does the base's own history", func(t *testing.T) {
		r := claimedRepo(t)
		blob := r.itemBlob()
		r.git("switch", "-q", "main")
		r.write(stopPath, stopRecord("spec-mismatch", blob, "on the base"))
		r.commit("a stop on the base")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "feat/T-7-tested")
		r.git("merge", "-q", "--no-edit", "origin/main")
		revise(r)
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), Unready, "sf-revise-item", 0)
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), NeedsOwner, "sf-judge-owner", 3)
	})
	t.Run("an owner answered a merge of the base brings in does not restart the count", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		r.git("switch", "-q", "main")
		r.write("docs/work-items/T-7/judgments/owner.md", itemOwnerVerdict("answered", "abcdef1", "an earlier stage"))
		r.commit("an owner verdict on the base")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "feat/T-7-tested")
		r.git("merge", "-q", "--no-edit", "origin/main")
		revise(r)
		stop(r, r.itemBlob())
		want(t, r.state(eng(r), "T-7"), NeedsOwner, "sf-judge-owner", 3)
	})
	t.Run("with the owner judge out of judges, the loop reads needs-owner, next owner, and the owner decides", func(t *testing.T) {
		r := claimedRepo(t)
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		revise(r)
		stop(r, r.itemBlob())
		e := r.engine(nil)
		e.Adapter.Judges = []string{"spec", "tests"}
		s := r.state(e, "T-7")
		want(t, s, NeedsOwner, "owner", 3)
		if !hasNoteWith(s, "the build stopped on it 3 times with its criteria unchanged") || !hasNoteWith(s, ": the owner decides") {
			t.Fatalf("notes: %q", s.Notes)
		}
	})
}
