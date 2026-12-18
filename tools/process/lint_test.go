package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// offlineGo is the environment a lint run gets here: the module proxy off
// and go.mod read-only, so a staticcheck that is not pinned in go.mod fails
// instead of fetching (T-113). The test downloads the pinned module first,
// with the process's own proxy, as a first make lint on a machine does.
func offlineGo() []string {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "GOFLAGS=") || strings.HasPrefix(e, "GOPROXY=") || strings.HasPrefix(e, "GOWORK=") || strings.HasPrefix(e, "MAKEFLAGS=") || strings.HasPrefix(e, "GO=") {
			continue
		}
		env = append(env, e)
	}
	return append(env, "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOWORK=off")
}

// checkoutCopy copies the repository's tracked and untracked, not ignored,
// files into a new directory and returns it: the tree make lint reads,
// without its .git or bin/.
func checkoutCopy(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "-co", "--exclude-standard").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	dst := t.TempDir()
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		// A file deleted in the working tree, an untracked nested
		// repository (listed as dir/) or a symlink is not copied.
		info, err := os.Lstat(filepath.Join(root, rel))
		if os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular()) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

// goModTool reports whether go.mod names path as a tool, on a tool line of
// its own or inside a tool ( … ) block, as go get -tool writes either.
func goModTool(mod []byte, path string) bool {
	q := regexp.QuoteMeta(path)
	return regexp.MustCompile(`(?m)^tool `+q+`\s*$`).Match(mod) ||
		regexp.MustCompile(`(?m)^tool \([^)]*^\s*`+q+`\s*$`).Match(mod)
}

func runIn(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestLintStaticcheck(t *testing.T) {
	t.Parallel()

	t.Run("T-113 AC-1: make lint fails on a tree with an unused function, which go vet does not report, and passes on this tree", func(t *testing.T) {
		t.Parallel()
		env := offlineGo()
		// A cold module cache is filled once, online, with every module
		// go.mod requires, since make lint builds deadcode too (T-135);
		// every run below is offline.
		dl := exec.Command("go", "mod", "download")
		dl.Dir = root
		if out, err := dl.CombinedOutput(); err != nil {
			t.Fatalf("go mod download: %v\n%s", err, out)
		}

		// The version is pinned: go.mod names staticcheck as a tool and
		// requires its module at a version.
		mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		if !goModTool(mod, "honnef.co/go/tools/cmd/staticcheck") ||
			!regexp.MustCompile(`(?m)^\s*honnef\.co/go/tools v\d+\.\d+\.\d+\b`).Match(mod) {
			t.Fatalf("go.mod pins no staticcheck tool at a version:\n%s", mod)
		}

		t.Run("this tree", func(t *testing.T) {
			t.Parallel()
			if out, err := runIn(checkoutCopy(t), env, "make", "lint"); err != nil {
				t.Fatalf("make lint on this tree: %v\n%s", err, out)
			}
		})

		t.Run("an unused function", func(t *testing.T) {
			t.Parallel()
			dir := checkoutCopy(t)
			src := "package items\n\nfunc t113Unused() int { return 1 }\n"
			if err := os.WriteFile(filepath.Join(dir, "internal/items/t113_unused.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := runIn(dir, env, "go", "vet", "./internal/items"); err != nil {
				t.Fatalf("go vet reports the unused function, so it proves nothing about staticcheck: %v\n%s", err, out)
			}
			out, err := runIn(dir, env, "make", "lint")
			if err == nil {
				t.Fatalf("make lint passed on a tree with an unused function:\n%s", out)
			}
			if !strings.Contains(out, "internal/items/t113_unused.go:3:6: func t113Unused is unused (U1000)") {
				t.Errorf("make lint failed without staticcheck's U1000 on the function:\n%s", out)
			}
		})
	})
}

func TestGateRace(t *testing.T) {
	t.Parallel()
	t.Run("T-113 AC-2: make check runs go test -race once, over at least internal/runner and internal/state", func(t *testing.T) {
		t.Parallel()
		check := makeDryEnv(t, nil, "check")
		var race []string
		for _, line := range strings.Split(check, "\n") {
			if strings.Contains(line, " test ") && strings.Contains(" "+line+" ", " -race ") {
				race = append(race, line)
			}
		}
		if len(race) != 1 {
			t.Fatalf("make -s -n check runs go test -race %d times, want once:\n%s", len(race), check)
		}
		pkgs := map[string]bool{}
		for _, f := range strings.Fields(race[0]) {
			pkgs[strings.TrimPrefix(f, "github.com/GermanDZ/software-factory/")] = true
			pkgs[strings.TrimPrefix(f, "./")] = true
		}
		for _, want := range []string{"internal/runner", "internal/state"} {
			if !pkgs[want] && !pkgs["..."] {
				t.Errorf("make check's race run %q leaves out %s", race[0], want)
			}
		}
		if test := makeDryEnv(t, nil, "test"); strings.Contains(" "+test+" ", " -race ") {
			t.Errorf("make test runs -race too, so make check runs it twice: %q", test)
		}
	})
}
