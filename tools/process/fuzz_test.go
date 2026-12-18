package process

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"
)

// fuzzTargets are the fuzz targets of the parsers of text a session or a
// person wrote (T-136, D-226), by package, each with the parser it fuzzes.
var fuzzTargets = []struct{ pkg, name, parser string }{
	{"./internal/items", "FuzzParse", "items.Parse"},
	{"./internal/adapter", "FuzzParse", "adapter.Parse"},
	{"./internal/state", "FuzzVerdictFindings", "Verdict.Findings"},
	{"./internal/brief", "FuzzParseRules", "brief.ParseRules"},
	{"./internal/brief", "FuzzMatchGlob", "brief.MatchGlob"},
}

// listFuzz is go test -list '^Fuzz' over pkgs, read as each package's
// import path to the targets it lists.
func listFuzz(t *testing.T, pkgs ...string) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"test", "-list", "^Fuzz"}, pkgs...)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test -list '^Fuzz': %v\n%s", err, out)
	}
	got := map[string][]string{}
	var names []string
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) == 1 && strings.HasPrefix(f[0], "Fuzz"):
			names = append(names, f[0])
		case len(f) >= 2 && f[0] == "ok":
			got[f[1]] = names
			names = nil
		}
	}
	return got
}

// importPath is the module's import path of a ./-relative package.
func importPath(pkg string) string {
	return "github.com/GermanDZ/software-factory/" + strings.TrimPrefix(pkg, "./")
}

func TestFuzzTargets(t *testing.T) {
	t.Parallel()
	t.Run("T-136 AC-1: go test -list lists a fuzz target for each parser a session or a person writes for", func(t *testing.T) {
		t.Parallel()
		var pkgs []string
		for _, ft := range fuzzTargets {
			if !slices.Contains(pkgs, ft.pkg) {
				pkgs = append(pkgs, ft.pkg)
			}
		}
		got := listFuzz(t, pkgs...)
		for _, ft := range fuzzTargets {
			if !slices.Contains(got[importPath(ft.pkg)], ft.name) {
				t.Errorf("%s: go test -list '^Fuzz' lists %q, want %s, the target for %s", ft.pkg, got[importPath(ft.pkg)], ft.name, ft.parser)
			}
		}
	})
}

// trackedFiles is git ls-files over the pathspecs, relative to the root.
func trackedFiles(t *testing.T, specs ...string) []string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"ls-files", "--"}, specs...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, l)); err == nil {
			files = append(files, l)
		}
	}
	if len(files) == 0 {
		t.Fatalf("git ls-files %q lists no file", specs)
	}
	return files
}

// seedLine is the line a target logs for each seed it reads from a file.
var seedLine = regexp.MustCompile(`(?m)^\s*fuzz_test\.go:\d+: seed (\S+)\s*$`)

// runSeeds runs one target over its seeds, as make test does, and returns
// what it logged with -v; it fails the test when the target fails.
func runSeeds(t *testing.T, pkg, name string) (seeds []string, out []byte) {
	t.Helper()
	cmd := exec.Command("go", "test", "-count=1", "-v", "-run", "^"+name+"$", pkg)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test -run %s %s: %v\n%s", name, pkg, err, out)
	}
	if !bytes.Contains(out, []byte("--- PASS: "+name+" ")) {
		t.Fatalf("go test -run %s %s ran no %s:\n%s", name, pkg, name, out)
	}
	for _, m := range seedLine.FindAllSubmatch(out, -1) {
		seeds = append(seeds, string(m[1]))
	}
	return seeds, out
}

func TestFuzzSeeds(t *testing.T) {
	t.Parallel()
	// The files of each kind this repository tracks, as git pathspecs.
	kinds := map[string][]string{
		"items.Parse":      {":(glob)docs/work-items/*.md"},
		"adapter.Parse":    {".claude/factory.yml", ":(glob)examples/*.yml"},
		"Verdict.Findings": {":(glob)docs/work-items/*/judgments/*.md"},
		"brief.ParseRules": {"docs/review.md"},
	}
	for _, ft := range fuzzTargets {
		t.Run("T-136 AC-2: "+ft.name+" in "+ft.pkg+" passes over its seeds, which hold this repository's files", func(t *testing.T) {
			t.Parallel()
			seeds, out := runSeeds(t, ft.pkg, ft.name)
			if ft.parser == "brief.MatchGlob" {
				text, err := os.ReadFile(filepath.Join(root, "docs/review.md"))
				if err != nil {
					t.Fatal(err)
				}
				rules, _ := brief.ParseRules(text)
				for _, r := range rules {
					for _, g := range r.Paths {
						if !slices.Contains(seeds, "glob:"+g) {
							t.Errorf("%s's seeds lack docs/review.md's glob %q:\n%s", ft.name, g, out)
						}
					}
				}
				return
			}
			for _, f := range trackedFiles(t, kinds[ft.parser]...) {
				if !slices.Contains(seeds, f) {
					t.Errorf("%s's seeds lack %s", ft.name, f)
				}
			}
		})
	}
}

