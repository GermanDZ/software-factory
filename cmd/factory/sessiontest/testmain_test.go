package sessiontest

import (
	"os"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// bin is the factory binary these tests run, built once for the package.
var bin string

func TestMain(m *testing.M) { os.Exit(factorytest.Main(m, &bin)) }
