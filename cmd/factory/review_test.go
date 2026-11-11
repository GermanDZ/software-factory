package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reviewFlat collapses every run of whitespace to one space, so a phrase the
// step wraps across lines still matches.
func reviewFlat(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestTheBuildReviewsItsBranch(t *testing.T) {
	t.Run("T-028 AC-1: The build brief, after the stage's criteria pass and before the session ends, runs /code-review on the branch's diff against the base, fixes what it finds and records what it leaves, so the tests judge sees reviewed code.", func(t *testing.T) {
		got := readFirstBrief(t, map[string]string{
			"docs/work-items/T-1.md":      stagedItem,
			"docs/work-items/T-1/plan.md": stagedPlan,
		}, "", "build")
		step := reviewFlat(readFirstTiles(t, got)["step"])

		review := strings.Index(step, "/code-review")
		finish := strings.Index(step, "Finish every stage before you end the turn")
		done := strings.Index(step, "Done means")
		if review < 0 || finish < 0 || done < 0 {
			t.Fatalf("the build step lacks /code-review (%d), Finish every stage (%d) or Done means (%d):\n%s", review, finish, done, step)
		}
		if review < finish || review > done {
			t.Errorf("/code-review at %d is not between Finish every stage (%d) and Done means (%d):\n%s", review, finish, done, step)
		}
		para := step[finish:done] // the review paragraph sits between them
		for _, want := range []string{
			"the branch's diff against the base (origin/main)", // the rendered base
			"before the session ends",
			"test-first",                        // fixes like any other change
			"docs/work-items/T-1/ship-notes.md", // what it leaves
			"## Not checked",
			"the commits since",           // a refuted round
			"sha",                         // the verdict's
			"before deleting the verdict", // the boundary is read first
		} {
			if !strings.Contains(para, want) {
				t.Errorf("the build's review paragraph lacks %q:\n%s", want, para)
			}
		}

		skill, err := os.ReadFile(filepath.Join("..", "..", "skills", "sf-build", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		flat := reviewFlat(string(skill))
		for _, want := range []string{"/code-review", "the branch's diff against the base (<base>)", "<items_dir>/$0/ship-notes.md"} {
			if !strings.Contains(flat, want) {
				t.Errorf("skills/sf-build/SKILL.md lacks %q", want)
			}
		}
	})
}
