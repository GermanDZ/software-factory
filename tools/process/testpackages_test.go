package process

import (
	"encoding/json"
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

// t061Done is the commit that made T-061 done, or "" before it is. Once
// it is done, the checks below read that commit, not the tree: a later item
// moving or removing a test is that item's call.
func t061Done(t *testing.T) string {
	t.Helper()
	if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-061.md"); len(done) == 1 {
		return done[0]
	}
	return ""
}

// namesAt is testNames at rev, or in the working tree when rev is "",
// keyed by movedDir: a test that moved within cmd/factory keeps its key.
func namesAt(t *testing.T, rev string) map[string]bool {
	t.Helper()
	var names map[string]bool
	if rev == "" {
		names = testNames(t, notTestdata(gitLines(t, "ls-files", "-co", "--exclude-standard")), func(f string) ([]byte, error) {
			return os.ReadFile(filepath.Join(root, f))
		})
	} else {
		names = testNames(t, notTestdata(gitLines(t, "ls-tree", "-r", "--name-only", rev)), func(f string) ([]byte, error) {
			cmd := exec.Command("git", "show", rev+":"+f)
			cmd.Dir = root
			return cmd.Output()
		})
	}
	out := map[string]bool{}
	for n := range names {
		dir, name, _ := strings.Cut(n, ": ")
		out[movedDir(dir)+": "+name] = true
	}
	return out
}

// movedDir is the directory a test is keyed by: cmd/factory for any
// package under it, where T-061 moved them; the directory itself elsewhere.
func movedDir(dir string) string {
	if dir == "cmd/factory" || strings.HasPrefix(dir, "cmd/factory/") {
		return "cmd/factory"
	}
	return dir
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

// listed is the top-level tests go test -list names, keyed as namesAt.
func listed(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, l := range strings.Split(goCmd(t, "test", "-json", "-list", ".*", "./..."), "\n") {
		var e struct{ Action, Package, Output string }
		if json.Unmarshal([]byte(l), &e) != nil || e.Action != "output" || !topLevel.MatchString(strings.TrimSpace(e.Output)) {
			continue
		}
		dir := strings.TrimPrefix(strings.TrimPrefix(e.Package, module), "/")
		out[movedDir(dir)+": "+strings.TrimSpace(e.Output)] = true
	}
	return out
}

const module = "github.com/GermanDZ/software-factory"

var topLevel = regexp.MustCompile(`^Test[A-Za-z0-9_]*$`)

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
			if out := goCmd(t, "test", "-count=1", "-run", "^$", p); !regexp.MustCompile(`(?m)^ok\s+` + regexp.QuoteMeta(p) + `\s`).MatchString(out) {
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
		done := t061Done(t)
		now := namesAt(t, done)
		tops := now
		if done == "" {
			tops = listed(t)
		}
		var lost []string
		for n := range before {
			_, name, _ := strings.Cut(n, ": ")
			if topLevel.MatchString(name) && !tops[n] || !topLevel.MatchString(name) && !now[n] {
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
		done := t061Done(t)
		for c := range seen {
			id, ac, _ := strings.Cut(c, " ")
			args := []string{"grep", "-qE", state.CriterionPattern(id, ac)}
			if done != "" {
				args = append(args, done)
			}
			grep := exec.Command("git", append(args, "--", "*_test.go")...)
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
			rel := strings.TrimPrefix(p, module+"/")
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
