package main

import (
	"os"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// TestMain builds no binary: TestHelpFlags builds its own (plugBuild).
func TestMain(m *testing.M) { os.Exit(factorytest.Main(m, nil)) }
