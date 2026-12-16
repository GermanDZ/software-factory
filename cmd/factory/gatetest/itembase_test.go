package gatetest

import (
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestGateItemBase(t *testing.T) {
	t.Parallel()
	t.Run("T-140 AC-2: factory gate merges the item's group branch, not the adapter's base, before it runs the gate", func(t *testing.T) {
		t.Parallel()
		w, wt, _ := factorytest.GroupShipRepo(t)
		onGroup := factorytest.GroupCommit(t, w, "integration/billing-export", "group.txt")
		onMain := factorytest.GroupCommit(t, w, "main", "main.txt")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if !shipAncestor(w, onGroup, head) {
			t.Errorf("the item's branch does not hold the group's commit %s after the gate", onGroup)
		}
		if shipAncestor(w, onMain, head) {
			t.Errorf("the item's branch holds main's commit %s: the gate merged the adapter's base", onMain)
		}
	})
}
