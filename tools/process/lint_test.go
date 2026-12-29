package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// offlineGo is the environment a lint run gets here: the module proxy off
// and go.mod read-only, so a staticcheck that is not pinned in go.mod fails
// instead of fetching (T-113). lintTreeLocked downloads the pinned modules first,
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

// lintInputs lists the files make lint reads, relative to the repository's
// root (T-144): every .go file git lists as tracked or untracked and not
// ignored, every go.mod and go.sum (a nested module's included, so its files
// stay out of this one), the Makefile, and each file a package embeds, its
// tests' included. About 560 files where the whole checkout holds 2,500.
func lintInputs(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "-co", "--exclude-standard").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		base := filepath.Base(rel)
		if strings.HasSuffix(rel, ".go") || base == "go.mod" || base == "go.sum" || rel == "Makefile" {
			files = append(files, rel)
		}
	}
	list := exec.Command("go", "list", "-f", `{{$d := .Dir}}{{range .EmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestEmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .XTestEmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}`, "./...")
	list.Dir = root
	emb, err := list.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range strings.Fields(string(emb)) {
		if f, err = filepath.EvalSymlinks(f); err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(abs, f)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, rel)
	}
	return files
}

// copyInputs copies lintInputs into dst: the tree make lint reads, without
// its .git, bin/ or any file make lint does not read.
func copyInputs(t *testing.T, dst string) {
	t.Helper()
	for _, rel := range lintInputs(t) {
		// A file deleted in the working tree, or a symlink, is not copied.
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
		if err := testbin.WriteFile(p, b, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
}

var (
	lintMu  sync.Mutex
	lintDir string
	lintOut string
	lintErr error
	lintRan bool
)

// lintTreeLocked is the one copy of make lint's inputs a test process
// makes, the first time a test asks; lintMu is held. TestMain removes it.
func lintTreeLocked(t *testing.T) string {
	t.Helper()
	if lintDir == "" {
		// A cold module cache is filled here, online, with every module
		// go.mod requires (staticcheck's, and deadcode's
		// golang.org/x/telemetry), whichever test asks first; every run on
		// the copy is offline (offlineGo).
		dl := exec.Command("go", "mod", "download")
		dl.Dir = root
		if out, err := dl.CombinedOutput(); err != nil {
			t.Fatalf("go mod download: %v\n%s", err, out)
		}
		d, err := os.MkdirTemp("", "process-lint-")
		if err != nil {
			t.Fatal(err)
		}
		copyInputs(t, d)
		lintDir = d
	}
	return lintDir
}

// lintThisTree runs make lint once per test process on the copy of this
// tree's inputs; a second asker reads the first's output and creates no file
// (T-144 AC-2).
func lintThisTree(t *testing.T, env []string) (string, error) {
	t.Helper()
	lintMu.Lock()
	defer lintMu.Unlock()
	dir := lintTreeLocked(t)
	if !lintRan {
		lintOut, lintErr = runIn(dir, env, "make", "lint")
		lintRan = true
	}
	return lintOut, lintErr
}

// lintEdited runs check on the same copy with files (paths relative to the
// tree, and their contents) added, for a test that expects another result
// than this tree's; the files are removed after. One test at a time holds
// the copy, so the lint tests make one copy a process, not one a test
// (T-144 AC-2).
func lintEdited(t *testing.T, files map[string]string, check func(dir string)) {
	t.Helper()
	lintMu.Lock()
	defer lintMu.Unlock()
	dir := lintTreeLocked(t)
	for p, src := range files {
		path := filepath.Join(dir, p)
		defer os.Remove(path)
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check(dir)
}

// lintCleanup removes the lint tests' copy.
func lintCleanup() {
	if lintDir != "" {
		os.RemoveAll(lintDir)
	}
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
			if out, err := lintThisTree(t, env); err != nil {
				t.Fatalf("make lint on this tree: %v\n%s", err, out)
			}
		})

		t.Run("an unused function", func(t *testing.T) {
			t.Parallel()
			src := "package items\n\nfunc t113Unused() int { return 1 }\n"
			lintEdited(t, map[string]string{"internal/items/t113_unused.go": src}, func(dir string) {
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