// fuzzModule writes a module whose fuzz targets are files: path to source.
func fuzzModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/fz\n\ngo 1.24\n"
	for p, src := range files {
		p = filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// makeFuzz runs this repository's make fuzz in dir with args, and returns
// its output and whether it exited 0.
func makeFuzz(t *testing.T, dir string, args ...string) (string, bool) {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("make", append([]string{"-s", "-f", abs, "fuzz"}, args...)...)
	cmd.Dir = dir
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "MAKEFLAGS=") && !strings.HasPrefix(e, "GO=") && !strings.HasPrefix(e, "T=") && !strings.HasPrefix(e, "GOFLAGS=") {
			env = append(env, e)
		}
	}
	cmd.Env = append(env, "FUZZ_PARALLEL=1")
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

// passing is a fuzz target that holds for every input; failing one that
// fails on any input but its seed, so the fuzzer's first new input fails it
// whatever the machine's load: the test passes T as a count (100x), never a
// time, and one worker, so make test runs no timed fuzzing (D-226 §2).
const (
	passing = "package ok\n\nimport \"testing\"\n\nfunc FuzzHolds(f *testing.F) {\n\tf.Add([]byte(\"a\"))\n\tf.Fuzz(func(t *testing.T, b []byte) {})\n}\n"
	failing = "package bad\n\nimport \"testing\"\n\nfunc FuzzBreaks(f *testing.F) {\n\tf.Add([]byte(\"a\"))\n\tf.Fuzz(func(t *testing.T, b []byte) {\n\t\tif string(b) != \"a\" {\n\t\t\tt.Fatal(\"not the seed\")\n\t\t}\n\t})\n}\n"
)

// failingInput is the line make fuzz prints for a target's failing input.
var failingInput = regexp.MustCompile(`(?m)^fuzz: FuzzBreaks in \S+ failed: (/\S+)$`)

func TestMakeFuzz(t *testing.T) {
	t.Parallel()
	t.Run("T-136 AC-3: make fuzz fuzzes every target for T, one after another, and names a failing input's path", func(t *testing.T) {
		t.Parallel()
		dir := fuzzModule(t, map[string]string{
			"a/ok_test.go":  passing,
			"b/bad_test.go": failing,
		})
		out, ok := makeFuzz(t, dir, "T=100x")
		if ok {
			t.Fatalf("make fuzz with a failing target exited 0:\n%s", out)
		}
		holds := strings.Index(out, "fuzz: FuzzHolds in example.com/fz/a for 100x")
		breaks := strings.Index(out, "fuzz: FuzzBreaks in example.com/fz/b for 100x")
		if holds < 0 || breaks < 0 || holds > breaks {
			t.Errorf("make fuzz did not fuzz FuzzHolds, then FuzzBreaks, each for 100x:\n%s", out)
		}
		m := failingInput.FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("make fuzz printed no path of FuzzBreaks' failing input:\n%s", out)
		}
		want, err := filepath.EvalSymlinks(filepath.Join(dir, "b", "testdata", "fuzz", "FuzzBreaks"))
		if err != nil {
			t.Fatalf("no input kept under b/testdata/fuzz/FuzzBreaks: %v\n%s", err, out)
		}
		got, err := filepath.EvalSymlinks(m[1])
		if err != nil {
			t.Fatalf("make fuzz printed %s, which does not exist: %v", m[1], err)
		}
		if filepath.Dir(got) != want {
			t.Errorf("make fuzz printed %s, want a file in %s", got, want)
		}
	})
	t.Run("T-136 AC-3: make fuzz exits 0 when every target holds", func(t *testing.T) {
		t.Parallel()
		dir := fuzzModule(t, map[string]string{"a/ok_test.go": passing})
		out, ok := makeFuzz(t, dir, "T=100x")
		if !ok || !strings.Contains(out, "fuzz: FuzzHolds in example.com/fz/a for 100x") {
			t.Errorf("make fuzz T=100x over a target that holds: exit 0 = %v\n%s", ok, out)
		}
	})
	t.Run("T-136 AC-3: make fuzz with no T says how to call it and exits non-zero", func(t *testing.T) {
		t.Parallel()
		dir := fuzzModule(t, map[string]string{"a/ok_test.go": passing})
		out, ok := makeFuzz(t, dir)
		if ok || !strings.Contains(out, "make fuzz T=<duration>") || strings.Contains(out, "fuzz: FuzzHolds") {
			t.Errorf("make fuzz with no T: exit 0 = %v, want a usage line and no target fuzzed\n%s", ok, out)
		}
	})
	t.Run("T-136 AC-3: make check does not run make fuzz", func(t *testing.T) {
		t.Parallel()
		check := makeDryEnv(t, nil, "check")
		if strings.Contains(check, "fuzz") {
			t.Errorf("make -n check runs the fuzzer:\n%s", check)
		}
		fuzz := makeDryEnv(t, nil, "fuzz", "T=1s")
		if !strings.Contains(fuzz, "fuzz") {
			t.Errorf("make -n fuzz T=1s names no fuzz command:\n%s", fuzz)
		}
	})
}
