package prtest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestPRItemBase(t *testing.T) {
	t.Parallel()
	t.Run("T-140 AC-2: factory pr opens the pull request into the item's group branch", func(t *testing.T) {
		t.Parallel()
		w, _, branch := factorytest.GroupShipRepo(t)
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		env, logFile, _ := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "pr create --head "+branch+" --base integration/billing-export ") {
			t.Errorf("gh pr create should name --base integration/billing-export:\n%s", calls)
		}
	})
}
