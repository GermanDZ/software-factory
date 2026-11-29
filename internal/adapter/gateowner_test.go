package adapter

import (
	"strings"
	"testing"
)

func TestGateOwnerExit(t *testing.T) {
	t.Parallel()
	t.Run("BUG-024 AC-1: gate_owner_exit parses as the gate's exit code for the owner; unset is 0, and a code outside 1 to 255, or one under forge none, is refused", func(t *testing.T) {
		a, err := Parse([]byte("gate_owner_exit: 3\n"), "factory.yml")
		if err != nil || a.GateOwnerExit != 3 {
			t.Fatalf("gate_owner_exit: 3 → %+v, %v", a, err)
		}
		if a, err = Parse([]byte("merge: self\n"), "factory.yml"); err != nil || a.GateOwnerExit != 0 {
			t.Fatalf("unset → %d, %v; want 0", a.GateOwnerExit, err)
		}
		for _, bad := range []string{"-1", "256"} {
			if _, err := Parse([]byte("gate_owner_exit: "+bad+"\n"), "factory.yml"); err == nil || !strings.Contains(err.Error(), "gate_owner_exit") {
				t.Errorf("gate_owner_exit: %s → %v, want refused naming the field", bad, err)
			}
		}
		if _, err := Parse([]byte("forge: none\ngate_owner_exit: 3\n"), "factory.yml"); err == nil || !strings.Contains(err.Error(), "forge") {
			t.Errorf("gate_owner_exit with forge none → %v, want refused: no pull request to hand to the owner", err)
		}
	})
}
