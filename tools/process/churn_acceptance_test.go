package process

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// T-143's acceptance test for AC-1, written before the build from the item
// and its plan: make test-churn runs make test's packages and flags in a
// fresh TMPDIR, through tools/churn, which reads go test -json, takes each
// package's "churn: <n> files" line (the plan's), prints each package's
// count and the total, and fails naming both when the total is above the
// bound written in the tool, a tenth of the baseline measured on origin/main
// and dated beside it, or the higher figure a decision records.

// t143Event is one go test -json event.
type t143Event struct {
	Action  string
	Package string
	Output  string  `json:",omitempty"`
	Elapsed float64 `json:",omitempty"`
}

// t143Stream is what make test-churn's pipe hands the tool: go test -json
// for each package, a package's count as the counter prints it after its
// tests, and the line the Makefile echoes with go test's exit.
func t143Stream(t *testing.T, counts map[string]int, order []string) []byte {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, p := range order {
		evs := []t143Event{{Action: "start", Package: p}, {Action: "output", Package: p, Output: "PASS\n"}}
		if n, ok := counts[p]; ok {
			evs = append(evs, t143Event{Action: "output", Package: p, Output: fmt.Sprintf("churn: %d files\n", n)})
		}
		evs = append(evs, t143Event{Action: "output", Package: p, Output: "ok  \t" + p + "\t0.100s\n"}, t143Event{Action: "pass", Package: p, Elapsed: 0.1})
		for _, e := range evs {
			if err := enc.Encode(e); err != nil {
				t.Fatal(err)
			}
		}
	}
	b.WriteString("go-test-exit 0\n")
	return b.Bytes()
}

// t143Digits is every number in s, written with or without separators.
func t143Digits(s string) []int64 {
	var ns []int64
	for _, m := range regexp.MustCompile(`\d[\d_,]*\d|\d`).FindAllString(s, -1) {
		n, err := strconv.ParseInt(strings.NewReplacer("_", "", ",", "").Replace(m), 10, 64)
		if err == nil {
			ns = append(ns, n)
		}
	}
	return ns
}

func t143Has(out string, n int64) bool {
	for _, m := range t143Digits(out) {
		if m == n {
			return true
		}
	}
	return false
}

