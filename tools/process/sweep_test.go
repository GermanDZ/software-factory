package process

import (
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestAdapterSweeps(t *testing.T) {
	t.Parallel()
	t.Run("T-088 AC-4: this repository's adapter names commands.sweep running factory sweep", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Commands["sweep"]; got != "bin/factory sweep" {
			t.Errorf("commands.sweep is %q, want %q", got, "bin/factory sweep")
		}
	})
}
