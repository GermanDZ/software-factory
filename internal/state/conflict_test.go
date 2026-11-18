package state

import (
	"testing"
)

// countingEngine is threadsEngine with both forge lookups counted: the
// conflict is read from git, so it adds no call to either.
func (r *repo) countingEngine(yml string, body *string, threads *[]Thread, prs, thr *int) *Engine {
	r.t.Helper()
	e := r.parsedPR(yml, body)
	lookup := e.LookupPR
	e.LookupPR = func(branch string) (*PR, error) {
		*prs++
		return lookup(branch)
	}
	e.LookupThreads = func(int) ([]Thread, error) {
		*thr++
		return *threads, nil
	}
	return e
}

// onBaseTip commits files on main and pushes it, leaving T-7's branch checked
// out: the base's tip moves, the branch does not merge it.
func (r *repo) onBaseTip(msg string, files map[string]string) {
	r.t.Helper()
	r.git("switch", "-q", "main")
	for p, b := range files {
		r.write(p, b)
	}
	r.commit(msg)
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "feat/T-7-tested")
}

func TestAConflictWithTheBase(t *testing.T) {
	t.Parallel()
	t.Run("T-024 AC-1: an item that would read shipped whose branch conflicts with the base's tip reads conflicted, next sf-ship, with no call to the forge; a clean one reads shipped", func(t *testing.T) {
		read := func(t *testing.T, r *repo, body string, threads []Thread) (State, int, int) {
			t.Helper()
			prs, thr := 0, 0
			s := r.state(r.countingEngine("", &body, &threads, &prs, &thr), "T-7")
			return s, prs, thr
		}

		t.Run("clean", func(t *testing.T) {
			r, body := shippedRepo(t)
			r.onBaseTip("other code on main", map[string]string{"y.go": "package x\n\nfunc Y() int { return 2 }\n"})
			s, prs, thr := read(t, r, body, nil)
			if s.State != Shipped || s.Next != "merge" || hasNote(s, "conflicts with") {
				t.Fatalf("a branch that merges cleanly: %+v", s)
			}
			if prs != 1 || thr != 1 {
				t.Fatalf("a clean branch asked the forge %d PR and %d thread lookups, want 1 and 1", prs, thr)
			}
		})

		t.Run("conflict outside items_dir", func(t *testing.T) {
			r, body := shippedRepo(t)
			r.onBaseTip("x.go on main", map[string]string{"x.go": "package x\n\nfunc X() int { return 7 }\n"})
			s, prs, thr := read(t, r, body, nil)
			if s.State != Conflicted || s.Next != "sf-ship" || s.PR != "u9" || !hasNote(s, "conflicts with origin/main in x.go") {
				t.Fatalf("a branch that conflicts with the base: %+v", s)
			}
			if prs != 1 || thr != 1 {
				t.Fatalf("a conflicting branch asked the forge %d PR and %d thread lookups, want 1 and 1, as a clean one", prs, thr)
			}
		})

		t.Run("conflict only inside items_dir", func(t *testing.T) {
			r, body := shippedRepo(t)
			r.onBaseTip("a note on main", map[string]string{"docs/work-items/T-7/notes.md": "the base's\n"})
			r.write("docs/work-items/T-7/notes.md", "the branch's\n")
			r.commit("docs(T-7): notes")
			r.git("push", "-q")
			s, _, _ := read(t, r, body, nil)
			if s.State != Conflicted || s.Next != "sf-ship" || !hasNote(s, "docs/work-items/T-7/notes.md") {
				t.Fatalf("a conflict only in items_dir: %+v", s)
			}
		})

		t.Run("no tests judge", func(t *testing.T) {
			r := builtRepo(t)
			r.git("push", "-q")
			r.onBaseTip("x.go on main", map[string]string{"x.go": "package x\n\nfunc X() int { return 7 }\n"})
			body, threads, prs, thr := "", []Thread(nil), 0, 0
			if s := r.state(r.countingEngine("judges: []\n", &body, &threads, &prs, &thr), "T-7"); s.State != Conflicted || s.Next != "sf-ship" {
				t.Fatalf("no tests judge, a conflict: %+v", s)
			}
		})

		t.Run("unrouted threads keep commented", func(t *testing.T) {
			r, body := shippedRepo(t)
			r.onBaseTip("x.go on main", map[string]string{"x.go": "package x\n\nfunc X() int { return 7 }\n"})
			threads := []Thread{{ID: "PRRT_1", Path: "x.go", Line: 3, Comments: []Comment{comment("owner", "X should return 2.")}}}
			if s, _, _ := read(t, r, body, threads); s.State != Commented || s.Next != "sf-build" || hasNote(s, "conflicts with") {
				t.Fatalf("threads and a conflict: %+v", s)
			}
		})

		t.Run("a stale verdict keeps built", func(t *testing.T) {
			r, body := shippedRepo(t)
			r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
			r.commit("fix(x): after the verdict (T-7)")
			r.git("push", "-q")
			r.onBaseTip("x.go on main", map[string]string{"x.go": "package x\n\nfunc X() int { return 7 }\n"})
			if s, _, _ := read(t, r, body, nil); s.State != Built || s.Next != "sf-judge-tests" || hasNote(s, "conflicts with") {
				t.Fatalf("a stale verdict and a conflict: %+v", s)
			}
		})

		t.Run("a git error is a note and shipped", func(t *testing.T) {
			r, body := shippedRepo(t)
			threads, prs, thr := []Thread(nil), 0, 0
			e := r.countingEngine("", &body, &threads, &prs, &thr)
			e.Adapter.Base = "refs/remotes/origin/nowhere"
			var s State
			if n := e.conflicted(&s, "feat/T-7-tested"); n != Shipped || !hasNote(s, "could not merge-tree with") {
				t.Fatalf("merge-tree failing: %v %+v", n, s)
			}
		})
	})
}
