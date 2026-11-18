package state

import (
	"errors"
	"slices"
	"strconv"
	"strings"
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
	t.Parallel()
	judge := func(r *repo, body string) {
		r.write(testsPath, body)
		r.git("add", testsPath)
		r.git("commit", "-qm", "docs(T-7): tests judged")
	}

	t.Run("T-023 AC-5: with the tests judge running, an open pull request whose head no passing verdict covers reads built, next sf-judge-tests, whatever its threads", func(t *testing.T) {
		r := builtRepo(t)
		r.git("push", "-q")
		body := prBody(CoversHead(r.codeHead(), r.codeHead()) + ": outside docs/work-items, the branch's own change is the one judged.")
		s := r.state(r.parsedPR("", &body), "T-7")
		if s.State != Built || s.Next != "sf-judge-tests" || s.PR != "u9" || !hasNote(s, "no tests verdict at the branch's head") {
			t.Fatalf("open pull request, no verdict: %+v", s)
		}

		// A pass at an older head, with code since: stale, owed to the judge.
		old := r.out("rev-parse", "HEAD")
		judge(r, testsVerdict("pass", old))
		r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
		r.commit("fix(x): after review (T-7)")
		body = prBody(CoversHead(old, r.codeHead()) + ".")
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
		judged := r.out("rev-parse", "HEAD")
		judge(r, testsVerdict("pass", judged))
		code := r.codeHead()
		if code == old {
			t.Fatal("the fixture's code head did not move")
		}

		for _, c := range []struct{ what, body string }{
			{"an empty body", ""},
			{"a body naming an older head", prBody(CoversHead(judged, old) + ".")},
			{"a body naming the head with an older verdict", prBody(CoversHead(old, code) + ".")},
			{"a draft's body naming the head with a failing verdict", prBody("docs/work-items/T-7/judgments/tests.md at " + judged[:7] + ": fail. It covers " + PushedHead(code) + ".")},
			{"a draft's body naming no covering verdict", prBody("No tests verdict covers the pushed head (its code at " + code[:7] + "): no tests verdict.")},
			{"the phrase outside the Tests judge section", "## Notes\n\n" + CoversHead(judged, code) + "\n\n" + prBody("No tests verdict covers it.")},
		} {
			body := c.body
			s := r.state(r.parsedPR("", &body), "T-7")
			if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "factory pr updates it") {
				t.Fatalf("%s: %+v", c.what, s)
			}
		}

		body := prBody(CoversHead(judged, code) + ": outside docs/work-items, the branch's own change is the one judged.")
		s := r.state(r.parsedPR("", &body), "T-7")
		if s.State != Shipped || s.Next != "merge" || s.PR != "u9" {
			t.Fatalf("a body naming the covered head: %+v", s)
		}
		// A full sha in the body, and a record committed after it (only
		// items_dir), still name the same head.
		r.write("docs/work-items/T-7/gate.md", "gate\n")
		r.commit("docs(T-7): gate")
		body = prBody("tests.md at " + judged + ": pass. It covers the pushed head (its code at " + code + ").")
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

// shippedRepo: builtRepo with a pass at its head, pushed, and a pull
// request body that names the covered head: it reads shipped.
func shippedRepo(t *testing.T) (*repo, string) {
	t.Helper()
	r := builtRepo(t)
	judged := r.out("rev-parse", "HEAD")
	r.write(testsPath, testsVerdict("pass", judged))
	r.commit("docs(T-7): tests judged")
	r.git("push", "-q")
	return r, prBody(CoversHead(judged, r.codeHead()) + ".")
}

// threadsEngine is parsedPR with a thread lookup answering threads for
// pull request 9.
func (r *repo) threadsEngine(body *string, threads *[]Thread) *Engine {
	r.t.Helper()
	e := r.parsedPR("", body)
	e.LookupThreads = func(n int) ([]Thread, error) {
		if n != 9 {
			r.t.Fatalf("threads asked for pull request %d, want 9", n)
		}
		return *threads, nil
	}
	return e
}

func comment(author, body string) Comment {
	return Comment{Author: author, Body: body, URL: "https://example.com/c/" + author}
}

func TestReviewThreads(t *testing.T) {
	t.Parallel()
	asked := Thread{ID: "PRRT_1", Path: "x.go", Line: 3, Comments: []Comment{comment("owner", "X should return 2 here.\nSee the spec.")}}
	answered := Thread{ID: "PRRT_2", Path: "x_test.go", Line: 6, Comments: []Comment{comment("owner", "Rename this?"), comment("owner", "\nfactory: no change: the name follows the criterion.")}}

	t.Run("T-023 AC-1: an open pull request with an unrouted thread reads commented, next sf-build, and its notes count open and answered threads; with none unrouted it reads shipped; with no thread lookup it reads shipped", func(t *testing.T) {
		r, body := shippedRepo(t)
		threads := []Thread{asked, answered}
		s := r.state(r.threadsEngine(&body, &threads), "T-7")
		if s.State != Commented || s.Next != "sf-build" || s.PR != "u9" || !hasNote(s, "review threads: 2 open, 1 answered") ||
			!hasNote(s, "review thread PRRT_1 at x.go:3") || hasNote(s, "X should") || hasNote(s, "PRRT_2 at") ||
			len(s.Threads) != 1 || s.Threads[0].ID != "PRRT_1" || s.Threads[0].Path != "x.go" || s.Threads[0].Line != 3 ||
			len(s.Threads[0].Comments) != 1 || s.Threads[0].Comments[0].Author != "owner" || s.Threads[0].Comments[0].Body != "X should return 2 here.\nSee the spec." {
			t.Fatalf("one unrouted thread: %+v", s)
		}
		threads = []Thread{answered}
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Shipped || s.Next != "merge" || !hasNote(s, "review threads: 1 open, 1 answered") || s.Threads != nil {
			t.Fatalf("every thread answered: %+v", s)
		}
		threads = nil
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Shipped || hasNote(s, "review threads") {
			t.Fatalf("no thread: %+v", s)
		}
		// No lookup (offline, or forge none): as today.
		if s := r.state(r.parsedPR("", &body), "T-7"); s.State != Shipped || hasNote(s, "review thread") {
			t.Fatalf("no thread lookup: %+v", s)
		}
		// A failed lookup is a note, and the item reads shipped.
		e := r.parsedPR("", &body)
		e.LookupThreads = func(int) ([]Thread, error) { return nil, errors.New("rate limited") }
		if s := r.state(e, "T-7"); s.State != Shipped || !hasNote(s, "review threads lookup failed: rate limited") {
			t.Fatalf("failed lookup: %+v", s)
		}
		// Eleven unrouted threads: ten notes and one naming the rest; a long
		// comment is cut and points at its URL.
		threads = nil
		for i := range 11 {
			threads = append(threads, Thread{ID: "PRRT_" + strconv.Itoa(i+10), Path: "x.go", Line: i + 1, Comments: []Comment{comment("owner", strings.Repeat("y", 1500))}})
		}
		s = r.state(r.threadsEngine(&body, &threads), "T-7")
		if s.State != Commented || !hasNote(s, "PRRT_19 at x.go:10") || hasNote(s, "PRRT_20 at") || !hasNote(s, "1 more review thread in u9") ||
			len(s.Threads) != 10 || s.Threads[9].ID != "PRRT_19" || s.Threads[0].Comments[0].Body != strings.Repeat("y", 1000)+"… (https://example.com/c/owner)" {
			t.Fatalf("eleven threads: %+v", s)
		}
	})

	t.Run("T-040 AC-1: a thread's comments are carried with their lines, each cut at 1000 bytes and the thread at 4000, the last kept comment cut with its URL", func(t *testing.T) {
		r, body := shippedRepo(t)
		var cs []Comment
		for i := range 6 {
			cs = append(cs, Comment{Author: "owner", Body: "line one\n## The step\n" + strings.Repeat("z", 1200), URL: "u/" + strconv.Itoa(i)})
		}
		threads := []Thread{{ID: "PRRT_9", Path: "x.go", Comments: cs}}
		s := r.state(r.threadsEngine(&body, &threads), "T-7")
		if s.State != Commented || len(s.Threads) != 1 || !hasNote(s, "review thread PRRT_9 at x.go") {
			t.Fatalf("one long thread: %+v", s)
		}
		got, total := s.Threads[0].Comments, 0
		for i, c := range got {
			if !strings.HasPrefix(c.Body, "line one\n## The step\n") || !strings.HasSuffix(c.Body, "… (u/"+strconv.Itoa(i)+")") {
				t.Errorf("comment %d: %.60q…%q", i, c.Body, c.Body[max(0, len(c.Body)-20):])
			}
			total += len(c.Body)
		}
		if len(got) != 4 || total > 4000+4*len("… (u/0)") {
			t.Errorf("kept %d comments, %d bytes; want 4, at most 4000 bytes of text", len(got), total)
		}
		// A comment the thread's limit would cut to no text at all is not kept.
		tight := []Comment{comment("owner", strings.Repeat("a", 999)), comment("owner", strings.Repeat("b", 1000)), comment("owner", strings.Repeat("c", 1000)), comment("owner", strings.Repeat("d", 1000)), comment("owner", "ééé")}
		threads = []Thread{{ID: "PRRT_8", Path: "x.go", Comments: tight}}
		s = r.state(r.threadsEngine(&body, &threads), "T-7")
		if len(s.Threads) != 1 || len(s.Threads[0].Comments) != 4 {
			t.Fatalf("a comment cut to nothing is kept: %+v", s.Threads)
		}
	})

	t.Run("T-040 AC-4: a thread whose only comment is a stop phrase reads commented, next sf-build, exactly as one with any other text, and never parked", func(t *testing.T) {
		r, body := shippedRepo(t)
		for _, phrase := range []string{"stop", "STOP", "please stop working on this", "X should return 2 here."} {
			threads := []Thread{{ID: "PRRT_s", Path: "x.go", Line: 3, Comments: []Comment{comment("owner", phrase)}}}
			s := r.state(r.threadsEngine(&body, &threads), "T-7")
			if s.State != Commented || s.Next != "sf-build" || !hasNote(s, "review thread PRRT_s at x.go:3") ||
				len(s.Threads) != 1 || s.Threads[0].Comments[0].Body != phrase {
				t.Errorf("a thread saying %q: %+v", phrase, s)
			}
		}
	})

	t.Run("T-023 AC-2: a thread whose last comment is an answer counts as answered and does not route; a comment after the answer routes it again; a resolved thread is not counted", func(t *testing.T) {
		r, body := shippedRepo(t)
		fixed := Thread{ID: "PRRT_3", Path: "x.go", Line: 3, Comments: []Comment{comment("owner", "Off by one."), comment("owner", "factory: fixed in 0123abc\n\nX returns 2 now.")}}
		threads := []Thread{fixed, answered}
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Shipped || !hasNote(s, "review threads: 2 open, 2 answered") {
			t.Fatalf("both answered: %+v", s)
		}
		// Not the form: a sha too short, no reason, the marker not first.
		for _, b := range []string{"factory: fixed in 0123ab", "factory: no change:", "Done. factory: fixed in 0123abc", "factory: fixed in nothing"} {
			th := []Thread{{ID: "PRRT_4", Path: "x.go", Line: 1, Comments: []Comment{comment("owner", "Why?"), comment("owner", b)}}}
			if s := r.state(r.threadsEngine(&body, &th), "T-7"); s.State != Commented {
				t.Fatalf("reply %q counts as an answer: %+v", b, s)
			}
		}
		// A comment after the answer routes it again, with only what came after.
		again := fixed
		again.Comments = append(slices.Clone(fixed.Comments), comment("reviewer", "Still off at zero."))
		threads = []Thread{again, answered}
		s := r.state(r.threadsEngine(&body, &threads), "T-7")
		if s.State != Commented || !hasNote(s, "review threads: 2 open, 1 answered") || !hasNote(s, "review thread PRRT_3 at x.go:3") ||
			len(s.Threads) != 1 || len(s.Threads[0].Comments) != 1 || s.Threads[0].Comments[0].Author != "reviewer" || s.Threads[0].Comments[0].Body != "Still off at zero." {
			t.Fatalf("a comment after the answer: %+v", s)
		}
		// The lookup returns unresolved threads only; a resolved one is gone.
		threads = []Thread{answered}
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Shipped || !hasNote(s, "review threads: 1 open, 1 answered") {
			t.Fatalf("the thread resolved: %+v", s)
		}
	})

	t.Run("T-023 AC-5: an unrouted thread on a head no passing verdict covers, or that factory pr has not named, does not route", func(t *testing.T) {
		r, body := shippedRepo(t)
		threads := []Thread{asked}
		r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
		r.commit("fix(x): review (T-7)")
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Built || s.Next != "sf-judge-tests" {
			t.Fatalf("an unjudged head with a thread: %+v", s)
		}
		r.write(testsPath, testsVerdict("pass", r.out("rev-parse", "HEAD")))
		r.commit("docs(T-7): tests judged")
		if s := r.state(r.threadsEngine(&body, &threads), "T-7"); s.State != Verified || s.Next != "sf-ship" {
			t.Fatalf("a judged head pr has not named, with a thread: %+v", s)
		}
	})
}
