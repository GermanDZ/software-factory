package state

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// parsedPR is parsed with a PRLookup that reads T-7's branch's pull request
// as open, with *body as its body: the test changes body between reads.
func (r *repo) parsedPR(yml string, body *string) *Engine {
	r.t.Helper()
	a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+yml), "factory.yml")
	if err != nil {
		r.t.Fatal(err)
	}
	lookup := func(branch string) (*PR, error) {
		if branch != "feat/T-7-tested" {
			return nil, nil
		}
		return &PR{Number: 9, State: "OPEN", URL: "u9", Body: *body}, nil
	}
	e, err := New(r.dir, a, lookup)
	if err != nil {
		r.t.Fatal(err)
	}
	return e
}

// codeHead is the branch's last commit outside items_dir: the head factory
// pr names in its Tests judge section.
func (r *repo) codeHead() string {
	r.t.Helper()
	return r.out("rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
}

// prBody is a pull request body as factory pr writes it, with tests as its
// Tests judge section.
func prBody(tests string) string {
	return "## Evidence\n\nrows\n\n## Gate\n\ngreen\n\n## Tests judge\n\n" + tests + "\n\n## Not checked\n\n- nothing\n"
}

func TestAnOpenPullRequest(t *testing.T) {
	judge := func(r *repo, body string) {
		r.write(testsPath, body)
		r.git("add", testsPath)
		r.git("commit", "-qm", "docs(T-7): tests judged")
	}

	t.Run("T-023 AC-5: with the tests judge running, an open pull request whose head no passing verdict covers reads built, next sf-judge-tests, whatever its threads", func(t *testing.T) {
		r := builtRepo(t)
		r.git("push", "-q")
		body := prBody(CoversHead(r.codeHead()) + ": outside docs/work-items, the branch's own change is the one judged.")
		s := r.state(r.parsedPR("", &body), "T-7")
		if s.State != Built || s.Next != "sf-judge-tests" || s.PR != "u9" || !hasNote(s, "no tests verdict at the branch's head") {
			t.Fatalf("open pull request, no verdict: %+v", s)
		}

		// A pass at an older head, with code since: stale, owed to the judge.
		old := r.out("rev-parse", "HEAD")
		judge(r, testsVerdict("pass", old))
		r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
		r.commit("fix(x): after review (T-7)")
		body = prBody(CoversHead(r.codeHead()) + ".")
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "stale") {
			t.Fatalf("open pull request, stale pass: %+v", s)
		}

		// A current fail is the judge's route: refuted, next sf-build.
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), "x_test.go:6: asserts nothing"))
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State != Refuted || s.Next != "sf-build" || !hasNote(s, "x_test.go:6: asserts nothing") {
			t.Fatalf("open pull request, current fail: %+v", s)
		}

		// A stage of several shipped (a criterion no test names) reads
		// shipped as before: tested is defined only for a built item.
		r.git("rm", "-q", testsPath)
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		r.commit("docs(T-7): a second criterion")
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State != Shipped || s.Next != "merge" {
			t.Fatalf("open pull request, a criterion unnamed: %+v", s)
		}
	})

	t.Run("T-023 AC-6: an open pull request whose head a passing verdict covers reads verified, next sf-ship, until its body's Tests judge section names that head, then shipped", func(t *testing.T) {
		r := builtRepo(t)
		old := r.codeHead()
		r.write("x.go", "package x\n\nfunc X() int { return 1 } // reviewed\n")
		r.commit("fix(x): review (T-7)")
		judge(r, testsVerdict("pass", r.out("rev-parse", "HEAD")))
		code := r.codeHead()
		if code == old {
			t.Fatal("the fixture's code head did not move")
		}

		for _, c := range []struct{ what, body string }{
			{"an empty body", ""},
			{"a body naming an older head", prBody(CoversHead(old) + ".")},
			{"a draft's body naming no covering verdict", prBody("No tests verdict covers the pushed head (its code at " + code[:7] + "): no tests verdict.")},
			{"the phrase outside the Tests judge section", "## Notes\n\n" + CoversHead(code) + "\n\n" + prBody("No tests verdict covers it.")},
		} {
			body := c.body
			s := r.state(r.parsedPR("", &body), "T-7")
			if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "factory pr updates it") {
				t.Fatalf("%s: %+v", c.what, s)
			}
		}

		body := prBody(CoversHead(code) + ": outside docs/work-items, the branch's own change is the one judged.")
		s := r.state(r.parsedPR("", &body), "T-7")
		if s.State != Shipped || s.Next != "merge" || s.PR != "u9" {
			t.Fatalf("a body naming the covered head: %+v", s)
		}
		// A full sha in the body, and a record committed after it (only
		// items_dir), still name the same head.
		r.write("docs/work-items/T-7/gate.md", "gate\n")
		r.commit("docs(T-7): gate")
		body = prBody("It covers the pushed head (its code at " + code + ").")
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State != Shipped {
			t.Fatalf("a full sha, a record after it: %+v", s)
		}
	})

	t.Run("T-023 AC-6: with no tests judge an open pull request reads shipped as today; an unpushed code commit on its local branch reads built, next sf-ship", func(t *testing.T) {
		r := builtRepo(t)
		r.git("push", "-q")
		body := ""
		if s := r.state(r.parsedPR("judges: []\n", &body), "T-7"); s.State != Shipped || s.Next != "merge" {
			t.Fatalf("no tests judge, pushed: %+v", s)
		}
		// A commit inside items_dir only, unpushed, changes nothing.
		r.write("docs/work-items/T-7/ship-notes.md", "notes\n")
		r.commit("docs(T-7): notes")
		if s := r.state(r.parsedPR("judges: []\n", &body), "T-7"); s.State != Shipped {
			t.Fatalf("no tests judge, an unpushed record: %+v", s)
		}
		r.write("x.go", "package x\n\nfunc X() int { return 1 } // review fix\n")
		r.commit("fix(x): review (T-7)")
		if s := r.state(r.parsedPR("judges: []\n", &body), "T-7"); s.State != Built || s.Next != "sf-ship" || !hasNote(s, "not pushed") {
			t.Fatalf("no tests judge, an unpushed fix: %+v", s)
		}
		r.git("push", "-q")
		if s := r.state(r.parsedPR("judges: []\n", &body), "T-7"); s.State != Shipped {
			t.Fatalf("no tests judge, the fix pushed: %+v", s)
		}
	})
}
