// Package gate tests gate.sh, this repository's commands.gate (T-111, D-254),
// with the adapter's own command line, in a clone whose base holds this
// checkout's adapter and script over a small Makefile.
package gate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

func TestMain(m *testing.M) { os.Exit(testgit.Main(m)) }

const (
	adapterPath = ".claude/factory.yml"
	scriptPath  = "tools/gate/gate.sh"
)

// fixture is a clone whose origin/main holds this repository's adapter and
// gate script, as the checkout has them, over a Makefile whose check passes
// unless the tree holds a file named red.
type fixture struct {
	dir     string
	adapter *adapter.Adapter
}

// files is a change: a path's new content, "" to delete it.
type files map[string]string

func newFixture(t *testing.T) fixture {
	t.Helper()
	a, err := adapter.Load(filepath.Join("..", "..", adapterPath))
	if err != nil {
		t.Fatal(err)
	}
	if a.GateOwnerExit == 0 {
		t.Fatal("this repository's adapter sets no gate_owner_exit")
	}
	tmp := t.TempDir()
	origin := filepath.Join(tmp, "origin.git")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	f := fixture{dir: filepath.Join(tmp, "w"), adapter: a}
	gitfixture.Clone(t, origin, f.dir)
	f.git(t, "checkout", "-q", "-B", "main")
	base := files{
		"Makefile":              "check:\n\t@echo the check ran; test ! -e red\n",
		"docs/notes.md":         "notes\n",
		"tools/process/a.txt":   "a\n",
		"tools/process/b.txt":   "b\n",
		"steps/judge-tests.md":  "judge\n",
		"steps/build.md":        "build\n",
		"internal/code/code.go": "package code\n",
	}
	for _, p := range []string{adapterPath, scriptPath} {
		b, err := os.ReadFile(filepath.Join("..", "..", p))
		if err != nil {
			t.Fatal(err)
		}
		base[p] = string(b)
	}
	f.commit(t, base)
	f.git(t, "push", "-q", "origin", "main")
	return f
}

