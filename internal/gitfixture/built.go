package gitfixture

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// built is one fixture Built made for a key: the snapshot's directory and
// whether its builder finished.
type built struct {
	once sync.Once
	dir  string
	ok   bool
	err  error
}

var builts = map[string]*built{}

// Built is a copy, in a fresh directory of t's, of the fixture build makes
// for key (T-086, D-158). build runs once per key per test process, with
// the first caller's t, and returns the directory it built the fixture in;
// Built snapshots that directory at once, so build may make it under its
// own t.TempDir. Every caller of the key, the first included, gets its own
// copy with every absolute path to the build's directory rewritten to the
// copy's, with no process: remote URLs in each git config, and each linked
// worktree's .git file and gitdir record. Copies share their commits'
// shas; what a test then does to its copy is its own. A key must name
// everything that shapes the fixture. A build that fails fails its own
// test, and every later caller of the key with it.
func Built(t testing.TB, key string, build func(t testing.TB) string) string {
	t.Helper()
	mu.Lock()
	b, ok := builts[key]
	if !ok {
		b = &built{}
		builts[key] = b
	}
	mu.Unlock()
	b.once.Do(func() {
		src := build(t) // t.Fatal here ends the Do with ok false
		dir, err := snapshotDir(key)
		if err == nil {
			err = copyTree(src, dir)
		}
		if err == nil {
			err = readOnly(dir)
		}
		b.dir, b.err, b.ok = dir, err, err == nil
	})
	if !b.ok {
		t.Fatalf("gitfixture: the fixture %q did not build: %v", key, b.err)
	}
	dst := t.TempDir()
	if err := borrowTree(b.dir, dst); err != nil {
		t.Fatalf("gitfixture: copy %q: %v", key, err)
	}
	return dst
}

// Shared is the fixture build makes for key, the one directory every
// caller of the key in the process is handed (T-143): for a test that only
// reads the repository. build runs once per key per test process, with the
// first caller's t, as Built's does, and its directory is snapshotted once
// under the fixture root; every caller, the first included, gets that
// snapshot itself, so a second ask creates no file. The snapshot's
// directories are made read-only, so a test that writes in it fails
// rather than reach the next reader; such a test asks Built for its own.
// git reads it with GIT_OPTIONAL_LOCKS=0 (testgit.Env), so parallel
// readers take no index.lock. Cleanup makes it writable and removes it.
func Shared(t testing.TB, key string, build func(t testing.TB) string) string {
	t.Helper()
	mu.Lock()
	b, ok := shareds[key]
	if !ok {
		b = &built{}
		shareds[key] = b
	}
	mu.Unlock()
	b.once.Do(func() {
		src := build(t)
		dir, err := snapshotDir("shared\x00" + key)
		if err == nil {
			err = copyTree(src, dir)
		}
		if err == nil {
			err = readOnly(dir)
		}
		b.dir, b.err, b.ok = dir, err, err == nil
	})
	if !b.ok {
		t.Fatalf("gitfixture: the shared fixture %q did not build: %v", key, b.err)
	}
	return b.dir
}

var shareds = map[string]*built{}

// readOnly takes the write bit off every directory under dir, so no file
// can be added, removed or renamed there.
func readOnly(dir string) error {
	var dirs []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return err
	})
	for i := len(dirs) - 1; i >= 0 && err == nil; i-- {
		err = os.Chmod(dirs[i], 0o555)
	}
	return err
}

// writable gives every directory under dir its write bit back, for
// os.RemoveAll.
func writable(dir string) {
	_ = os.Chmod(dir, 0o755)
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
}

// snapshotDir is a new directory for key's snapshot under the process's
// fixture root, which Cleanup removes.
func snapshotDir(key string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if root == "" {
		r, err := os.MkdirTemp("", "gitfixture-")
		if err != nil {
			return "", err
		}
		root = r
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(root, "built-"+hex.EncodeToString(sum[:8])), nil
}

// copyTree copies src into dst, a directory that is empty or absent, and
// rewrites src's absolute path, as written and with symlinks resolved, to
// dst's in every git config, .git file and gitdir record under dst.
func copyTree(src, dst string) error {
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		return err
	}
	return rewriteTree(src, dst)
}

// borrowTree is copyTree with no object copied (T-144, D-245): each object
// store under src (an objects directory beside a HEAD file) becomes, under
// dst, an objects directory holding only info/alternates, naming src's. src
// is a read-only snapshot no test writes in, so what a caller writes lands
// in its own store and no caller sees another's, while the fixture's
// objects are never copied. The tests' git runs no gc (testgit, T-068), and
// git never deletes an alternate's objects.
func borrowTree(src, dst string) error {
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == "objects" {
				if fi, err := os.Stat(filepath.Join(filepath.Dir(p), "HEAD")); err == nil && fi.Mode().IsRegular() {
					if err := os.MkdirAll(filepath.Join(out, "info"), 0o755); err != nil {
						return err
					}
					if err := os.MkdirAll(filepath.Join(out, "pack"), 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(filepath.Join(out, "info", "alternates"), []byte(p+"\n"), 0o644); err != nil {
						return err
					}
					return fs.SkipDir
				}
			}
			return os.MkdirAll(out, 0o755)
		}
		if d.Type()&fs.ModeSymlink != 0 {
			l, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(l, out)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return testbin.WriteFile(out, b, 0o666|info.Mode().Perm()&0o111)
	})
	if err != nil {
		return err
	}
	return rewriteTree(src, dst)
}

// rewriteTree rewrites src's absolute path to dst's in every git config,
// .git file and gitdir record under dst.
func rewriteTree(src, dst string) error {
	pairs := [][2]string{{src, dst}}
	if rs, err := filepath.EvalSymlinks(src); err == nil && rs != src {
		rd, err := filepath.EvalSymlinks(dst)
		if err != nil {
			rd = dst
		}
		pairs = append([][2]string{{rs, rd}}, pairs...)
	}
	return filepath.WalkDir(dst, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch name := d.Name(); {
		case name == ".git", name == "gitdir", name == "config" && strings.Contains(p, ".git"):
		default:
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := rewrite(string(b), pairs, d.Name() == "config")
		if s == string(b) {
			return nil
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			return fmt.Errorf("rewrite %s: %w", p, err)
		}
		return nil
	})
}

// rewrite replaces each pair's old path with its new one. In a git config
// a rewritten line's value is written quoted, since the new path may hold
// a # or ; (a test's name does), which git reads as a comment.
func rewrite(s string, pairs [][2]string, config bool) string {
	lines := strings.SplitAfter(s, "\n")
	for i, l := range lines {
		n := l
		for _, pr := range pairs {
			n = strings.ReplaceAll(n, pr[0], pr[1])
		}
		if n == l {
			continue
		}
		if key, val, ok := strings.Cut(n, "="); config && ok {
			val = strings.TrimSpace(val)
			val = strings.TrimSuffix(strings.TrimPrefix(val, `"`), `"`)
			val = strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(val)
			n = key + `= "` + val + "\"\n"
		}
		lines[i] = n
	}
	return strings.Join(lines, "")
}
