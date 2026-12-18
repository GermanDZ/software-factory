package statustest

import (
	"strings"
	"testing"
)

func TestBuildRefutedCause(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		wants []string
	}{
		{"T-139 AC-1: factory brief --step build says that, for a bug, when a test or a run refutes the cause it stated, the session reverts what that cause motivated before it states the next one", []string{
			"For a bug, state the cause in two sentences with file:line before changing code.",
			"When a test or a run refutes the cause you stated, revert what that cause motivated before you state the next one",
		}},
		{"T-139 AC-2: the same brief says a guard or check added for a cause the session did not reproduce does not ship, and the branch holds the smallest change the reproduced cause needs", []string{
			"A guard or check added for a cause you did not reproduce does not ship",
			"the branch holds the smallest change the reproduced cause needs",
		}},
		{"T-139 AC-3: the same brief says to write the bug's cause, the two sentences with file:line, in the body of the fix's commit message", []string{
			"Write the cause, the two sentences with file:line, in the body of the fix's commit message",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			body, _ := buildBriefParts(t)
			for _, want := range c.wants {
				if !strings.Contains(body, want) {
					t.Errorf("the build brief lacks %q:\n%s", want, body)
				}
			}
		})
	}
}
