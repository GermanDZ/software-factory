package state

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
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
	t.Parallel()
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
		r.git("switch", "-q", "feat/T-2-thing")
		r.write("docs/work-items/T-2.md", item("T-2", "done", "feature", "T-1", "AC-1", "AC-10"))
		r.commit("done")
		r.git("push", "-q")
		r.git("switch", "-q", "main")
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

// mergeToMain merges branch into main with a merge commit and pushes main,
// as the forge does when the owner merges a pull request.
func (r *repo) mergeToMain(branch string) {
	r.t.Helper()
	r.git("switch", "-q", "main")
	r.git("merge", "-q", "--no-ff", "-m", "Merge "+branch, branch)
	r.git("push", "-q", "origin", "main")
}

func TestBranchChoice(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "done", "feature", "", "AC-1"))
	r.commit("items")
	r.git("push", "-q", "origin", "main")

	// file pushes a filing branch for id and merges it, as a filing pull
	// request does.
	file := func(id string) {
		t.Helper()
		r.git("switch", "-q", "-c", "docs/"+id+"-file", "main")
		r.write("docs/work-items/"+id+".md", item(id, "pending", "bug", "", "AC-1"))
		r.commit("file " + id)
		r.git("push", "-q", "-u", "origin", "docs/"+id+"-file")
		r.mergeToMain("docs/" + id + "-file")
	}
	// build claims id on branch and names its criterion in a test there.
	build := func(id, branch, testFile string) {
		t.Helper()
		r.git("switch", "-q", "-c", branch, "main")
		r.write("docs/work-items/"+id+".md", item(id, "in-progress", "bug", "", "AC-1"))
		r.commit("claim " + id)
		r.write(testFile, "package x\n// t.Run(\""+id+" AC-1: fixed\")\n")
		r.commit("build " + id)
		r.git("push", "-q", "-u", "origin", branch)
		r.git("switch", "-q", "main")
	}

	t.Run("BUG-006 AC-1: a merged filing branch does not hide the unmerged branch building the item", func(t *testing.T) {
		file("BUG-1")
		build("BUG-1", "fix/BUG-1-x", "bug1_test.go")
		// docs/BUG-1-file sorts before fix/BUG-1-x; offline nothing says it merged
		// but git, and online its pull request is merged.
		offline := r.state(r.engine(nil), "BUG-1")
		online := r.state(r.engine(map[string]PR{"docs/BUG-1-file": {State: "MERGED", URL: "u1"}}), "BUG-1")
		for name, got := range map[string]State{"offline": offline, "online": online} {
			if got.State != Built || got.Branch != "fix/BUG-1-x" {
				t.Errorf("%s: %+v, want built on fix/BUG-1-x", name, got)
			}
		}
		if ref, name := r.engine(nil).Ref("BUG-1"); ref != "origin/fix/BUG-1-x" || name != "fix/BUG-1-x" {
			t.Errorf("Ref = %q, %q", ref, name)
		}
	})

	t.Run("BUG-006 AC-2: with only a merged branch named after it, the item is read from the base", func(t *testing.T) {
		file("BUG-2")
		got := r.state(r.engine(nil), "BUG-2")
		if got.State != Ready || got.Branch != "" || got.Next != "sf-build" {
			t.Fatalf("offline: %+v, want ready from the base with no branch", got)
		}
		e := r.engine(nil)
		if ref, name := e.Ref("BUG-2"); ref != e.Adapter.Base || name != "" {
			t.Errorf("Ref = %q, %q, want the base %q", ref, name, e.Adapter.Base)
		}
		// The clone's own docs/BUG-2-file, left behind after the merge, claims
		// nothing either: the remote one is gone and the local one is merged.
		r.git("push", "-q", "origin", "--delete", "docs/BUG-2-file")
		r.git("fetch", "-q", "--prune", "origin")
		if r.out("rev-parse", "--verify", "-q", "refs/heads/docs/BUG-2-file") == "" {
			t.Fatal("the local filing branch is gone; the case is not set up")
		}
		if got := r.state(r.engine(nil), "BUG-2"); got.State != Ready || got.Branch != "" {
			t.Errorf("merged local branch: %+v", got)
		}
	})

	t.Run("a branch at the base's tip still claims, as an interrupted claim with no commit yet does (D-020)", func(t *testing.T) {
		r.write("docs/work-items/BUG-4.md", item("BUG-4", "pending", "bug", "", "AC-1"))
		r.commit("file BUG-4")
		r.git("push", "-q", "origin", "main")
		r.git("branch", "-q", "fix/BUG-4-started", "main")
		if got := r.state(r.engine(nil), "BUG-4"); got.State != Claimed || got.Branch != "fix/BUG-4-started" {
			t.Fatalf("branch at the tip: %+v, want claimed", got)
		}
		// Once the base moves past it, the same branch is merged history.
		r.write("README.md", "y\n")
		r.commit("move on")
		r.git("push", "-q", "origin", "main")
		if got := r.state(r.engine(nil), "BUG-4"); got.State != Ready || got.Branch != "" {
			t.Errorf("branch the base moved past: %+v, want ready", got)
		}
	})

	t.Run("of two unmerged branches the one with work is read, and the note names the other", func(t *testing.T) {
		file("BUG-3")
		// chore/BUG-3-a sorts first and only claims; fix/BUG-3-b has the work.
		r.git("switch", "-q", "-c", "chore/BUG-3-a", "main")
		r.write("docs/work-items/BUG-3.md", item("BUG-3", "in-progress", "bug", "", "AC-1"))
		r.commit("claim BUG-3")
		r.git("push", "-q", "-u", "origin", "chore/BUG-3-a")
		r.git("switch", "-q", "main")
		build("BUG-3", "fix/BUG-3-b", "bug3_test.go")
		got := r.state(r.engine(nil), "BUG-3")
		if got.State != Built || got.Branch != "fix/BUG-3-b" {
			t.Fatalf("%+v, want built on fix/BUG-3-b", got)
		}
		if !hasNote(got, "chore/BUG-3-a") {
			t.Errorf("notes %q do not name the other branch", got.Notes)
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
	t.Parallel()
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
		// With no owner judge (T-031 sends it there when one runs).
		s := r.state(r.parsed("judges: [questions, tests, spec]\n"), "T-7")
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

const testsPath = "docs/work-items/T-7/judgments/tests.md"

func testsVerdict(v, sha string, findings ...string) string {
	s := "---\njudge: tests\nverdict: " + v + "\nsha: " + sha + "\n---\n\n## Findings\n\n"
	if len(findings) == 0 {
		return s + "- no findings\n"
	}
	for _, f := range findings {
		s += "- " + f + "\n"
	}
	return s
}

// builtRepo: T-7 filed on the base, claimed and planned on its pushed branch,
// and built locally (not pushed, as the build step leaves it): code and a
// test naming its one criterion.
func builtRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
	r.commit("file")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", "feat/T-7-tested")
	r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
	r.write(planPath, closedPlan)
	r.commit("plan")
	r.git("push", "-q", "-u", "origin", "feat/T-7-tested")
	r.write("x.go", "package x\n\nfunc X() int { return 1 }\n")
	r.write("x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: X is one\", func(t *testing.T) {})\n}\n")
	r.commit("build")
	return r
}

func TestTestsJudge(t *testing.T) {
	t.Parallel()
	// judge commits only the verdict file, as the judge step does.
	judge := func(r *repo, body string) {
		r.write(testsPath, body)
		r.git("add", testsPath)
		r.git("commit", "-qm", "docs(T-7): tests judged")
	}

	t.Run("T-009 AC-1: a built item with no tests verdict at the branch's head is next-stepped to the tests judge", func(t *testing.T) {
		r := builtRepo(t)
		s := r.state(r.parsed(""), "T-7")
		if s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "no tests verdict at the branch's head") || s.Branch != "feat/T-7-tested" {
			t.Fatalf("built, no verdict: %+v", s)
		}

		// A verdict at an older commit, with different code since, is stale.
		old := r.out("rev-parse", "HEAD")
		r.write("x.go", "package x\n\nfunc X() int { return 2 }\n")
		r.commit("fix X")
		judge(r, testsVerdict("pass", old))
		if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "stale") || !hasNote(s, old[:7]) {
			t.Fatalf("stale pass: %+v", s)
		}

		// A sha too short to pin anything, a verdict the tests judge never
		// writes, a sha that is not a commit, a file that does not parse and
		// one with no frontmatter all count as none and never fail the engine.
		head := r.out("rev-parse", "HEAD")
		for _, c := range []struct{ body, note string }{
			{testsVerdict("pass", head[:6]), "not 7 to 64 hex digits"},
			{testsVerdict("owner", head), "not pass or fail"},
			{testsVerdict("pass", "-"+head[:7]), "not 7 to 64 hex digits"},
			{testsVerdict("pass", strings.Repeat("a", 40)), "names no commit"},
			{"---\nverdict: [pass\n---\n", "no tests verdict"},
			{"no frontmatter\n", "no tests verdict"},
		} {
			judge(r, c.body)
			if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, c.note) {
				t.Fatalf("verdict %q, want a note with %q: %+v", c.body, c.note, s)
			}
		}

		// judges: [] runs no judge, and a list without tests is the same:
		// built goes to ship as before, whatever verdict file is there.
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), "x_test.go:6: asserts nothing; assert X()"))
		for _, yml := range []string{"judges: []\n", "judges: [questions]\n"} {
			if s := r.state(r.parsed(yml), "T-7"); s.State != Built || s.Next != "sf-ship" {
				t.Fatalf("%s: %+v", strings.TrimSpace(yml), s)
			}
		}
	})

	t.Run("T-009 AC-2: a fail verdict at the head is refuted, next sf-build, with its findings in the notes; a pass is verified, next sf-ship", func(t *testing.T) {
		r := builtRepo(t)
		finding := "x_test.go:6: the subtest asserts nothing; call X() and compare with 1"
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), finding, "x.go:3: X is untested at zero; add a case"))
		e := r.parsed("")
		s := r.state(e, "T-7")
		if s.State != Refuted || s.Next != "sf-build" || !hasNote(s, "the tests judge refuted the branch") || !slices.Contains(s.Notes, finding) {
			t.Fatalf("current fail: %+v", s)
		}
		v, ok := e.Verdict("feat/T-7-tested", "T-7", "tests")
		if !ok || v.Judge != "tests" || v.Verdict != "fail" || !slices.Equal(v.Findings(), []string{finding, "x.go:3: X is untested at zero; add a case"}) {
			t.Fatalf("Verdict read back: %+v, %v, findings %q", v, ok, v.Findings())
		}

		// A commit that touches only items_dir keeps the verdict current.
		r.write(planPath, closedPlan+"\n1. AC-1, again.\n")
		r.commit("docs(T-7): plan edit")
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted {
			t.Fatalf("after a plan edit: %+v", s)
		}
		// Any other change makes it stale: the judge is owed again.
		r.write("x.go", "package x\n\nfunc X() int { return 1 } // fixed\n")
		r.commit("fix(x): answer the findings (T-7)")
		if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "stale") {
			t.Fatalf("after a code change: %+v", s)
		}

		// A pass at the new head, by a 7-digit prefix, is verified.
		judge(r, testsVerdict("pass", r.out("rev-parse", "HEAD")[:7]))
		if s := r.state(r.parsed(""), "T-7"); s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "the tests judge passed the branch") {
			t.Fatalf("current pass: %+v", s)
		}

		// Eleven findings give ten notes and one naming the file for the rest.
		var many []string
		for i := range 11 {
			many = append(many, "x.go:"+strconv.Itoa(i+1)+": finding "+strconv.Itoa(i+1))
		}
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), many...))
		s = r.state(r.parsed(""), "T-7")
		if s.State != Refuted || !slices.Contains(s.Notes, many[9]) || slices.Contains(s.Notes, many[10]) || !hasNote(s, "1 more finding in "+testsPath) {
			t.Fatalf("eleven findings: %+v", s)
		}

		// A fail with no `- ` lines points at the file.
		judge(r, "---\njudge: tests\nverdict: fail\nsha: "+r.out("rev-parse", "HEAD")+"\n---\n\n1. x.go:3: a numbered finding\n")
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted || !hasNote(s, "its findings are in "+testsPath) {
			t.Fatalf("fail with no finding lines: %+v", s)
		}

		// A fix inside items_dir alone keeps the verdict current, so the build
		// deletes the verdict with it: the item is built again, owed to the judge.
		r.write(planPath, closedPlan+"\n1. AC-1, every fact with file:line.\n")
		r.commit("docs(T-7): answer a plan finding")
		if s := r.state(r.parsed(""), "T-7"); s.State != Refuted {
			t.Fatalf("after a fix inside items_dir: %+v", s)
		}
		r.git("rm", "-q", testsPath)
		r.commit("fix(T-7): answer the findings")
		if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" {
			t.Fatalf("after deleting the verdict: %+v", s)
		}
	})

	// judgedAfterShare: builtRepo, then lib.go (six lines) on the base, merged
	// into the branch, the branch's own change to its line 2, and a pass at
	// that head. It returns the judged sha.
	judgedAfterShare := func(t *testing.T) (*repo, string) {
		t.Helper()
		r := builtRepo(t)
		r.git("switch", "-q", "main")
		r.write("lib.go", "package x\n// two\n// three\n// four\n// five\n// six\n")
		r.commit("lib on main")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "feat/T-7-tested")
		r.git("merge", "-q", "--no-edit", "origin/main")
		r.write("lib.go", "package x\n// two, the branch's\n// three\n// four\n// five\n// six\n")
		r.commit("feat(T-7): the branch's line two")
		sha := r.out("rev-parse", "HEAD")
		judge(r, testsVerdict("pass", sha))
		return r, sha
	}
	// onMain commits files on main and pushes it, leaving the branch checked out.
	onMain := func(r *repo, msg string, files map[string]string) {
		r.t.Helper()
		r.git("switch", "-q", "main")
		for p, b := range files {
			r.write(p, b)
		}
		r.commit(msg)
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "feat/T-7-tested")
	}

	t.Run("T-029 AC-1: a passing verdict stays verified across a clean merge of the base", func(t *testing.T) {
		r, sha := judgedAfterShare(t)
		if s := r.state(r.parsed(""), "T-7"); s.State != Verified {
			t.Fatalf("before the merge: %+v", s)
		}
		// The base changes the file the branch changed, other lines, and adds one.
		onMain(r, "code on main", map[string]string{
			"lib.go": "package x\n// two\n// three\n// four\n// five, the base's\n// six\n",
			"new.go": "package x\n\nfunc New() int { return 3 }\n",
		})
		r.git("merge", "-q", "--no-edit", "origin/main")
		if r.out("rev-parse", "HEAD") == sha {
			t.Fatal("the merge moved nothing")
		}
		s := r.state(r.parsed(""), "T-7")
		if s.State != Verified || s.Next != "sf-ship" || !hasNote(s, "the tests judge passed the branch at "+sha[:7]) {
			t.Fatalf("after a clean base merge: %+v", s)
		}

		// A merge whose only conflict is in items_dir (the item file both
		// sides edited) is still clean outside it.
		onMain(r, "park T-7, more code", map[string]string{
			"docs/work-items/T-7.md": item("T-7", "parked", "feature", "", "AC-1"),
			"more.go":                "package x\n\nfunc More() int { return 4 }\n",
		})
		cmd := exec.Command("git", "merge", "-q", "--no-edit", "origin/main")
		cmd.Dir = r.dir
		if err := cmd.Run(); err == nil {
			t.Fatal("the item file did not conflict")
		}
		r.git("checkout", "--ours", "docs/work-items/T-7.md")
		r.git("add", "docs/work-items/T-7.md")
		r.git("commit", "-q", "--no-edit")
		if s := r.state(r.parsed(""), "T-7"); s.State != Verified {
			t.Fatalf("after a merge conflicting only in items_dir: %+v", s)
		}
	})

	t.Run("T-029 AC-2: a commit of its own or a conflict resolved after the verdict reads stale", func(t *testing.T) {
		stale := func(t *testing.T, r *repo, what string) {
			t.Helper()
			if s := r.state(r.parsed(""), "T-7"); s.State != Built || s.Next != "sf-judge-tests" || !hasNote(s, "the tests verdict is stale") {
				t.Fatalf("%s: %+v", what, s)
			}
		}

		t.Run("own commit after a clean merge", func(t *testing.T) {
			r, _ := judgedAfterShare(t)
			onMain(r, "code on main", map[string]string{"new.go": "package x\n"})
			r.git("merge", "-q", "--no-edit", "origin/main")
			r.write("x.go", "package x\n\nfunc X() int { return 1 } // own change\n")
			r.commit("own change")
			stale(t, r, "own commit after a clean merge")
		})

		// conflict: the base changes line two, the one the branch changed;
		// the merge is resolved by writing lib.go as body.
		conflict := func(t *testing.T, body string) *repo {
			t.Helper()
			r, _ := judgedAfterShare(t)
			onMain(r, "line two on main", map[string]string{"lib.go": "package x\n// two, the base's\n// three\n// four\n// five\n// six\n"})
			cmd := exec.Command("git", "merge", "-q", "--no-edit", "origin/main")
			cmd.Dir = r.dir
			if err := cmd.Run(); err == nil {
				t.Fatal("lib.go did not conflict")
			}
			r.write("lib.go", body)
			r.git("add", "lib.go")
			r.git("commit", "-q", "--no-edit")
			return r
		}
		t.Run("a conflict resolved to a third text", func(t *testing.T) {
			r := conflict(t, "package x\n// two, both\n// three\n// four\n// five\n// six\n")
			stale(t, r, "a third text")
		})
		t.Run("a conflict resolved to the base's side", func(t *testing.T) {
			r := conflict(t, "package x\n// two, the base's\n// three\n// four\n// five\n// six\n")
			stale(t, r, "the base's side")
		})
		// A resolution that leaves the tree outside items_dir the one the
		// judge saw is that code, as a revert to it is (D-017 §1, D-041 §2).
		t.Run("a conflict resolved to the judged tree stays current", func(t *testing.T) {
			r := conflict(t, "package x\n// two, the branch's\n// three\n// four\n// five\n// six\n")
			if s := r.state(r.parsed(""), "T-7"); s.State != Verified {
				t.Fatalf("the judged tree: %+v", s)
			}
		})
	})
}

