package statustest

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
	t.Parallel()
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
			"run `/code-review` on the branch's diff against the base (`origin/main...HEAD`)", // three dots: the branch's own changes
			"before the session ends",
			"Fix what it finds test-first",
			"under `## Not checked` in docs/work-items/T-1/ship-notes.md",
			"add to that section when the file has one", // a second round keeps one section
			"review only the commits since the refuted verdict's `sha`",
		} {
			if !strings.Contains(para, want) {
				t.Errorf("the build's review paragraph lacks %q:\n%s", want, para)
			}
		}
		// The sha is read where the step says to delete the verdict, before the fix commit.
		refuted := strings.Index(step, "If the item is refuted")
		if refuted < 0 || !strings.Contains(step[refuted:finish], "Before that commit, note the verdict's `sha`") {
			t.Errorf("the refuted paragraph does not say to note the verdict's sha before deleting it:\n%s", step)
		}

		skill, err := os.ReadFile(filepath.Join("..", "..", "..", "skills", "sf-build", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		flat := reviewFlat(string(skill))
		for _, want := range []string{"/code-review", "the branch's diff against the base (`<base>...HEAD`)", "<items_dir>/$0/ship-notes.md"} {
			if !strings.Contains(flat, want) {
				t.Errorf("skills/sf-build/SKILL.md lacks %q", want)
			}
		}
	})
}