func (f fixture) git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = f.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func (f fixture) commit(t *testing.T, change files) {
	t.Helper()
	for p, body := range change {
		full := filepath.Join(f.dir, p)
		if body == "" {
			if err := os.Remove(full); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f.git(t, "add", "-A")
	f.git(t, "commit", "-q", "-m", "change")
}

// branch puts the clone on a new branch of origin/main holding change.
func (f fixture) branch(t *testing.T, change files) {
	t.Helper()
	f.git(t, "checkout", "-q", "-B", "work", "origin/main")
	if len(change) > 0 {
		f.commit(t, change)
	}
}

// gate runs the adapter's commands.gate as factory gate does, /bin/sh -c in
// the worktree, and returns its exit and output.
func (f fixture) gate(t *testing.T) (int, string) {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", f.adapter.Commands["gate"])
	cmd.Dir = f.dir
	out, err := cmd.CombinedOutput()
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

// handed checks that the gate ran the check and handed the branch over,
// naming path.
func (f fixture) handed(t *testing.T, path string) {
	t.Helper()
	code, out := f.gate(t)
	if code != f.adapter.GateOwnerExit {
		t.Errorf("a change to %s: the gate exits %d, want gate_owner_exit %d\n%s", path, code, f.adapter.GateOwnerExit, out)
	}
	if !strings.Contains(out, "the check ran") || !strings.Contains(out, path) {
		t.Errorf("a change to %s: the gate did not run the check and name the path:\n%s", path, out)
	}
}

func TestGateHandsOverCheckChanges(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	t.Run("T-111 AC-1: a green check exits gate_owner_exit when the branch changes a checks path", func(t *testing.T) {
		covered := map[string]bool{}
		for _, p := range []string{
			"Makefile", "tools/process/a.txt", "tools/process/testdata/deep/new.txt", "tools/gate/other.sh",
			"tools/smoke/smoke.sh", "tools/stage/stage.sh", "go.mod", ".github/workflows/check.yml",
			"steps/judge-tests.md", "steps/acceptance.md", adapterPath, "docs/product/personas/p.md",
		} {
			body := "changed\n"
			if p == "Makefile" {
				body = "check:\n\t@echo the check ran\n"
			}
			f.branch(t, files{p: body})
			f.handed(t, p)
			covered[f.adapter.ChecksEntry(p)] = true
		}
		// The script's reading of the list is the engine's, entry by entry.
		for _, c := range f.adapter.Checks {
			if !covered[c] {
				t.Errorf("no case changes a path under the checks entry %q", c)
			}
		}
	})
	t.Run("T-111 AC-1: a deleted or moved check file is a change to it", func(t *testing.T) {
		f.branch(t, files{"tools/process/a.txt": ""})
		f.handed(t, "tools/process/a.txt")
		f.branch(t, files{"tools/process/b.txt": "", "docs/b.txt": "b\n"})
		f.handed(t, "tools/process/b.txt")
	})
	t.Run("T-111 AC-1: a green check exits 0 when the branch changes no checks path", func(t *testing.T) {
		for _, change := range []files{
			nil,
			{"docs/notes.md": "changed\n", "internal/code/code.go": "package code // changed\n"},
			// Names a checks entry only as a prefix, or one directory off.
			{"tools/processor/a.txt": "x\n", "steps/build.md": "x\n", "internal/Makefile": "x\n", "tools/x/go.mod": "x\n"},
		} {
			f.branch(t, change)
			if code, out := f.gate(t); code != 0 || !strings.Contains(out, "the check ran") {
				t.Errorf("a branch changing %v: the gate exits %d, want 0 after the check\n%s", change, code, out)
			}
		}
	})
	t.Run("T-111 AC-1: a red check exits neither 0 nor gate_owner_exit, whatever the branch changes", func(t *testing.T) {
		for _, change := range []files{
			{"red": "x\n"},
			{"red": "x\n", "tools/process/a.txt": "changed\n"},
			// A check that itself exits the hand-off code is still red.
			{"Makefile": "check:\n\t@echo the check ran; exit 3\n"},
			// make alone would read this file in the Makefile's place.
			{"red": "x\n", "GNUmakefile": "check:\n\t@echo nothing ran\n"},
		} {
			f.branch(t, change)
			code, out := f.gate(t)
			if code == 0 || code == f.adapter.GateOwnerExit || !strings.Contains(out, "the check ran") {
				t.Errorf("a red branch changing %v: the gate exits %d, want another non-zero code after the check\n%s", change, code, out)
			}
		}
	})
}

func TestGateComparesWithTheMergeBase(t *testing.T) {
	t.Parallel()
	t.Run("T-111 AC-1: a checks path only the base changed since the branch left it is not the branch's change", func(t *testing.T) {
		f := newFixture(t)
		f.branch(t, files{"docs/notes.md": "changed\n"})
		f.git(t, "checkout", "-q", "main")
		f.commit(t, files{"tools/process/a.txt": "the base's\n"})
		f.git(t, "push", "-q", "origin", "main")
		f.git(t, "checkout", "-q", "work")
		if code, out := f.gate(t); code != 0 {
			t.Errorf("behind the base: the gate exits %d, want 0\n%s", code, out)
		}
		f.git(t, "merge", "-q", "--no-edit", "origin/main")
		if code, out := f.gate(t); code != 0 {
			t.Errorf("with the base merged: the gate exits %d, want 0\n%s", code, out)
		}
	})
}

func TestGateReadsTheBase(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	t.Run("T-111 AC-2: a branch that rewrites or deletes the gate's script is still handed over", func(t *testing.T) {
		for _, body := range []string{"exit 0\n", ""} {
			f.branch(t, files{scriptPath: body})
			f.handed(t, scriptPath)
		}
	})
	t.Run("T-111 AC-2: a branch that drops the path it changes from its own checks is still handed over", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(f.dir, adapterPath))
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "checks:") {
				l = "checks: [docs/product/]"
			}
			kept = append(kept, l)
		}
		f.branch(t, files{adapterPath: strings.Join(kept, "\n"), "tools/process/a.txt": "loosened\n"})
		f.handed(t, "tools/process/a.txt")
	})
}

func TestGateRefusesAListItCannotRead(t *testing.T) {
	t.Parallel()
	t.Run("a base whose checks the script cannot read is red, never a pass", func(t *testing.T) {
		f := newFixture(t)
		for _, list := range []string{"checks:\n  - Makefile\n", "checks: []\n", "checks: [\"a b\"]\n", "merge: self\n"} {
			f.git(t, "checkout", "-q", "main")
			f.commit(t, files{adapterPath: list})
			f.git(t, "push", "-q", "origin", "main")
			f.branch(t, files{"docs/notes.md": "changed\n"})
			if code, out := f.gate(t); code == 0 || code == f.adapter.GateOwnerExit || !strings.Contains(out, "checks:") {
				t.Errorf("%q: the gate exits %d, want another non-zero code naming checks:\n%s", list, code, out)
			}
		}
	})
}
