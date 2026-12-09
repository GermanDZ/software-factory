package state

import (
	"errors"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// forged builds the engine with an adapter read by the real parser and a
// pull request lookup that answers from prs: a branch absent from prs has
// no pull request, open or closed.
func (r *repo) forged(yml string, prs map[string]PR) *Engine {
	r.t.Helper()
	a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+yml), "factory.yml")
	if err != nil {
		r.t.Fatal(err)
	}
	e, err := New(r.dir, a, func(branch string) (*PR, error) {
		if p, ok := prs[branch]; ok {
			return &p, nil
		}
		return nil, nil
	})
	if err != nil {
		r.t.Fatal(err)
	}
	return e
}

// shipDone commits status: done on T-7's branch, touching only the items
// directory, as factory done and ship-notes.md do.
func (r *repo) shipDone() {
	r.t.Helper()
	r.write("docs/work-items/T-7.md", item("T-7", "done", "feature", "", "AC-1"))
	r.write("docs/work-items/T-7/ship-notes.md", "## Summary\n\nshipped\n\n## Not checked\n\n- none\n")
	r.commit("docs(T-7): done")
}

const noPRNote = "done on its branch, but no pull request: not shipped"

func TestDoneOnlyOnItsBranch(t *testing.T) {
	t.Parallel()
	const branch = "feat/T-7-tested"
	judged := func(t *testing.T) *repo {
		r := builtRepo(t)
		r.write(testsPath, testsVerdict("pass", r.out("rev-parse", "HEAD")))
		r.commit("docs(T-7): tests judged")
		if s := r.state(r.forged("", nil), "T-7"); s.State != Verified || s.Next != "sf-ship" {
			t.Fatalf("before ship, want verified: %+v", s)
		}
		return r
	}

	t.Run("BUG-011 AC-1: done only on its branch with no pull request reads as before ship, with a note, local or pushed", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		// Local and ahead of its remote.
		s := r.state(r.forged("", nil), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || s.Branch != branch || !hasNote(s, noPRNote) {
			t.Fatalf("local done, no PR: %+v", s)
		}
		// Pushed, as a factory pr that pushed and failed to open one leaves it.
		r.git("push", "-q")
		s = r.state(r.forged("", nil), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, noPRNote) {
			t.Fatalf("pushed done, no PR: %+v", s)
		}
	})

	t.Run("BUG-011 AC-1: with code changed since the tests verdict it reads built, next the tests judge", func(t *testing.T) {
		r := judged(t)
		r.write("x.go", "package x\n\nfunc X() int { return 3 }\n")
		r.commit("fix X")
		r.shipDone()
		s := r.state(r.forged("", nil), "T-7")
		if s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, noPRNote) {
			t.Fatalf("done, code changed since the verdict: %+v", s)
		}
	})

	t.Run("BUG-011 AC-1: a closed pull request keeps done as before", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		r.git("push", "-q")
		if s := r.state(r.forged("", map[string]PR{branch: {State: "CLOSED", URL: "u1"}}), "T-7"); s.State != Done || s.Next != "" {
			t.Fatalf("closed PR: %+v", s)
		}
	})

	failing := func(r *repo) *Engine {
		e := r.forged("", nil)
		e.LookupPR = func(string) (*PR, error) { return nil, errors.New("gh: offline") }
		return e
	}
	const (
		failedNote  = "done on its branch, not yet in origin/main: pull request lookup failed"
		offlineNote = "done on its branch, not yet in origin/main: the forge was not asked about its pull request"
	)

	// A failed lookup leaves the state before ship with no next step
	// (BUG-041, D-196, narrowing D-137 §1).
	t.Run("BUG-021 AC-1: done only on its branch with a failed pull request lookup reads verified, with a note and no next step since BUG-041", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		r.git("push", "-q")
		s := r.state(failing(r), "T-7")
		if s.State != Verified || s.Next != "none" || s.Branch != branch || !hasNote(s, failedNote) || !hasNote(s, "pull request lookup failed: gh: offline") || hasNote(s, noPRNote) {
			t.Fatalf("failed lookup: %+v", s)
		}
	})

	t.Run("BUG-021 AC-1: with code changed since the tests verdict and a failed lookup it reads built, with no next step since BUG-041", func(t *testing.T) {
		r := judged(t)
		r.write("x.go", "package x\n\nfunc X() int { return 3 }\n")
		r.commit("fix X")
		r.shipDone()
		s := r.state(failing(r), "T-7")
		if s.State != Built || s.Next != "none" || !hasNote(s, failedNote) {
			t.Fatalf("failed lookup, code changed since the verdict: %+v", s)
		}
	})

	t.Run("BUG-021 AC-2: done only on its branch with no lookup (offline) reads as before ship, with a note", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		s := r.state(r.parsed(""), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, offlineNote) || hasNote(s, noPRNote) || hasNote(s, "lookup failed") {
			t.Fatalf("offline, verdict covers the head: %+v", s)
		}
		r.write("x.go", "package x\n\nfunc X() int { return 4 }\n")
		r.commit("fix X")
		if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, offlineNote) {
			t.Fatalf("offline, code changed since the verdict: %+v", s)
		}
	})

	t.Run("BUG-021 AC-3: once the base reads done, offline or with a failed lookup, the item is done with no next step and no done-on-its-branch note", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		r.git("push", "-q")
		r.mergeToMain(branch)
		for name, e := range map[string]*Engine{"offline": r.parsed(""), "failed": failing(r)} {
			if s := r.state(e, "T-7"); s.State != Done || s.Next != "" || hasNote(s, "done on its branch") {
				t.Fatalf("%s, base done: %+v", name, s)
			}
		}
	})

	t.Run("BUG-011 AC-3: shipped while its pull request is open, done once it merged and the base reads done", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		r.git("push", "-q")
		code := r.out("rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
		body := "## Tests judge\n\n" + CoversHead(code, code) + "\n"
		if s := r.state(r.forged("", map[string]PR{branch: {State: "OPEN", URL: "u9", Body: body}}), "T-7"); s.State != Shipped || s.PR != "u9" || hasNote(s, noPRNote) {
			t.Fatalf("open PR: %+v", s)
		}
		r.mergeToMain(branch)
		if s := r.state(r.forged("", map[string]PR{branch: {State: "MERGED", URL: "u9"}}), "T-7"); s.State != Done || s.Next != "" {
			t.Fatalf("merged PR, base done: %+v", s)
		}
	})

	t.Run("BUG-011 AC-4: with forge none, done on its branch keeps the not-yet-in-base note, and is done once the base says so", func(t *testing.T) {
		r := judged(t)
		r.shipDone()
		e := r.forged("forge: none\n", nil)
		s := r.state(e, "T-7")
		if s.State == Done || !hasNote(s, "done on its branch, not yet in origin/main") || hasNote(s, noPRNote) {
			t.Fatalf("forge none, done on the branch only: %+v", s)
		}
		r.git("switch", "-q", "main")
		r.git("merge", "-q", "--ff-only", branch)
		r.git("push", "-q", "origin", "main")
		if s := r.state(r.forged("forge: none\n", nil), "T-7"); s.State != Done {
			t.Fatalf("forge none, base done: %+v", s)
		}
	})
}
