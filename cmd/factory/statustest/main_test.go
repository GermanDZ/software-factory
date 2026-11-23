package statustest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// clone makes a repository with a bare origin, an adapter on origin/main,
// and the given work items committed and pushed.
func clone(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	_, dir := gitfixture.Copy(t, root, "main", "origin.git", "work")
	files[".claude/factory.yml"] = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\n"
	for path, body := range files {
		write(t, dir, path, body)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "items")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

func write(t *testing.T, dir, path, body string) {
	t.Helper()
	p := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// unclosed is an item whose frontmatter never ends.
const unclosed = "---\nid: BUG-1\ntitle: broken\nstatus: pending\nkind: bug\n\n# no closing fence\n"

func TestBrokenItem(t *testing.T) {
	t.Parallel()
	dir := clone(t, map[string]string{
		"docs/work-items/BUG-1.md": unclosed,
		"docs/work-items/T-1.md":   item("T-1", "pending"),
		"docs/work-items/T-2.md":   item("T-2", "done"),
		"docs/work-items/T-3.md":   item("T-3", "pending"),
	})

	t.Run("BUG-002 AC-1: factory status lists every other item and the unparsable one as unready with its parse error", func(t *testing.T) {
		all := states(t, factory(t, dir, "--json", "status", "--all"))
		for id, want := range map[string]string{"T-1": "ready", "T-2": "done", "T-3": "ready", "BUG-1": "unready"} {
			if got := all[id].State; got != want {
				t.Errorf("%s: state %q, want %q (all: %+v)", id, got, want, all)
			}
		}
		notes := strings.Join(all["BUG-1"].Notes, "; ")
		if !strings.Contains(notes, "docs/work-items/BUG-1.md") || !strings.Contains(notes, "frontmatter not closed") {
			t.Errorf("the note does not name the file and the parse error: %q", notes)
		}
		// Without --all, status still shows it: the fix is someone's to make.
		if _, ok := states(t, factory(t, dir, "--json", "status"))["BUG-1"]; !ok {
			t.Errorf("status without --all hides the item that does not parse")
		}
		if got := states(t, factory(t, dir, "--json", "state", "BUG-1"))["BUG-1"]; got.State != "unready" || got.Next != "owner" {
			t.Errorf("state BUG-1: %+v", got)
		}
		// The table names the error too.
		if table := factory(t, dir, "status", "--all"); !strings.Contains(table, "frontmatter not closed") {
			t.Errorf("table:\n%s", table)
		}
	})

	t.Run("BUG-002 AC-2: factory next skips an item that does not parse and returns the next ready one", func(t *testing.T) {
		// BUG-1 would sort first by id; it does not parse, so T-1 is next.
		if got := strings.TrimSpace(factory(t, dir, "next")); got != "T-1" {
			t.Errorf("next = %q, want T-1", got)
		}
	})

	t.Run("an item a branch breaks is unready on that branch; the others are untouched", func(t *testing.T) {
		sh(t, dir, "git", "switch", "-q", "-c", "feat/T-3-thing")
		write(t, dir, "docs/work-items/T-3.md", strings.Replace(item("T-3", "in-progress"), "\n---\n\n#", "\n\n#", 1))
		sh(t, dir, "git", "commit", "-qam", "claim, badly")
		sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-3-thing")
		all := states(t, factory(t, dir, "--json", "status", "--all"))
		if got := all["T-3"]; got.State != "unready" || !strings.Contains(strings.Join(got.Notes, "; "), "feat/T-3-thing") {
			t.Errorf("T-3 broken on its branch: %+v", got)
		}
		if got := all["T-1"].State; got != "ready" {
			t.Errorf("T-1: %s", got)
		}

		// The branch fixes it: the item is read again.
		write(t, dir, "docs/work-items/T-3.md", item("T-3", "in-progress"))
		sh(t, dir, "git", "commit", "-qam", "fix the item")
		sh(t, dir, "git", "push", "-q")
		if got := states(t, factory(t, dir, "--json", "state", "T-3"))["T-3"]; got.State != "claimed" {
			t.Errorf("T-3 fixed on its branch: %+v", got)
		}
		sh(t, dir, "git", "switch", "-q", "main")
	})
}

// remote is a clone of a remote whose default branch is def, holding two
// item directories: docs/work-items (BUG-1) and other/items (T-9). The
// adapter is committed to def only when adapterOnDef is not empty; each of
// others is a further branch, off def, whose adapter is the value given.
func remote(t *testing.T, def, adapterOnDef string, others map[string]string) string {
	t.Helper()
	root := t.TempDir()
	up, seed, dir := filepath.Join(root, "o.git"), filepath.Join(root, "seed"), filepath.Join(root, "repo")
	sh(t, root, "git", "init", "-q", "--bare", "-b", def, up)
	sh(t, root, "git", "init", "-q", "-b", def, seed)
	sh(t, seed, "git", "config", "user.email", "t@example.com")
	sh(t, seed, "git", "config", "user.name", "t")
	write(t, seed, "docs/work-items/BUG-1.md", item("BUG-1", "pending"))
	write(t, seed, "other/items/T-9.md", item("T-9", "pending"))
	if adapterOnDef != "" {
		write(t, seed, ".claude/factory.yml", adapterOnDef)
	}
	sh(t, seed, "git", "add", "-A")
	sh(t, seed, "git", "commit", "-qm", "init")
	sh(t, seed, "git", "push", "-q", up, def)
	for b, text := range others {
		sh(t, seed, "git", "switch", "-q", "-c", b, def)
		write(t, seed, ".claude/factory.yml", text)
		sh(t, seed, "git", "add", "-A")
		sh(t, seed, "git", "commit", "-qm", b)
		sh(t, seed, "git", "push", "-q", up, b)
	}
	sh(t, root, "git", "clone", "-q", up, dir) // records origin/HEAD -> origin/<def>
	return dir
}

// ids runs factory status --all on dir and returns the item ids it lists.
func ids(t *testing.T, dir string, flags ...string) string {
	t.Helper()
	out, err := status(dir, flags...)
	if err != nil {
		t.Fatalf("factory status: %v\n%s", err, out)
	}
	var list []struct{ ID string }
	if err := json.Unmarshal(out, &list); err != nil {
		var one struct{ ID string }
		if err := json.Unmarshal(out, &one); err != nil {
			t.Fatalf("factory status printed %q: %v", out, err)
		}
		list = append(list, one)
	}
	var got []string
	for _, s := range list {
		got = append(got, s.ID)
	}
	sort.Strings(got)
	return strings.Join(got, " ")
}

func status(dir string, flags ...string) ([]byte, error) {
	args := append([]string{"--repo", dir, "--offline", "--json"}, flags...)
	cmd := exec.Command(bin, append(args, "status", "--all")...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

func TestTheAdapterIsReadFromItsBase(t *testing.T) {
	t.Parallel()
	const onTrunk = "items_dir: docs/work-items\nbase: origin/trunk\n"
	// The checkout's change points at the other items; it has not merged.
	const inCheckout = "items_dir: other/items\nbase: origin/trunk\n"

	t.Run("BUG-001 AC-1: a repository whose adapter says base: origin/trunk has its adapter read from origin/trunk by factory status, not from the checkout", func(t *testing.T) {
		dir := remote(t, "trunk", onTrunk, nil)
		write(t, dir, ".claude/factory.yml", inCheckout)
		if got := ids(t, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from the adapter on origin/trunk", got)
		}
	})
	t.Run("--config still wins over the base", func(t *testing.T) {
		dir := remote(t, "trunk", onTrunk, nil)
		tmp := t.TempDir()
		cfg := filepath.Join(tmp, "factory.yml")
		write(t, tmp, "factory.yml", inCheckout)
		if got := ids(t, dir, "--config", cfg); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from --config", got)
		}
	})
	t.Run("the checkout's adapter is used when the base has none", func(t *testing.T) {
		dir := remote(t, "trunk", "", nil)
		write(t, dir, ".claude/factory.yml", inCheckout)
		if got := ids(t, dir); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from the checkout", got)
		}
	})
	t.Run("a checkout's adapter cannot choose the ref the adapter is read from", func(t *testing.T) {
		// origin's default branch is main; a pushed branch carries another
		// adapter, and the checkout's (unmerged) adapter points at it.
		evil := "items_dir: other/items\nbase: origin/evil\n"
		dir := remote(t, "main", "items_dir: docs/work-items\n", map[string]string{"evil": evil})
		write(t, dir, ".claude/factory.yml", evil)
		if got := ids(t, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from the adapter on origin/main", got)
		}
	})
	t.Run("the default branch's adapter may name another base, read once", func(t *testing.T) {
		// trunk's own adapter names origin/main again; there is no second hop.
		dir := remote(t, "main", "base: origin/trunk\n", map[string]string{"trunk": "items_dir: other/items\nbase: origin/main\n"})
		if got := ids(t, dir); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from the adapter on origin/trunk", got)
		}
	})
	t.Run("a tag named origin/main does not change which adapter is read", func(t *testing.T) {
		dir := remote(t, "main", "items_dir: docs/work-items\n", nil)
		sh(t, dir, "git", "config", "user.email", "t@example.com")
		sh(t, dir, "git", "config", "user.name", "t")
		write(t, dir, ".claude/factory.yml", "items_dir: other/items\n")
		// The tag also carries a different item set.
		write(t, dir, "docs/work-items/BUG-7.md", item("BUG-7", "pending"))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "shadow")
		sh(t, dir, "git", "tag", "origin/main")
		sh(t, dir, "git", "reset", "-q", "--hard", "origin/main") // the checkout is not ahead of the remote
		sh(t, dir, "git", "branch", "origin/trunk")               // a local branch shadowing a base
		if got := ids(t, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from refs/remotes/origin/main, not the tag", got)
		}
	})
	t.Run("a base that a tag or local branch shadows is refused", func(t *testing.T) {
		dir := remote(t, "main", "base: origin/trunk\n", map[string]string{"trunk": "items_dir: other/items\n"})
		sh(t, dir, "git", "tag", "origin/trunk", "HEAD")
		out, err := status(dir)
		if err == nil || !strings.Contains(string(out), "is not a remote-tracking branch") {
			t.Errorf("status gave %v:\n%s", err, out)
		}
	})
	t.Run("a base git would read as an option is refused", func(t *testing.T) {
		for name, dir := range map[string]string{
			"in the checkout": remote(t, "main", "", nil),
			"on the base":     remote(t, "main", "base: --output=x\n", nil),
		} {
			write(t, dir, ".claude/factory.yml", "base: --output=x\n")
			out, err := status(dir)
			if err == nil || !strings.Contains(string(out), `base "--output=x" is not a ref`) {
				t.Errorf("%s: status gave %v:\n%s", name, err, out)
			}
			if _, err := os.Stat(filepath.Join(dir, "x")); err == nil {
				t.Errorf("%s: git wrote the file the base named", name)
			}
		}
	})
}

