package process

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestTheFastCommandLeavesTheCommandTestsToTheGate(t *testing.T) {
	t.Parallel()
	t.Run("T-147 AC-4: this repository's adapter names make lint test-fast as commands.fast, and commands.gate still runs make check, through the base's gate script (T-111)", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Commands["fast"]; got != "make lint test-fast" {
			t.Errorf("commands.fast = %q, want make lint test-fast", got)
		}
		if got, want := a.Commands["gate"], `s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"`; got != want {
			t.Errorf("commands.gate = %q, want %q", got, want)
		}
		script, err := os.ReadFile(filepath.Join(root, "tools/gate/gate.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(script), "\nmake -f Makefile check ||") {
			t.Error("tools/gate/gate.sh does not run make check")
		}
	})
}
