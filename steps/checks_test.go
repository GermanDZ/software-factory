package steps

import (
	"regexp"
	"strings"
	"testing"
)

// TestJudgeTestsChecks: the tests judge's paragraph on changed checks
// (T-044, D-117) is said only when the brief has some, and adds nothing to
// the text otherwise.
func TestJudgeTestsChecks(t *testing.T) {
	t.Parallel()
	s, err := Get("judge-tests")
	if err != nil {
		t.Fatal(err)
	}
	ctx := Ctx{ID: "T-1", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions",
		Forge: "github", BaseBranch: "main", Runner: true, Cmd: func(n string) string { return "`make " + n + "`" },
		Tool: func(n string, args ...string) string { return factoryTool(n, "T-1", args) }}
	without, err := s.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// The body with the checks block taken out, as the base held it.
	plain := s
	plain.Body = regexp.MustCompile(`(?s)\{\{if \.Checks\}\}- a change to the checks.*?decision's reasons;\n\{\{end\}\}`).ReplaceAllString(s.Body, "")
	if plain.Body == s.Body {
		t.Fatal("the checks block was not found in the step")
	}
	base, err := plain.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if without != base {
		t.Errorf("with no changed checks the step differs from the step without the block:\n%s", without)
	}
	ctx.Checks = true
	with, err := s.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"`## Checks changed`", "no decision on the branch names is an `Important`\n  finding naming the path"} {
		if !strings.Contains(with, want) {
			t.Errorf("with changed checks the step lacks %q", want)
		}
	}
	if strings.Contains(with, "factory brief T-1") {
		t.Error("a runner's step tells the judge to run factory brief")
	}
}
