package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func sh(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// binary builds the real factory binary once per test.
func binary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "factory")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func item(id string) string {
	return "---\nid: " + id + "\ntitle: an item\nstatus: pending\nkind: chore\npriority: high\nmilestone: M1\n---\n"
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
	write(t, filepath.Join(seed, "docs/work-items/BUG-1.md"), item("BUG-1"))
	write(t, filepath.Join(seed, "other/items/T-9.md"), item("T-9"))
	if adapterOnDef != "" {
		write(t, filepath.Join(seed, ".claude/factory.yml"), adapterOnDef)
	}
	sh(t, seed, "git", "add", "-A")
	sh(t, seed, "git", "commit", "-qm", "init")
	sh(t, seed, "git", "push", "-q", up, def)
	for b, text := range others {
		sh(t, seed, "git", "switch", "-q", "-c", b, def)
		write(t, filepath.Join(seed, ".claude/factory.yml"), text)
		sh(t, seed, "git", "add", "-A")
		sh(t, seed, "git", "commit", "-qm", b)
		sh(t, seed, "git", "push", "-q", up, b)
	}
	sh(t, root, "git", "clone", "-q", up, dir) // records origin/HEAD -> origin/<def>
	return dir
}

// ids runs factory status --all on dir and returns the item ids it lists.
func ids(t *testing.T, bin, dir string, flags ...string) string {
	t.Helper()
	out, err := status(bin, dir, flags...)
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

func status(bin, dir string, flags ...string) ([]byte, error) {
	args := append([]string{"--repo", dir, "--offline", "--json"}, flags...)
	cmd := exec.Command(bin, append(args, "status", "--all")...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

func TestTheAdapterIsReadFromItsBase(t *testing.T) {
	bin := binary(t)
	const onTrunk = "items_dir: docs/work-items\nbase: origin/trunk\n"
	// The checkout's change points at the other items; it has not merged.
	const inCheckout = "items_dir: other/items\nbase: origin/trunk\n"

	t.Run("BUG-001 AC-1: a repository whose adapter says base: origin/trunk has its adapter read from origin/trunk by factory status, not from the checkout", func(t *testing.T) {
		dir := remote(t, "trunk", onTrunk, nil)
		write(t, filepath.Join(dir, ".claude/factory.yml"), inCheckout)
		if got := ids(t, bin, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from the adapter on origin/trunk", got)
		}
	})
	t.Run("--config still wins over the base", func(t *testing.T) {
		dir := remote(t, "trunk", onTrunk, nil)
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		write(t, cfg, inCheckout)
		if got := ids(t, bin, dir, "--config", cfg); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from --config", got)
		}
	})
	t.Run("the checkout's adapter is used when the base has none", func(t *testing.T) {
		dir := remote(t, "trunk", "", nil)
		write(t, filepath.Join(dir, ".claude/factory.yml"), inCheckout)
		if got := ids(t, bin, dir); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from the checkout", got)
		}
	})
	t.Run("a checkout's adapter cannot choose the ref the adapter is read from", func(t *testing.T) {
		// origin's default branch is main; a pushed branch carries another
		// adapter, and the checkout's (unmerged) adapter points at it.
		evil := "items_dir: other/items\nbase: origin/evil\n"
		dir := remote(t, "main", "items_dir: docs/work-items\n", map[string]string{"evil": evil})
		write(t, filepath.Join(dir, ".claude/factory.yml"), evil)
		if got := ids(t, bin, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from the adapter on origin/main", got)
		}
	})
	t.Run("the default branch's adapter may name another base, read once", func(t *testing.T) {
		// trunk's own adapter names origin/main again; there is no second hop.
		dir := remote(t, "main", "base: origin/trunk\n", map[string]string{"trunk": "items_dir: other/items\nbase: origin/main\n"})
		if got := ids(t, bin, dir); got != "T-9" {
			t.Errorf("status listed %q, want T-9 from the adapter on origin/trunk", got)
		}
	})
	t.Run("a tag named origin/main does not change which adapter is read", func(t *testing.T) {
		dir := remote(t, "main", "items_dir: docs/work-items\n", nil)
		sh(t, dir, "git", "config", "user.email", "t@example.com")
		sh(t, dir, "git", "config", "user.name", "t")
		write(t, filepath.Join(dir, ".claude/factory.yml"), "items_dir: other/items\n")
		// The tag also carries a different item set.
		write(t, filepath.Join(dir, "docs/work-items/BUG-7.md"), item("BUG-7"))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "shadow")
		sh(t, dir, "git", "tag", "origin/main")
		sh(t, dir, "git", "reset", "-q", "--hard", "origin/main") // the checkout is not ahead of the remote
		sh(t, dir, "git", "branch", "origin/trunk")               // a local branch shadowing a base
		if got := ids(t, bin, dir); got != "BUG-1" {
			t.Errorf("status listed %q, want BUG-1 from refs/remotes/origin/main, not the tag", got)
		}
	})
	t.Run("a base that a tag or local branch shadows is refused", func(t *testing.T) {
		dir := remote(t, "main", "base: origin/trunk\n", map[string]string{"trunk": "items_dir: other/items\n"})
		sh(t, dir, "git", "tag", "origin/trunk", "HEAD")
		out, err := status(bin, dir)
		if err == nil || !strings.Contains(string(out), "is not a remote-tracking branch") {
			t.Errorf("status gave %v:\n%s", err, out)
		}
	})
	t.Run("a base git would read as an option is refused", func(t *testing.T) {
		for name, dir := range map[string]string{
			"in the checkout": remote(t, "main", "", nil),
			"on the base":     remote(t, "main", "base: --output=x\n", nil),
		} {
			write(t, filepath.Join(dir, ".claude/factory.yml"), "base: --output=x\n")
			out, err := status(bin, dir)
			if err == nil || !strings.Contains(string(out), `base "--output=x" is not a ref`) {
				t.Errorf("%s: status gave %v:\n%s", name, err, out)
			}
			if _, err := os.Stat(filepath.Join(dir, "x")); err == nil {
				t.Errorf("%s: git wrote the file the base named", name)
			}
		}
	})
}
