package gitfixture

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// T-144's acceptance test for AC-3, written before the build from the item
// and its plan: a writer's ask, Built for a key or Copy of a branch's base,
// hands a repository whose object store holds none of the fixture's objects
// (it borrows them, by objects/info/alternates or as a worktree of the
// shared history), and what one caller writes is never seen by another
// caller of the same key writing at the same time.

func t144Git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git -C %s %v: %v\n%s", dir, args, err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

var t144Loose = regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{38,62}$`)

// t144Borrows checks that the repository at repo (a work tree or a bare
// repository) owns no object of the fixture's: its common git directory is
// outside under, a worktree of the shared history, or its objects directory
// holds no loose object and no pack and an alternates file names an objects
// directory outside under. It returns the borrowed objects directories.
func t144Borrows(t *testing.T, repo, under string) []string {
	t.Helper()
	common, err := t144Git(repo, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		t.Errorf("%v", err)
		return nil
	}
	ru, _ := filepath.EvalSymlinks(under)
	rc, _ := filepath.EvalSymlinks(common)
	if rel, err := filepath.Rel(ru, rc); err == nil && strings.HasPrefix(rel, "..") {
		return []string{filepath.Join(common, "objects")}
	}
	objects := filepath.Join(common, "objects")
	var own []string
	_ = filepath.WalkDir(objects, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(objects, p)
		rel = filepath.ToSlash(rel)
		if t144Loose.MatchString(rel) || strings.HasPrefix(rel, "pack/") && (strings.HasSuffix(rel, ".pack") || strings.HasSuffix(rel, ".idx")) {
			own = append(own, rel)
		}
		return nil
	})
	if len(own) > 0 {
		t.Errorf("%s holds %d object files of its own right after the ask (%v…): it copies the fixture's objects rather than borrow them", objects, len(own), own[0])
	}
	b, err := os.ReadFile(filepath.Join(objects, "info", "alternates"))
	if err != nil {
		t.Errorf("%s has no info/alternates naming the shared history's objects: %v", objects, err)
		return nil
	}
	var alts []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if !filepath.IsAbs(l) {
			l = filepath.Join(objects, l)
		}
		ra, _ := filepath.EvalSymlinks(l)
		if rel, err := filepath.Rel(ru, ra); err == nil && !strings.HasPrefix(rel, "..") {
			t.Errorf("%s's alternate %s is inside the caller's own directory", objects, l)
		}
		if fi, err := os.Stat(l); err != nil || !fi.IsDir() {
			t.Errorf("%s's alternate %s is no directory: %v", objects, l, err)
		}
		alts = append(alts, l)
	}
	if len(alts) == 0 {
		t.Errorf("%s's info/alternates names no directory", objects)
	}
	return alts
}

// t144Listing is every file under dirs with its size and time, to see that
// nobody changed the shared objects.
func t144Listing(dirs []string) []string {
	var l []string
	for _, d := range dirs {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			fi, err := e.Info()
			if err == nil {
				l = append(l, fmt.Sprintf("%s %d %s", p, fi.Size(), fi.ModTime().Format(time.RFC3339Nano)))
			}
			return nil
		})
	}
	sort.Strings(l)
	return l
}

// t144Writes is what one caller does to its own repository: a commit on a
// branch of its own, pushed to its origin, a worktree, and a ref. It
// returns the commit's sha.
func t144Writes(origin, clone, name, wt string) (string, error) {
	if err := os.WriteFile(filepath.Join(clone, name+".txt"), []byte(name+"\n"), 0o644); err != nil {
		return "", err
	}
	for _, args := range [][]string{
		{"switch", "-q", "-c", "own/" + name},
		{"add", name + ".txt"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", name},
		{"push", "-q", "origin", "own/" + name},
		{"worktree", "add", "-q", "--detach", wt},
		{"update-ref", "refs/claims/" + name, "HEAD"},
	} {
		if _, err := t144Git(clone, args...); err != nil {
			return "", err
		}
	}
	if _, err := t144Git(origin, "rev-parse", "--verify", "refs/heads/own/"+name); err != nil {
		return "", fmt.Errorf("the push of own/%s did not reach %s: %w", name, origin, err)
	}
	return t144Git(clone, "rev-parse", "HEAD")
}

type t144Caller struct {
	dir, origin, clone, name, sha string
}

func t144Exercise(t *testing.T, what string, ask func(t *testing.T, i int) t144Caller) {
	callers := []t144Caller{ask(t, 0), ask(t, 1)}
	var shared []string
	for _, c := range callers {
		for _, r := range []string{c.origin, c.clone} {
			shared = append(shared, t144Borrows(t, r, c.dir)...)
		}
		if _, err := t144Git(c.clone, "fsck", "--connectivity-only", "--no-progress"); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if _, err := t144Git(c.clone, "log", "--oneline", "-1", "origin/main"); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	before := t144Listing(shared)

	// Both write at once.
	var wg sync.WaitGroup
	errs := make([]error, len(callers))
	for i := range callers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := &callers[i]
			c.sha, errs[i] = t144Writes(c.origin, c.clone, c.name, filepath.Join(c.dir, "wt-"+c.name))
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("%s: caller %d writes: %v", what, i, err)
		}
	}

	// Neither sees the other's writes.
	for i, c := range callers {
		o := callers[1-i]
		refs, err := t144Git(c.clone, "for-each-ref", "--format=%(refname)")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(refs, o.name) {
			t.Errorf("%s: caller %s's clone lists caller %s's refs:\n%s", what, c.name, o.name, refs)
		}
		orefs, err := t144Git(c.origin, "for-each-ref", "--format=%(refname)")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(orefs, o.name) {
			t.Errorf("%s: caller %s's origin holds caller %s's pushed branch:\n%s", what, c.name, o.name, orefs)
		}
		wts, err := t144Git(c.clone, "worktree", "list", "--porcelain")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(wts, "wt-"+o.name) {
			t.Errorf("%s: caller %s's worktree list names caller %s's worktree:\n%s", what, c.name, o.name, wts)
		}
		for _, r := range []string{c.clone, c.origin} {
			if _, err := t144Git(r, "cat-file", "-e", o.sha+"^{commit}"); err == nil {
				t.Errorf("%s: %s reads caller %s's commit %s", what, r, o.name, o.sha)
			}
		}
	}

	// The shared objects are as they were.
	if after := t144Listing(shared); strings.Join(after, "\n") != strings.Join(before, "\n") {
		t.Errorf("%s: the shared history's object files changed under the writers:\nbefore %d files, after %d", what, len(before), len(after))
	}
}

func TestAcceptanceT144Borrow(t *testing.T) {
	t.Parallel()
	t.Run("T-144 AC-3: a writer's repository from Built or Copy borrows the fixture's objects, holding none of its own after the ask, and what one writer commits, pushes, claims or adds as a worktree is never seen by another asking the same key in parallel", func(t *testing.T) {
		t.Parallel()
		key := "t144-borrow-" + t.Name()
		build := func(t testing.TB) string {
			dir := t.TempDir()
			up, w := filepath.Join(dir, "origin.git"), filepath.Join(dir, "work")
			Init(t, up, "--bare", "-b", "main")
			Clone(t, up, w)
			for i := 0; i < 3; i++ {
				if err := os.WriteFile(filepath.Join(w, fmt.Sprintf("f%d.txt", i)), []byte(strings.Repeat("x", i+1)), 0o644); err != nil {
					t.Fatal(err)
				}
				for _, args := range [][]string{{"add", "-A"}, {"-c", "commit.gpgsign=false", "commit", "-qm", fmt.Sprintf("c%d", i)}} {
					if _, err := t144Git(w, args...); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := t144Git(w, "push", "-q", "origin", "main"); err != nil {
				t.Fatal(err)
			}
			if _, err := t144Git(w, "fetch", "-q", "origin"); err != nil {
				t.Fatal(err)
			}
			return dir
		}
		t144Exercise(t, "Built", func(t *testing.T, i int) t144Caller {
			d := Built(t, key, build)
			return t144Caller{dir: d, origin: filepath.Join(d, "origin.git"), clone: filepath.Join(d, "work"), name: fmt.Sprintf("b%d", i)}
		})
		t144Exercise(t, "Copy", func(t *testing.T, i int) t144Caller {
			d := t.TempDir()
			o, c := Copy(t, d, "main", "o.git", "w")
			return t144Caller{dir: d, origin: o, clone: c, name: fmt.Sprintf("c%d", i)}
		})
	})
}