// TestWork is what counts as work on a branch (BUG-007, D-028): the
// branch's tree against its merge-base with the base, outside items_dir,
// less the files it adds under the adapter's decisions directory.
func TestWork(t *testing.T) {
	t.Parallel()
	// setup files T-7 on main and pushes a claim with a plan on
	// feat/T-7-x; withQuestions picks the plan.
	setup := func(t *testing.T, plan string) *repo {
		r := newRepo(t)
		r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
		r.commit("file")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-7-x")
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
		r.write(planPath, plan)
		r.commit("plan")
		r.git("push", "-q", "-u", "origin", "feat/T-7-x")
		return r
	}
	// onMain commits a code change on main and pushes it.
	onMain := func(r *repo, path string) {
		r.t.Helper()
		r.git("switch", "-q", "main")
		r.write(path, "package x\n")
		r.commit("base " + path)
		r.git("push", "-q", "origin", "main")
	}
	// mergeBase merges origin/main into the branch and pushes it.
	mergeBase := func(r *repo) {
		r.t.Helper()
		r.git("switch", "-q", "feat/T-7-x")
		r.git("fetch", "-q")
		r.git("merge", "-q", "--no-ff", "-m", "merge base", "origin/main")
		r.git("push", "-q")
	}
	const decisions = "decisions: docs/decisions\n"

	t.Run("BUG-007 AC-1: a plan branch that merged the base reads planned, not building, after the base moves on", func(t *testing.T) {
		r := setup(t, closedPlan)
		onMain(r, "a.go")
		mergeBase(r)
		if s := r.state(r.parsed(decisions), "T-7"); s.State != Planned {
			t.Fatalf("base at the merged commit: %+v", s)
		}
		onMain(r, "b.go") // the base gains a commit outside items_dir the branch lacks
		if s := r.state(r.parsed(decisions), "T-7"); s.State != Planned || s.Next != "sf-build" {
			t.Fatalf("base moved on: %+v", s)
		}

		// With owner questions open, the plan still goes to the questions
		// judge rather than straight to the build.
		q := setup(t, openPlan)
		onMain(q, "a.go")
		mergeBase(q)
		onMain(q, "b.go")
		if s := q.state(q.parsed(decisions), "T-7"); s.State != Questioned || s.Next != "sf-judge-questions" {
			t.Fatalf("open questions, base moved on: %+v", s)
		}
	})

	t.Run("BUG-007 AC-2: a branch with a commit of its own outside items_dir still reads building after it merges the base and the base moves on", func(t *testing.T) {
		r := setup(t, closedPlan)
		r.write("x.go", "package x\n")
		r.commit("build")
		r.git("push", "-q")
		onMain(r, "a.go")
		mergeBase(r)
		onMain(r, "b.go")
		if s := r.state(r.parsed(decisions), "T-7"); s.State != Building || s.Next != "sf-build" {
			t.Fatalf("own work, base merged and moved on: %+v", s)
		}
	})

	t.Run("BUG-007 AC-3: a branch that only adds decisions outside items_dir reads filing, not shipped, while its pull request is open", func(t *testing.T) {
		r := newRepo(t)
		r.write("docs/decisions/D-1.md", "# D-1\n")
		r.commit("a decision")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "docs/T-9-file")
		r.write("docs/work-items/T-9.md", item("T-9", "pending", "feature", "", "AC-1"))
		r.write("docs/decisions/D-2.md", "# D-2\n")
		r.commit("file T-9 with D-2")
		r.git("push", "-q", "-u", "origin", "docs/T-9-file")
		open := func(yml string) State {
			a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+yml), "factory.yml")
			if err != nil {
				t.Fatal(err)
			}
			e, err := New(r.dir, a, func(b string) (*PR, error) {
				if b == "docs/T-9-file" {
					return &PR{Number: 9, State: "OPEN", URL: "u9"}, nil
				}
				return nil, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			return r.state(e, "T-9")
		}
		if s := open(decisions); s.State != Filing {
			t.Fatalf("an added decision: %+v", s)
		}
		// With no decisions directory in the adapter, the file is work.
		if s := open(""); s.State != Shipped {
			t.Fatalf("no decisions directory: %+v", s)
		}
		// Editing a decision the base already has is work.
		r.write("docs/decisions/D-1.md", "# D-1, changed\n")
		r.commit("edit D-1")
		r.git("push", "-q")
		if s := open(decisions); s.State != Shipped {
			t.Fatalf("an edited decision: %+v", s)
		}
		// So is code beside an added decision.
		r.git("reset", "-q", "--hard", "HEAD~1")
		r.write("x.go", "package x\n")
		r.commit("code")
		r.git("push", "-q", "-f")
		if s := open(decisions); s.State != Shipped {
			t.Fatalf("a decision and code: %+v", s)
		}
	})

	t.Run("a commit and its revert outside items_dir are not work", func(t *testing.T) {
		r := setup(t, closedPlan)
		r.write("docs/gotchas.md", "a trap\n")
		r.commit("note")
		r.git("revert", "--no-edit", "HEAD")
		r.git("push", "-q")
		if s := r.state(r.parsed(decisions), "T-7"); s.State != Planned {
			t.Fatalf("commit and revert: %+v", s)
		}
	})
}
