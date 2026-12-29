// Package gitfixture gives tests a bare origin and a clone of it without
// building them for each test (T-060). The base, a bare origin holding one
// empty commit on a branch and a clone of it with user.name and user.email
// set, is built once per branch per process and copied, file by file, into
// each test's own directory; a copy costs no process but the copy's own
// writes. Only tests import it.
//
// Built does the same for any fixture a test can build, keyed by what
// shapes it; Shared hands one read-only copy to every test that only reads.
// Init and Clone are the only code that starts git init or git clone in the
// module's tests (T-143, D-238): source_acceptance_test.go fails, naming
// file:line, on a test file that starts either itself.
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
	// The base's objects are borrowed, never copied (T-144, D-245).
	if err := borrowTree(filepath.Join(src, baseOrigin), o); err != nil {
		t.Fatalf("gitfixture: copy origin: %v", err)
	}
	if err := borrowTree(filepath.Join(src, baseClone), c); err != nil {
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
		writable(root)
		_ = os.RemoveAll(root)
	}
	root, bases, builts, shareds = "", map[string]*base{}, map[string]*built{}, map[string]*built{}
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
	b.once.Do(func() {
		if b.err = build(b.dir, branch); b.err == nil {
			// Borrowers name its objects: nothing may change them.
			b.err = readOnly(b.dir)
		}
	})
	return b.dir, b.err
}

// build makes the base in dir: the origin, with one empty commit on branch
// pushed from a scratch repository, and a clone made after the push, so it
// records origin/HEAD. Git runs with no global or system config.
func build(dir, branch string) error {
	seed := filepath.Join(dir, "seed")
	// --template= keeps git's sample hooks, description and info/exclude
	// out of every repository (T-143): a plain init writes 28 files, this
	// one 10. The clone takes its identity with --config, no process each.
	steps := [][]string{
		{dir, "init", "--template=", "-q", "--bare", "-b", branch, baseOrigin},
		{dir, "init", "--template=", "-q", "-b", branch, "seed"},
		{seed, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init"},
		{seed, "push", "-q", filepath.Join(dir, baseOrigin), branch},
		{dir, "clone", "--template=", "-q", "--config", "user.email=t@example.com", "--config", "user.name=t", baseOrigin, baseClone},
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range steps {
		if err := gitRun(s[0], s[1:]...); err != nil {
			return err
		}
	}
	return os.RemoveAll(seed)
}

// gitRun runs git with args in dir under the tests' git config only: no
// signing, hooks or templates of the operator's (D-022), no automatic
// maintenance (T-068), and no optional locks, so readers of one shared
// repository never race for its index.lock (T-143).
func gitRun(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), testgit.Env()...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %v\n%s", args, err, out)
	}
	return nil
}

// Init makes a repository at dir, git init with flags (--bare, -b <branch>,
// --initial-branch), and no template, so it holds only what git needs
// (T-143). It is the one place a test starts git init: a test that wants a
// repository asks here, or Copy, Built or Shared, never git itself
// (source_acceptance_test.go holds it). A relative dir is the process's.
func Init(t testing.TB, dir string, flags ...string) {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
	args := append(append([]string{"init", "--template=", "-q"}, flags...), abs)
	if err := gitRun(filepath.Dir(abs), args...); err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
}

// Clone clones src into dst with flags (--bare, -b <branch>,
// --single-branch, --no-checkout, --config <k=v>) and no template, and
// sets the clone's user.name and user.email (t, t@example.com) so a test,
// the factory binary or a fake session can commit in it (BUG-027), unless
// flags set user.name themselves. It is
// the one place a test starts git clone (T-143). Relative paths are the
// process's.
func Clone(t testing.TB, src, dst string, flags ...string) {
	t.Helper()
	abs, err := filepath.Abs(dst)
	if err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
	if !strings.Contains(src, "://") {
		if src, err = filepath.Abs(src); err != nil {
			t.Fatalf("gitfixture: %v", err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
	args := []string{"clone", "--template=", "-q"}
	if !strings.Contains(strings.Join(flags, " "), "user.name=") {
		args = append(args, "--config", "user.email=t@example.com", "--config", "user.name=t")
	}
	args = append(args, flags...)
	if err := gitRun(filepath.Dir(abs), append(args, src, abs)...); err != nil {
		t.Fatalf("gitfixture: %v", err)
	}
}
