package statustest

import (
	"strings"
	"testing"
)

func TestBuildRefutedCause(t *testing.T) {
	t.Parallel()
	check := func(t *testing.T, wants ...string) {
		t.Helper()
		body, _ := buildBriefParts(t)
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("the build brief lacks %q:\n%s", want, body)
			}
		}
	}
	t.Run("T-139 AC-1: factory brief --step build says that, for a bug, when a test or a run refutes the cause it stated, the session reverts what that cause motivated before it states the next one", func(t *testing.T) {
		t.Parallel()
		check(t,
			"For a bug, state the cause in two sentences with file:line before changing code.",
			"When a test or a run refutes the cause you stated, revert what that cause motivated before you state the next one")
	})
	t.Run("T-139 AC-2: the same brief says a guard or check added for a cause the session did not reproduce does not ship, and the branch holds the smallest change the reproduced cause needs", func(t *testing.T) {
		t.Parallel()
		check(t,
			"A guard or check added for a cause you did not reproduce does not ship",
			"the branch holds the smallest change the reproduced cause needs")
	})
	t.Run("T-139 AC-3: the same brief says to write the bug's cause, the two sentences with file:line, in the body of the fix's commit message", func(t *testing.T) {
		t.Parallel()
		check(t, "Write the cause, the two sentences with file:line, in the body of the fix's commit message")
	})
}
