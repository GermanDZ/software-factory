// Package testgit gives the tests their git environment (T-068): a global
// config file of its own, which turns off automatic maintenance and holds
// nothing of the operator's, and no system config. It is imported by tests
// and by the test-only packages (internal/gitfixture,
// cmd/factory/internal/factorytest) only; the engine never reads it.
package testgit

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Config is the global git config the tests run with. Git starts no
// git maintenance or git gc after a commit, fetch or push with these set
// (receive.autogc for a push into a bare origin on git before 2.45, whose
// receive-pack starts gc --auto without reading maintenance.auto); no test
// needs one, and they were 9% of the git processes make test started. The
// ignore and attributes files git reads under XDG_CONFIG_HOME whatever
// GIT_CONFIG_GLOBAL says are turned off. user.useConfigOnly makes git
// refuse the identity it would derive from the host (the login's name and
// user@host), so a repository a test makes commits only with the
// user.name and user.email it sets itself, on every machine: a Mac's
// .local host name no longer hides a fixture an Ubuntu runner refuses
// (BUG-027). Nothing else is in it: the operator's signing, hooks and
// identity stay out (D-022).
const Config = "[maintenance]\n\tauto = false\n[gc]\n\tauto = 0\n[receive]\n\tautogc = false\n[core]\n\texcludesFile = /dev/null\n\tattributesFile = /dev/null\n[user]\n\tuseConfigOnly = true\n"

var (
	once sync.Once
	dir  string
	path string
	err  error
)

// file writes Config once per process and returns its path.
func file() string {
	once.Do(func() {
		if dir, err = os.MkdirTemp("", "testgit"); err != nil {
			return
		}
		path = filepath.Join(dir, "gitconfig")
		err = os.WriteFile(path, []byte(Config), 0o644)
	})
	if err != nil {
		panic("testgit: " + err.Error())
	}
	return path
}

// Env is the environment that points git at Config and away from the
// system config: entries to append to a command's environment, after any
// GIT_CONFIG_GLOBAL it holds, since the last entry wins.
func Env() []string {
	return []string{"GIT_CONFIG_GLOBAL=" + file(), "GIT_CONFIG_NOSYSTEM=1"}
}

// Setup sets Env in the process's environment, so every git a test starts,
// itself or through the factory binary, a fake session or gitfixture,
// reads Config, and unsets the variables that carry config above the
// global file (GIT_CONFIG_PARAMETERS, GIT_CONFIG_COUNT and its keys). Call
// it from TestMain, before any test runs.
func Setup() {
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k == "GIT_CONFIG_PARAMETERS" || k == "GIT_CONFIG_COUNT" || strings.HasPrefix(k, "GIT_CONFIG_KEY_") || strings.HasPrefix(k, "GIT_CONFIG_VALUE_") {
			os.Unsetenv(k)
		}
	}
	for _, kv := range Env() {
		k, v, _ := strings.Cut(kv, "=")
		if err := os.Setenv(k, v); err != nil {
			panic("testgit: " + err.Error())
		}
	}
}

// Cleanup removes the config file; a later Env or Setup writes it again.
// Call it from TestMain after the tests.
func Cleanup() {
	if dir != "" {
		os.RemoveAll(dir)
	}
	once, dir, path, err = sync.Once{}, "", "", nil
}

// Main is a test package's TestMain body: Setup, the tests, Cleanup. It
// returns the tests' exit code.
func Main(m *testing.M) int {
	Setup()
	defer Cleanup()
	return m.Run()
}
