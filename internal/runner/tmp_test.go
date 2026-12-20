package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCacheTrim(t *testing.T) {
	t.Parallel()
	t.Run("BUG-049: trimming a cache over its cap empties the directory in place and never makes it again", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "factory-gocache-1")
		if err := os.MkdirAll(filepath.Join(dir, "aa"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "aa", "entry"), make([]byte, 2048), 0o600); err != nil {
			t.Fatal(err)
		}
		before, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		c := &runCache{dir: dir, cap: 1024}
		c.trim(&Runner{})
		after, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("the cache is gone after a trim: %v", err)
		}
		if !os.SameFile(before, after) {
			t.Error("the trim removed the cache's directory and made another at its path, which another user could have taken in between")
		}
		if n := dirSize(dir); n != 0 {
			t.Errorf("the cache holds %d bytes after the trim, want 0", n)
		}
	})
}
