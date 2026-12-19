package factorytest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// ParityCommands are the commands Parity runs, in order, on one fixture:
// a read of every item, the next pick (T-1), a brief,
// the claim, a new item, the gate, and a brief of an id no item has.
var ParityCommands = [][]string{
	{"status", "--all"},
	{"next"},
	{"brief", "T-1"},
	{"claim", "T-1"},
	{"new", "item", "T-2", "Two"},
	{"gate", "T-1"},
	{"brief", "T-9"},
}

// parityRun is what one command printed and exited with.
type parityRun struct {
	stdout, stderr string
	code           int
}

// Parity is T-064 AC-1 for one test package: it runs ParityCommands
// in-process through ShipRun on a fixture, removes it, makes the same
// fixture again at the same path and runs them through the built binary,
// and fails on any difference in stdout, stderr or exit status. Bin and
// *pkgBin point at a wrapper that logs each call while it runs: Factory,
// ShipRun and ToolsRun(Bin, …) must leave the log empty, and the binary's
// run must write one line per command. It sets Bin, *pkgBin and the
// process's git dates, so the test that calls it is serial (T-059).
func Parity(t *testing.T, pkgBin *string) {
	real := Bin
	if real == "" {
		t.Fatal("factorytest.Bin is not built")
	}
	base := t.TempDir()
	log := filepath.Join(base, "calls.log")
	wrapper := filepath.Join(base, "factory")
	ToolsWrite(t, base, "factory", "#!/bin/sh\necho \"$*\" >> '"+log+"'\nexec '"+real+"' \"$@\"\n", 0o755)
	Bin = wrapper
	if pkgBin != nil {
		*pkgBin = wrapper
	}
	t.Cleanup(func() {
		Bin = real
		if pkgBin != nil {
			*pkgBin = real
		}
	})
	// Commits made at different seconds have different shas, and gate
	// prints one: every commit of both runs is made at the same instant.
	t.Setenv("GIT_AUTHOR_DATE", "2026-11-19T12:00:00Z")
	t.Setenv("GIT_COMMITTER_DATE", "2026-11-19T12:00:00Z")

	root := filepath.Join(base, "fixture")
	w := parityFixture(t, root)
	var inproc []parityRun
	for _, args := range ParityCommands {
		out, errs, code := ShipRun(t, w, nil, append([]string{"--offline"}, args...)...)
		inproc = append(inproc, parityRun{out, errs, code})
	}
	// The other in-process helpers start no binary either.
	Factory(t, w, "status", "--all")
	if _, _, err := ToolsRun(Bin, w, "--offline", "status"); err != nil {
		t.Fatalf("ToolsRun(Bin, status): %v", err)
	}
	if b, err := os.ReadFile(log); err == nil || !os.IsNotExist(err) {
		t.Fatalf("the in-process helpers ran the binary:\n%s", b)
	}

	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if w2 := parityFixture(t, root); w2 != w {
		t.Fatalf("the second fixture is at %s, not %s", w2, w)
	}
	for i, args := range ParityCommands {
		cmd := exec.Command(Bin, append([]string{"--offline"}, args...)...)
		cmd.Dir = w
		var out, errb lockedBuffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		code := 0
		if err := cmd.Run(); err != nil {
			ee, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("factory %v: %v", args, err)
			}
			code = ee.ExitCode()
		}
		got, want := parityRun{out.String(), errb.String(), code}, inproc[i]
		if got != want {
			t.Errorf("factory %v differs in-process and through the binary:\nin-process exit %d\nstdout:\n%s\nstderr:\n%s\nbinary exit %d\nstdout:\n%s\nstderr:\n%s",
				args, want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
		}
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"); len(lines) != len(ParityCommands) {
		t.Errorf("the binary's run logged %d calls, want %d:\n%s", len(lines), len(ParityCommands), b)
	}
	// A command that succeeds and one that fails both ran: the comparison
	// covers the error path's stderr and status, not only the happy one.
	var ok, failed bool
	for _, r := range inproc {
		ok = ok || r.code == 0
		failed = failed || (r.code == 1 && strings.HasPrefix(r.stderr, "factory: "))
	}
	if !ok || !failed {
		t.Errorf("the commands did not both succeed and fail: %+v", inproc)
	}
}

// parityFixture is a bare origin at root/o.git and its clone root/w, whose
// main holds an adapter with a passing gate and the ready chore T-1.
func parityFixture(t *testing.T, root string) string {
	t.Helper()
	origin, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	ToolsGit(t, w, "config", "user.email", "t@example.com")
	ToolsGit(t, w, "config", "user.name", "t")
	ToolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\njudges: []\ncommands:\n  gate: \"true\"\n  test: sh {paths}\n", 0o644)
	ToolsWrite(t, w, "docs/work-items/T-1.md", ClaimItem("T-1", "Ship it", "pending", "chore"), 0o644)
	ToolsGit(t, w, "add", "-A")
	ToolsGit(t, w, "commit", "-qm", "init")
	ToolsGit(t, w, "push", "-q", "origin", "main")
	return w
}
