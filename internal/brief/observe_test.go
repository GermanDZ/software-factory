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
