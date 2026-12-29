package brief

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// specFixture: a clone with one ready feature, T-7, on the base: criteria,
// no branch, no plan.
func specFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	run(t, dir, "git", "config", "user.email", "t@example.com")
	run(t, dir, "git", "config", "user.name", "t")
	write(t, dir, "docs/work-items/T-7.md", "---\nid: T-7\ntitle: seventh\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-7\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "init")
	run(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

func TestSpecJudgeBrief(t *testing.T) {
	t.Parallel()
	t.Run("a ready item is briefed for the spec judge, which must reach claimed, unready or needs-owner", func(t *testing.T) {
		dir := specFixture(t)
		b, err := Build(engine(t, dir), "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-judge-spec" || b.Step.Model != "opus" || b.State.State != state.Ready {
			t.Fatalf("step %s on %s from %s, want sf-judge-spec on opus from ready", b.Step.Skill, b.Step.Model, b.State.State)
		}
		flat := strings.Join(strings.Fields(b.Text), " ")
		for _, w := range []string{
			"claimed, unready or needs-owner",
			"`docs/work-items/T-7/judgments/spec.md`",
			"judge: spec",
			"`git hash-object docs/work-items/T-7.md`",
			"after the claim commit",
			"The runner claimed it before this session",
			"D-005 §3",
		} {
			if !strings.Contains(flat, w) {
				t.Errorf("spec judge's brief lacks %q:\n%s", w, b.Text)
			}
		}
	})

	t.Run("a failed item is briefed for sf-revise-item with the judge's findings", func(t *testing.T) {
		dir := specFixture(t)
		sha, err := exec.Command("git", "-C", dir, "hash-object", "docs/work-items/T-7.md").Output()
		if err != nil {
			t.Fatal(err)
		}
		write(t, dir, "docs/work-items/T-7/judgments/spec.md", "---\njudge: spec\nverdict: fail\nsha: "+strings.TrimSpace(string(sha))+"\n---\n\n## Findings\n\n- 1 testable from outside, AC-1: x is not observable; say what the user sees\n- 3 scope in and out: nothing says what is out\n")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "docs(T-7): spec judged")
		run(t, dir, "git", "push", "-q", "origin", "main")
		b, err := Build(engine(t, dir), "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.Step.Skill != "sf-revise-item" || b.Step.Model != "sonnet" || b.State.State != state.Unready {
			t.Fatalf("step %s on %s from %s, want sf-revise-item on sonnet from unready", b.Step.Skill, b.Step.Model, b.State.State)
		}
		for _, w := range []string{"x is not observable; say what the user sees", "nothing says what is out", "docs/work-items/T-7/judgments/spec.md", "criteria revised"} {
			if !strings.Contains(b.Text, w) {
				t.Errorf("revise brief lacks %q:\n%s", w, b.Text)
			}
		}
	})
}
