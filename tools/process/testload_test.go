package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// makeDryEnv is make -s -n with args, run on this repository's Makefile with
// TEST_P and TEST_PARALLEL taken out of the environment and extra added, so
// the test's own environment never decides the defaults it reads (T-109).
func makeDryEnv(t *testing.T, extra []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("make", append([]string{"-s", "-n"}, args...)...)
	cmd.Dir = root
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "TEST_P=") || strings.HasPrefix(e, "TEST_PARALLEL=") || strings.HasPrefix(e, "MAKEFLAGS=") || strings.HasPrefix(e, "GO=") {
			continue
		}
		env = append(env, e)
	}
	cmd.Env = append(env, extra...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -s -n %v: %v\n%s", args, err, out)
	}
	return binUnwrapped(strings.TrimSpace(string(out)))
}

// gotestLine is make test's one command: go test under nice -n 10 with -p and
// -parallel, over every package.
var gotestLine = regexp.MustCompile(`^nice -n 10 go test -count=1 -p (\d+) -parallel (\d+) \./\.\.\.$`)

// makefileDefault reads the number a ?= line sets var to in the Makefile.
func makefileDefault(t *testing.T, name string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^` + name + ` \?= (\d+)\s*$`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("the Makefile sets no %s ?= <number>", name)
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// testFlags returns make test's -p and -parallel under extra and args.
func testFlags(t *testing.T, extra []string, args ...string) (int, int) {
	t.Helper()
	got := makeDryEnv(t, extra, append([]string{"test"}, args...)...)
	m := gotestLine.FindStringSubmatch(got)
	if m == nil {
		t.Fatalf("make -s -n test = %q, want one command nice -n 10 go test -count=1 -p <n> -parallel <m> ./...", got)
	}
	p, _ := strconv.Atoi(m[1])
	par, _ := strconv.Atoi(m[2])
	return p, par
}

func TestTestLoad(t *testing.T) {
	t.Parallel()
	t.Run("T-109 AC-1: make test runs go test -count=1 -p <n> -parallel <m> ./... under nice -n 10, with the Makefile's TEST_P and TEST_PARALLEL defaults, each below 8", func(t *testing.T) {
		t.Parallel()
		p, par := testFlags(t, nil)
		wantP, wantPar := makefileDefault(t, "TEST_P"), makefileDefault(t, "TEST_PARALLEL")
		if p != wantP || par != wantPar {
			t.Errorf("make test runs -p %d -parallel %d, want the Makefile's defaults -p %d -parallel %d", p, par, wantP, wantPar)
		}
		for name, v := range map[string]int{"TEST_P": p, "TEST_PARALLEL": par} {
			if v < 1 || v >= 8 {
				t.Errorf("%s's default is %d, want a whole number from 1 to 7", name, v)
			}
		}
	})

	t.Run("T-109 AC-2: TEST_P and TEST_PARALLEL override the defaults from the command line and from the environment", func(t *testing.T) {
		t.Parallel()
		if p, par := testFlags(t, nil, "TEST_P=8", "TEST_PARALLEL=8"); p != 8 || par != 8 {
			t.Errorf("make test TEST_P=8 TEST_PARALLEL=8 runs -p %d -parallel %d, want 8 and 8", p, par)
		}
		if p, par := testFlags(t, []string{"TEST_P=8", "TEST_PARALLEL=8"}); p != 8 || par != 8 {
			t.Errorf("TEST_P=8 TEST_PARALLEL=8 make test runs -p %d -parallel %d, want 8 and 8", p, par)
		}
		// Each overrides alone, leaving the other at its default.
		defP, defPar := testFlags(t, nil)
		if p, par := testFlags(t, []string{"TEST_P=5"}); p != 5 || par != defPar {
			t.Errorf("TEST_P=5 make test runs -p %d -parallel %d, want -p 5 -parallel %d", p, par, defPar)
		}
		if p, par := testFlags(t, nil, "TEST_PARALLEL=3"); p != defP || par != 3 {
			t.Errorf("make test TEST_PARALLEL=3 runs -p %d -parallel %d, want -p %d -parallel 3", p, par, defP)
		}
	})

	t.Run("T-109 AC-3: make test-fast and make test-times run go test under make test's nice, -p and -parallel, and make check is still lint, test, build", func(t *testing.T) {
		t.Parallel()
		for _, env := range [][]string{nil, {"TEST_P=6", "TEST_PARALLEL=5"}} {
			test := makeDryEnv(t, env, "test")
			if !gotestLine.MatchString(test) {
				t.Fatalf("make -s -n test = %q", test)
			}
			prefix := strings.TrimSuffix(test, " ./...")

			fast := makeDryEnv(t, env, "test-fast")
			if strings.Count(fast, "\n") != 0 || !strings.HasPrefix(fast, prefix+" ") {
				t.Errorf("make -s -n test-fast (env %v) = %q, want one command starting %q", env, fast, prefix+" ")
			}
			times := makeDryEnv(t, env, "test-times")
			if !strings.Contains(times, "{ "+prefix+" -json ./...;") {
				t.Errorf("make -s -n test-times (env %v) = %q, want it to run %q", env, times, prefix+" -json ./...")
			}
			if strings.Count(times, " test ") != 1 {
				t.Errorf("make -s -n test-times runs go test more than once: %q", times)
			}

			// T-113: make check runs the race detector between test and build.
			want := makeDryEnv(t, env, "lint") + "\n" + test + "\n" + makeDryEnv(t, env, "test-race") + "\n" + makeDryEnv(t, env, "build")
			if got := makeDryEnv(t, env, "check"); got != want {
				t.Errorf("make -s -n check (env %v) =\n%s\nwant lint, test, test-race, build:\n%s", env, got, want)
			}
		}
	})
}