func TestAcceptanceT143Churn(t *testing.T) {
	t.Parallel()
	t.Run("T-143 AC-1: make test-churn runs make test's packages and flags with a fresh TMPDIR, prints the files the suite created per package and in total, and exits non-zero naming the total and the bound when the total is above the bound written in the tool: a tenth of the baseline measured on origin/main, dated beside it, or a higher figure a decision records", func(t *testing.T) {
		t.Parallel()

		// The target: make test's go test, with -json, once, in a fresh
		// TMPDIR, into tools/churn; at the defaults and under overrides.
		var line string
		for _, env := range [][]string{nil, {"TEST_P=6", "TEST_PARALLEL=5"}} {
			test := makeDryEnv(t, env, "test")
			if !gotestLine.MatchString(test) {
				t.Fatalf("make -s -n test = %q", test)
			}
			prefix := strings.TrimSuffix(test, " ./...")
			churn := makeDryEnv(t, env, "test-churn")
			if !strings.Contains(churn, prefix+" -json ./...") {
				t.Errorf("make -s -n test-churn (env %v) = %q, want it to run %q, make test's packages and flags", env, churn, prefix+" -json ./...")
			}
			if n := strings.Count(churn, " test "); n != 1 {
				t.Errorf("make -s -n test-churn runs go test %d times, want once: %q", n, churn)
			}
			if !strings.Contains(churn, "TMPDIR=") || !strings.Contains(churn, "mktemp") {
				t.Errorf("make -s -n test-churn = %q, want go test run with TMPDIR a fresh directory (mktemp)", churn)
			}
			if !strings.Contains(churn, "./tools/churn") {
				t.Errorf("make -s -n test-churn = %q, want go test's stream piped into ./tools/churn", churn)
			}
			line = churn
		}
		// make check does not run it (the plan's decision C, as D-152 for
		// test-times).
		if check := makeDryEnv(t, nil, "check"); strings.Contains(check, "tools/churn") {
			t.Errorf("make -s -n check runs tools/churn: %q", check)
		}

		// The tool, built, run with the arguments the target gives it.
		bin := filepath.Join(t.TempDir(), "churn")
		build := exec.Command("go", "build", "-o", bin, "./tools/churn")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build ./tools/churn: %v\n%s", err, out)
		}
		_, after, ok := strings.Cut(line, "./tools/churn")
		if !ok {
			t.Fatalf("make -s -n test-churn names no ./tools/churn: %q", line)
		}
		if i := strings.IndexAny(after, ";&|\n"); i >= 0 {
			after = after[:i]
		}
		run := func(stream []byte) (string, bool) {
			t.Helper()
			cmd := exec.Command("sh", "-c", "exec \"$0\""+after, bin)
			cmd.Dir = root
			cmd.Stdin = bytes.NewReader(stream)
			out, err := cmd.CombinedOutput()
			if err != nil {
				if _, exit := err.(*exec.ExitError); !exit {
					t.Fatalf("run %s%s: %v", bin, after, err)
				}
			}
			return string(out), err == nil
		}
		one := func(n int64) bool {
			_, pass := run(t143Stream(t, map[string]int{"example.com/m/a": int(n)}, []string{"example.com/m/a"}))
			return pass
		}

		// The bound, read off the tool: the largest total it passes.
		if !one(0) {
			out, _ := run(t143Stream(t, map[string]int{"example.com/m/a": 0}, []string{"example.com/m/a"}))
			t.Fatalf("tools/churn fails a suite that created no file:\n%s", out)
		}
		const top = int64(1) << 40
		if one(top) {
			t.Fatalf("tools/churn passes a total of %d files: it holds no bound", top)
		}
		lo, hi := int64(0), top // one(lo) passes, one(hi) fails
		for hi-lo > 1 {
			mid := lo + (hi-lo)/2
			if one(mid) {
				lo = mid
			} else {
				hi = mid
			}
		}
		bound := lo
		if bound < 1 {
			t.Fatalf("tools/churn's bound is %d files", bound)
		}

		// At the bound: exit 0, each package's count and the total printed;
		// a package that printed no count is no failure.
		pa := bound / 3
		pb := bound - pa
		pkgs := []string{"example.com/m/alpha", "example.com/m/beta", "example.com/m/quiet"}
		out, pass := run(t143Stream(t, map[string]int{pkgs[0]: int(pa), pkgs[1]: int(pb)}, pkgs))
		if !pass {
			t.Errorf("tools/churn fails a total of %d, its bound:\n%s", bound, out)
		}
		for _, l := range []struct {
			pkg string
			n   int64
		}{{pkgs[0], pa}, {pkgs[1], pb}} {
			found := false
			for _, ln := range strings.Split(out, "\n") {
				if strings.Contains(ln, l.pkg) && t143Has(ln, l.n) {
					found = true
				}
			}
			if !found {
				t.Errorf("tools/churn prints no line naming %s with its %d files:\n%s", l.pkg, l.n, out)
			}
		}
		if !t143Has(out, bound) {
			t.Errorf("tools/churn does not print the total, %d:\n%s", bound, out)
		}

		// One file above it: non-zero, naming the total and the bound.
		total := bound + 1
		out, pass = run(t143Stream(t, map[string]int{pkgs[0]: int(total / 2), pkgs[1]: int(total - total/2)}, pkgs))
		if pass {
			t.Errorf("tools/churn passes a total of %d, above its bound %d:\n%s", total, bound, out)
		}
		if !t143Has(out, total) || !t143Has(out, bound) {
			t.Errorf("tools/churn, failing a total of %d, does not name both the total and the bound %d:\n%s", total, bound, out)
		}

		// Where the bound comes from: a tenth of a baseline written in the
		// tool with its date, or a figure a decision on T-143 records.
		var src strings.Builder
		ents, err := os.ReadDir(filepath.Join(root, "tools", "churn"))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
				b, err := os.ReadFile(filepath.Join(root, "tools", "churn", e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				src.Write(b)
			}
		}
		tenth := false
		for _, n := range t143Digits(src.String()) {
			if n > bound && (n+9)/10 == bound || n > bound && n/10 == bound {
				tenth = true
			}
		}
		dated := regexp.MustCompile(`\b20\d\d-\d\d-\d\d\b`).MatchString(src.String())
		if tenth && dated {
			return
		}
		decided := false
		decs, _ := filepath.Glob(filepath.Join(root, "docs", "decisions", "D-*.md"))
		for _, d := range decs {
			b, err := os.ReadFile(d)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "T-143") && t143Has(string(b), bound) {
				decided = true
			}
		}
		if !decided {
			t.Errorf("tools/churn's bound is %d files, but its source holds no baseline of which it is a tenth (found: %v) with a date (found: %v), and no decision naming T-143 records %d", bound, tenth, dated, bound)
		}
	})
}
