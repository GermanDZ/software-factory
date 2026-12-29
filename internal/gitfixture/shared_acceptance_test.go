package gitfixture

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// T-143's acceptance test for AC-3, written before the build from the item
// and its plan. The plan names the shared fixture's read-only ask
// gitfixture.Shared(t, key, build), built once per key per process like
// Built, and keeps Built (or its new name Own) as the writer's ask. Neither
// a reader's ask exists on the base, so this file cannot call it and still
// compile there: it runs the package's own test binary, with the child test
// below added through go test -overlay, in a TMPDIR of its own. The child
// calls the asks through reflect, so a builder taking testing.TB or
// *testing.T fits.

// t143Child is the test the overlay adds to the package. WRITER is replaced
// with the writer's ask, Own when the package declares it, else Built.
const t143Child = `package gitfixture

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// t143cAsk calls ask(t, key, build) whatever testing type build takes.
func t143cAsk(t *testing.T, ask any, key string, build func(testing.TB) string) string {
	t.Helper()
	fn := reflect.ValueOf(ask)
	ft := fn.Type()
	if ft.NumIn() != 3 || ft.In(1).Kind() != reflect.String || ft.In(2).Kind() != reflect.Func || ft.NumOut() != 1 || ft.Out(0).Kind() != reflect.String {
		t.Fatalf("the ask is %v, want func(t, key string, build func(t) string) string", ft)
	}
	bt := ft.In(2)
	b := reflect.MakeFunc(bt, func(args []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(build(args[0].Interface().(testing.TB)))}
	})
	return fn.Call([]reflect.Value{reflect.ValueOf(t), reflect.ValueOf(key), b})[0].String()
}

func t143cGit(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// t143cBuild is a fixture: the base's origin and clone with one file
// committed and pushed.
func t143cBuild(builds *int, file string) func(testing.TB) string {
	return func(tb testing.TB) string {
		*builds++
		dir := tb.TempDir()
		_, w := Copy(tb, dir, "main", "o.git", "w")
		if err := os.WriteFile(filepath.Join(w, file), []byte(file+"\n"), 0o644); err != nil {
			tb.Fatal(err)
		}
		t143cGit(tb, w, "add", "-A")
		t143cGit(tb, w, "commit", "-q", "-m", "add "+file)
		t143cGit(tb, w, "push", "-q", "origin", "main")
		return dir
	}
}

// t143cFiles is every path under root that is no directory.
func t143cFiles(root string) map[string]bool {
	got := map[string]bool{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got[p] = true
		}
		return nil
	})
	return got
}

// t143cFind is the directory under dir holding file in a git work tree.
func t143cFind(dir, file string) string {
	found := ""
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == file && found == "" {
			found = filepath.Dir(p)
		}
		return nil
	})
	return found
}

// t143cHolds says whether any repository under dir reaches a commit whose
// subject is subject, or holds file in a work tree.
func t143cHolds(t *testing.T, dir, subject, file string) bool {
	t.Helper()
	if t143cFind(dir, file) != "" {
		return true
	}
	hit := false
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if _, err := os.Stat(filepath.Join(p, "HEAD")); err != nil {
			return nil
		}
		if _, err := os.Stat(filepath.Join(p, "objects")); err != nil {
			return nil
		}
		out, err := exec.Command("git", "--git-dir", p, "log", "--all", "--format=%s").CombinedOutput()
		if err == nil && strings.Contains("\n"+string(out), "\n"+subject+"\n") {
			hit = true
		}
		return nil
	})
	return hit
}

func TestT143AC3Child(t *testing.T) {
	tmp := os.TempDir()

	// Readers.
	readerBuilds := 0
	readerBuild := t143cBuild(&readerBuilds, "shared.txt")
	var first, second string
	t.Run("first reader", func(t *testing.T) {
		first = t143cAsk(t, Shared, "T-143 AC-3 reader", readerBuild)
	})
	before := t143cFiles(tmp)
	t.Run("second reader", func(t *testing.T) {
		second = t143cAsk(t, Shared, "T-143 AC-3 reader", readerBuild)
	})
	after := t143cFiles(tmp)
	if first == "" || second != first {
		t.Errorf("two readers of one key got %q and %q, want the one same repository", first, second)
	}
	if readerBuilds != 1 {
		t.Errorf("the reader's fixture was built %d times for two asks, want once", readerBuilds)
	}
	var made []string
	for p := range after {
		if !before[p] {
			made = append(made, p)
		}
	}
	if len(made) > 0 {
		t.Errorf("the second reader's ask created %d files under TMPDIR, want none: %v", len(made), made)
	}
	if t143cFind(second, "shared.txt") == "" {
		t.Errorf("the shared repository at %q does not hold what its builder committed", second)
	}

	// Writers.
	writerBuilds := 0
	writerBuild := t143cBuild(&writerBuilds, "base.txt")
	var one, two string
	t.Run("first writer", func(t *testing.T) {
		one = t143cAsk(t, WRITER, "T-143 AC-3 writer", writerBuild)
		w := t143cFind(one, "base.txt")
		if w == "" {
			t.Fatalf("the writer's repository at %q holds no work tree with the builder's file", one)
		}
		if err := os.WriteFile(filepath.Join(w, "mine.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t143cGit(t, w, "add", "-A")
		t143cGit(t, w, "commit", "-q", "-m", "T-143 AC-3 the first writer's own")
		t143cGit(t, w, "push", "-q", "origin", "main")
		if !t143cHolds(t, one, "T-143 AC-3 the first writer's own", "mine.txt") {
			t.Fatalf("the first writer's commit is not in its own repository")
		}
	})
	t.Run("second writer", func(t *testing.T) {
		two = t143cAsk(t, WRITER, "T-143 AC-3 writer", writerBuild)
		if two == "" || two == one {
			t.Errorf("two writers of one key got %q and %q, want a repository each", one, two)
		}
		if t143cFind(two, "base.txt") == "" {
			t.Errorf("the second writer's repository at %q does not hold what its builder committed", two)
		}
		if t143cHolds(t, two, "T-143 AC-3 the first writer's own", "mine.txt") {
			t.Errorf("the second writer's repository at %q sees the first writer's commit", two)
		}
	})
	if t143cHolds(t, second, "T-143 AC-3 the first writer's own", "mine.txt") {
		t.Errorf("the shared readers' repository at %q sees a writer's commit", second)
	}
}
`

