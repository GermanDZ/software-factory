// Package factorytest holds what cmd/factory's test packages share: the
// TestMain that builds the factory binary once per package, and the
// fixture helpers that run it (T-061). It is imported by tests only.
package factorytest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// Bin is the factory binary the helpers run, built by Main.
var Bin string

// Main is a test package's TestMain: it keeps the operator's git config
// out, builds cmd/factory into a temp directory and sets *bin and Bin to it
// (unless bin is nil, for a package whose tests build their own), runs the
// tests and returns their exit code. Each package builds its own binary, so
// go test runs it alone or beside the others.
func Main(m *testing.M, bin *string) int {
	dir, err := os.MkdirTemp("", "factory-bin")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	// The operator's global and system git config (commit.gpgsign above
	// all, D-022) must not reach the test repositories: every commit would
	// sign with their key, and an unsigned case would read signed.
	empty := filepath.Join(dir, "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		panic(err)
	}
	os.Setenv("GIT_CONFIG_GLOBAL", empty)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	defer gitfixture.Cleanup()
	if bin == nil {
		return m.Run()
	}
	Bin = filepath.Join(dir, "factory")
	if out, err := exec.Command("go", "build", "-o", Bin, "github.com/GermanDZ/software-factory/cmd/factory").CombinedOutput(); err != nil {
		panic("go build: " + err.Error() + "\n" + string(out))
	}
	*bin = Bin
	return m.Run()
}
