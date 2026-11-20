package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func worktreeGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// The runner hands Worktree the checkout it runs in; from a linked worktree
// the item's worktree still goes beside the main one, where claim looks.
func TestWorktreePlacesFromTheMainWorktree(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	origin, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	worktreeGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	worktreeGit(t, root, "clone", "-q", origin, w)
	worktreeGit(t, w, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init")
	worktreeGit(t, w, "push", "-q", "origin", "main")
	linked := filepath.Join(root, "w-worktrees", "T-1")
	worktreeGit(t, w, "worktree", "add", "-q", "--detach", linked, "origin/main")

	a := &adapter.Adapter{Base: "refs/remotes/origin/main"}
	got, err := Worktree(linked, a, nil, "T-2", "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "w-worktrees", "T-2")
	if !samePath(got, want) {
		t.Errorf("Worktree from a linked worktree made %s, want %s", got, want)
	}
	if _, err := os.Stat(filepath.Join(linked+"-worktrees", "T-2")); err == nil {
		t.Errorf("Worktree nested under the linked worktree")
	}
	if ok, err := registered(w, got); err != nil || !ok {
		t.Errorf("%s is not registered: %v", got, err)
	}
}

// A commands.worktree that fails after locking its worktree still leaves
// no worktree to reuse: a locked one takes a double --force (T-058).
func TestWorktreeCommandFailureRemovesALockedWorktree(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	origin, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	worktreeGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	worktreeGit(t, root, "clone", "-q", origin, w)
	worktreeGit(t, w, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init")
	worktreeGit(t, w, "push", "-q", "origin", "main")
	worktreeGit(t, w, "fetch", "-q", "origin")

	a := &adapter.Adapter{Base: "refs/remotes/origin/main", Commands: map[string]string{"worktree": "git worktree lock . && exit 3"}}
	if _, err := Worktree(w, a, nil, "T-2", "feat/T-2-x"); err == nil {
		t.Fatal("Worktree succeeded with a failing commands.worktree")
	}
	wt := filepath.Join(root, "w-worktrees", "T-2")
	if _, err := os.Lstat(wt); err == nil {
		t.Errorf("%s is left behind", wt)
	}
	if ok, _ := registered(w, wt); ok {
		t.Errorf("%s is still registered", wt)
	}
	if hasRef(w, "refs/heads/feat/T-2-x") {
		t.Error("the branch Worktree made is left behind")
	}
}
