package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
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
	// reach the test repositories.
	empty := filepath.Join(dir, "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		panic(err)
	}
	os.Setenv("GIT_CONFIG_GLOBAL", empty)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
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
	os.Exit(code)
}

// benchFake is a fake claude that plays the whole roadmap of the tiny
// benchmark through the real graph: inception pushes an adapter with no
// forge and no judges and one chore, build claims it and writes the test
// that names its criterion, ship marks it done and fast-forwards main.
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
A
  printf -- '---\nid: T-001\ntitle: the skeleton\nstatus: pending\nkind: chore\npriority: high\nmilestone: M1\nacceptance: ["AC-1 the page answers"]\n---\n' > docs/work-items/T-001.md
  git add -A && git commit -qm "docs: inception from the stakeholder brief" && git push -q origin HEAD:main
  cost=$FAKE_INCEPTION_COST ;;
"# sf-build "*)
  git switch -q -c chore/T-001-skeleton
  sed -i.bak 's/status: pending/status: in-progress/' docs/work-items/T-001.md && rm docs/work-items/T-001.md.bak
  printf 'package x\n// t.Run("T-001 AC-1: the page answers")\n' > x_test.go
  git add -A && git commit -qm "chore(x): T-001 the page" && git push -q -u origin chore/T-001-skeleton ;;
"# sf-ship "*)
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/T-001.md && rm docs/work-items/T-001.md.bak
  git commit -qam "docs(T-001): done" && git push -q origin HEAD && git push -q origin HEAD:main ;;
esac
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":$cost,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// benchEnv puts the fake claude first on PATH and keeps the operator's
// Claude Code configuration and plugin out (plugEnv in cmd/factory).
func benchEnv(t *testing.T, inceptionCost string) {
	t.Helper()
	fakeDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(benchFake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("FACTORY_PLUGIN_DIR", moduleRoot)
	for _, k := range []string{"CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_DIRS"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	t.Setenv("FAKE_INCEPTION_COST", inceptionCost)
}

func runBench(t *testing.T, out string, extra ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append([]string{"-name", "tiny", "-benchmarks", "testdata", "-out", out, "-factory", factoryBin}, extra...)
	err := bench(args, &stdout, &stderr)
	return stdout.String() + stderr.String(), err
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

func steps(entries []runner.Entry) map[string]runner.Entry {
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
	t.Run("T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout", func(t *testing.T) {
		benchEnv(t, "0.5")
		marker, err := os.ReadFile("testdata/tiny/holdout/secret.txt")
		if err != nil {
			t.Fatal(err)
		}
		marker = bytes.TrimSpace(marker)
		if len(holding(t, "testdata/tiny/holdout", marker)) == 0 {
			t.Fatal("the scan does not find the marker where it is")
		}
		out := filepath.Join(t.TempDir(), "run")
		msgs, err := runBench(t, out, "-budget", "10")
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

		got := steps(logOf(t, out))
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
		benchEnv(t, "0.5")
		// $0.70 less inception's $0.50 leaves $0.20: build ($0.25) runs, and
		// then the run stops before ship. Given the whole $0.70, ship would run.
		out := filepath.Join(t.TempDir(), "run")
		if msgs, err := runBench(t, out, "-budget", "0.7"); err != nil {
			t.Fatalf("bench: %v\n%s", err, msgs)
		}
		got := steps(logOf(t, out))
		if _, ok := got["build"]; !ok {
			t.Errorf("no build in the run log: %+v", got)
		}
		if _, ok := got["ship"]; ok {
			t.Errorf("ship ran past the budget: %+v", got)
		}
	})

	t.Run("a budget inception spends runs no step", func(t *testing.T) {
		benchEnv(t, "0.5")
		out := filepath.Join(t.TempDir(), "run")
		if msgs, err := runBench(t, out, "-budget", "0.4"); err != nil {
			t.Fatalf("bench: %v\n%s", err, msgs)
		}
		got := steps(logOf(t, out))
		if _, ok := got["inception"]; !ok {
			t.Errorf("no inception in the run log: %+v", got)
		}
		if _, ok := got["build"]; ok {
			t.Errorf("a step ran with no budget left: %+v", got)
		}
	})

	t.Run("an output directory inside the factory checkout, or not empty, is refused and left alone", func(t *testing.T) {
		benchEnv(t, "0.5")
		inside := filepath.Join(moduleRoot, "tools", "bench", "testdata", "out-refused")
		msgs, err := runBench(t, inside)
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
		msgs, err = runBench(t, full)
		if err == nil || !strings.Contains(err.Error(), "not empty") {
			t.Errorf("bench into a full directory returned %v\n%s", err, msgs)
		}
		if entries, _ := os.ReadDir(full); len(entries) != 1 {
			t.Errorf("the full directory was written to: %v", entries)
		}
	})

	t.Run("a benchmark with no brief is an error", func(t *testing.T) {
		benchEnv(t, "0.5")
		var so, se bytes.Buffer
		err := bench([]string{"-name", "none", "-benchmarks", "testdata", "-out", filepath.Join(t.TempDir(), "x"), "-factory", factoryBin}, &so, &se)
		if err == nil || !strings.Contains(err.Error(), "brief.md") {
			t.Errorf("bench of a missing benchmark returned %v", err)
		}
	})
}
