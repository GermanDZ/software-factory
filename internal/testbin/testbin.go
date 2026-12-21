// Package testbin builds the unstamped factory binary the module's tests run,
// once per make test run (T-144, D-B). With FACTORY_TEST_BIN_DIR (DirVar)
// set, the binary is <dir>/bin/factory: the first process to ask builds it
// under an exclusive lock on <dir>/lock, and every later one, in this
// process or another, runs it with no go build. Unset (a lone go test), it
// is built once per test process into a directory Cleanup removes. <dir>
// holds no .claude-plugin, so cli.pluginDir never reads it as a plugin.
// Tests only: no engine package imports it.
package testbin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
)

// DirVar names the directory a make test run shares its binary in.
const DirVar = "FACTORY_TEST_BIN_DIR"

// Pkg is the package the binary is built from.
const Pkg = "github.com/GermanDZ/software-factory/cmd/factory"

// Build builds the binary to out; a test replaces it to count builds.
var Build = func(out string) error {
	if b, err := exec.Command("go", "build", "-o", out, Pkg).CombinedOutput(); err != nil {
		return fmt.Errorf("go build: %v\n%s", err, b)
	}
	return nil
}

var (
	mu    sync.Mutex
	path  string
	owned string
)

// Path returns the binary, building it when it is not there yet.
func Path() (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if path != "" {
		return path, nil
	}
	dir := os.Getenv(DirVar)
	if dir == "" {
		d, err := os.MkdirTemp("", "factory-testbin")
		if err != nil {
			return "", err
		}
		owned, dir = d, d
	}
	p, err := InDir(dir)
	if err != nil {
		return "", err
	}
	path = p
	return p, nil
}

// InDir returns <dir>/bin/factory, building it under an exclusive lock on
// <dir>/lock when it is missing: a process that takes the lock and finds it
// there builds nothing.
func InDir(dir string) (string, error) {
	exe := filepath.Join(dir, "bin", "factory")
	if fi, err := os.Stat(exe); err == nil && fi.Mode().IsRegular() {
		return exe, nil
	}
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return "", err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return "", err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if fi, err := os.Stat(exe); err == nil && fi.Mode().IsRegular() {
		return exe, nil
	}
	tmp := exe + ".building"
	if err := Build(tmp); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, exe); err != nil {
		return "", err
	}
	return exe, nil
}

// Factory is Path for a test: it fails the test when the build fails.
func Factory(t interface {
	Helper()
	Fatal(...any)
}) string {
	t.Helper()
	p, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Cleanup removes the directory Path made itself, never the run's shared one.
func Cleanup() {
	mu.Lock()
	defer mu.Unlock()
	if owned != "" {
		os.RemoveAll(owned)
	}
	owned, path = "", ""
}
