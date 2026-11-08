package state

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// repo builds a git repository with an "origin" remote, so the engine reads
// refs exactly as it does in a real clone.
type repo struct {
	t          *testing.T
	dir, upstr string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	root := t.TempDir()
	r := &repo{t: t, dir: filepath.Join(root, "work"), upstr: filepath.Join(root, "origin.git")}
	r.run(root, "git", "init", "-q", "--bare", "-b", "main", r.upstr)
	r.run(root, "git", "clone", "-q", r.upstr, r.dir)
	r.git("config", "user.email", "t@example.com")
	r.git("config", "user.name", "t")
	r.write("README.md", "x\n")
	r.commit("init")
	r.git("push", "-q", "origin", "main")
	return r
}

func (r *repo) run(dir string, name string, args ...string) {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}
func (r *repo) git(args ...string) { r.t.Helper(); r.run(r.dir, "git", args...) }
func (r *repo) write(path, body string) {
	r.t.Helper()
	p := filepath.Join(r.dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
}
func (r *repo) commit(msg string) { r.t.Helper(); r.git("add", "-A"); r.git("commit", "-qm", msg) }

func item(id, status, kind string, deps string, acs ...string) string {
	s := "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: " + kind + "\npriority: medium\ndepends_on: [" + deps + "]\nacceptance:\n"
	for _, a := range acs {
		s += "  - \"" + a + " something\"\n"
	}
	return s + "---\n\n# " + id + "\n"
}

func (r *repo) engine(prs map[string]PR) *Engine {
	r.t.Helper()
	a := &adapter.Adapter{ItemsDir: "docs/work-items", Base: "origin/main", TestGlobs: []string{"*_test.go"}, Order: []string{"priority", "id"}, SkipPlanKinds: []string{"bug", "chore"}}
	lookup := func(branch string) (*PR, error) {
		if p, ok := prs[branch]; ok {
			return &p, nil
		}
		return nil, nil
	}
	e, err := New(r.dir, a, lookup)
	if err != nil {
		r.t.Fatal(err)
	}
	return e
}

func (r *repo) state(e *Engine, id string) State {
	r.t.Helper()
	s, err := e.Of(id)
	if err != nil {
		r.t.Fatal(err)
	}
	return s
}

func TestStates(t *testing.T) {
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1"))
	r.write("docs/work-items/T-2.md", item("T-2", "pending", "feature", "T-1", "AC-1"))
	r.write("docs/work-items/T-3.md", item("T-3", "pending", "feature", "T-2", "AC-1"))
	r.write("docs/work-items/T-4.md", item("T-4", "pending", "feature", ""))
	r.write("docs/work-items/T-5.md", item("T-5", "parked", "feature", "", "AC-1"))
	r.write("docs/work-items/BUG-1.md", item("BUG-1", "pending", "bug", "", "AC-1"))
	r.commit("items")
	r.git("push", "-q", "origin", "main")

	// T-15 is a branch for a different item than T-1 and must not claim it.
	r.git("switch", "-q", "-c", "feat/T-15-other")
	r.git("switch", "-q", "main")

	e := r.engine(nil)
	for id, want := range map[string]Name{"T-1": Done, "T-2": Ready, "T-3": Blocked, "T-4": Unready, "T-5": Parked, "BUG-1": Ready} {
		if got := r.state(e, id).State; got != want {
			t.Errorf("%s: state %s, want %s", id, got, want)
		}
	}
	if got := r.state(e, "BUG-1").Next; got != "sf-build" {
		t.Errorf("a ready bug skips the plan: next %q", got)
	}
	if got := r.state(e, "T-2").Next; got != "sf-plan" {
		t.Errorf("a ready feature is planned first: next %q", got)
	}

	t.Run("next is the first ready item in order", func(t *testing.T) {
		s, err := e.NextReady()
		if err != nil || s == nil || s.ID != "BUG-1" { // BUG sorts before T by id prefix
			t.Fatalf("next = %+v, %v", s, err)
		}
	})

	t.Run("a branch walks claimed, planned, building, built", func(t *testing.T) {
		r.git("switch", "-q", "-c", "feat/T-2-thing", "main")
		r.write("docs/work-items/T-2.md", item("T-2", "in-progress", "feature", "T-1", "AC-1", "AC-10"))
		r.commit("claim")
		r.git("push", "-q", "-u", "origin", "feat/T-2-thing")
		if got := r.state(r.engine(nil), "T-2"); got.State != Claimed || got.Branch != "feat/T-2-thing" {
			t.Fatalf("after claim: %+v", got)
		}

		r.write("docs/work-items/T-2/plan.md", "# plan\n\n## Owner questions\n\n1. Which way?\n\n## Stages\n")
		r.commit("plan")
		r.git("push", "-q")
		if got := r.state(r.engine(nil), "T-2").State; got != NeedsOwner {
			t.Fatalf("open owner question: %s", got)
		}
		r.write("docs/work-items/T-2/plan.md", "# plan\n\n## Owner questions\n\nNone.\n\n## Stages\n")
		r.commit("answers")
		r.git("push", "-q")
		if got := r.state(r.engine(nil), "T-2").State; got != Planned {
			t.Fatalf("answered plan: %s", got)
		}

		// AC-1 named, AC-10 not: AC-1 must not count as AC-10.
		r.write("x_test.go", "package x\n// t.Run(\"T-2 AC-1: works\")\n")
		r.commit("build")
		r.git("push", "-q")
		got := r.state(r.engine(nil), "T-2")
		if got.State != Building || !slices.Equal(got.Missing, []string{"AC-10"}) {
			t.Fatalf("half built: %+v", got)
		}
		r.write("x_test.go", "package x\n// t.Run(\"T-2 AC-1: works\")\n// t.Run(\"T-2 AC-10: too\")\n")
		r.commit("build more")
		r.git("push", "-q")
		if got := r.state(r.engine(nil), "T-2").State; got != Built {
			t.Fatalf("built: %s", got)
		}
	})

	t.Run("a local branch ahead of its remote is read before it is pushed", func(t *testing.T) {
		r.git("switch", "-q", "-c", "feat/T-3-local", "main")
		r.write("docs/work-items/T-3.md", item("T-3", "in-progress", "feature", "", "AC-1"))
		r.commit("claim")
		r.git("push", "-q", "-u", "origin", "feat/T-3-local")
		r.write("y_test.go", "package x\n// t.Run(\"T-3 AC-1: works\")\n")
		r.commit("build, not pushed")
		got := r.state(r.engine(nil), "T-3")
		if got.State != Built || got.Branch != "feat/T-3-local" {
			t.Fatalf("unpushed build: %+v", got)
		}
		// A local branch behind its remote (another clone pushed) is not:
		// the remote is read.
		r.git("push", "-q")
		r.git("reset", "-q", "--hard", "HEAD~1")
		if got := r.state(r.engine(nil), "T-3").State; got != Built {
			t.Fatalf("local behind remote: %s", got)
		}
		r.git("switch", "-q", "main")
	})

	t.Run("an open PR with the work is shipped even when the branch says done", func(t *testing.T) {
		r.write("docs/work-items/T-2.md", item("T-2", "done", "feature", "T-1", "AC-1", "AC-10"))
		r.commit("done")
		r.git("push", "-q")
		e := r.engine(map[string]PR{"feat/T-2-thing": {Number: 7, State: "OPEN", URL: "u7"}})
		if got := r.state(e, "T-2"); got.State != Shipped || got.PR != "u7" || got.Next != "merge" {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("a PR that only files an item is filing; once merged the item is ready", func(t *testing.T) {
		r.git("switch", "-q", "-c", "docs/BUG-2-file", "main")
		r.write("docs/work-items/BUG-2.md", item("BUG-2", "pending", "bug", "", "AC-1"))
		r.commit("file")
		r.git("push", "-q", "-u", "origin", "docs/BUG-2-file")
		open := r.engine(map[string]PR{"docs/BUG-2-file": {State: "OPEN", URL: "u8"}})
		if got := r.state(open, "BUG-2").State; got != Filing {
			t.Fatalf("open filing PR: %s", got)
		}
		merged := r.engine(map[string]PR{"docs/BUG-2-file": {State: "MERGED", URL: "u8"}})
		if got := r.state(merged, "BUG-2"); got.State != Ready || got.Branch != "" {
			t.Fatalf("merged filing PR: %+v", got)
		}
	})

	t.Run("an uncommitted edit in the checkout changes nothing", func(t *testing.T) {
		r.git("switch", "-q", "main")
		r.write("docs/work-items/T-4.md", item("T-4", "done", "feature", "", "AC-1"))
		if got := r.state(r.engine(nil), "T-4").State; got != Unready {
			t.Fatalf("read the working tree: %s", got)
		}
	})
}

// out runs git in the clone and returns its trimmed output.
func (r *repo) out(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	b, err := cmd.Output()
	if err != nil {
		r.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(b))
}

// parsed builds the engine with an adapter read by the real parser, so the
// defaults (judges: unset means every known judge) are the ones a repository gets.
func (r *repo) parsed(yml string) *Engine {
	r.t.Helper()
	a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+yml), "factory.yml")
	if err != nil {
		r.t.Fatal(err)
	}
	e, err := New(r.dir, a, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	return e
}

func verdict(v, sha string) string {
	return "---\njudge: questions\nverdict: " + v + "\nsha: " + sha + "\n---\n\n## Kept for the owner\n\n- Which way?\n"
}

func hasNote(s State, part string) bool {
	return slices.ContainsFunc(s.Notes, func(n string) bool { return strings.Contains(n, part) })
}

const (
	openPlan   = "# plan\n\n## Owner questions\n\n1. Which way? Recommendation: left.\n\n## Answers taken\n\nNone.\n\n## Stages\n"
	closedPlan = "# plan\n\n## Owner questions\n\nNone.\n\n## Answers taken\n\n- Which way: left (D-1, agent's choice).\n\n## Stages\n"
	planPath   = "docs/work-items/T-7/plan.md"
	judgedPath = "docs/work-items/T-7/judgments/questions.md"
)

func TestQuestionsJudge(t *testing.T) {
	setup := func(t *testing.T) *repo {
		r := newRepo(t)
		r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
		r.commit("file")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-7-judged")
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
		r.write(planPath, openPlan)
		r.commit("plan")
		r.git("push", "-q", "-u", "origin", "feat/T-7-judged")
		return r
	}
	push := func(r *repo, path, body string) {
		r.write(path, body)
		r.commit("edit " + path)
		r.git("push", "-q")
	}

	t.Run("T-007 AC-1: open owner questions with no questions verdict at the plan's sha go to the questions judge", func(t *testing.T) {
		r := setup(t)
		s := r.state(r.parsed(""), "T-7")
		if s.State != Questioned || s.Next != "sf-judge-questions" || !hasNote(s, "no questions verdict") {
			t.Fatalf("plan with questions, no verdict: %+v", s)
		}

		// A verdict at an older blob of the plan is stale: it counts as none.
		old := r.out("hash-object", planPath)
		push(r, planPath, openPlan+"\n1. AC-1, with the edge case.\n")
		push(r, judgedPath, verdict("owner", old))
		if s := r.state(r.parsed(""), "T-7"); s.State != Questioned || s.Next != "sf-judge-questions" || !hasNote(s, "stale") {
			t.Fatalf("stale owner verdict: %+v", s)
		}

		// A sha too short to pin anything, a verdict the questions judge
		// never writes, and a file that does not parse all count as none and
		// never fail the engine.
		cur := r.out("hash-object", planPath)
		for _, body := range []string{verdict("owner", cur[:6]), verdict("fail", cur), "---\nverdict: [owner\n---\n", "no frontmatter\n"} {
			push(r, judgedPath, body)
			if s := r.state(r.parsed(""), "T-7"); s.State != Questioned {
				t.Fatalf("verdict %q: %+v", body, s)
			}
		}

		// judges: [] runs no judge: open questions go to the owner as before.
		if s := r.state(r.parsed("judges: []\n"), "T-7"); s.State != NeedsOwner || s.Next != "owner" {
			t.Fatalf("judges: []: %+v", s)
		}
		// A list without questions is the same.
		if s := r.state(r.parsed("judges: [spec]\n"), "T-7"); s.State != NeedsOwner {
			t.Fatalf("judges: [spec]: %+v", s)
		}

		// With no branch, a plan on the base with questions is judged too.
		r.git("switch", "-q", "main")
		r.write("docs/work-items/T-8.md", item("T-8", "pending", "feature", "", "AC-1"))
		r.write("docs/work-items/T-8/plan.md", openPlan)
		r.commit("T-8 planned through a filing PR")
		r.git("push", "-q", "origin", "main")
		if s := r.state(r.parsed(""), "T-8"); s.State != Questioned || s.Next != "sf-judge-questions" || s.Branch != "" {
			t.Fatalf("plan on the base with questions: %+v", s)
		}
	})

	t.Run("T-007 AC-3: an owner verdict at the plan's sha is needs-owner; a pass with no open questions is planned", func(t *testing.T) {
		r := setup(t)
		push(r, judgedPath, verdict("owner", r.out("hash-object", planPath)))
		s := r.state(r.parsed(""), "T-7")
		if s.State != NeedsOwner || s.Next != "owner" || !hasNote(s, "kept questions for the owner") {
			t.Fatalf("current owner verdict: %+v", s)
		}
		// The engine reads the sha as a prefix of the plan's blob.
		push(r, judgedPath, verdict("owner", r.out("hash-object", planPath)[:7]))
		if s := r.state(r.parsed(""), "T-7"); s.State != NeedsOwner {
			t.Fatalf("owner verdict with a short sha: %+v", s)
		}

		// A current pass while questions are still open: the judge did not
		// finish, and it is owed again.
		push(r, judgedPath, verdict("pass", r.out("hash-object", planPath)))
		if s := r.state(r.parsed(""), "T-7"); s.State != Questioned {
			t.Fatalf("pass with open questions: %+v", s)
		}

		// The judge answers the question, moves it to Answers taken and
		// passes at the plan's new blob.
		r.write(planPath, closedPlan)
		r.write(judgedPath, verdict("pass", r.out("hash-object", planPath)))
		r.commit("questions judged")
		r.git("push", "-q")
		e := r.parsed("")
		if s := r.state(e, "T-7"); s.State != Planned || s.Next != "sf-build" {
			t.Fatalf("pass, no open questions: %+v", s)
		}
		v, ok := e.Verdict("origin/feat/T-7-judged", "T-7", "questions")
		if !ok || v.Judge != "questions" || v.Verdict != "pass" || !strings.Contains(v.Body, "Kept for the owner") {
			t.Fatalf("Verdict read back: %+v, %v", v, ok)
		}
	})
}
