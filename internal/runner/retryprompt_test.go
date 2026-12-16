package runner

import (
	"errors"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// A failed verdict tool asks the judge for its answer again, not for a
// commit: the judge commits nothing (T-112, D-205).
func TestRetryPromptAfterAFailedTool(t *testing.T) {
	t.Parallel()
	now := state.State{State: state.Built, Branch: "feat/T-1-x"}
	st := steps.Step{To: []string{"verified", "refuted"}, After: []string{"verdict", "push"}}
	judge := retryPrompt("T-1", st, now, nil, "verdict", errors.New("exit status 1"))
	if !strings.Contains(judge, "`factory verdict T-1`, and it failed: exit status 1. Fix what it names: write the answer again.") {
		t.Errorf("a failed verdict's retry does not ask for the answer again:\n%s", judge)
	}
	if strings.Contains(judge, "and commit.") || !strings.Contains(judge, "Finish the step as the brief says, commit nothing, and end your turn.") {
		t.Errorf("a retry of a step whose verdict tool commits asks the judge to commit:\n%s", judge)
	}
	ship := steps.Step{To: []string{"shipped"}, After: []string{"gate", "pr"}}
	gate := retryPrompt("T-1", ship, now, nil, "gate", errors.New("exit status 2"))
	if !strings.Contains(gate, "`factory gate T-1`, and it failed: exit status 2. Fix what it names and commit.") {
		t.Errorf("another tool's retry changed:\n%s", gate)
	}
	if !strings.Contains(gate, "Finish the step as the brief says, commit, and end your turn.") {
		t.Errorf("another step's retry no longer asks for a commit:\n%s", gate)
	}
}
