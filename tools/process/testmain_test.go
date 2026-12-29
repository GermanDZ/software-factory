package process

import (
	"os"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

// TestMain runs the tests' git with the shared test config (T-068), then
// removes the one copy of this tree the lint tests share and the factory
// binary, when this process built it (T-144).
func TestMain(m *testing.M) {
	code := testgit.Main(m)
	lintCleanup()
	testbin.Cleanup()
	os.Exit(code)
}
