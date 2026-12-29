// Package testgit gives the tests their git environment (T-068): a global
// config file of its own, which turns off automatic maintenance and holds
// nothing of the operator's, and no system config. It is imported by tests
// and by the test-only packages (internal/gitfixture,
// cmd/factory/internal/factorytest) only; the engine never reads it.
package testgit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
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
// (BUG-027). No reflog is kept, and a push or fetch keeps the pack it
// received rather than unpack it into loose objects, a file each: no test
// reads a reflog, and both cut the files a test repository holds (T-143).
// A kept pack gets no reverse index (.rev) beside it: git computes one in
// memory when it needs it, and a tenth of a writing package's files were
// .rev files (T-144, D-246).
// Nothing else is in it: the operator's signing, hooks and identity stay
// out (D-022).
const Config = "[maintenance]\n\tauto = false\n[gc]\n\tauto = 0\n[receive]\n\tautogc = false\n[core]\n\texcludesFile = /dev/null\n\tattributesFile = /dev/null\n\tlogAllRefUpdates = false\n[transfer]\n\tunpackLimit = 1\n[pack]\n\twriteReverseIndex = false\n[user]\n\tuseConfigOnly = true\n"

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
// system config, and takes no optional lock (GIT_OPTIONAL_LOCKS=0, T-143),
// so tests reading one shared repository never race for its index.lock: entries to append to a command's environment, after any
// GIT_CONFIG_GLOBAL it holds, since the last entry wins.
func Env() []string {
	return []string{"GIT_CONFIG_GLOBAL=" + file(), "GIT_CONFIG_NOSYSTEM=1", "GIT_OPTIONAL_LOCKS=0"}
}

// Setup sets Env in the process's environment, so every git a test starts,
// itself or through the factory binary, a fake session or gitfixture,
// reads Config, and unsets the variables that carry config above the
// global file (GIT_CONFIG_PARAMETERS, GIT_CONFIG_COUNT and its keys). Call
// it from TestMain, before any test runs.
func Setup() {
	startChurn()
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
	stopChurn()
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

// ChurnVar names the variable make test-churn sets (T-143, D-235). With
// it set, Setup gives the test process a TMPDIR of its own, before any test
// runs, so t.TempDir, os.MkdirTemp and every child the tests start (git,
// the factory binary, a fake session, go build) write under it, and walks
// it every ChurnEvery, keeping every path it sees that is not a directory.
// It unsets GOTMPDIR, which the gate sets (BUG-049) and t.TempDir and go
// build prefer to TMPDIR, or their files would land where it does not walk.
// Cleanup takes a last walk, prints "churn: <n> files" on stdout, which go
// test -json gives the package, and removes the directory. A file that
// lives less than one interval is not counted. Cleanup puts both back, so
// a later Setup counts again in a directory of its own and prints its own
// line, which tools/churn adds to the package's. Unset, nothing changes.
const ChurnVar = "FACTORY_TEST_CHURN"

// ChurnEvery is how often the counter walks the process's TMPDIR.
const ChurnEvery = 25 * time.Millisecond

var churn struct {
	dir  string
	was  map[string]string // TMPDIR and GOTMPDIR, those set before the counter's
	seen map[string]bool
	stop chan struct{}
	done chan struct{}
}

func startChurn() {
	if os.Getenv(ChurnVar) == "" || churn.dir != "" {
		return
	}
	churn.was = map[string]string{}
	for _, k := range []string{"TMPDIR", "GOTMPDIR"} {
		if v, ok := os.LookupEnv(k); ok {
			churn.was[k] = v
		}
	}
	d, err := os.MkdirTemp("", "churn-")
	if err != nil {
		panic("testgit: churn: " + err.Error())
	}
	if err := os.Setenv("TMPDIR", d); err != nil {
		panic("testgit: churn: " + err.Error())
	}
	if err := os.Unsetenv("GOTMPDIR"); err != nil {
		panic("testgit: churn: " + err.Error())
	}
	churn.dir, churn.seen = d, map[string]bool{}
	churn.stop, churn.done = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(churn.done)
		tick := time.NewTicker(ChurnEvery)
		defer tick.Stop()
		for {
			walkChurn()
			select {
			case <-churn.stop:
				return
			case <-tick.C:
			}
		}
	}()
}

// walkChurn adds every non-directory path under the counted TMPDIR to the
// set; a path removed while it walks is skipped.
func walkChurn() {
	_ = filepath.WalkDir(churn.dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			churn.seen[p] = true
		}
		return nil
	})
}

func stopChurn() {
	if churn.dir == "" {
		return
	}
	close(churn.stop)
	<-churn.done
	walkChurn()
	fmt.Printf("churn: %d files\n", len(churn.seen))
	_ = os.Chmod(churn.dir, 0o755)
	_ = filepath.WalkDir(churn.dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
	_ = os.RemoveAll(churn.dir)
	_ = os.Unsetenv("TMPDIR")
	for k, v := range churn.was {
		_ = os.Setenv(k, v)
	}
	churn.dir, churn.seen = "", nil
}
