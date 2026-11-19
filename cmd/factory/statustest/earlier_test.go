package statustest

import (
	"strings"
	"testing"
)

// earlierRound commits and pushes a fix that deletes the tests verdict and
// changes x.go, as the build does after a fail, and returns the new head.
func earlierRound(t *testing.T, dir string, n int) string {
	t.Helper()
	sh(t, dir, "git", "rm", "-q", "docs/work-items/T-7/judgments/tests.md")
	write(t, dir, "x.go", "package x\n\nfunc X() int { return 1 } // fix "+strings.Repeat("i", n)+"\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "fix(T-7): answer the judge")
	sh(t, dir, "git", "push", "-q", "origin", "feat/T-7-seventh")
	return strings.TrimSpace(sh(t, dir, "git", "rev-parse", "HEAD"))
}

// earlierPart returns the brief's ## Earlier rounds part, up to ## The step.
func earlierPart(t *testing.T, out string) string {
	t.Helper()
	at, end := strings.Index(out, "## Earlier rounds"), strings.Index(out, "## The step")
	if at < 0 || end < at {
		t.Fatalf("no ## Earlier rounds before ## The step:\n%s", out)
	}
	return out[at:end]
}

func TestTheTestsJudgeReadsTheEarlierRounds(t *testing.T) {
	t.Parallel()
	t.Run("T-054 AC-1: factory brief --step judge-tests prints the earlier tests verdicts in the branch's history and ship-notes' Not checked lines, the command listing the commits since, and asks the judge to mark each fixed, still standing or wrongly raised; with none it says so", func(t *testing.T) {
		dir, first := builtClone(t)
		verdictAt(t, dir, "fail", first, "- Important: x.go:3: round one breaks; fix one\n")
		second := earlierRound(t, dir, 1)
		verdictAt(t, dir, "fail", second, "- Important: x_test.go:5: round two echoes; fix two\n- Nit: x.go:1: a name\n")
		third := earlierRound(t, dir, 2)
		write(t, dir, "docs/work-items/T-7/ship-notes.md", "# notes\n\n## Not checked\n\n- Pre-existing: y.go:9: the base's parser drops tabs; left, filed apart\n")
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "docs(T-7): ship notes")
		sh(t, dir, "git", "push", "-q", "origin", "feat/T-7-seventh")
		if s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]; s.State != "built" || s.Next != "sf-judge-tests" {
			t.Fatalf("after two fixed rounds: %+v (third head %s)", s, third)
		}

		out := factory(t, dir, "brief", "T-7", "--step", "judge-tests")
		part := earlierPart(t, out)
		one, two := strings.Index(part, "the tests judge at "+first[:7]+": fail"), strings.Index(part, "the tests judge at "+second[:7]+": fail")
		if one < 0 || two < one {
			t.Fatalf("the rounds at %s and %s are not there, oldest first:\n%s", first[:7], second[:7], part)
		}
		for _, want := range []string{
			"- Important: x.go:3: round one breaks; fix one",
			"- Important: x_test.go:5: round two echoes; fix two",
			"- Nit: x.go:1: a name",
			"git show ",
			":docs/work-items/T-7/judgments/tests.md",
			"- Pre-existing: y.go:9: the base's parser drops tabs; left, filed apart",
			"docs/work-items/T-7/ship-notes.md",
			"`git log --first-parent --no-merges --oneline " + second[:7] + "..HEAD -- . ':(exclude)docs/work-items'`",
		} {
			if !strings.Contains(part, want) {
				t.Errorf("the earlier rounds lack %q:\n%s", want, part)
			}
		}
		if strings.Index(part, "round one breaks") > two {
			t.Errorf("round one's finding is not under its round:\n%s", part)
		}
		step := reviewFlat(out[strings.Index(out, "## The step"):])
		for _, want := range []string{
			"whether it is fixed, still stands or was wrongly raised",
			"## Earlier findings",
		} {
			if !strings.Contains(step, want) {
				t.Errorf("the judge's step lacks %q:\n%s", want, step)
			}
		}
	})

	t.Run("T-054 AC-1: with no earlier tests verdict and no Not checked lines, the judge's brief says there is no earlier round", func(t *testing.T) {
		dir, _ := builtClone(t)
		part := reviewFlat(earlierPart(t, factory(t, dir, "brief", "T-7", "--step", "judge-tests")))
		if !strings.Contains(part, "None: the branch's history holds no earlier tests verdict and `docs/work-items/T-7/ship-notes.md` has no `## Not checked` lines.") {
			t.Errorf("no earlier round is not said:\n%s", part)
		}
		if strings.Contains(part, "### ") {
			t.Errorf("a round is shown with none in history:\n%s", part)
		}
	})

	t.Run("T-054 AC-1: an earlier pass with a Nit line shows as a round with pass, and its Nit line", func(t *testing.T) {
		dir, first := builtClone(t)
		verdictAt(t, dir, "pass", first, "- Nit: x.go:1: name it Y\n")
		earlierRound(t, dir, 1) // the ship's fix deleted it
		part := earlierPart(t, factory(t, dir, "brief", "T-7", "--step", "judge-tests"))
		for _, want := range []string{"the tests judge at " + first[:7] + ": pass", "- Nit: x.go:1: name it Y", first[:7] + "..HEAD"} {
			if !strings.Contains(part, want) {
				t.Errorf("the earlier pass lacks %q:\n%s", want, part)
			}
		}
	})
}
