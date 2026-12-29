package process

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// helperFile holds testbin.WriteFile, the one place that hands os.WriteFile
// an executable's mode (BUG-056).
const helperFile = "internal/testbin/writefile.go"

// mayBeExecutable reports whether a file mode, as written in the source, has
// an execute bit. A mode that is not a constant expression of literals (a
// parameter, the mode of a copied file) may have one.
func mayBeExecutable(mode ast.Expr) bool {
	tv, err := types.Eval(token.NewFileSet(), nil, token.NoPos, types.ExprString(mode))
	if err != nil || tv.Value == nil {
		return true
	}
	n, ok := constant.Int64Val(constant.ToInt(tv.Value))
	return !ok || n&0o111 != 0
}

// osCall is the name of the os function a call calls, or "".
func osCall(c *ast.CallExpr) string {
	if s, ok := c.Fun.(*ast.SelectorExpr); ok {
		if x, ok := s.X.(*ast.Ident); ok && x.Name == "os" {
			return s.Sel.Name
		}
	}
	return ""
}

// ifDir reports whether a statement is an if whose body runs only for a
// directory: its condition is, or requires with &&, a call of IsDir.
func ifDir(s *ast.IfStmt) bool {
	var is func(e ast.Expr) bool
	is = func(e ast.Expr) bool {
		switch e := e.(type) {
		case *ast.ParenExpr:
			return is(e.X)
		case *ast.BinaryExpr:
			return e.Op == token.LAND && (is(e.X) || is(e.Y))
		case *ast.CallExpr:
			f, ok := e.Fun.(*ast.SelectorExpr)
			return ok && f.Sel.Name == "IsDir"
		}
		return false
	}
	return is(s.Cond)
}

// directories reads what a function shows to be a directory: the bodies that
// run only for one, and the expressions, as written, that it makes, walks,
// or joins another name to.
func directories(fn ast.Node) (bodies []*ast.BlockStmt, paths map[string]bool) {
	paths = map[string]bool{}
	ast.Inspect(fn, func(n ast.Node) bool {
		if s, ok := n.(*ast.IfStmt); ok && ifDir(s) {
			bodies = append(bodies, s.Body)
		}
		return true
	})
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if c, ok := n.Rhs[0].(*ast.CallExpr); ok {
				if f, ok := c.Fun.(*ast.SelectorExpr); ok && (f.Sel.Name == "TempDir" || f.Sel.Name == "MkdirTemp") {
					paths[types.ExprString(n.Lhs[0])] = true
				}
			}
		case *ast.CallExpr:
			name := types.ExprString(n.Fun)
			switch {
			case len(n.Args) == 0:
			case name == "filepath.Join":
				for _, a := range n.Args[:len(n.Args)-1] {
					paths[types.ExprString(a)] = true
				}
			case name == "filepath.WalkDir", name == "os.Mkdir", name == "os.MkdirAll", name == "os.ReadDir":
				paths[types.ExprString(n.Args[0])] = true
			case name == "append" && within(n, bodies):
				paths[types.ExprString(n.Args[0])+"[]"] = true
			}
		}
		return true
	})
	return bodies, paths
}

// within reports whether n is inside one of the bodies.
func within(n ast.Node, bodies []*ast.BlockStmt) bool {
	return slices.ContainsFunc(bodies, func(b *ast.BlockStmt) bool { return b.Pos() <= n.Pos() && n.End() <= b.End() })
}

// isDirectory reports whether a path is one of paths: itself, an element of
// a slice of directories, or a join whose last name another join goes on
// from.
func isDirectory(p ast.Expr, paths map[string]bool) bool {
	if paths[types.ExprString(p)] {
		return true
	}
	switch p := p.(type) {
	case *ast.IndexExpr:
		return paths[types.ExprString(p.X)+"[]"]
	case *ast.CallExpr:
		if len(p.Args) > 0 && types.ExprString(p.Fun) == "filepath.Join" {
			return paths[types.ExprString(p.Args[len(p.Args)-1])]
		}
	}
	return false
}

// execWrites lists, as file:line and what is there, each place in one Go
// file that writes an executable file itself: an os.WriteFile whose mode is
// or may be executable, or an os.Chmod to such a mode of anything the
// function around it does not show to be a directory. The source is all it
// reads, so a new way to name a directory is reported until directories
// knows it, and a program is never passed for lack of a clue.
func execWrites(t *testing.T, root, rel string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(root, rel), nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, d := range f.Decls {
		bodies, paths := directories(d)
		ast.Inspect(d, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch name := osCall(c); {
			case name == "WriteFile" && len(c.Args) == 3 && mayBeExecutable(c.Args[2]),
				name == "Chmod" && len(c.Args) == 2 && mayBeExecutable(c.Args[1]) && !within(c, bodies) && !isDirectory(c.Args[0], paths):
				found = append(found, fmt.Sprintf("%s:%d: os.%s with mode %s", rel, fset.Position(c.Pos()).Line, name, types.ExprString(c.Args[len(c.Args)-1])))
			}
			return true
		})
	}
	return found
}

