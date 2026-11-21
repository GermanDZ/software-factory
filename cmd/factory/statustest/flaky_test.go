package statustest

import (
	"strings"
	"testing"
)

// buildBriefParts renders factory brief T-1 --step build through the
// command and returns the step's paragraphs and its judgment bullets, each
// flattened: the step part cut at "## What good looks like".
func buildBriefParts(t *testing.T) (body, judgment string) {
	t.Helper()
	step := readFirstTiles(t, readFirstBrief(t, map[string]string{}, "", "build"))["step"]
	b, j, ok := strings.Cut(step, "\n## What good looks like\n")
	if !ok {
		t.Fatalf("the build brief has no What good looks like:\n%s", step)
	}
	return reviewFlat(b), j
}

func TestBuildFlakyAndPropertyTests(t *testing.T) {
	t.Parallel()
	t.Run("T-052 AC-1: factory brief --step build says a test that passes and fails on the same code is never skipped, given a sleep or a retry, or run again until it passes, and is fixed at its cause or deleted with why under Not checked", func(t *testing.T) {
		body, _ := buildBriefParts(t)
		for _, want := range []string{
			"A test that passes and fails on the same code is never skipped, given a sleep or a retry, or run again until it passes",
			"find the cause and fix it",
			"delete the test and write why under `## Not checked` in docs/work-items/T-1/ship-notes.md",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the build brief lacks %q:\n%s", want, body)
			}
		}
	})
	t.Run("T-052 AC-2: the build step's judgment bullets, as factory brief --step build prints them, ask for a testing/quick property test or a go test -fuzz test for a round trip, an invariant, idempotency or the equivalence of two implementations", func(t *testing.T) {
		_, judgment := buildBriefParts(t)
		var line string
		for _, l := range strings.Split(judgment, "\n") {
			if strings.HasPrefix(l, "- ") && strings.Contains(l, "property test") {
				line = l
			}
		}
		if line == "" {
			t.Fatalf("no judgment bullet asks for a property test:\n%s", judgment)
		}
		for _, want := range []string{"`testing/quick`", "`go test -fuzz`", "a round trip", "an invariant", "idempotency", "the equivalence of two implementations"} {
			if !strings.Contains(line, want) {
				t.Errorf("the property bullet lacks %q: %s", want, line)
			}
		}
	})
}
