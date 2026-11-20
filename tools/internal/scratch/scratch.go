// Package scratch is where this repository's tools (make bench, make
// judge-eval) put the repositories their sessions run in: a directory outside
// the factory checkout, new or empty (D-030). It is not part of the engine.
package scratch

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Checkouts are the directories a session must not run under: the work
// tree that holds the benchmarks, and the main checkout of its clone (the
// parent of the common git directory), since a worktree may sit elsewhere.
func Checkouts(dir string) []string {
	var roots []string
	if b, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output(); err == nil {
		roots = append(roots, strings.TrimSpace(string(b)))
	}
	if b, err := exec.Command("git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir").Output(); err == nil {
		if c := strings.TrimSpace(string(b)); filepath.Base(c) == ".git" {
			roots = append(roots, filepath.Dir(c))
		}
	}
	for i, r := range roots {
		roots[i] = Resolve(r)
	}
	return roots
}

// OutDir checks and makes the output directory: refused inside a checkout,
// where Claude Code would load the factory's CLAUDE.md and a relative path
// reaches the holdout or the eval cases, and refused when it holds anything.
func OutDir(p string, roots []string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	real := Resolve(abs)
	for _, r := range roots {
		if rel, err := filepath.Rel(r, real); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("the output directory %s is inside the factory checkout %s: sessions there would read its CLAUDE.md and could reach the holdout or the eval cases", abs, r)
		}
	}
	if entries, err := os.ReadDir(abs); err == nil && len(entries) > 0 {
		return "", fmt.Errorf("the output directory %s is not empty", abs)
	}
	return abs, os.MkdirAll(abs, 0o755)
}

// Resolve follows symlinks in the longest part of p that exists, so
// /var/... and /private/var/... compare equal on macOS.
func Resolve(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	parent := filepath.Dir(p)
	if parent == p {
		return p
	}
	return filepath.Join(Resolve(parent), filepath.Base(p))
}
