package process

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// beforeT060 is origin/main before T-060 changed the fixtures and the
// runner's tests.
const beforeT060 = "443c207ef9518fda7a068263e47c46aeb8ce176f"

// testNames reads the Go test files git lists and returns each top-level
// test and each t.Run name written as a string literal, keyed by package
// directory: "dir: name". read gives a file's source.
func testNames(t *testing.T, files []string, read func(string) ([]byte, error)) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	fset := token.NewFileSet()
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := read(f)
		if errors.Is(err, fs.ErrNotExist) {
			continue // deleted in the working tree: its names are lost
		}
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		dir := path.Dir(f)
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv == nil && strings.HasPrefix(n.Name.Name, "Test") && n.Name.Name != "TestMain" {
					names[dir+": "+n.Name.Name] = true
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Run" && len(n.Args) == 2 {
					if s, ok := stringLit(n.Args[0]); ok {
						names[dir+": "+s] = true
					}
				}
			}
			return true
		})
	}
	return names
}

func gitLines(t *testing.T, args ...string) []string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.Fields(string(out))
}

func TestNoTestIsLost(t *testing.T) {
	t.Parallel()
	t.Run("T-060 AC-4: every test and literal t.Run name origin/main declared before T-060 is still declared", func(t *testing.T) {
		before := testNames(t, gitLines(t, "ls-tree", "-r", "--name-only", beforeT060), func(f string) ([]byte, error) {
			cmd := exec.Command("git", "show", beforeT060+":"+f)
			cmd.Dir = root
			return cmd.Output()
		})
		// After T-060 is done, the tree at its done commit; before that, the
		// working tree. A later item removing a test is that item's call.
		var now map[string]bool
		if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-060.md"); len(done) == 1 {
			now = testNames(t, gitLines(t, "ls-tree", "-r", "--name-only", done[0]), func(f string) ([]byte, error) {
				cmd := exec.Command("git", "show", done[0]+":"+f)
				cmd.Dir = root
				return cmd.Output()
			})
		} else {
			now = testNames(t, gitLines(t, "ls-files", "-co", "--exclude-standard"), func(f string) ([]byte, error) {
				return os.ReadFile(filepath.Join(root, f))
			})
		}
		if len(before) < 200 {
			t.Fatalf("read %d names at %s, too few to be the suite", len(before), beforeT060)
		}
		for n := range before {
			if !now[n] {
				t.Errorf("lost: %s", n)
			}
		}
	})
}
