package product

import (
	"os"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
)

// TestMain runs the tests' git with the shared test config (T-068).
func TestMain(m *testing.M) { os.Exit(testgit.Main(m)) }
