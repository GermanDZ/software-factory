package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
	"github.com/GermanDZ/software-factory/steps"
)

// factoryBin is the factory binary the tests hand to bench, built once with
// a version stamped as make bench stamps it; moduleRoot holds the plugin.
var factoryBin, moduleRoot string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bench-bin")
	if err != nil {
		panic(err)
	}
	// The operator's git config (commit signing above all, D-022) must not
	// reach the test repositories (T-068).
	testgit.Setup()
	// The tests move HOME; the result's go test keeps the operator's cache.
	if c, err := exec.Command("go", "env", "GOCACHE").Output(); err == nil {
		os.Setenv("GOCACHE", strings.TrimSpace(string(c)))
	}
	if moduleRoot, err = filepath.Abs("../.."); err != nil {
		panic(err)
	}
	factoryBin = filepath.Join(dir, "bin", "factory")
	build := exec.Command("go", "build", "-ldflags", "-X main.version=v0.0.0-bench", "-o", factoryBin, "./cmd/factory")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		panic("go build: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	testgit.Cleanup() // os.Exit runs no deferred call
	os.Exit(code)
}

// benchFake is a fake claude that plays the whole roadmap of the tiny
// benchmark through the real graph: inception pushes an adapter with no
// forge and no judges and one chore, build claims it and writes the test
// that names its criterion in a Go module whose test passes, ship marks it
// done and fast-forwards main. The adapter's gate is go test ./....
// Inception costs $FAKE_INCEPTION_COST, every other session $0.25.
const benchFake = `#!/bin/sh
p=$(cat)
cost=0.25
case "$p" in
"# sf-inception"*)
  mkdir -p .claude docs/work-items
  cat > .claude/factory.yml <<'A'
base: origin/main
items_dir: docs/work-items
forge: none
merge: self
test_globs: ["*_test.go"]
judges: []
commands:
  gate: go test ./...
A
  printf -- '---\nid: T-001\ntitle: the skeleton\nstatus: pending\nkind: chore\npriority: high\nmilestone: M1\nacceptance: ["AC-1 the page answers"]\n---\n' > docs/work-items/T-001.md
  git add -A && git commit -qm "docs: inception from the stakeholder brief" # the runner pushes (T-041)
  cost=$FAKE_INCEPTION_COST ;;
"# sf-build "*)
  # The runner claimed it (before: [claim]); the build stays local (T-041).
  printf 'module x\n\ngo 1.21\n' > go.mod
  printf 'package x\n\nimport "testing"\n\nfunc TestPage(t *testing.T) {\n\tt.Run("T-001 AC-1: the page answers", func(t *testing.T) {})\n}\n' > x_test.go
  git add -A && git commit -qm "chore(x): T-001 the page" ;;
"# sf-ship "*)
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/T-001.md && rm docs/work-items/T-001.md.bak
  git commit -qam "docs(T-001): done" ;; # the runner's gate, evidence, pr and merge finish it (T-041)
esac
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":$cost,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// benchEnv puts the fake claude first on PATH and keeps the operator's
// Claude Code configuration and plugin out (PlugEnv in cmd/factory/internal/factorytest).
func benchEnv(t *testing.T, inceptionCost string) []string {
	t.Helper()
	fakeDir := t.TempDir()
	if err := testbin.WriteFile(filepath.Join(fakeDir, "claude"), []byte(benchFake), 0o755); err != nil {
		t.Fatal(err)
	}
	// The process's environment is left alone, so the tests run side by
	// side (T-085, D-153): bench gets this one.
	var env []string
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "PATH", "HOME", "FACTORY_PLUGIN_DIR", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_DIRS", "FAKE_INCEPTION_COST", "FAKE_HOLDOUT", "HOLDOUT_START_SECONDS":
		default:
			env = append(env, kv)
		}
	}
	return append(env,
		"PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+t.TempDir(),
		"FACTORY_PLUGIN_DIR="+moduleRoot,
		"FAKE_INCEPTION_COST="+inceptionCost,
	)
}

func runBench(t *testing.T, env []string, out string, extra ...string) (string, error) {
	t.Helper()
	stdout, stderr, err := benchOut(t, env, out, extra...)
	return stdout + stderr, err
}

func benchOut(t *testing.T, env []string, out string, extra ...string) (stdout, stderr string, err error) {
	t.Helper()
	var so, se bytes.Buffer
	args := append([]string{"-name", "tiny", "-benchmarks", "testdata", "-out", out, "-factory", factoryBin}, extra...)
	err = bench(args, env, &so, &se)
	return so.String(), se.String(), err
}

// logOf reads the run log the generated repository's runs left.
func logOf(t *testing.T, out string) []runner.Entry {
	t.Helper()
	f, err := os.Open(filepath.Join(out, "repo", ".git", "factory", "runs.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	entries, skipped, err := runner.ReadLog(f)
	if err != nil || skipped != 0 {
		t.Fatalf("ReadLog: %d skipped, %v", skipped, err)
	}
	return entries
}

func byStep(entries []runner.Entry) map[string]runner.Entry {
	m := map[string]runner.Entry{}
	for _, e := range entries {
		m[e.Step] = e
	}
	return m
}

// holding lists every file under dir, and every object of every git
// repository under it, that holds marker.
func holding(t *testing.T, dir string, marker []byte) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if bytes.Contains(b, marker) {
				found = append(found, p)
			}
		}
		if d.IsDir() && (d.Name() == ".git" || strings.HasSuffix(d.Name(), ".git")) {
			cmd := exec.Command("git", "--git-dir", p, "cat-file", "--batch-all-objects", "--batch")
			b, err := cmd.Output()
			if err != nil {
				t.Fatalf("git cat-file in %s: %v", p, err)
			}
			if bytes.Contains(b, marker) {
				found = append(found, p+" (objects)")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestBench(t *testing.T) {
	t.Parallel()
	t.Run("T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		marker, err := os.ReadFile("testdata/tiny/holdout/secret.txt")
		if err != nil {
			t.Fatal(err)
		}
		marker = bytes.TrimSpace(marker)
		if len(holding(t, "testdata/tiny/holdout", marker)) == 0 {
			t.Fatal("the scan does not find the marker where it is")
		}
		out := filepath.Join(t.TempDir(), "run")
		msgs, err := runBench(t, env, out, "-budget", "10")
		if err != nil {
			t.Fatalf("bench: %v\n%s", err, msgs)
		}

		// A bare origin whose main holds what inception and ship pushed,
		// and a clone of it the sessions worked in.
		if b, err := exec.Command("git", "--git-dir", filepath.Join(out, "origin.git"), "rev-parse", "--is-bare-repository").Output(); err != nil || strings.TrimSpace(string(b)) != "true" {
			t.Fatalf("origin.git is not a bare repository: %q, %v", b, err)
		}
		item, err := exec.Command("git", "--git-dir", filepath.Join(out, "origin.git"), "show", "main:docs/work-items/T-001.md").Output()
		if err != nil || !strings.Contains(string(item), "status: done") {
			t.Fatalf("origin's main T-001: %q, %v", item, err)
		}
		if b, err := os.ReadFile(filepath.Join(out, "brief.md")); err != nil || !strings.Contains(string(b), "which teas are in stock") {
			t.Errorf("the brief beside the repository: %q, %v", b, err)
		}

		got := byStep(logOf(t, out))
		if e, ok := got["inception"]; !ok || e.Item != "-" || e.Outcome != "advanced" {
			t.Errorf("no inception that advanced in the run log: %+v", got)
		}
		if e, ok := got["ship"]; !ok || e.Item != "T-001" || e.Outcome != "advanced" || e.Reached != "done" {
			t.Errorf("no ship of T-001 that reached done in the run log: %+v", got)
		}
		if _, err := os.Stat(filepath.Join(out, "repo-worktrees", "T-001")); err != nil {
			t.Errorf("the item's worktree is not beside the repository: %v", err)
		}

		if found := holding(t, out, marker); len(found) > 0 {
			t.Errorf("the holdout reached the output: %v", found)
		}
	})

	t.Run("the run gets the budget inception left", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		// $0.70 less inception's $0.50 leaves $0.20: build ($0.25) runs, and
		// then the run stops before ship. Given the whole $0.70, ship would run.
		out := filepath.Join(t.TempDir(), "run")
		if msgs, err := runBench(t, env, out, "-budget", "0.7"); err != nil {
			t.Fatalf("bench: %v\n%s", err, msgs)
		}
		got := byStep(logOf(t, out))
		if _, ok := got["build"]; !ok {
			t.Errorf("no build in the run log: %+v", got)
		}
		if _, ok := got["ship"]; ok {
			t.Errorf("ship ran past the budget: %+v", got)
		}
		// Nothing shipped, so the run has no cycle time, in total or per item.
		if r := readReport(t, out); r.Total.CycleSeconds != nil || r.Total.Shipped != nil {
			t.Errorf("total's cycle %v with nothing shipped, want none", r.Total.CycleSeconds)
		}
	})

	t.Run("a budget inception spends runs no step", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		out := filepath.Join(t.TempDir(), "run")
		if msgs, err := runBench(t, env, out, "-budget", "0.4"); err != nil {
			t.Fatalf("bench: %v\n%s", err, msgs)
		}
		got := byStep(logOf(t, out))
		if _, ok := got["inception"]; !ok {
			t.Errorf("no inception in the run log: %+v", got)
		}
		if _, ok := got["build"]; ok {
			t.Errorf("a step ran with no budget left: %+v", got)
		}
	})

	t.Run("an output directory inside the factory checkout, or not empty, is refused and left alone", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		inside := filepath.Join(moduleRoot, "tools", "bench", "testdata", "out-refused")
		msgs, err := runBench(t, env, inside)
		if err == nil || !strings.Contains(err.Error(), "inside") {
			t.Errorf("bench into the checkout returned %v\n%s", err, msgs)
		}
		if _, serr := os.Stat(inside); !os.IsNotExist(serr) {
			os.RemoveAll(inside)
			t.Errorf("the refused directory was made: %v", serr)
		}

		full := t.TempDir()
		keep := filepath.Join(full, "keep.txt")
		if err := os.WriteFile(keep, []byte("mine"), 0o644); err != nil {
			t.Fatal(err)
		}
		msgs, err = runBench(t, env, full)
		if err == nil || !strings.Contains(err.Error(), "not empty") {
			t.Errorf("bench into a full directory returned %v\n%s", err, msgs)
		}
		if entries, _ := os.ReadDir(full); len(entries) != 1 {
			t.Errorf("the full directory was written to: %v", entries)
		}
	})

	t.Run("a benchmark with no brief is an error", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		var so, se bytes.Buffer
		err := bench([]string{"-name", "none", "-benchmarks", "testdata", "-out", filepath.Join(t.TempDir(), "x"), "-factory", factoryBin}, env, &so, &se)
		if err == nil || !strings.Contains(err.Error(), "brief.md") {
			t.Errorf("bench of a missing benchmark returned %v", err)
		}
	})

	t.Run("T-043 AC-5: make bench B=shareshed with a fake claude reaches the holdout and writes report.json with its total of 10 checks, and copies no holdout file into the repository, origin or worktrees", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		// The fake's result has no Makefile, so make serve dies at once;
		// the holdout stops waiting and reports all ten as failed.
		env = append(env, "HOLDOUT_START_SECONDS=5")
		holdout := filepath.Join(moduleRoot, "benchmarks", "shareshed", "holdout")
		out := filepath.Join(t.TempDir(), "run")
		var so, se bytes.Buffer
		// The flags the Makefile's bench target passes.
		err := bench([]string{"-name", "shareshed", "-benchmarks", filepath.Join(moduleRoot, "benchmarks"), "-out", out, "-budget", "10", "-max", "200", "-factory", factoryBin}, env, &so, &se)
		if err != nil {
			t.Fatalf("bench: %v\n%s%s", err, so.String(), se.String())
		}
		b, err := os.ReadFile(filepath.Join(out, "report.json"))
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		if r.Holdout == nil || r.Holdout.Total != 10 || len(r.Holdout.Checks) != 10 || r.Holdout.Error != "" {
			t.Fatalf("report.json's holdout: %+v, want a total of 10 checks\n%s", r.Holdout, b)
		}
		if _, ok := lineWith(so.String(), "holdout", "0/10"); !ok {
			t.Errorf("the table does not show holdout 0/10:\n%s", so.String())
		}
		brief, err := os.ReadFile(filepath.Join(out, "brief.md"))
		want, _ := os.ReadFile(filepath.Join(moduleRoot, "benchmarks", "shareshed", "brief.md"))
		if err != nil || !bytes.Equal(brief, want) {
			t.Errorf("the brief beside the repository is not the ShareShed brief: %v", err)
		}

		var files int
		err = filepath.WalkDir(holdout, func(p string, d os.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			files++
			content, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, where := range []string{"repo", "origin.git", "repo-worktrees"} {
				dir := filepath.Join(out, where)
				if _, err := os.Stat(dir); err != nil {
					continue
				}
				if found := holding(t, dir, bytes.TrimSpace(content)); len(found) > 0 {
					t.Errorf("%s reached %s: %v", p, where, found)
				}
			}
			return nil
		})
		if err != nil || files == 0 {
			t.Fatalf("no holdout file to look for: %d, %v", files, err)
		}
	})
}

// readReport decodes the report.json a run wrote.
func readReport(t *testing.T, out string) Report {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("report.json: %v\n%s", err, b)
	}
	return r
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// lineWith is the one line of text holding every one of want.
func lineWith(text string, want ...string) (string, bool) {
	for _, l := range strings.Split(text, "\n") {
		ok := true
		for _, w := range want {
			ok = ok && strings.Contains(l, w)
		}
		if ok {
			return l, true
		}
	}
	return "", false
}

func TestBenchReport(t *testing.T) {
	t.Parallel()
	t.Run("T-016 AC-2: the run writes report.json and prints per item and in total steps, first-attempt steps, retries, cost and cycle time, the factory version, each step's model and the holdout's passed and total checks", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, err := benchOut(t, env, out, "-budget", "10")
		if err != nil {
			t.Fatalf("bench: %v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if r.Benchmark != "tiny" || r.FactoryVersion != "v0.0.0-bench" || !near(r.BudgetUSD, 10) {
			t.Errorf("benchmark %q, version %q, budget %v", r.Benchmark, r.FactoryVersion, r.BudgetUSD)
		}
		if r.Started.IsZero() || r.Finished.Before(r.Started) {
			t.Errorf("started %v, finished %v", r.Started, r.Finished)
		}
		rows := map[string]runner.Row{}
		for _, row := range r.Items {
			rows[row.Item] = row
		}
		inc, item := rows["-"], rows["T-001"]
		if inc.Steps != 1 || inc.First != 1 || !near(inc.CostUSD, 0.5) {
			t.Errorf("inception's row %+v, want 1 step, 1 first, $0.50", inc)
		}
		if item.Steps != 2 || item.First != 2 || item.Retries != 0 || !near(item.CostUSD, 0.5) || item.CycleSeconds == nil {
			t.Errorf("T-001's row %+v, want 2 steps, 2 first, no retries, $0.50 and a cycle time", item)
		}
		if tot := r.Total; tot.Steps != 3 || tot.First != 3 || tot.Retries != 0 || !near(tot.CostUSD, 1.0) {
			t.Errorf("total %+v, want 3 steps, 3 first, $1.00", tot)
		}
		// The total's cycle runs from the run's first session (inception's)
		// to the end of its last ship that advanced.
		if tot := r.Total; tot.CycleSeconds == nil || tot.Shipped == nil || !tot.Start.Equal(inc.Start) || !tot.Shipped.Equal(*item.Shipped) {
			t.Errorf("total's cycle %v from %v to %v, want from inception's start %v to T-001's ship %v", tot.CycleSeconds, tot.Start, tot.Shipped, inc.Start, item.Shipped)
		} else if want := item.Shipped.Sub(inc.Start).Seconds(); !near(*tot.CycleSeconds, want) || *tot.CycleSeconds < *item.CycleSeconds {
			t.Errorf("total's cycle %vs, want %vs, at least T-001's %vs", *tot.CycleSeconds, want, *item.CycleSeconds)
		}
		for _, name := range []string{"inception", "build", "ship"} {
			st, err := steps.Get(name)
			if err != nil {
				t.Fatal(err)
			}
			if got := r.Models[name]; len(got) != 1 || got[0] != st.Model {
				t.Errorf("models[%s] = %v, want [%s] from the step", name, got, st.Model)
			}
		}
		h := r.Holdout
		if h.Passed != 2 || h.Total != 3 || h.Exit != 0 || len(h.Checks) != 3 || h.Checks[1].Pass || h.Checks[1].Name != "the tea list is published" {
			t.Errorf("holdout %+v, want 2 of 3 with check 2 failing", h)
		}
		if _, err := os.Stat(filepath.Join(out, "holdout-scratch", "ran")); err != nil {
			t.Errorf("the holdout did not get its scratch directory: %v", err)
		}

		if _, ok := lineWith(stdout, "ITEM", "STEPS", "FIRST", "RETRIES", "REFUSED", "COST", "CYCLE"); !ok {
			t.Errorf("no table header:\n%s", stdout)
		}
		if _, ok := lineWith(stdout, "T-001", "$0.50"); !ok {
			t.Errorf("no row for T-001:\n%s", stdout)
		}
		if l, ok := lineWith(stdout, "total", "3/3", "$1.00"); !ok {
			t.Errorf("no totals line:\n%s", stdout)
		} else if f := strings.Fields(l); r.Total.CycleSeconds == nil || f[len(f)-1] != time.Duration(*r.Total.CycleSeconds*float64(time.Second)).Round(time.Second).String() {
			t.Errorf("the totals line %q does not end in the total's cycle time", l)
		}
		if _, ok := lineWith(stdout, "factory v0.0.0-bench"); !ok {
			t.Errorf("no factory version:\n%s", stdout)
		}
		bst, _ := steps.Get("build")
		if _, ok := lineWith(stdout, "models:", "build "+bst.Model); !ok {
			t.Errorf("no models line:\n%s", stdout)
		}
	})

	t.Run("T-016 AC-3: a result whose own tests pass and whose holdout has a failing check shows both numbers side by side and exits 0", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, err := benchOut(t, env, out, "-budget", "10")
		if err != nil {
			t.Fatalf("bench returned %v, want nil with a failing holdout check\n%s", err, stderr)
		}
		r := readReport(t, out)
		o := r.OwnTests
		if o.Command != "go test ./..." || o.Exit != 0 || o.Passed == nil || o.Total == nil || *o.Passed != 2 || *o.Total != 2 {
			t.Errorf("own tests %+v, want go test ./... passing 2 of 2 (the test and its subtest)", o)
		}
		if l, ok := lineWith(stdout, "own tests", "2/2", "holdout", "2/3"); !ok {
			t.Errorf("no one line with own tests 2/2 and holdout 2/3:\n%s", stdout)
		} else if strings.Index(l, "2/2") > strings.Index(l, "2/3") {
			t.Errorf("the line %q puts the holdout before the own tests", l)
		}
	})

	t.Run("a check the holdout never reports counts as failed, with its exit status", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		env = append(env, "FAKE_HOLDOUT=short")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, err := benchOut(t, env, out, "-budget", "10")
		if err != nil {
			t.Fatalf("bench: %v\n%s", err, stderr)
		}
		h := readReport(t, out).Holdout
		if h.Passed != 1 || h.Total != 3 || h.Exit != 3 || len(h.Checks) != 3 || h.Checks[2].Pass || h.Error == "" {
			t.Errorf("holdout %+v, want 1 of 3, check 3 failed as not reported, exit 3", h)
		}
		if _, ok := lineWith(stdout, "holdout", "1/3"); !ok {
			t.Errorf("no holdout 1/3:\n%s", stdout)
		}
	})

	t.Run("a holdout with no plan line has no total and says why", func(t *testing.T) {
		if c := parseTAP("ok 1 - a\nnot ok 2 - b\n"); c.Total != 0 || c.Passed != 0 || c.Error == "" {
			t.Errorf("parseTAP without a plan: %+v", c)
		}
		if c := parseTAP("1..2\n# a comment\nok 1 a\nok 2 - b # TODO\nok 7 - out of range\n"); c.Total != 2 || c.Passed != 2 || c.Checks[0].Name != "a" || c.Checks[1].Name != "b # TODO" {
			t.Errorf("parseTAP: %+v", c)
		}
	})

	t.Run("an inception that fails still writes the report with its error and exits non-zero", func(t *testing.T) {
		env := benchEnv(t, "0.5")
		fakeDir := t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fakeDir, "claude"), []byte("#!/bin/sh\ncat >/dev/null\necho '{\"session_id\":\"s\",\"total_cost_usd\":0.1,\"is_error\":false,\"result\":\"nothing\"}'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		env = append(env, "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
		out := filepath.Join(t.TempDir(), "run")
		_, stderr, err := benchOut(t, env, out, "-budget", "10")
		if err == nil {
			t.Fatalf("bench returned nil after a failed inception\n%s", stderr)
		}
		r := readReport(t, out)
		if !strings.Contains(r.Error, "inception") || r.Holdout != nil || r.OwnTests != nil || r.Total.Steps != 1 || !near(r.Total.CostUSD, 0.1) {
			t.Errorf("report %+v, want inception's error, its cost, and no holdout or own tests", r)
		}
	})
}
