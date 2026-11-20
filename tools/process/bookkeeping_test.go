package process

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestThisRepositoryNamesNoBookkeeping(t *testing.T) {
	t.Parallel()
	t.Run("T-042 AC-4: this repository's adapter names no bookkeeping, so every rule of work reads the items_dir pathspec it read at the base", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Bookkeeping) != 0 {
			t.Fatalf("this repository's adapter names bookkeeping %q", a.Bookkeeping)
		}
		// The pathspec hasWork, the tests verdict and pr's unjudged commits
		// read before T-042, literally.
		if got, want := a.WorkPathspec(), []string{"--", ".", ":(exclude)" + a.ItemsDir}; !slices.Equal(got, want) {
			t.Fatalf("WorkPathspec on this repository is %q, want %q", got, want)
		}
	})
}
