package steps

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

var update = flag.Bool("update", false, "rewrite skills/ from the steps")

// The skills are generated; a hand edit to one would be lost, and a step
// edited without regenerating would leave sessions on the old text.
func TestSkillsInSync(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range all {
		want, err := s.SkillFile()
		if err != nil {
			t.Fatalf("%s: %v", s.Step, err)
		}
		path := filepath.Join("..", "skills", s.Skill, "SKILL.md")
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s is out of date with steps/%s.md: run go test ./steps -update", path, s.Step)
		}
	}
}

// Every skill the engine names as an item's next step has a step file, and
// every state a step starts from or reaches is one the engine derives.
func TestStepsMatchTheGraph(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	var skills []string
	for _, s := range all {
		if s.Scope == "project" {
			continue
		}
		skills = append(skills, s.Skill)
		for _, n := range append(slices.Clone(s.From), s.To...) {
			if !slices.Contains(state.Names(), state.Name(n)) {
				t.Errorf("steps/%s.md: %q is not a state", s.Step, n)
			}
		}
	}
	for _, sk := range state.Skills() {
		if !slices.Contains(skills, sk) {
			t.Errorf("the engine names %s, which has no step file", sk)
		}
	}
}

func TestRenderFillsTheRepositorysCommands(t *testing.T) {
	s, err := Get("sf-ship")
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.Render(Ctx{ID: "T-7", Base: "origin/main", Items: "docs/work-items",
		Cmd: func(n string) string { return "`make " + n + "`" }, Merge: "Merge it."})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ship T-7's branch", "Run `make gate`", "git merge origin/main", "6. Merge it."} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered ship step lacks %q:\n%s", want, out)
		}
	}
}
