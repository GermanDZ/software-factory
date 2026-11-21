package brief

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// observedEngine is engine with an observe: list.
func observedEngine(t *testing.T, dir, observe string) *state.Engine {
	t.Helper()
	a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nread_first: [CLAUDE.md]\ncommands:\n  test: go test {packages}\n  gate: make check\nobserve: "+observe+"\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	e, err := state.New(dir, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestObservedSpecFindingsInNoBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-050 AC-2: an observed spec fail's findings are in neither the next step's brief nor sf-revise-item's", func(t *testing.T) {
		dir := specFixture(t)
		sha, err := exec.Command("git", "-C", dir, "hash-object", "docs/work-items/T-7.md").Output()
		if err != nil {
			t.Fatal(err)
		}
		const finding = "x is not observable; an observed finding"
		write(t, dir, "docs/work-items/T-7/judgments/spec.md", "---\njudge: spec\nverdict: fail\nsha: "+strings.TrimSpace(string(sha))+"\n---\n\n## Findings\n\n- 1 testable from outside, AC-1: "+finding+"\n")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "docs(T-7): spec judged")
		run(t, dir, "git", "push", "-q", "origin", "main")

		// Enforced, the revise brief carries it: the fixture reaches the brief.
		if b, err := Build(engine(t, dir), "T-7", ""); err != nil || !strings.Contains(b.Text, finding) {
			t.Fatalf("enforced revise brief lacks the finding (%v)", err)
		}
		e := observedEngine(t, dir, "[spec]")
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-plan" || b.State.State != state.Ready {
			t.Fatalf("observed: step %s from %s, want sf-plan from ready", b.Step.Skill, b.State.State)
		}
		for _, step := range []string{"", "revise-item", "plan", "build"} {
			b, err := Build(e, "T-7", step)
			if err != nil {
				t.Fatalf("brief --step %q: %v", step, err)
			}
			if strings.Contains(b.Text, finding) {
				t.Errorf("brief --step %q carries the observed finding:\n%s", step, b.Text)
			}
		}
	})
}

func TestObservedTestsFindingsInNoBuildBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-050 AC-3: an observed tests fail's findings, this round's and earlier ones', are in neither the build's nor the ship's brief, and stay in the tests judge's own", func(t *testing.T) {
		_, dir := testsFixture(t)
		const first, second = "Important: x_test.go:6: asserts nothing; observed round one", "Important: x.go:3: untested at zero; observed round two"
		judge(t, dir, "fail", first)
		write(t, dir, "x.go", "package x\n\nfunc X() int { return 1 } // two\n")
		run(t, dir, "git", "rm", "-q", "docs/work-items/T-7/judgments/tests.md")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "fix(x): round two (T-7)")
		judge(t, dir, "fail", second)

		// Enforced, the build's brief carries the current round's findings.
		if b, err := Build(engine(t, dir), "T-7", ""); err != nil || b.Step.Skill != "sf-build" || !strings.Contains(b.Text, second) {
			t.Fatalf("enforced build brief lacks the finding (%v)", err)
		}
		e := observedEngine(t, dir, "[tests]")
		b, err := Build(e, "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-ship" || b.State.State != state.Verified {
			t.Fatalf("observed: step %s from %s, want sf-ship from verified", b.Step.Skill, b.State.State)
		}
		for _, step := range []string{"", "ship", "build"} {
			b, err := Build(e, "T-7", step)
			if err != nil {
				t.Fatalf("brief --step %q: %v", step, err)
			}
			for _, f := range []string{first, second} {
				if strings.Contains(b.Text, f) {
					t.Errorf("brief --step %q carries %q:\n%s", step, f, b.Text)
				}
			}
		}
		ship, _ := Build(e, "T-7", "ship")
		if !strings.Contains(ship.Text, "the tests judge is observed here (D-126)") || !strings.Contains(ship.Text, "Findings not carried") {
			t.Errorf("the ship's brief does not say the judge is observed:\n%s", ship.Text)
		}
		j, err := Build(e, "T-7", "judge-tests")
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{first, second} {
			if !strings.Contains(j.Text, f) {
				t.Errorf("the judge's own brief lacks %q in its earlier rounds", f)
			}
		}
	})
}