// testCode lists the repository's Go files that only tests run: every
// _test.go file, whatever system it builds on, and every file of a package
// no program of the module is built from. Untracked files count, so a new
// one is read before it is committed; testdata does not.
func testCode(t *testing.T) []string {
	t.Helper()
	built := map[string]bool{}
	mains := strings.Fields(goCmd(t, "list", "-f", `{{if eq .Name "main"}}{{.ImportPath}}{{end}}`, "./..."))
	for _, p := range strings.Fields(goCmd(t, append([]string{"list", "-deps"}, mains...)...)) {
		built[p] = true
	}
	cmd := exec.Command("git", "ls-files", "-z", "-co", "--exclude-standard", "--", "*.go")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if strings.Contains(rel, "testdata/") || !strings.HasSuffix(rel, "_test.go") && built[path.Join(module, path.Dir(rel))] {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, rel)); err == nil { // not deleted in the working tree
			files = append(files, rel)
		}
	}
	return files
}

func TestExecutablesAreWrittenByTheHelper(t *testing.T) {
	t.Parallel()

	t.Run("BUG-056 AC-2: both forms are named with file and line in a seeded example, and nothing else in it", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		// Each line that writes an executable ends in "// named".
		seed := `package seed

func literal(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil { // named
		t.Fatal(err)
	}
	os.WriteFile(fake, []byte(script), 0700) // named
	os.WriteFile(fake, []byte(script), 0o644|0o100) // named
	os.WriteFile(fake, []byte(script), os.ModePerm) // named
	os.WriteFile(fake, []byte(script), 0o644)
	os.WriteFile(fake, []byte(script), 0o600|0o044)
	testbin.WriteFile(fake, []byte(script), 0o755)
}

func parameter(p string, mode os.FileMode) {
	os.WriteFile(p, nil, mode) // named
}

func copied(p string, info os.FileInfo) {
	os.WriteFile(p, nil, info.Mode().Perm()) // named
	os.Chmod(p, info.Mode().Perm()) // named
}

func afterwards(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gh"), nil, 0o644)
	os.Chmod(filepath.Join(dir, "gh"), 0o755) // named
	os.Chmod(filepath.Join(dir, "gh"), 0o644)
}

func afterAWrapper(t *testing.T, bin string) {
	write(t, bin, "gh", script)
	write(t, bin, "usage", script)
	for _, p := range []string{"gh", "usage"} {
		os.Chmod(filepath.Join(bin, p), 0o755) // named
	}
	claude := filepath.Join(bin, "claude")
	write(t, bin, "claude", script)
	_ = os.Chmod(claude, 0o555) // named
}

func notADirectory(p string, d fs.DirEntry) {
	if !d.IsDir() {
		os.Chmod(p, 0o755) // named
	}
}

func onDirectories(t *testing.T, top string) {
	tmp := t.TempDir()
	os.Chmod(tmp, 0o755)
	os.Chmod(top, 0o755)
	var dirs []string
	filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			os.Chmod(p, 0o755)
			dirs = append(dirs, p)
		}
		return nil
	})
	os.Chmod(dirs[0], 0o555)
	other := filepath.Join(top, "other")
	write(t, filepath.Join(other, "case.md"), "x")
	os.Chmod(other, 0o755)
	write(t, filepath.Join(top, "aa", "entry"), "x")
	os.Chmod(filepath.Join(tmp, "aa"), 0o555)
}
`
		if err := os.WriteFile(filepath.Join(dir, "seed_test.go"), []byte(seed), 0o644); err != nil {
			t.Fatal(err)
		}
		var want []string
		for i, l := range strings.Split(seed, "\n") {
			if strings.HasSuffix(l, "// named") {
				want = append(want, fmt.Sprintf("seed_test.go:%d:", i+1))
			}
		}
		var got []string
		for _, w := range execWrites(t, dir, "seed_test.go") {
			at, _, _ := strings.Cut(w, " ")
			got = append(got, at)
		}
		if !slices.Equal(got, want) {
			t.Errorf("named %q\nwant  %q", got, want)
		}
	})

	t.Run("BUG-056 AC-2: no test code or test-only package of the repository writes an executable file itself", func(t *testing.T) {
		t.Parallel()
		files := testCode(t)
		// The two kinds of file, and the helper, are in what is read.
		for _, f := range []string{"internal/runner/split_test.go", "internal/testbin/writefile_linux_test.go", "cmd/factory/internal/factorytest/tools.go", helperFile} {
			if !slices.Contains(files, f) {
				t.Errorf("%s is not among the %d files read", f, len(files))
			}
		}
		if slices.Contains(files, "internal/runner/runner.go") {
			t.Error("the engine's runner.go is read as test code")
		}
		for _, f := range files {
			if f == helperFile {
				continue
			}
			for _, w := range execWrites(t, root, f) {
				t.Errorf("%s: a test writes an executable with testbin.WriteFile and its mode, or Linux may refuse to run it with \"text file busy\" (BUG-056)", w)
			}
		}
	})
}
