package main_test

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

	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// The pins' faults the acceptance tests leave out: a check or a reason that
// names nothing, or names a criterion twice over, would be counted and never
// read.
func TestCheckerCriteria(t *testing.T) {
	t.Parallel()
	s := chkMakeSource(t)
	good := chkCases(t, s)[0]
	with := func(ac, reason string) map[string]string {
		return map[string]string{"AC-3": "r", "AC-5": "r", ac: reason}
	}
	for _, c := range []struct {
		name   string
		change func(*chkCase)
		want   string
	}{
		{"a criterion checked and dropped", func(c *chkCase) { c.dropped = with("AC-1", "r") }, "T-1: AC-1: has a check and a reason"},
		{"a reason for no criterion", func(c *chkCase) { c.dropped = with("AC-9", "r") }, "T-1: AC-9: is checked or dropped"},
		{"a check of a criterion only the merge has", func(c *chkCase) { c.check = chkFile("", chkGreet, chkBye, chkCount, chkHolds(6, "x", "greet", "x")) }, "T-1: AC-6: is checked or dropped"},
		{"a check file that does not parse", func(c *chkCase) { c.check += "\nfunc {" }, "T-1: checks: "},
		{"a patch onto neither tree", func(c *chkCase) { c.onto = "main" }, `T-1: other: onto is "main"`},
	} {
		c1 := good
		c.change(&c1)
		faults, err := chkCheck(chkWriteBench(t, t.TempDir(), s, c1), ".")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(faults, c.want) || strings.Contains(faults, "\n") {
			t.Errorf("%s: the faults read %q, want the one line %q", c.name, faults, c.want)
		}
	}
}

// A check that ended its process with no result showed nothing on the first
// parent: -try says so, and it is no fault (AC-2 names three).
func TestTrySaysACheckGaveNoResult(t *testing.T) {
	t.Parallel()
	s := chkMakeSource(t)
	c := chkCases(t, s)[0]
	c.check = chkFile("", chkGreet, chkBye, "func TestAC4(t *testing.T) {\n\tif out, _ := exec.Command(bin, \"count\", \"a\").Output(); !strings.Contains(string(out), \"1\") {\n\t\tos.Exit(1)\n\t}\n}\n")
	_, tool := accBuilds(t)
	dir := t.TempDir()
	cmd := exec.Command(tool, "-cases", chkWriteBench(t, filepath.Join(dir, "bench"), s, c), "-out", filepath.Join(dir, "out"), "-try")
	cmd.Dir = s.dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("-try: %v\n%s", err, out)
	}
	if want := "note: T-1 AC-4: gives no result on parent"; !strings.Contains(string(out), want) || strings.Count(string(out), "note:") != 1 {
		t.Errorf("-try printed no single %q:\n%s", want, out)
	}
}

// The ten real cases, where the acceptance tests of -try use fixtures. It is
// what notices, in make check, a pinned check that is no longer fair (D-274).
func TestTryRealCases(t *testing.T) {
	t.Parallel()
	root := accRoot(t)
	if accGit(t, root, "rev-parse", "--is-shallow-repository") == "true" {
		t.Skip("a shallow clone does not hold the cases' merges")
	}
	t.Run("T-148 AC-5: AC-2's command over the ten real cases, with no session and no spend, exits 0, and its counts of checked and dropped criteria are the ones the README of benchmarks states", func(t *testing.T) {
		fakes, claudeLog, _ := accFakes(t, "")
		// make test's limits do not reach the go test -try starts, which
		// would build and test as wide as the machine, four cases at once.
		env := append(accEnv(t, fakes), "GOMAXPROCS=2")
		_, tool := accBuilds(t)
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
					// A check that hangs is this case's failure, before it is
					// the package's timeout; what it started dies with it.
					ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
					defer cancel()
					cmd := exec.CommandContext(ctx, tool, "-cases", yml, "-out", filepath.Join(t.TempDir(), "out"), "-try", "-case", c.Item)
					cmd.Dir, cmd.Env = root, env
					cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
					cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
					cmd.WaitDelay = 5 * time.Second
					var stderr strings.Builder
					cmd.Stderr = &stderr
					out, err := cmd.Output()
					if err != nil {
						t.Errorf("-try -case %s: %v\n%s%s", c.Item, err, out, stderr.String())
					}
					var n, d, faults int64
					_, total, _ := strings.Cut(string(out), "\ntotal: ")
					if _, err := fmt.Sscanf(total, "%d checked, %d dropped, %d faults", &n, &d, &faults); err != nil {
						t.Fatalf("-try -case %s prints no totals: %v\n%s", c.Item, err, out)
					}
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
		if ran := accLines(claudeLog); len(ran) > 0 {
			t.Errorf("-try started a session: %q", ran)
		}
	})
}
