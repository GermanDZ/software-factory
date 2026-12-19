package tools

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// sweepRepo is a bare origin and a clone where T-1 is done on the base,
// its feat/T-1-x and docs/T-1-file merged with --no-ff, both on the origin
// and local, T-1's worktree on feat/T-1-x; and T-2 in progress on
// feat/T-2-y with its own worktree.
type sweepRepo struct {
	t               *testing.T
	root, origin    string
	clone, wt1, wt2 string
}

func sweepGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func sweepItem(id, status string) string {
	return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: feature\npriority: medium\ndepends_on: []\nacceptance:\n  - \"AC-1 something\"\n---\n\n# " + id + "\n"
}

func newSweepRepo(t *testing.T) *sweepRepo {
	t.Helper()
	root := t.TempDir()
	r := &sweepRepo{t: t, root: root, origin: filepath.Join(root, "o.git"), clone: filepath.Join(root, "w")}
	r.wt1 = filepath.Join(root, "w-worktrees", "T-1")
	r.wt2 = filepath.Join(root, "w-worktrees", "T-2")
	gitfixture.Init(t, r.origin, "--bare", "-b", "main")
	gitfixture.Clone(t, r.origin, r.clone)
	w := r.clone
	r.write("docs/work-items/T-1.md", sweepItem("T-1", "in-progress"))
	r.write("docs/work-items/T-2.md", sweepItem("T-2", "in-progress"))
	sweepGit(t, w, "add", "-A")
	sweepGit(t, w, "commit", "-q", "-m", "init")

	sweepGit(t, w, "switch", "-q", "-c", "feat/T-1-x")
	r.write("a.txt", "a\n")
	r.write("docs/work-items/T-1.md", sweepItem("T-1", "done"))
	sweepGit(t, w, "add", "-A")
	sweepGit(t, w, "commit", "-q", "-m", "feat(T-1): a")
	sweepGit(t, w, "switch", "-q", "main")
	sweepGit(t, w, "switch", "-q", "-c", "docs/T-1-file")
	r.write("b.txt", "b\n")
	sweepGit(t, w, "add", "-A")
	sweepGit(t, w, "commit", "-q", "-m", "docs(T-1): file")
	sweepGit(t, w, "switch", "-q", "main")
	sweepGit(t, w, "merge", "-q", "--no-ff", "-m", "merge T-1", "feat/T-1-x")
	sweepGit(t, w, "merge", "-q", "--no-ff", "-m", "merge T-1 filing", "docs/T-1-file")
	sweepGit(t, w, "switch", "-q", "-c", "feat/T-2-y")
	r.write("c.txt", "c\n")
	sweepGit(t, w, "add", "-A")
	sweepGit(t, w, "commit", "-q", "-m", "feat(T-2): c")
	sweepGit(t, w, "switch", "-q", "main")
	sweepGit(t, w, "push", "-q", "origin", "main", "feat/T-1-x", "docs/T-1-file", "feat/T-2-y")
	sweepGit(t, w, "fetch", "-q", "origin")
	sweepGit(t, w, "worktree", "add", "-q", r.wt1, "feat/T-1-x")
	sweepGit(t, w, "worktree", "add", "-q", r.wt2, "feat/T-2-y")
	return r
}

