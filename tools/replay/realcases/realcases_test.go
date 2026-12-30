// Package realcases holds one test: make bench B=replay's tool, with -try,
// over the ten real cases of benchmarks/replay (T-148, D-274). It is a
// package of its own because it takes about as long as the rest of
// tools/replay's tests, and go test's time limit is a package's.
package realcases

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

func TestMain(m *testing.M) { os.Exit(testgit.Main(m)) }

// It is what notices, in make check, a pinned check that is no longer fair;
// the acceptance tests of -try use fixtures.
func TestTryRealCases(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", root, "rev-parse", "--is-shallow-repository").Output(); err != nil {
		t.Fatal(err)
	} else if strings.TrimSpace(string(out)) == "true" {
		t.Skip("a shallow clone does not hold the cases' merges")
	}
	t.Run("T-148 AC-5: AC-2's command over the ten real cases, with no session and no spend, exits 0, and its counts of checked and dropped criteria are the ones the README of benchmarks states", func(t *testing.T) {
		dir := t.TempDir()
		tool, sessions := filepath.Join(dir, "replay"), filepath.Join(dir, "sessions.log")
		build := exec.Command("go", "build", "-o", tool, "./tools/replay")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("the replay tool does not build: %v\n%s", err, out)
		}
		fakes := filepath.Join(dir, "fakes")
		if err := os.Mkdir(fakes, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := testbin.WriteFile(filepath.Join(fakes, "claude"), []byte("#!/bin/sh\necho \"$*\" >> '"+sessions+"'\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		// make test's limits do not reach the go test -try starts, which
		// would build and test as wide as the machine, four cases at once.
		env := append(os.Environ(), "PATH="+fakes+string(os.PathListSeparator)+os.Getenv("PATH"), "GOMAXPROCS=2")

		yml := filepath.Join(root, "benchmarks", "replay", "cases.yml")
		f, err := replaycase.Load(yml)
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Cases) != 10 {
			t.Errorf("%d cases pinned, want ten", len(f.Cases))
		}
		var checked, dropped atomic.Int64
		// A group, so that the counts are read once every case has run.
		t.Run("cases", func(t *testing.T) {
			for _, c := range f.Cases {
				t.Run(c.Item, func(t *testing.T) {
					t.Parallel()
					n, d := try(t, root, env, tool, yml, c.Item)
					checked.Add(n)
					dropped.Add(d)
				})
			}
		})
		b, err := os.ReadFile(filepath.Join(root, "benchmarks", "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		n, d := checked.Load(), dropped.Load()
		want := fmt.Sprintf("%d criteria: %d checked and %d dropped", n+d, n, d)
		if !strings.Contains(string(b), want) {
			t.Errorf("-try counted %q, which benchmarks/README.md does not say", want)
		}
		if b, err := os.ReadFile(sessions); err == nil {
			t.Errorf("-try started a session:\n%s", b)
		}
	})
}

// try runs -try on one case and returns the totals it prints. A check that
// hangs is this case's failure, before it is the package's timeout; what the
// tool started dies with it.
func try(t *testing.T, root string, env []string, tool, yml, item string) (checked, dropped int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "-cases", yml, "-out", filepath.Join(t.TempDir(), "out"), "-try", "-case", item)
	cmd.Dir, cmd.Env = root, env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Errorf("-try -case %s: %v\n%s%s", item, err, out, stderr.String())
	}
	var faults int64
	_, total, _ := strings.Cut(string(out), "\ntotal: ")
	if _, err := fmt.Sscanf(total, "%d checked, %d dropped, %d faults", &checked, &dropped, &faults); err != nil {
		t.Fatalf("-try -case %s prints no totals: %v\n%s", item, err, out)
	}
	return checked, dropped
}
