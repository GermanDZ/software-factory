package process

import (
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestPersonQueue(t *testing.T) {
	t.Parallel()
	t.Run("T-090 AC-1: this repository's adapter sets person_queue: 12, as D-253 raised it", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if a.PersonQueue != 12 {
			t.Errorf("person_queue is %d, want 12", a.PersonQueue)
		}
	})
}