func (r *sweepRepo) write(rel, body string) {
	r.t.Helper()
	p := filepath.Join(r.clone, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// sweep runs factory sweep as the command does: tools.Run on a fresh
// engine, in dir (the clone unless given).
func (r *sweepRepo) sweep(dir string) (stdout, stderr string, err error) {
	r.t.Helper()
	if dir == "" {
		dir = r.clone
	}
	a := &adapter.Adapter{ItemsDir: "docs/work-items", Base: "origin/main", Order: []string{"priority", "id"}}
	e, err := state.New(dir, a, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	defer e.Close()
	var out, errb bytes.Buffer
	err = Run(New(a, "", nil), Env{Engine: e, Stdout: &out, Stderr: &errb}, "sweep", nil)
	return out.String(), errb.String(), err
}

func (r *sweepRepo) localRef(ref string) bool { return hasRef(r.clone, ref) }

func (r *sweepRepo) onOrigin(branch string) bool { return hasRef(r.origin, "refs/heads/"+branch) }

// t1Parts says which of T-1's five parts are left.
func (r *sweepRepo) t1Parts() map[string]bool {
	ok, _ := registered(r.clone, r.wt1)
	return map[string]bool{
		"worktree":             ok || isDir(r.wt1),
		"branch":               r.localRef("refs/heads/feat/T-1-x"),
		"origin branch":        r.onOrigin("feat/T-1-x"),
		"filing branch":        r.localRef("refs/heads/docs/T-1-file"),
		"origin filing branch": r.onOrigin("docs/T-1-file"),
	}
}

func (r *sweepRepo) t2Untouched() {
	r.t.Helper()
	if ok, _ := registered(r.clone, r.wt2); !ok {
		r.t.Error("T-2's worktree is gone")
	}
	if !r.localRef("refs/heads/feat/T-2-y") || !r.onOrigin("feat/T-2-y") {
		r.t.Error("T-2's branch is gone")
	}
}

func TestSweep(t *testing.T) {
	t.Parallel()

	t.Run("a sweep after a group item is done keeps the group's integration branch (T-140, D-207 §7)", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		sweepGit(t, r.clone, "branch", "integration/billing", "main")
		sweepGit(t, r.clone, "push", "-q", "origin", "integration/billing")
		sweepGit(t, r.clone, "fetch", "-q", "origin")
		if _, _, err := r.sweep(""); err != nil {
			t.Fatal(err)
		}
		if !r.onOrigin("integration/billing") || !r.localRef("refs/heads/integration/billing") {
			t.Error("the sweep removed the group's branch")
		}
		if r.onOrigin("feat/T-1-x") {
			t.Error("the item's own branch is left: the sweep did not run")
		}
	})

	t.Run("T-088 AC-1: a done item merged into the base loses its worktree and its four branches, on one swept line; another item is untouched", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		out, _, err := r.sweep("")
		if err != nil {
			t.Fatal(err)
		}
		if want := "swept T-1: worktree, branch, origin branch, filing branch, origin filing branch\n"; out != want {
			t.Errorf("stdout %q, want %q", out, want)
		}
		for part, left := range r.t1Parts() {
			if left {
				t.Errorf("T-1's %s is left", part)
			}
		}
		if isDir(r.wt1) {
			t.Error("T-1's worktree directory is left")
		}
		if strings.Contains(out, "T-2") {
			t.Errorf("a line names T-2: %q", out)
		}
		r.t2Untouched()
	})

	t.Run("T-088 AC-1: parts already gone are not named", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		sweepGit(t, r.clone, "branch", "-D", "docs/T-1-file")
		sweepGit(t, r.clone, "push", "-q", "origin", "--delete", "feat/T-1-x")
		out, _, err := r.sweep("")
		if err != nil {
			t.Fatal(err)
		}
		if want := "swept T-1: worktree, branch, origin filing branch\n"; out != want {
			t.Errorf("stdout %q, want %q", out, want)
		}
		for part, left := range r.t1Parts() {
			if left {
				t.Errorf("T-1's %s is left", part)
			}
		}
	})

	keptWhole := func(t *testing.T, r *sweepRepo, reason string) {
		t.Helper()
		out, _, err := r.sweep("")
		if err != nil {
			t.Fatalf("a kept item is an error: %v", err)
		}
		if !strings.HasPrefix(out, "kept T-1: "+reason) || strings.Count(out, "\n") != 1 {
			t.Errorf("stdout %q, want one line kept T-1: %s", out, reason)
		}
		if strings.Contains(out, "swept T-1") {
			t.Errorf("stdout %q sweeps T-1", out)
		}
		for part, left := range r.t1Parts() {
			if !left {
				t.Errorf("T-1's %s is gone though T-1 was kept", part)
			}
		}
		r.t2Untouched()
	}

	t.Run("T-088 AC-2: an uncommitted change in the worktree keeps the item whole", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		if err := os.WriteFile(filepath.Join(r.wt1, "scratch.txt"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		keptWhole(t, r, "uncommitted changes")
	})

	t.Run("T-088 AC-2: a local filing branch the base lacks a commit of keeps the item whole", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		sweepGit(t, r.clone, "switch", "-q", "docs/T-1-file")
		r.write("d.txt", "d\n")
		sweepGit(t, r.clone, "add", "-A")
		sweepGit(t, r.clone, "commit", "-q", "-m", "more")
		sweepGit(t, r.clone, "switch", "-q", "main")
		keptWhole(t, r, "branch not merged")
	})

	t.Run("T-088 AC-2: an origin branch the base lacks a commit of keeps the item whole", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		other := filepath.Join(r.root, "other")
		gitfixture.Clone(t, r.origin, other, "-b", "feat/T-1-x")
		if err := os.WriteFile(filepath.Join(other, "e.txt"), []byte("e\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sweepGit(t, other, "add", "-A")
		sweepGit(t, other, "commit", "-q", "-m", "late")
		sweepGit(t, other, "push", "-q", "origin", "feat/T-1-x")
		keptWhole(t, r, "branch not merged")
	})

	t.Run("T-088 AC-2: the checkout factory runs in keeps the item whole", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		out, _, err := r.sweep(r.wt1)
		if err != nil || !strings.HasPrefix(out, "kept T-1: factory runs in it") {
			t.Errorf("from T-1's worktree: %q, %v", out, err)
		}
		if !isDir(r.wt1) {
			t.Error("the worktree factory runs in is gone")
		}
	})

	t.Run("T-088 AC-2: a second sweep after a clean one prints nothing", func(t *testing.T) {
		t.Parallel()
		r := newSweepRepo(t)
		if _, _, err := r.sweep(""); err != nil {
			t.Fatal(err)
		}
		out, _, err := r.sweep("")
		if err != nil || out != "" {
			t.Errorf("second sweep: %q, %v", out, err)
		}
	})
}

// The origin's deletion is leased on the sha the check read, so a commit
// pushed between the check and the push is never deleted.
func TestSweepDeleteArgs(t *testing.T) {
	t.Parallel()
	got := strings.Join(deleteRemoteArgs("origin", "feat/T-1-x", "abc123"), " ")
	want := "push --quiet --no-verify --force-with-lease=refs/heads/feat/T-1-x:abc123 origin :refs/heads/feat/T-1-x"
	if got != want {
		t.Errorf("args %q, want %q", got, want)
	}
}
