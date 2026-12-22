package steps

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// flatText is s with every run of whitespace a single space, so a test of a
// sentence does not depend on where the step wraps it.
func flatText(s string) string { return strings.Join(strings.Fields(s), " ") }

// trCtx renders a step for repository commands named `make <name>`.
func trCtx(runner bool, merge string) Ctx {
	return Ctx{ID: "T-7", Base: "origin/main", Items: "docs/work-items", Forge: "github", MergeBy: merge, Merge: "Merge it.", Runner: runner,
		Cmd:  func(n string) string { return "`make " + n + "`" },
		Tool: func(n string, args ...string) string { return "`factory " + n + " T-7`" }}
}

func trRender(t *testing.T, name string, c Ctx) string {
	t.Helper()
	s, err := Get(name)
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.Render(c)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// resultFromTheTable fails unless text's fifth refutation question takes the
// result from the evidence table and names each case the table leaves open.
func resultFromTheTable(t *testing.T, text string) {
	t.Helper()
	_, q, ok := strings.Cut(text, "\n5. ")
	q, _, end := strings.Cut(q, "\n\n")
	if !ok || !end {
		t.Fatalf("no fifth question:\n%s", text)
	}
	q = flatText(q)
	if strings.HasPrefix(q, "Run it") {
		t.Errorf("the fifth question still runs every test again: %q", q)
	}
	for _, want := range []string{
		"Take its result from the evidence table's `Result` column",
		"Run the test yourself, with the adapter's `test` command, only where the table does not settle it",
		"there is no table",
		"the row is not a `pass`",
		"a neighbour's",
		"a file or a package, not one test",
		"the test was skipped",
		"you doubt the test and want to see it fail",
	} {
		if !strings.Contains(q, want) {
			t.Errorf("the fifth question lacks %q: %q", want, q)
		}
	}
}

func TestTheJudgeReadsResultsFromTheEvidence(t *testing.T) {
	t.Parallel()
	t.Run("T-147 AC-1: the rendered judge-tests step takes each criterion's result from the evidence table and runs a test itself only in the named cases the table does not settle", func(t *testing.T) {
		for _, runner := range []bool{true, false} {
			out := trRender(t, "judge-tests", trCtx(runner, "self"))
			evidence, question := strings.Index(out, "Run `factory evidence T-7` first"), strings.Index(out, "\n5. ")
			if evidence < 0 || question < evidence {
				t.Errorf("runner %v: the evidence at %d does not come before the fifth question at %d", runner, evidence, question)
			}
			resultFromTheTable(t, out)
		}
	})
	t.Run("T-147 AC-2: the sf-ac-reviewer agent takes each criterion's result from the evidence table and runs a test itself only in the same named cases", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join("..", "agents", "sf-ac-reviewer.md"))
		if err != nil {
			t.Fatal(err)
		}
		resultFromTheTable(t, string(b))
	})
}

func TestTheRunnersShipLeavesACleanMergeToTheGate(t *testing.T) {
	t.Parallel()
	t.Run("T-147 AC-3: the ship step rendered for the runner runs the gate command after a resolved conflict or a fix, not after a clean merge of the base", func(t *testing.T) {
		// A sentence: text up to a full stop or colon followed by a space.
		sentences := regexp.MustCompile(`(?:[^.:]|[.:]\S)*[.:](?:\s|$)`)
		for _, merge := range []string{"self", "owner"} {
			out := flatText(trRender(t, "ship", trCtx(true, merge)))
			if !strings.Contains(out, "After a clean merge, don't run the gate command") {
				t.Errorf("merge %s: the step does not leave a clean merge to the runner's gate:\n%s", merge, out)
			}
			var conflict, fix bool
			for _, s := range sentences.FindAllString(out, -1) {
				if !strings.Contains(s, "run `make gate`") {
					continue
				}
				c, f := strings.Contains(s, "resolve a conflict"), strings.Contains(s, "after any fix")
				if !c && !f {
					t.Errorf("merge %s: the step runs the gate command with no conflict or fix: %q", merge, s)
				}
				conflict, fix = conflict || c, fix || f
			}
			if !conflict || !fix {
				t.Errorf("merge %s: the step runs the gate command after a conflict: %v, after a fix: %v; want both:\n%s", merge, conflict, fix, out)
			}
		}
		// By hand factory gate is the only run, so it stays.
		if out := trRender(t, "ship", trCtx(false, "self")); !strings.Contains(out, "1. Run `factory gate T-7`.") || strings.Contains(out, "After a clean merge") {
			t.Errorf("the ship step by hand no longer runs factory gate first:\n%s", out)
		}
	})
}
