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
	st := steps.Step{To: []string{"verified", "refuted"}}
	judge := retryPrompt("T-1", st, now, nil, "verdict", errors.New("exit status 1"))
	if !strings.Contains(judge, "`factory verdict T-1`, and it failed: exit status 1. Fix what it names: write the answer again.") {
		t.Errorf("a failed verdict's retry does not ask for the answer again:\n%s", judge)
	}
	if strings.Contains(judge, "Fix what it names and commit.") {
		t.Errorf("a failed verdict's retry asks the judge to commit:\n%s", judge)
	}
	gate := retryPrompt("T-1", st, now, nil, "gate", errors.New("exit status 2"))
	if !strings.Contains(gate, "`factory gate T-1`, and it failed: exit status 2. Fix what it names and commit.") {
		t.Errorf("another tool's retry changed:\n%s", gate)
	}
}
