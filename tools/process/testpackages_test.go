package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// beforeT061 is origin/main before T-061 split cmd/factory's tests into
// several packages.
const beforeT061 = "1ccb7536e88faec2f8c0fb2cce10dded8a82cd5f"

// namesAt is testNames at a commit, keyed by name alone: a test that moved
// to another package keeps its name.
func namesAt(t *testing.T, rev string) map[string]bool {
	t.Helper()
	return bare(testNames(t, notTestdata(gitLines(t, "ls-tree", "-r", "--name-only", rev)), func(f string) ([]byte, error) {
		cmd := exec.Command("git", "show", rev+":"+f)
		cmd.Dir = root
		return cmd.Output()
	}))
}

// namesNow is testNames for the tree T-061 is judged on: its done commit
// once T-061 is done, the working tree before that. A later item moving or
// removing a test is that item's call.
func namesNow(t *testing.T) map[string]bool {
	t.Helper()
	if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-061.md"); len(done) == 1 {
		return namesAt(t, done[0])
	}
	return bare(testNames(t, notTestdata(gitLines(t, "ls-files", "-co", "--exclude-standard")), func(f string) ([]byte, error) {
		return os.ReadFile(filepath.Join(root, f))
	}))
}

// notTestdata drops the files under a testdata directory, which go test
// ./... does not build (the ShareShed stub is its own module).
func notTestdata(files []string) []string {
	var out []string
	for _, f := range files {
		if !strings.Contains("/"+f, "/testdata/") {
			out = append(out, f)
		}
	}
	return out
}

// bare drops testNames' "dir: " prefix.
func bare(names map[string]bool) map[string]bool {
	out := map[string]bool{}
	for n := range names {
		_, name, _ := strings.Cut(n, ": ")
		out[name] = true
	}
	return out
}

func goCmd(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// factoryTestPackages lists the packages under cmd/factory, other than
// cmd/factory, that hold test files, from go list.
func factoryTestPackages(t *testing.T) []string {
	t.Helper()
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(goCmd(t, "list", "-f", "{{.ImportPath}} {{len .TestGoFiles}} {{len .XTestGoFiles}}", "./cmd/factory/...")), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || strings.HasSuffix(f[0], "/cmd/factory") {
			continue
		}
		if f[1] != "0" || f[2] != "0" {
			pkgs = append(pkgs, f[0])
		}
	}
	return pkgs
}

func TestCmdFactoryTestsAreSeveralPackages(t *testing.T) {
	t.Parallel()
	t.Run("T-061 AC-1: go list names at least four packages under cmd/factory besides cmd/factory with test files, and each one's tests build and start on their own", func(t *testing.T) {
		pkgs := factoryTestPackages(t)
		if len(pkgs) < 4 {
			t.Fatalf("go list names %d test packages under cmd/factory besides it, want at least 4: %v", len(pkgs), pkgs)
		}
		// Each package alone: its TestMain builds the binary itself and no
		// test needs another package's. go test ./... (make test) then runs
		// each package's tests in a process of its own, which is running it
		// alone; here -run '^$' keeps the suite from running twice.
		for _, p := range pkgs {
			if out := goCmd(t, "test", "-count=1", "-run", "^$", p); !strings.HasPrefix(out, "ok") {
				t.Errorf("go test %s alone:\n%s", p, out)
			}
		}
	})
}

func TestNoTestIsLostToTheSplit(t *testing.T) {
	t.Parallel()
	t.Run("T-061 AC-2: go test -list names every top-level test origin/main named before T-061, and every literal t.Run name it declared is still declared", func(t *testing.T) {
		before := namesAt(t, beforeT061)
		if len(before) < 200 {
			t.Fatalf("read %d names at %s, too few to be the suite", len(before), beforeT061)
		}
		listed := map[string]bool{}
		for _, l := range strings.Split(goCmd(t, "test", "-list", ".*", "./..."), "\n") {
			if strings.HasPrefix(l, "Test") {
				listed[l] = true
			}
		}
		now := namesNow(t)
		var lost []string
		for n := range before {
			top := regexp.MustCompile(`^Test[A-Za-z0-9_]*$`).MatchString(n)
			if top && !listed[n] || !top && !now[n] {
				lost = append(lost, n)
			}
		}
		sort.Strings(lost)
		for _, n := range lost {
			t.Errorf("lost: %s", n)
		}
	})
}

func TestNoCriterionIsLostToTheSplit(t *testing.T) {
	t.Parallel()
	t.Run("T-061 AC-3: every <ID> AC-n a test file named at origin/main before T-061 is still found by git grep with state.CriterionPattern", func(t *testing.T) {
		cmd := exec.Command("git", "grep", "-hoE", `[A-Z]+-[0-9]+ AC-[0-9]+`, beforeT061, "--", "*_test.go")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git grep at %s: %v", beforeT061, err)
		}
		seen := map[string]bool{}
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			seen[strings.TrimPrefix(l, beforeT061+":")] = true
		}
		if len(seen) < 200 {
			t.Fatalf("read %d criteria at %s, too few to be the suite", len(seen), beforeT061)
		}
		for c := range seen {
			id, ac, _ := strings.Cut(c, " ")
			grep := exec.Command("git", "grep", "-qE", state.CriterionPattern(id, ac), "--", "*_test.go")
			grep.Dir = root
			if err := grep.Run(); err != nil {
				t.Errorf("no test file names %s: %v", c, err)
			}
		}
	})
}

func TestViewsNameTheTestPackages(t *testing.T) {
	t.Parallel()
	t.Run("T-061 AC-4: the development view names each test package under cmd/factory, and every cmd/factory test file the architecture docs cite exists", func(t *testing.T) {
		dev := readDoc(t, "docs/architecture/development-view.md")
		for _, p := range factoryTestPackages(t) {
			rel := strings.TrimPrefix(p, "github.com/GermanDZ/software-factory/")
			if !strings.Contains(dev, "`"+rel+"`") && !strings.Contains(dev, "`"+rel+"/`") {
				t.Errorf("the development view does not name %s", rel)
			}
		}
		cite := regexp.MustCompile("cmd/factory/[A-Za-z0-9_/]*_test\\.go")
		docs, _ := filepath.Glob(filepath.Join(root, "docs/architecture/*.md"))
		more, _ := filepath.Glob(filepath.Join(root, "docs/architecture/scenarios/*.md"))
		n := 0
		for _, d := range append(docs, more...) {
			b, err := os.ReadFile(d)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range cite.FindAllString(string(b), -1) {
				n++
				if _, err := os.Stat(filepath.Join(root, p)); err != nil {
					rel, _ := filepath.Rel(root, d)
					t.Errorf("%s cites %s, which does not exist", rel, p)
				}
			}
		}
		if n == 0 {
			t.Errorf("the architecture docs cite no cmd/factory test file")
		}
	})
}