func TestAcceptanceT143Shared(t *testing.T) {
	t.Parallel()
	t.Run("T-143 AC-3: a test that asks the shared fixture for a repository it only reads gets the one copy every other such test in its process shares, the second ask creating no file under TMPDIR, and a test that asks for a repository it writes to gets its own, whose writes no other test sees", func(t *testing.T) {
		t.Parallel()
		pkg, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}

		// The writer's ask: Own when the build renamed Built, else Built.
		fset := token.NewFileSet()
		writer := "Built"
		ents, err := os.ReadDir(pkg)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			n := e.Name()
			if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(pkg, n), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "Own" {
					writer = "Own"
				}
			}
		}

		work := t.TempDir()
		child := filepath.Join(work, "child.go")
		if err := os.WriteFile(child, []byte(strings.Replace(t143Child, "WRITER", writer, -1)), 0o644); err != nil {
			t.Fatal(err)
		}
		overlay, err := json.Marshal(map[string]map[string]string{"Replace": {
			filepath.Join(pkg, "zz_t143_ac3_child_test.go"): child,
		}})
		if err != nil {
			t.Fatal(err)
		}
		ov := filepath.Join(work, "overlay.json")
		if err := os.WriteFile(ov, overlay, 0o644); err != nil {
			t.Fatal(err)
		}
		tmp, gotmp := filepath.Join(work, "tmp"), filepath.Join(work, "gotmp")
		for _, d := range []string{tmp, gotmp} {
			if err := os.Mkdir(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("go", "test", "-overlay", ov, "-count=1", "-v", "-run", "^TestT143AC3Child$", ".")
		cmd.Dir = pkg
		var env []string
		for _, e := range os.Environ() {
			if strings.HasPrefix(e, "TMPDIR=") || strings.HasPrefix(e, "GOTMPDIR=") || strings.HasPrefix(e, "GOFLAGS=") || strings.HasPrefix(e, "FACTORY_TEST_CHURN=") {
				continue
			}
			env = append(env, e)
		}
		cmd.Env = append(env, "TMPDIR="+tmp, "GOTMPDIR="+gotmp)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: TestT143AC3Child") {
			t.Errorf("the package's test binary with T-143 AC-3's child test (the shared fixture's reader ask gitfixture.Shared and the writer's %s): %v\n%s", writer, err, out)
		}
	})
}
