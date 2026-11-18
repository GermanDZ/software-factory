package brief

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
	"github.com/GermanDZ/software-factory/steps"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, path, body string) {
	t.Helper()
	p := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture: a clone with T-1 (done), T-2 citing T-1, D-1 and D-9 (missing),
// and T-2 claimed and planned on its own pushed branch.
func fixture(t *testing.T, decisions string) *state.Engine {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	run(t, root, "git", "init", "-q", "--bare", "-b", "main", up)
	run(t, root, "git", "clone", "-q", up, dir)
	run(t, dir, "git", "config", "user.email", "t@example.com")
	run(t, dir, "git", "config", "user.name", "t")
	write(t, dir, "docs/work-items/T-1.md", "---\nid: T-1\ntitle: first\nstatus: done\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n")
	write(t, dir, "docs/work-items/T-2.md", "---\nid: T-2\ntitle: second\nstatus: pending\nkind: feature\npriority: high\ndepends_on: [T-1]\nacceptance: [\"AC-1 x\", \"AC-2 y\"]\n---\n\n# T-2\n\nBuilds on T-1, as D-1 says; see D-9.\n")
	write(t, dir, "docs/decisions/D-1.md", "# D-1 — the first call\n")
	write(t, dir, "docs/decisions.md", "# Decisions\n\n## D-1 — the first call, in one file\n\nbody\n\n## D-2 — another\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "init")
	run(t, dir, "git", "push", "-q", "origin", "main")
	run(t, dir, "git", "switch", "-q", "-c", "feat/T-2-second")
	write(t, dir, "docs/work-items/T-2/plan.md", "# plan\n\n## Owner questions\n\nNone.\n\n## Stages\n\n1. AC-1, AC-2\n")
	write(t, dir, "x_test.go", "package x\n// T-2 AC-1\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "plan and half")
	run(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-2-second")

	a := &adapter.Adapter{ItemsDir: "docs/work-items", Base: "origin/main", TestGlobs: []string{"*_test.go"},
		Order: []string{"priority", "id"}, SkipPlanKinds: []string{"bug", "chore"}, Merge: "owner",
		Decisions: decisions, ReadFirst: adapter.ReadList{"all": {"CLAUDE.md"}},
		Commands: map[string]string{"gate": "make check", "test": "go test {packages}"}}
	e, err := state.New(dir, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestBrief(t *testing.T) {
	e := fixture(t, "docs/decisions")
	b, err := Build(e, "T-2", "")
	if err != nil {
		t.Fatal(err)
	}
	if b.Step.Step != "build" || b.State.State != state.Building {
		t.Fatalf("step %s from %s, want build from building", b.Step.Step, b.State.State)
	}
	for _, want := range []string{
		"`factory state T-2` must read built",
		"- Branch: `feat/T-2-second`",
		"- Criteria no test names yet: AC-2",
		"`go test {packages}` on what you touched",
		"the `fast` command (the adapter names none",
		"## The plan (`docs/work-items/T-2/plan.md`)",
		"- T-1 (done): first",
		"# D-1 — the first call\n",
		"Also cited, not copied here: D-9 (not found in docs/decisions).",
		"- `CLAUDE.md`",
	} {
		if !strings.Contains(b.Text, want) {
			t.Errorf("brief lacks %q", want)
		}
	}

	t.Run("a decision log in one file gives the decision's section", func(t *testing.T) {
		b, err := Build(fixture(t, "docs/decisions.md"), "T-2", "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.Text, "## D-1 — the first call, in one file\n\nbody\n````") || strings.Contains(b.Text, "D-2 — another") {
			t.Errorf("wrong section:\n%s", b.Text)
		}
	})

	t.Run("a named step out of order is briefed with a warning", func(t *testing.T) {
		b, err := Build(e, "T-2", "ship")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.Text, "this step starts from built, verified, conflicted or shipped: check") || !strings.Contains(b.Text, "Don't merge: the owner does.") {
			t.Errorf("no warning or merge rule:\n%s", b.Text)
		}
	})

	t.Run("T-013 AC-4: the ship brief calls gate, evidence and pr as tools and keeps only the review, the fixes and the merge rule", func(t *testing.T) {
		check := func(t *testing.T, e *state.Engine, tools []string) string {
			t.Helper()
			b, err := Build(e, "T-2", "ship")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range append(tools, "`make check`", "sf-ac-reviewer", "/code-review", "ship-notes.md", "## Not checked", "Don't merge: the owner does.") {
				if !strings.Contains(b.Text, want) {
					t.Errorf("the ship brief lacks %q:\n%s", want, b.Text)
				}
			}
			for _, gone := range []string{"git merge", "git fetch", "a table of every AC-n", "Push the branch", "from the repository's template", "where the gate ran"} {
				if strings.Contains(b.Text, gone) {
					t.Errorf("the ship brief still spells out %q:\n%s", gone, b.Text)
				}
			}
			return b.Text
		}
		calls := []string{"`factory gate T-2`", "`factory evidence T-2`", "`factory pr T-2`"}
		if text := check(t, e, calls); !strings.Contains(text, "opens a draft") {
			t.Errorf("the github brief does not say pr opens a draft while anything is red:\n%s", text)
		}

		none := *e.Adapter
		none.Forge = "none"
		en := *e
		en.Adapter = &none
		if text := check(t, &en, calls); !strings.Contains(text, "shipped.md") {
			t.Errorf("the forge none brief does not name shipped.md:\n%s", text)
		}

		over := *e.Adapter
		over.Tools = map[string]string{"gate": "bin/gate {id}"}
		eo := *e
		eo.Adapter = &over
		check(t, &eo, []string{"`bin/gate T-2`", "`factory evidence T-2`", "`factory pr T-2`"})

		st, _ := steps.Get("ship")
		skill := mustSkill(t, st)
		for _, want := range []string{"`factory gate $0`", "`factory evidence $0`", "`factory pr $0`"} {
			if !strings.Contains(skill, want) {
				t.Errorf("the ship skill lacks %q", want)
			}
		}
	})

	t.Run("BUG-005 AC-1: the sf-plan brief sends a trap found while planning to the plan and keeps the plan branch inside the items directory", func(t *testing.T) {
		b, err := Build(e, "T-2", "plan")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-plan" {
			t.Fatalf("briefed %s, want sf-plan", b.Step.Skill)
		}
		text := strings.Join(strings.Fields(b.Text), " ")
		for _, want := range []string{
			"- `## For the build session`:",
			"A trap found while planning goes into the plan's `## For the build session` section, not into a doc",
			"the plan branch changes nothing outside docs/work-items",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("sf-plan brief lacks %q:\n%s", want, b.Text)
			}
		}
	})

	t.Run("T-011 AC-1: a step calling a tool renders factory <name> <ID> in the brief and factory <name> $0 in the skill", func(t *testing.T) {
		st := steps.Step{Step: "x", Skill: "sf-x", Description: "d", Model: "sonnet", Body: "Run {{tool \"claim\"}}."}
		out, err := st.Render(Ctx(e, "T-2"))
		if err != nil {
			t.Fatal(err)
		}
		if out != "Run `factory claim T-2`." {
			t.Errorf("brief renders %q, want Run `factory claim T-2`.", out)
		}
		skill, err := st.SkillFile()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(skill, "Run `factory claim $0`.") {
			t.Errorf("skill lacks Run `factory claim $0`.:\n%s", skill)
		}
	})

	t.Run("an adapter's tool override renders as its own command, expanded", func(t *testing.T) {
		e := fixture(t, "docs/decisions")
		e.Adapter.Tools = map[string]string{"claim": "bin/claim {id} {branch} {base} {items_dir} {packages}"}
		st := steps.Step{Step: "x", Skill: "sf-x", Body: "Run {{tool \"claim\"}}; then {{tool \"noop\"}}."}
		out, err := st.Render(Ctx(e, "T-2"))
		if err != nil {
			t.Fatal(err)
		}
		// {base} is the full ref git reads (D-010, D-012), not the short form the text shows.
		want := "Run `bin/claim T-2 feat/T-2-second refs/remotes/origin/main docs/work-items {packages}`; then `factory noop T-2`."
		if out != want {
			t.Errorf("renders %q, want %q", out, want)
		}
		// T-1 has no branch: {branch} stays as written.
		out, err = st.Render(Ctx(e, "T-1"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "`bin/claim T-1 {branch} refs/remotes/origin/main") {
			t.Errorf("an unclaimed item renders %q", out)
		}
	})

	t.Run("T-012 AC-4: the plan and build briefs call claim through the tool and no longer spell out the branch, status, commit and push", func(t *testing.T) {
		root := t.TempDir()
		up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
		run(t, root, "git", "init", "-q", "--bare", "-b", "main", up)
		run(t, root, "git", "clone", "-q", up, dir)
		run(t, dir, "git", "config", "user.email", "t@example.com")
		run(t, dir, "git", "config", "user.name", "t")
		write(t, dir, "docs/work-items/T-1.md", "---\nid: T-1\ntitle: first\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "init")
		run(t, dir, "git", "push", "-q", "origin", "main")
		a := &adapter.Adapter{ItemsDir: "docs/work-items", Base: "origin/main", TestGlobs: []string{"*_test.go"},
			Order: []string{"priority", "id"}, Merge: "owner", Commands: map[string]string{"gate": "make check"}}
		e, err := state.New(dir, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		text := map[string]string{}
		for _, step := range []string{"", "sf-build"} {
			b, err := Build(e, "T-1", step)
			if err != nil {
				t.Fatal(err)
			}
			text[b.Step.Step] = b.Text
		}
		for _, step := range []string{"plan", "build"} {
			body, ok := text[step]
			if !ok {
				t.Fatalf("no %s brief: got %v", step, text)
			}
			// The runner claims before the session (before: [claim], T-041):
			// the brief says so and the skill keeps the call.
			if strings.Contains(body, "factory claim") || !strings.Contains(body, "The runner claimed it before this session") {
				t.Errorf("the %s brief does not say the runner claimed it, or still calls factory claim", step)
			}
			for _, gone := range []string{"status: in-progress", "<type>/T-1-<slug>", "pushed. A pushed branch is the claim"} {
				if strings.Contains(body, gone) {
					t.Errorf("the %s brief still spells out %q", step, gone)
				}
			}
		}
		if !strings.Contains(text["plan"], "`factory new plan T-1`") {
			t.Error("the plan brief does not start the plan with `factory new plan T-1`")
		}
		if !strings.Contains(text["build"], "`factory next-id D`") {
			t.Error("the build brief does not take a decision's id with `factory next-id D`")
		}
		for _, name := range []string{"plan", "build"} {
			st, err := steps.Get(name)
			if err != nil {
				t.Fatal(err)
			}
			skill, err := st.SkillFile()
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(skill, "`factory claim $0`") || strings.Contains(skill, "status: in-progress") {
				t.Errorf("the %s skill does not call `factory claim $0` alone:\n%s", name, skill)
			}
		}
		if st, _ := steps.Get("ship"); !strings.Contains(mustSkill(t, st), "`factory done $0`") {
			t.Error("the ship skill does not finish the item with `factory done $0`")
		}

		// The kaze example's override reads $FACTORY_*, which only factory
		// sets: the brief shows factory's command with the line beside it.
		kaze, err := adapter.Load("../../examples/kaze.factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		line, ok := kaze.Tools["claim"]
		if !ok || !strings.Contains(line, "$FACTORY_") {
			t.Fatalf("the kaze example's claim is %q, want an override reading $FACTORY_", line)
		}
		e.Adapter.Tools = kaze.Tools
		got := tools.Render(e.Adapter, "claim", tools.Vars{ID: "T-1", Base: e.Adapter.Base, ItemsDir: e.Adapter.ItemsDir})
		if want := "`factory claim T-1` (the adapter's override: `" + line + "`)"; got != want {
			t.Errorf("claim with kaze's override renders %q, want %q", got, want)
		}
		if strings.HasPrefix(got, "`"+line+"`") {
			t.Errorf("the override's line is shown as the command to run: %s", got)
		}
	})

	t.Run("an item waiting on the owner has no brief unless a step is named", func(t *testing.T) {
		if _, err := Build(e, "T-1", ""); err == nil {
			t.Error("a done item got a brief")
		}
	})
}

// questionsFixture: a clone with T-3 claimed on its pushed branch, whose plan
// leaves two questions for the owner.
func questionsFixture(t *testing.T) *state.Engine {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	run(t, root, "git", "init", "-q", "--bare", "-b", "main", up)
	run(t, root, "git", "clone", "-q", up, dir)
	run(t, dir, "git", "config", "user.email", "t@example.com")
	run(t, dir, "git", "config", "user.name", "t")
	write(t, dir, "docs/work-items/T-3.md", "---\nid: T-3\ntitle: third\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-3\n")
	write(t, dir, "docs/decisions/D-5.md", "# D-5 — the contact policy\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "init")
	run(t, dir, "git", "push", "-q", "origin", "main")
	run(t, dir, "git", "switch", "-q", "-c", "feat/T-3-third")
	write(t, dir, "docs/work-items/T-3/plan.md", "# plan\n\n## Owner questions\n\n"+
		"- Should the cache key include the tenant? Recommendation: yes.\n"+
		"- May the migration delete the old table in production? Recommendation: no, keep it a release.\n\n"+
		"## Answers taken\n\n- None yet.\n\n## Stages\n\n1. AC-1\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "plan")
	run(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-3-third")

	a := &adapter.Adapter{ItemsDir: "docs/work-items", Base: "origin/main", TestGlobs: []string{"*_test.go"},
		Order: []string{"priority", "id"}, SkipPlanKinds: []string{"bug", "chore"}, Merge: "owner",
		Decisions: "docs/decisions", ReadFirst: adapter.ReadList{"all": {"CLAUDE.md"}},
		Commands: map[string]string{"gate": "make check"}, Judges: []string{"questions"}}
	e, err := state.New(dir, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestQuestionsJudgeBrief(t *testing.T) {
	t.Run("T-007 AC-2: the judge's brief carries D-005's contact policy and tells the session to answer the rest as the agent's choice", func(t *testing.T) {
		e := questionsFixture(t)
		b, err := Build(e, "T-3", "judge-questions")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-judge-questions" || b.Step.Model != "opus" {
			t.Errorf("step %s on %s, want sf-judge-questions on opus", b.Step.Skill, b.Step.Model)
		}
		if b.State.State != state.Questioned {
			t.Errorf("state %s, want questioned", b.State.State)
		}
		for _, want := range []string{
			// The five cases of D-005 §3 that reach the owner.
			"a change to the vision's scope or to a success measure",
			"money beyond the budgets the adapter sets",
			"an action that cannot be undone or that reaches outside the repository",
			"safety, privacy or legal exposure",
			"a question the brief or the owner has already said to ask",
			// Everything else is answered, recorded and moved.
			"(agent's choice)",
			"`## Answers taken`",
			"`proposed`",
			// The verdict file, with the plan's blob as its sha.
			"`docs/work-items/T-3/judgments/questions.md`",
			"`verdict: owner`",
			"`verdict: pass`",
			"`git hash-object docs/work-items/T-3/plan.md`",
			// The plan it judges, copied in from the branch.
			"## The plan (`docs/work-items/T-3/plan.md`)",
			"- Should the cache key include the tenant? Recommendation: yes.",
			"- May the migration delete the old table in production?",
		} {
			if !strings.Contains(b.Text, want) {
				t.Errorf("judge's brief lacks %q", want)
			}
		}
		if strings.Contains(b.Text, "this step starts from") {
			t.Errorf("a questioned item should be in the judge's from:\n%s", b.Text)
		}
	})

	t.Run("with no step named, a questioned item is briefed for the judge, and the owner's item is not", func(t *testing.T) {
		e := questionsFixture(t)
		b, err := Build(e, "T-3", "")
		if err != nil || b.Step.Skill != "sf-judge-questions" {
			t.Fatalf("brief for a questioned item: %v, %v", b, err)
		}
		e.Adapter.Judges = []string{}
		if _, err := Build(e, "T-3", ""); err == nil || !strings.Contains(err.Error(), "needs-owner") {
			t.Fatalf("with no questions judge the item waits on the owner, got %v", err)
		}
	})
}

func mustSkill(t *testing.T, st steps.Step) string {
	t.Helper()
	s, err := st.SkillFile()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// testsFixture: a clone with T-7 claimed and planned on its pushed branch and
// built locally, not pushed, as the build step leaves it. The adapter is read
// by the real parser, so every known judge runs.
func testsFixture(t *testing.T) (*state.Engine, string) {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	run(t, root, "git", "init", "-q", "--bare", "-b", "main", up)
	run(t, root, "git", "clone", "-q", up, dir)
	run(t, dir, "git", "config", "user.email", "t@example.com")
	run(t, dir, "git", "config", "user.name", "t")
	write(t, dir, "docs/work-items/T-7.md", "---\nid: T-7\ntitle: seventh\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-7\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "init")
	run(t, dir, "git", "push", "-q", "origin", "main")
	run(t, dir, "git", "switch", "-q", "-c", "feat/T-7-seventh")
	write(t, dir, "docs/work-items/T-7/plan.md", "# plan\n\n## Owner questions\n\nNone.\n\n## Stages\n\n1. AC-1\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "plan")
	run(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-seventh")
	write(t, dir, "x.go", "package x\n\nfunc X() int { return 1 }\n")
	write(t, dir, "x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: X is one\", func(t *testing.T) {})\n}\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "build")
	return engine(t, dir), dir
}

func engine(t *testing.T, dir string) *state.Engine {
	t.Helper()
	a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nread_first: [CLAUDE.md]\ncommands:\n  test: go test {packages}\n  gate: make check\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	e, err := state.New(dir, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// judge commits a tests verdict at the head, touching only the verdict file.
func judge(t *testing.T, dir, verdict, finding string) *state.Engine {
	t.Helper()
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: "+verdict+"\nsha: "+strings.TrimSpace(string(head))+"\n---\n\n## Findings\n\n- "+finding+"\n")
	run(t, dir, "git", "add", "docs/work-items/T-7/judgments/tests.md")
	run(t, dir, "git", "commit", "-qm", "docs(T-7): tests judged")
	return engine(t, dir)
}

func TestTestsJudgeBrief(t *testing.T) {
	t.Run("T-017 AC-4: the judge's brief tells it to read the evidence table's On base column first and to report a test green on the base as a finding unless the criterion describes behaviour the base already had", func(t *testing.T) {
		e, _ := testsFixture(t)
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		flat := strings.Join(strings.Fields(b.Text), " ") // the step wraps its lines
		for _, w := range []string{
			"`factory evidence T-7`",
			"`On base`",
			"green on the base",
			"unless the criterion describes behaviour the base already had",
			"does not build",
		} {
			if !strings.Contains(flat, w) {
				t.Errorf("judge's brief lacks %q:\n%s", w, b.Text)
			}
		}
		col, find := strings.Index(b.Text, "`On base`"), strings.Index(b.Text, "Find the test whose declaration names")
		if col < 0 || find < 0 || col > find {
			t.Errorf("the On base column (at %d) is not read before the test is found (at %d)", col, find)
		}
		skill, err := os.ReadFile("../../skills/sf-judge-tests/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(skill), "`factory evidence $0`") {
			t.Errorf("skills/sf-judge-tests/SKILL.md lacks `factory evidence $0`")
		}
	})

	t.Run("T-009 AC-1: the judge's brief tells the session to write judgments/tests.md with verdict, sha and one line per finding", func(t *testing.T) {
		e, _ := testsFixture(t)
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-judge-tests" || b.Step.Model != "opus" || b.State.State != state.Built {
			t.Fatalf("step %s on %s from %s, want sf-judge-tests on opus from built", b.Step.Skill, b.Step.Model, b.State.State)
		}
		want := []string{
			"`docs/work-items/T-7/judgments/tests.md`",
			"judge: tests",
			"`verdict: pass`",
			"`verdict: fail`",
			"`git rev-parse HEAD`",
			"one line per finding",
			"`docs(T-7): tests judged`",
			"don't push",
			// The reviewer's rubric, with the repository's test command.
			"Find the test whose declaration names \"<ID> AC-n\"",
			"`go test {packages}`",
		}
		for _, w := range want {
			if !strings.Contains(b.Text, w) {
				t.Errorf("judge's brief lacks %q", w)
			}
		}
		if strings.Contains(b.Text, "this step starts from") {
			t.Errorf("a built item should be in the judge's from:\n%s", b.Text)
		}
		skill, err := os.ReadFile("../../skills/sf-judge-tests/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{"`<items_dir>/$0/judgments/tests.md`", "`git rev-parse HEAD`", "one line per finding", "`docs($0): tests judged`"} {
			if !strings.Contains(string(skill), w) {
				t.Errorf("skills/sf-judge-tests/SKILL.md lacks %q", w)
			}
		}
	})

	t.Run("T-009 AC-2: a refuted item is briefed for sf-build with the judge's findings", func(t *testing.T) {
		_, dir := testsFixture(t)
		finding := "x_test.go:6: the subtest asserts nothing; call X() and compare with 1"
		e := judge(t, dir, "fail", finding)
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-build" || b.State.State != state.Refuted {
			t.Fatalf("step %s from %s, want sf-build from refuted", b.Step.Skill, b.State.State)
		}
		if !strings.Contains(b.Text, "- Note: "+finding+"\n") || !strings.Contains(b.Text, "the tests judge's findings") {
			t.Errorf("the build's brief lacks the finding or what to do with it:\n%s", b.Text)
		}
		if strings.Contains(b.Text, "this step starts from") {
			t.Errorf("a refuted item should be in the build's from:\n%s", b.Text)
		}

		// A pass at the head is verified, and goes to ship.
		_, dir = testsFixture(t)
		e = judge(t, dir, "pass", "no findings")
		b, err = Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-ship" || b.State.State != state.Verified || strings.Contains(b.Text, "this step starts from") {
			t.Fatalf("step %s from %s, want sf-ship from verified:\n%s", b.Step.Skill, b.State.State, b.Text)
		}
		if !strings.Contains(b.Text, "`factory state T-7` must read shipped, done, commented or planned, or built when the step below sends it back;") {
			t.Errorf("BUG-008 AC-3: the ship brief does not say the step may end at built:\n%s", b.Text)
		}
	})

	t.Run("T-009 AC-3: the ship brief reads a current tests verdict instead of starting the reviewer", func(t *testing.T) {
		_, dir := testsFixture(t)
		e := judge(t, dir, "pass", "no findings")
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-ship" || b.State.State != state.Verified {
			t.Fatalf("step %s from %s, want sf-ship from verified", b.Step.Skill, b.State.State)
		}
		// The check follows the merge of the base, which can make the verdict stale.
		// The brief's preamble names `factory state T-7` too, so look only after the merge.
		merge := strings.Index(b.Text, "`factory gate T-7`")
		if merge < 0 || !strings.Contains(b.Text[merge:], "`factory state T-7`") {
			t.Errorf("the ship brief should run `factory state T-7` after merging the base:\n%s", b.Text)
		}
		want := []string{
			"reads `verified`",
			"`docs/work-items/T-7/judgments/tests.md`",
			"don't start the sf-ac-reviewer agent",
			// The other case: no verdict holds for the head.
			"Otherwise",
			"start the sf-ac-reviewer agent with the item id",
			// With no judge, the ship reviews the whole branch (T-028).
			"start the sf-ac-reviewer agent with the item id, and run `/code-review` on the branch",
		}
		flatText := strings.Join(strings.Fields(b.Text), " ") // a reflowed step still matches
		for _, w := range want {
			if !strings.Contains(flatText, w) {
				t.Errorf("ship brief lacks %q:\n%s", w, b.Text)
			}
		}
		skill, err := os.ReadFile("../../skills/sf-ship/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{"`factory state $0`", "reads `verified`", "`<items_dir>/$0/judgments/tests.md`", "don't start the sf-ac-reviewer agent", "start the sf-ac-reviewer agent with the item id", "run `/code-review` on the branch"} {
			if !strings.Contains(strings.Join(strings.Fields(string(skill)), " "), w) {
				t.Errorf("skills/sf-ship/SKILL.md lacks %q", w)
			}
		}
	})

	t.Run("T-028 AC-2: The ship brief reviews only what the tests judge has not seen as reviewed: it runs /code-review on the commits since the build's review, and says that a finding it leaves rather than fixes goes under Not checked without sending the branch back.", func(t *testing.T) {
		_, dir := testsFixture(t)
		e := judge(t, dir, "pass", "no findings")
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-ship" || b.State.State != state.Verified {
			t.Fatalf("step %s from %s, want sf-ship from verified", b.Step.Skill, b.State.State)
		}
		flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		text := flat(b.Text)
		verified := strings.Index(text, "If it reads `verified`")
		otherwise := strings.Index(text, "Otherwise (no judge runs here)")
		if verified < 0 || otherwise < verified {
			t.Fatalf("the ship brief lacks the verified and no-judge cases in order (%d, %d):\n%s", verified, otherwise, b.Text)
		}
		onVerified := text[verified:otherwise]
		for _, w := range []string{
			"since the verdict's `sha`",
			"`git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude)docs/work-items'`",
			"the judge saw this head's code), don't run `/code-review`, and say so",
			"run `/code-review` on the commits since the verdict's `sha` only",
		} {
			if !strings.Contains(onVerified, w) {
				t.Errorf("the ship brief's verified case lacks %q:\n%s", w, onVerified)
			}
		}
		for _, w := range []string{
			"A finding you leave rather than fix goes, with the reason, as a list item under `## Not checked` in `docs/work-items/T-7/ship-notes.md`, and does not send the branch back",
			"keeping the build's `## Not checked` lines",
		} {
			if !strings.Contains(text, w) {
				t.Errorf("the ship brief lacks %q:\n%s", w, b.Text)
			}
		}
		if strings.Contains(text, "Either way, run `/code-review`") {
			t.Errorf("the ship brief still reviews the whole branch either way:\n%s", b.Text)
		}

		raw, err := os.ReadFile("../../skills/sf-ship/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		skill := flat(string(raw))
		for _, w := range []string{
			"`git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude)<items_dir>'`",
			"don't run `/code-review`",
			"under `## Not checked` in `<items_dir>/$0/ship-notes.md`, and does not send the branch back",
		} {
			if !strings.Contains(skill, w) {
				t.Errorf("skills/sf-ship/SKILL.md lacks %q", w)
			}
		}
		if strings.Contains(skill, "Either way, run `/code-review`") {
			t.Errorf("skills/sf-ship/SKILL.md still reviews the whole branch either way")
		}
	})
}

func TestHeading(t *testing.T) {
	doc := []byte("# Top\n\n## One ##\n\none\n\n~~~~\n## fenced\n~~~\n## still fenced\n~~~~\n\n## Two\n\ntwo\n")
	for _, c := range []struct {
		frag, want string
		ok         bool
	}{
		{"one", "## One ##\n\none\n\n~~~~\n## fenced\n~~~\n## still fenced\n~~~~", true},
		{"Two", "## Two\n\ntwo", true},
		{"top", strings.TrimSpace(string(doc)), true},
		{"fenced", "", false},
		{"three", "", false},
	} {
		got, ok := Heading(doc, c.frag)
		if ok != c.ok || got != c.want {
			t.Errorf("Heading(%q) = %q, %v; want %q, %v", c.frag, got, ok, c.want, c.ok)
		}
	}
}

func TestProjectBrief(t *testing.T) {
	e := fixture(t, "docs/decisions")
	e.Adapter.Commands["next_id"] = "make next-id P={prefix}"
	e.Adapter.ReadFirst = adapter.ReadList{"all": {"CLAUDE.md"}, "item": {"docs/decisions.md#D-2 — another"}}
	st, text, err := Project(e, "item", "tea shops want a loyalty card")
	if err != nil {
		t.Fatal(err)
	}
	if st.Skill != "sf-item" {
		t.Errorf("step %q, want sf-item", st.Skill)
	}
	for _, want := range []string{
		"# sf-item\n\n" + TurnEnds,
		"File a work item for: tea shops want a loyalty card",
		"Take the id from `make next-id P={prefix}` with that prefix",
		"## What good looks like",
		"- `CLAUDE.md`\n",
		"### `docs/decisions.md#D-2 — another`",
		"- next_id: `make next-id P={prefix}`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the item step's brief lacks %q:\n%s", want, text)
		}
	}
	if _, _, err := Project(e, "build", "x"); err == nil {
		t.Error("an item's step rendered as a project step")
	}
	if _, err := Build(e, "T-2", "item"); err == nil || !strings.Contains(err.Error(), `run factory file "<sentence>"`) {
		t.Errorf("brief --step item: %v, want it to name factory file", err)
	}
	if _, err := Build(e, "T-2", "inception"); err == nil || !strings.Contains(err.Error(), "run factory inception <brief.md>") {
		t.Errorf("brief --step inception: %v, want it to name factory inception", err)
	}
}
