package main

import (
	"os"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
)

// TestMain keeps the operator's git config out of the fixture repositories
// (T-068).
func TestMain(m *testing.M) {
	os.Exit(testgit.Main(m))
}
