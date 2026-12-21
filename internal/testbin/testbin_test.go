package testbin

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// TestInDirBuildsOnce holds the lock's promise in one process: many askers
// at once against one directory start one build, and an asker after it none.
func TestInDirBuildsOnce(t *testing.T) {
	dir := t.TempDir()
	var builds atomic.Int32
	old := Build
	Build = func(out string) error {
		builds.Add(1)
		return os.WriteFile(out, []byte("#!/bin/sh\n"), 0o755)
	}
	defer func() { Build = old }()
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := InDir(dir)
			if err != nil {
				t.Error(err)
			}
			if p != filepath.Join(dir, "bin", "factory") {
				t.Errorf("InDir = %s", p)
			}
		}()
	}
	wg.Wait()
	if _, err := InDir(dir); err != nil {
		t.Fatal(err)
	}
	if n := builds.Load(); n != 1 {
		t.Errorf("%d builds, want 1", n)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude-plugin")); err == nil {
		t.Error("the directory holds a .claude-plugin")
	}
}
