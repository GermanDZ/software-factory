// Package factorytest holds what cmd/factory's test packages share: the
// TestMain that finds the run's shared factory binary, and the
// fixture helpers that run it (T-061). It is imported by tests only.
//
// The six packages split the commands so go test runs them side by side:
// statustest holds the read-only commands, the briefs and log; gatetest gate
// and gate --base; prtest pr and the review threads; mergetest evidence,
// merge, done, tries, log --outcomes, retro and the studies; claimtest claim,
// new, next-id, overrule, version and make dist; sessiontest what starts a
// session. A helper one package alone calls stays in that package.
package factorytest

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

// Bin is the factory binary the helpers run, built by Main.
var Bin string

// Main is a test package's TestMain: it keeps the operator's git config
// out, sets *bin and Bin to the run's shared factory binary (internal/testbin,
// T-144: built once per make test run under FACTORY_TEST_BIN_DIR, else once
// per test process; unless bin is nil, for a package whose tests build their
// own), runs the tests and returns their exit code. The binary is found
// before testgit.Setup, so the churn counter never counts it.
func Main(m *testing.M, bin *string) int {
	defer testbin.Cleanup()
	if bin != nil {
		p, err := testbin.Path()
		if err != nil {
			panic(err)
		}
		Bin = p
		*bin = Bin
	}
	// The operator's global and system git config (commit.gpgsign above
	// all, D-022) must not reach the test repositories: every commit would
	// sign with their key, and an unsigned case would read signed. The
	// tests' own config also turns off automatic maintenance (T-068).
	testgit.Setup()
	defer testgit.Cleanup()
	defer gitfixture.Cleanup()
	return m.Run()
}
