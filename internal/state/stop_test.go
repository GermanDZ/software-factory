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