// withFinding is item(id, status) with a finding: line in its frontmatter.
func withFinding(id, status, finding string) string {
	return strings.Replace(item(id, status), "milestone: M1\n", "milestone: M1\nfinding: "+finding+"\n", 1)
}

func TestFindingField(t *testing.T) {
	t.Parallel()
	dir := clone(t, map[string]string{
		"docs/work-items/T-1.md": withFinding("T-1", "pending", "soon"),
		"docs/work-items/T-2.md": item("T-2", "pending"),
		"docs/work-items/T-3.md": withFinding("T-3", "pending", "2026-12-01/F-3"),
		"docs/work-items/T-4.md": item("T-4", "done"),
	})

	t.Run("T-081 AC-2: an item whose finding is not of the form <date>/F-n reads unready, its note naming the field and the form, and status lists every other item", func(t *testing.T) {
		got := states(t, factory(t, dir, "--json", "state", "T-1"))["T-1"]
		notes := strings.Join(got.Notes, "; ")
		if got.State != "unready" || !strings.Contains(notes, "finding") || !strings.Contains(notes, "<date>/F-n") || !strings.Contains(notes, `"soon"`) {
			t.Errorf("state T-1: %+v", got)
		}
		if text := factory(t, dir, "state", "T-1"); !strings.Contains(text, "unready") || !strings.Contains(text, "<date>/F-n") {
			t.Errorf("state T-1 as text:\n%s", text)
		}
		all := states(t, factory(t, dir, "--json", "status", "--all"))
		for id, want := range map[string]string{"T-1": "unready", "T-2": "ready", "T-3": "ready", "T-4": "done"} {
			if got := all[id].State; got != want {
				t.Errorf("%s: state %q, want %q (all: %+v)", id, got, want, all)
			}
		}
		if a, b := strings.Join(all["T-3"].Notes, "; "), strings.Join(all["T-2"].Notes, "; "); a != b {
			t.Errorf("a well-formed finding changes the notes: %q, without one %q", a, b)
		}

		// A branch that writes a bad finding into its own copy reads unready
		// there; the others are untouched.
		sh(t, dir, "git", "switch", "-q", "-c", "feat/T-3-thing")
		write(t, dir, "docs/work-items/T-3.md", withFinding("T-3", "in-progress", "2026-12-01/F3"))
		sh(t, dir, "git", "commit", "-qam", "claim, badly")
		sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-3-thing")
		sh(t, dir, "git", "switch", "-q", "main")
		all = states(t, factory(t, dir, "--json", "status", "--all"))
		if got := all["T-3"]; got.State != "unready" || !strings.Contains(strings.Join(got.Notes, "; "), "<date>/F-n") {
			t.Errorf("T-3 with a bad finding on its branch: %+v", got)
		}
		if got := all["T-2"].State; got != "ready" {
			t.Errorf("T-2: %s", got)
		}
	})
}
