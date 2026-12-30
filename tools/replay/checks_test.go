package main_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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

// TestReplayCountsInREADME holds the counts benchmarks/README.md states to
// the pins, so a person who runs -try compares it with the truth (AC-5).
func TestReplayCountsInREADME(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(accRoot(t), "benchmarks")
	f, err := replaycase.Load(filepath.Join(dir, "replay", "cases.yml"))
	if err != nil {
		t.Fatal(err)
	}
	checked, dropped := 0, 0
	for _, c := range f.Cases {
		acs, err := c.Checked()
		if err != nil {
			t.Fatalf("%s: %v", c.Item, err)
		}
		checked, dropped = checked+len(acs), dropped+len(c.Dropped)
	}
	b, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%d criteria: %d checked and %d dropped", checked+dropped, checked, dropped)
	if !strings.Contains(string(b), want) {
		t.Errorf("benchmarks/README.md does not say %q", want)
	}
}
