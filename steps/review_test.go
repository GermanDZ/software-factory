package steps

import (
	"regexp"
	"strings"
	"testing"
)

// reviewBlock is a step's {{if .ReviewRules}} paragraph (T-045).
var reviewBlock = regexp.MustCompile(`(?s)\{\{if \.ReviewRules\}\}.*?(like any other\.|its severity;)\s*\{\{end\}\}`)

// TestReviewRulesSteps: the build's, the ship's and the tests judge's
// paragraph on review rules is said only when the brief carries some, and
// adds nothing to the text otherwise.
func TestReviewRulesSteps(t *testing.T) {
	t.Parallel()
	for step, want := range map[string]string{
		"build":       "Give `/code-review` the review rules under\n`## Review rules for this diff` above",
		"ship":        "give it the review rules under\n   `## Review rules for this diff` above",
		"judge-tests": "one row per\n  rule in a table, `| Rule | Holds |`, the rule's `R-n` and `held` or the\n  finding; never as `- ` lines",
	} {
		s, err := Get(step)
		if err != nil {
			t.Fatal(err)
		}
		ctx := Ctx{ID: "T-1", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions",
			Forge: "github", BaseBranch: "main", Runner: true, Merge: "merge it", MergeBy: "self",
			Cmd:  func(n string) string { return "`make " + n + "`" },
			Tool: func(n string, args ...string) string { return factoryTool(n, "T-1", args) }}
		without, err := s.Render(ctx)
		if err != nil {
			t.Fatal(err)
		}
		plain := s
		if plain.Body = reviewBlock.ReplaceAllString(s.Body, ""); plain.Body == s.Body {
			t.Fatalf("%s: the review rules block was not found", step)
		}
		base, err := plain.Render(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if without != base {
			t.Errorf("%s: with no review rules the step differs from the step without the block:\n%s", step, without)
		}
		ctx.ReviewRules = true
		with, err := s.Render(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(with, want) {
			t.Errorf("%s: with review rules the step lacks %q:\n%s", step, want, with)
		}
		if strings.Contains(with, "factory brief T-1") {
			t.Errorf("%s: a runner's step tells the session to run factory brief", step)
		}
	}
}
