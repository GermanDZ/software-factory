package brief

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/release"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// verdictFieldsFixture: a clone whose base holds T-7, a ready feature, and
// D-3, a proposed decision, read by the real parser with an adapter whose
// models: moves every judge off its step file's model or effort.
func verdictFieldsFixture(t *testing.T) *state.Engine {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	run(t, dir, "git", "config", "user.email", "t@example.com")
	run(t, dir, "git", "config", "user.name", "t")
	write(t, dir, "docs/work-items/T-7.md", "---\nid: T-7\ntitle: seventh\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-7\n")
	write(t, dir, "docs/decisions/D-3.md", "# D-3 — a call\n\n**status**: proposed\n\n**Decision**: x.\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", "init")
	run(t, dir, "git", "push", "-q", "origin", "main")
	a, err := adapter.Parse([]byte(`items_dir: docs/work-items
base: origin/main
decisions: docs/decisions
test_globs: ["*_test.go"]
models:
  judge-spec: {effort: low}
  judge-questions: {model: claude-opus-5-5}
  judge-tests: {model: sonnet, effort: max}
  judge-owner: {effort: xhigh}
`), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	e, err := state.New(dir, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestVerdictFieldsInTheBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-039 AC-1: each judge's brief names the step_hash, release, model and effort its verdict records, after the adapter's models:", func(t *testing.T) {
		e := verdictFieldsFixture(t)
		hex12 := regexp.MustCompile(`^[0-9a-f]{12}$`)
		for _, c := range []struct {
			id, step, model, effort string
			// lines is how many times each field is named: the owner judge
			// on an item names them in its two owner.md paragraphs.
			lines int
		}{
			{"T-7", "judge-spec", "opus", "low", 1},
			{"T-7", "judge-questions", "claude-opus-5-5", "medium", 1},
			{"T-7", "judge-tests", "sonnet", "max", 1},
			{"D-3", "judge-owner", "opus", "xhigh", 3},
			{"T-7", "judge-owner", "opus", "xhigh", 3},
		} {
			b, err := Build(e, c.id, c.step)
			if err != nil {
				t.Fatalf("%s %s: %v", c.id, c.step, err)
			}
			st, err := steps.Get(c.step)
			if err != nil {
				t.Fatal(err)
			}
			if !hex12.MatchString(st.Hash) || b.Step.Hash != st.Hash {
				t.Fatalf("%s: brief's step hash %q, embedded step's %q; want the same 12 hex digits", c.step, b.Step.Hash, st.Hash)
			}
			if b.Step.Model != c.model || b.Step.Effort != c.effort {
				t.Fatalf("%s: brief's step runs %s/%s, want %s/%s", c.step, b.Step.Model, b.Step.Effort, c.model, c.effort)
			}
			for _, want := range []string{
				"step_hash: " + st.Hash,
				"release: " + release.String(),
				"model: " + c.model,
				"effort: " + c.effort,
			} {
				if n := strings.Count(b.Text, want); n < c.lines {
					t.Errorf("%s %s: %q appears %d times, want %d:\n%s", c.id, c.step, want, n, c.lines, b.Text)
				}
			}
			if strings.Contains(b.Text, "{{") || strings.Contains(b.Text, "factory brief $0") {
				t.Errorf("%s: a template or a skill's placeholder is left in the brief", c.step)
			}
			// The skill run by hand names, for this very step, where each is.
			skill, err := st.SkillFile()
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{"step_hash", "release", "model", "effort"} {
				if want := f + ": <the " + f + " that factory brief $0 --step " + c.step + " --json prints>"; !strings.Contains(skill, want) {
					t.Errorf("%s's skill has no %q", c.step, want)
				}
			}
		}
	})
}

// A step's hash is git's blob id of its file, so `git log --find-object`
// finds the rubric a verdict was judged by.
func TestStepHashIsTheFilesBlob(t *testing.T) {
	t.Parallel()
	all, err := steps.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range all {
		out, err := exec.Command("git", "hash-object", filepath.Join("..", "..", "steps", st.Step+".md")).Output()
		if err != nil {
			t.Fatal(err)
		}
		if want := strings.TrimSpace(string(out))[:12]; st.Hash != want {
			t.Errorf("steps/%s.md: Hash %q, git hash-object %q", st.Step, st.Hash, want)
		}
	}
}
