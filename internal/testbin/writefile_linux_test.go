package testbin

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestWriteFileThenRunOnLinux is the try of BUG-056's third criterion, on
// the one system that refuses to run a file open for writing. Take the two
// ForkLock lines out of WriteFile and its second subtest fails with "text
// file busy".
func TestWriteFileThenRunOnLinux(t *testing.T) {
	script := []byte("#!/bin/sh\nexit 0\n")

	t.Run("a script held open for writing is refused with text file busy", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "held")
		if err := WriteFile(p, script, 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(p, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		err = exec.Command(p).Run()
		f.Close()
		if !errors.Is(err, syscall.ETXTBSY) {
			t.Fatalf("running a script held open for writing: %v, want %v", err, syscall.ETXTBSY)
		}
		if err := exec.Command(p).Run(); err != nil {
			t.Fatalf("running it once closed: %v", err)
		}
	})

	t.Run("programs written with WriteFile and run at once, while other goroutines start commands, all run", func(t *testing.T) {
		dir := t.TempDir()
		end := time.Now().Add(3 * time.Second)
		var wg sync.WaitGroup
		for w := range 8 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				for time.Now().Before(end) {
					if err := exec.Command("/bin/sh", "-c", ":").Run(); err != nil {
						t.Errorf("a command beside the writers: %v", err)
						return
					}
				}
			}()
			go func() {
				defer wg.Done()
				for i := 0; time.Now().Before(end); i++ {
					p := filepath.Join(dir, fmt.Sprintf("fake-%d-%d", w, i))
					if err := WriteFile(p, script, 0o755); err != nil {
						t.Error(err)
						return
					}
					if err := exec.Command(p).Run(); err != nil {
						t.Errorf("program %d of writer %d: %v", i, w, err)
						return
					}
				}
			}()
		}
		wg.Wait()
	})
}
