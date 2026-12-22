package process

import (
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestTheFastCommandLeavesTheCommandTestsToTheGate(t *testing.T) {
	t.Parallel()
	t.Run("T-147 AC-4: this repository's adapter names make lint test-fast as commands.fast, and commands.gate is still make check", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Commands["fast"]; got != "make lint test-fast" {
			t.Errorf("commands.fast = %q, want make lint test-fast", got)
		}
		if got := a.Commands["gate"]; got != "make check" {
			t.Errorf("commands.gate = %q, want make check", got)
		}
	})
}
