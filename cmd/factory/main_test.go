package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// bin is the factory binary these tests run, built once from this package.
var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "factory-bin")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "factory")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		panic("go build: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// clone makes a repository with a bare origin, an adapter on origin/main,
// and the given work items committed and pushed.
func clone(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	upstr, dir := filepath.Join(root, "origin.git"), filepath.Join(root, "work")
	sh(t, root, "git", "init", "-q", "--bare", "-b", "main", upstr)
	sh(t, root, "git", "clone", "-q", upstr, dir)
	sh(t, dir, "git", "config", "user.email", "t@example.com")
	sh(t, dir, "git", "config", "user.name", "t")
	files[".claude/factory.yml"] = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\n"
	for path, body := range files {
		write(t, dir, path, body)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "items")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

func sh(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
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

func item(id, status string) string {
	return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: feature\npriority: medium\nmilestone: M1\nacceptance:\n  - \"AC-1 something\"\n---\n\n# " + id + "\n"
}

// unclosed is an item whose frontmatter never ends.
const unclosed = "---\nid: BUG-1\ntitle: broken\nstatus: pending\nkind: bug\n\n# no closing fence\n"

// factory runs the built binary on dir and returns its stdout.
func factory(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--repo", dir, "--offline"}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("factory %v: %v\n%s", args, err, stderr.String())
	}
	return string(out)
}

type st struct {
	ID    string   `json:"id"`
	State string   `json:"state"`
	Next  string   `json:"next"`
	Notes []string `json:"notes"`
}

func states(t *testing.T, out string) map[string]st {
	t.Helper()
	var list []st
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		var one st
		if err1 := json.Unmarshal([]byte(out), &one); err1 != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		list = []st{one}
	}
	m := map[string]st{}
	for _, s := range list {
		m[s.ID] = s
	}
	return m
}

func TestBrokenItem(t *testing.T) {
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
