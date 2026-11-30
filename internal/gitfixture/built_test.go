package gitfixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// gitIn runs git in dir and returns its trimmed stdout.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestBuilt: a fixture with a bare origin, a clone and a linked worktree
// on a branch is built once for its key, and each copy is a repository of
// its own whose paths all lie inside it (T-086).
func TestBuilt(t *testing.T) {
	t.Parallel()
	var builds atomic.Int32
	key := "TestBuilt #1; a key with a comment character"
	build := func(tb testing.TB) string {
		t := tb.(*testing.T)
		builds.Add(1)
		root := t.TempDir()
		o, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
		gitIn(t, root, "init", "-q", "--bare", "-b", "main", o)
		gitIn(t, root, "clone", "-q", o, w)
		if err := os.WriteFile(filepath.Join(w, "a.txt"), []byte("a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, w, "add", "-A")
		gitIn(t, w, "commit", "-qm", "a")
		gitIn(t, w, "push", "-q", "origin", "main")
		gitIn(t, w, "worktree", "add", "-q", "-b", "feat/x", filepath.Join(root, "wt"))
		return root
	}
	one, two := Built(t, key, build), Built(t, key, build)
	if n := builds.Load(); n != 1 {
		t.Errorf("built %d times, want once", n)
	}
	if a, b := gitIn(t, filepath.Join(one, "w"), "rev-parse", "HEAD"), gitIn(t, filepath.Join(two, "w"), "rev-parse", "HEAD"); a != b {
		t.Errorf("copies' commits differ: %s and %s", a, b)
	}
	// A commit, push and worktree change in one copy is not in the other.
	w1 := filepath.Join(one, "wt")
	if err := os.WriteFile(filepath.Join(w1, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, w1, "add", "-A")
	gitIn(t, w1, "commit", "-qm", "b")
	gitIn(t, w1, "push", "-q", "origin", "feat/x")
	if out := gitIn(t, filepath.Join(two, "o.git"), "branch", "--list", "feat/x"); out != "" {
		t.Errorf("the push to the first copy's origin reached the second's: %q", out)
	}
	if out := gitIn(t, filepath.Join(two, "wt"), "log", "--oneline"); strings.Contains(out, " b") {
		t.Errorf("the second copy's worktree holds the first's commit:\n%s", out)
	}
	// The second copy's linked worktree is clean, on its branch, and every
	// path git lists lies inside the copy.
	wt2 := filepath.Join(two, "wt")
	if out := gitIn(t, wt2, "status", "--porcelain"); out != "" {
		t.Errorf("copied worktree not clean:\n%s", out)
	}
	if b := gitIn(t, wt2, "symbolic-ref", "--short", "HEAD"); b != "feat/x" {
		t.Errorf("copied worktree on %q, want feat/x", b)
	}
	real2, err := filepath.EvalSymlinks(two)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(gitIn(t, filepath.Join(two, "w"), "worktree", "list", "--porcelain"), "\n") {
		if p, ok := strings.CutPrefix(l, "worktree "); ok && !strings.HasPrefix(p, real2) && !strings.HasPrefix(p, two) {
			t.Errorf("worktree list names %s, outside the copy %s", p, two)
		}
	}
	if u := gitIn(t, filepath.Join(two, "w"), "remote", "get-url", "origin"); !strings.HasPrefix(u, two) && !strings.HasPrefix(u, real2) {
		t.Errorf("origin is %s, outside the copy", u)
	}
}
