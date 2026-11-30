package steps

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/tools"
)

// TestTheShipStepFillsTheTemplate: the ship step tells the session to fill
// the repository's pull request template in ship-notes.md (BUG-023, D-149).
func TestTheShipStepFillsTheTemplate(t *testing.T) {
	t.Parallel()
	t.Run("BUG-023 AC-3: the ship skill and its briefs tell the session to read the pull request template from the head in pr's order and write it into ship-notes.md filled, with the risk box and the owed checks", func(t *testing.T) {
		paths := tools.TemplatePaths()
		for i, p := range paths {
			paths[i] = "`" + p + "`"
		}
		order := strings.Join(paths[:len(paths)-1], ", ") + " and " + paths[len(paths)-1]
		wants := []string{
			"read the repository's pull request template from the branch's head",
			"the first of " + order + " there",
			"write it into `<items>/<id>/ship-notes.md` filled",
			"every section it has",
			"and its text above the first heading",
			"each checkbox group answered by the template's own rules",
			"one box ticked where it asks for one",
			"a migration or other change the template names as high risk ticked so",
			"a section about checks a person owes after the merge",
			"listing each criterion that changes what a user sees",
			"or `None` with the reason",
		}
		for _, runner := range []bool{true, false} {
			texts := stepTexts(t, "sf-ship", Ctx{ID: "T-7", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions",
				Forge: "github", BaseBranch: "main", Runner: runner, MergeBy: "self", Merge: "Merge it.",
				Cmd:  func(n string) string { return "`make " + n + "`" },
				Tool: func(n string, args ...string) string { return factoryTool(n, "T-7", args) }})
			for name, text := range texts {
				items, id := "docs/work-items", "T-7"
				if name != "brief" {
					items, id = "<items_dir>", "$0"
				}
				for _, w := range wants {
					w = strings.ReplaceAll(strings.ReplaceAll(w, "<items>", items), "<id>", id)
					if !strings.Contains(text, w) {
						t.Errorf("%s (runner %v) lacks %q", name, runner, w)
					}
				}
			}
		}
	})
}

// TestTheShipStepCarriesEverySection: the ship step tells the session to
// carry every section of the template, one that does not apply written as
// not applying (BUG-025, D-154).
func TestTheShipStepCarriesEverySection(t *testing.T) {
	t.Parallel()
	t.Run("BUG-025 AC-2: the ship skill and its briefs tell the session to carry every section of the template into ship-notes.md, one applying only to a choice the branch did not make written as not applying, with the reason and without its unticked boxes", func(t *testing.T) {
		wants := []string{
			"Carry every `## ` section of the template but those pr writes itself into `<items>/<id>/ship-notes.md`",
			"a section the notes leave out, when they hold some of its headings, reaches the body unfilled",
			"including a section that applies only to a choice the branch did not make (a high-risk-only section on a low-risk change)",
			"written as not applying, with the reason and without the template's unticked boxes",
		}
		for _, runner := range []bool{true, false} {
			texts := stepTexts(t, "sf-ship", Ctx{ID: "T-7", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions",
				Forge: "github", BaseBranch: "main", Runner: runner, MergeBy: "self", Merge: "Merge it.",
				Cmd:  func(n string) string { return "`make " + n + "`" },
				Tool: func(n string, args ...string) string { return factoryTool(n, "T-7", args) }})
			for name, text := range texts {
				items, id := "docs/work-items", "T-7"
				if name != "brief" {
					items, id = "<items_dir>", "$0"
				}
				for _, w := range wants {
					w = strings.ReplaceAll(strings.ReplaceAll(w, "<items>", items), "<id>", id)
					if !strings.Contains(text, w) {
						t.Errorf("%s (runner %v) lacks %q", name, runner, w)
					}
				}
			}
		}
	})
}
