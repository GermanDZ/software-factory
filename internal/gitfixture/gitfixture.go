// Package gitfixture gives tests a bare origin and a clone of it without
// building them for each test (T-060). The base, a bare origin holding one
// empty commit on a branch and a clone of it with user.name and user.email
// set, is built once per branch per process and copied, file by file, into
// each test's own directory; a copy costs no process but the copy's own
// writes. Only tests import it.
package gitfixture

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
)

const (
	baseOrigin = "origin.git"
	baseClone  = "work"
)

type base struct {
	once sync.Once
	dir  string
	err  error
}

var (
	mu    sync.Mutex
	root  string
	bases = map[string]*base{}
)

// Copy puts a copy of branch's base in dir: the bare origin at
// dir/origin and its clone at dir/clone, the clone's origin remote pointing
// at the copied origin. The clone is on branch, tracks origin/branch, and
// records origin/HEAD as origin/branch. Every call for one branch in a
// process copies the same base, so their first commits share a sha; what a
// test then does to its copy is its own. It returns the two paths.
func Copy(t testing.TB, dir, branch, origin, clone string) (string, string) {
	t.Helper()
	src, err := baseFor(branch)
	if err != nil {
		t.Fatalf("gitfixture: base for %s: %v", branch, err)
	}
	o, c := filepath.Join(dir, origin), filepath.Join(dir, clone)
	if err := os.CopyFS(o, os.DirFS(filepath.Join(src, baseOrigin))); err != nil {
		t.Fatalf("gitfixture: copy origin: %v", err)
	}
	if err := os.CopyFS(c, os.DirFS(filepath.Join(src, baseClone))); err != nil {
		t.Fatalf("gitfixture: copy clone: %v", err)
	}
	if err := setURL(filepath.Join(c, ".git", "config"), o); err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
	return o, c
}

// Cleanup removes every base this process built. A package's TestMain
// calls it after m.Run.
func Cleanup() {
	mu.Lock()
	defer mu.Unlock()
	if root != "" {
		_ = os.RemoveAll(root)
	}
	root, bases, builts = "", map[string]*base{}, map[string]*built{}
}

var urlLine = regexp.MustCompile(`(?m)^(\s*url = ).*$`)

// setURL points the clone's only remote at origin by editing its config
// file, which costs no process.
func setURL(config, origin string) error {
	b, err := os.ReadFile(config)
	if err != nil {
		return err
	}
	if n := len(urlLine.FindAllIndex(b, -1)); n != 1 {
		return fmt.Errorf("%s holds %d url lines, want 1", config, n)
	}
	// Quoted, with \ and " escaped, as git config writes a value that
	// holds # or ;, which it would otherwise read as a comment.
	q := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(origin) + `"`
	loc := urlLine.FindSubmatchIndex(b)
	fixed := append(append(append([]byte{}, b[:loc[3]]...), q...), b[loc[1]:]...)
	return os.WriteFile(config, fixed, 0o644)
}

func baseFor(branch string) (string, error) {
	mu.Lock()
	if root == "" {
		d, err := os.MkdirTemp("", "gitfixture-")
		if err != nil {
			mu.Unlock()
			return "", err
		}
		root = d
	}
	b, ok := bases[branch]
	if !ok {
		b = &base{dir: filepath.Join(root, fmt.Sprintf("%d", len(bases)))}
		bases[branch] = b
	}
	mu.Unlock()
	b.once.Do(func() { b.err = build(b.dir, branch) })
	return b.dir, b.err
}

// build makes the base in dir: the origin, with one empty commit on branch
// pushed from a scratch repository, and a clone made after the push, so it
// records origin/HEAD. Git runs with no global or system config.
func build(dir, branch string) error {
	seed := filepath.Join(dir, "seed")
	steps := [][]string{
		{dir, "init", "-q", "--bare", "-b", branch, baseOrigin},
		{dir, "init", "-q", "-b", branch, "seed"},
		{seed, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init"},
		{seed, "push", "-q", filepath.Join(dir, baseOrigin), branch},
		{dir, "clone", "-q", baseOrigin, baseClone},
		{filepath.Join(dir, baseClone), "config", "user.email", "t@example.com"},
		{filepath.Join(dir, baseClone), "config", "user.name", "t"},
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range steps {
		cmd := exec.Command("git", s[1:]...)
		cmd.Dir = s[0]
		// Only the tests' config reaches the base, whatever the test
		// process's: no signing, hooks or templates (D-022), no automatic
		// maintenance (T-068).
		cmd.Env = append(os.Environ(), testgit.Env()...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %v: %v\n%s", s[1:], err, out)
		}
	}
	return os.RemoveAll(seed)
}
