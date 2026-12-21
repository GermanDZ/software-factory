package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// slowPackages are the cmd/factory command-test packages make test-fast
// leaves out (T-069).
var slowPackages = []string{"claimtest", "gatetest", "mergetest", "prtest", "sessiontest", "statustest"}

// makeDry is make -s -n <target> run on this repository's Makefile.
func makeDry(t *testing.T, target string) string {
	t.Helper()
	cmd := exec.Command("make", "-s", "-n", target)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -s -n %s: %v\n%s", target, err, out)
	}
	return binUnwrapped(strings.TrimSpace(string(out)))
}

// binWrap is what make test's and make test-fast's recipes put around their
// go test since T-144 (D-243): a directory for the run's shared factory
// binary, made before and removed after, go test's exit kept.
const (
	binWrapHead = `b="$(mktemp -d "${TMPDIR:-/tmp}/factory-testbin.XXXXXX")"; export FACTORY_TEST_BIN_DIR="$b"; `
	binWrapTail = `; s=$?; rm -rf "${b:?}"; exit $s`
)

// binUnwrapped is each line of a dry run with binWrap taken off when the line
// carries both its ends, so the tests of go test's own command read it as
// they did before T-144; TestAcceptanceT144SharedBinary holds the wrapping.
func binUnwrapped(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, binWrapHead) && strings.HasSuffix(l, binWrapTail) {
			lines[i] = strings.TrimSuffix(strings.TrimPrefix(l, binWrapHead), binWrapTail)
		}
	}
	return strings.Join(lines, "\n")
}

func TestTestFast(t *testing.T) {
	t.Parallel()
	t.Run("T-069 AC-1: make test-fast runs every package but the six cmd/factory command-test packages, and make test and make check are unchanged", func(t *testing.T) {
		list := exec.Command("go", "list", "./...")
		list.Dir = root
		out, err := list.Output()
		if err != nil {
			t.Fatalf("go list: %v", err)
		}
		all := strings.Fields(string(out))
		slow := map[string]bool{}
		for _, p := range slowPackages {
			slow["github.com/GermanDZ/software-factory/cmd/factory/"+p] = true
		}
		var want []string
		found := 0
		for _, p := range all {
			if slow[p] {
				found++
				continue
			}
			want = append(want, p)
		}
		if found != len(slowPackages) {
			t.Fatalf("go list holds %d of the six command-test packages, want all six:\n%s", found, out)
		}

		fast := makeDry(t, "test-fast")
		if strings.Count(fast, "\n") != 0 {
			t.Fatalf("make -s -n test-fast prints more than one command:\n%s", fast)
		}
		// T-109: go test runs under nice -n 10 with -p and -parallel.
		f := strings.Fields(fast)
		if len(f) < 10 || strings.Join(f[:6], " ") != "nice -n 10 go test -count=1" || f[6] != "-p" || f[8] != "-parallel" {
			t.Fatalf("make -s -n test-fast = %q, want nice -n 10 go test -count=1 -p <n> -parallel <m> <packages>", fast)
		}
		got := append([]string(nil), f[10:]...)
		sort.Strings(got)
		sort.Strings(want)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("make test-fast's packages:\n%s\nwant go list ./... minus the six:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		for _, p := range got {
			if slow[p] {
				t.Errorf("make test-fast runs %s", p)
			}
		}

		if got := makeDry(t, "test"); !regexp.MustCompile(`^nice -n 10 go test -count=1 -p \d+ -parallel \d+ \./\.\.\.$`).MatchString(got) {
			t.Errorf("make -s -n test = %q, want go test -count=1 ./... (under nice -n 10 with -p and -parallel, T-109)", got)
		}
		// T-113: make check runs the race detector between test and build.
		want3 := makeDry(t, "lint") + "\n" + makeDry(t, "test") + "\n" + makeDry(t, "test-race") + "\n" + makeDry(t, "build")
		if got := makeDry(t, "check"); got != want3 {
			t.Errorf("make -s -n check =\n%s\nwant lint, test, test-race, build:\n%s", got, want3)
		}
	})

	t.Run("T-069 AC-2: docs/process.md names make test-fast as the loop while working and make check before pushing, and CLAUDE.md's commands name make test-fast", func(t *testing.T) {
		read := func(name string) string {
			b, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		// A sentence: text up to a full stop followed by a space or line end.
		sentences := regexp.MustCompile(`[^.]*(?:\.[^\s.][^.]*)*\.(?:\s|$)`)
		has := func(doc, cmd, when string) bool {
			for _, s := range sentences.FindAllString(doc, -1) {
				if strings.Contains(s, "`"+cmd+"`") && strings.Contains(strings.ToLower(s), when) {
					return true
				}
			}
			return false
		}
		process := read("docs/process.md")
		if !has(process, "make test-fast", "while working") {
			t.Error("docs/process.md has no sentence naming `make test-fast` as the loop while working")
		}
		if !has(process, "make check", "before pushing") {
			t.Error("docs/process.md has no sentence naming `make check` as what runs before pushing")
		}
		var commands string
		for _, l := range strings.Split(read("CLAUDE.md"), "\n") {
			if strings.HasPrefix(l, "Commands:") {
				commands = l
			}
		}
		if !strings.Contains(commands, "`make test-fast`") {
			t.Errorf("CLAUDE.md's Commands: line does not name `make test-fast`: %q", commands)
		}
	})
}
