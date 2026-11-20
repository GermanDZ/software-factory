package steps

import (
	"slices"
	"strings"
	"testing"
)

// buildTexts renders the build step as factory brief does for a person
// (Runner false: the session pushes), as the skill and as its skill file.
func buildTexts(t *testing.T, runner bool) map[string]string {
	t.Helper()
	return stepTexts(t, "sf-build", Ctx{ID: "T-1", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions",
		Forge: "github", BaseBranch: "main", Runner: runner, Cmd: func(n string) string { return "`make " + n + "`" },
		Tool: func(n string, args ...string) string { return factoryTool(n, "T-1", args) }})
}

func TestABuildStop(t *testing.T) {
	t.Parallel()
	t.Run("T-070 AC-3: the build step tells a session that finds a criterion or the scope contradicts the code to write stop.md with kind spec-mismatch, the item's blob sha and its findings as - lines, commit, push and end, and no longer offers only the owner question", func(t *testing.T) {
		texts := buildTexts(t, false)
		requireIn(t, texts,
			"a criterion or the scope contradicts the code",
			"an API it assumes does not exist",
			"a criterion current behaviour already contradicts",
			"/stop.md",
			"`kind: spec-mismatch`",
			"git hash-object",
			"`file:line`",
			"why you stopped",
			"the rewrite you recommend",
			"as `- ` lines",
			"build stopped`",
			"push the branch",
			"and end",
			"`sf-revise-item`")
		if !strings.Contains(texts["brief"], "docs/work-items/T-1/stop.md") || !strings.Contains(texts["brief"], "git hash-object docs/work-items/T-1.md") {
			t.Errorf("the brief does not name the item's stop file and blob:\n%s", texts["brief"])
		}
		for name, text := range texts {
			if strings.Contains(text, "Stop early only for an owner question the plan doesn't answer or a check you can't make green") {
				t.Errorf("the step's %s still offers only the owner question and a red check", name)
			}
		}
		runner := buildTexts(t, true)["brief"]
		if strings.Contains(runner, "push the branch") || !strings.Contains(runner, "don't push") {
			t.Errorf("the runner's brief tells a session with no credentials to push the stop:\n%s", runner)
		}
		s, err := Get("sf-build")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(s.Back, "unready") {
			t.Errorf("sf-build's back is %v: a build that stops would read as short and be resumed", s.Back)
		}
	})
	t.Run("T-070 AC-4: the revise step reads stop.md when it is there and answers each of its findings as a spec verdict's, by a rewrite or a line in Notes", func(t *testing.T) {
		texts := reviseTexts(t)
		requireIn(t, texts,
			"or a build stopped on it",
			"/stop.md",
			"Answer each of its findings as you answer a spec verdict's, by a rewrite or a line in the item's Notes",
			"Leave `stop.md` where it is")
		if !strings.Contains(texts["brief"], "docs/work-items/T-1/stop.md") {
			t.Errorf("the brief does not name the item's stop file:\n%s", texts["brief"])
		}
		s, err := Get("sf-revise-item")
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range []string{"ready", "claimed", "planned", "building", "refuted"} {
			if !slices.Contains(s.To, st) {
				t.Errorf("sf-revise-item's to lacks %s, which an item reads once a revise makes its build stop stale", st)
			}
		}
	})
}
