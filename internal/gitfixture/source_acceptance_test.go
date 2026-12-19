package gitfixture

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// T-143's acceptance test for AC-2, written before the build from the item
// and its plan: only internal/gitfixture's non-test code starts git init or
// git clone in the module's test code, and every git init it runs passes
// --template=.

// t143Exempt are the files AC-2 lets start a repository themselves: the
// fixture's own (its non-test files and its tests, which test repository
// building itself) and testgit's test, which proves the hostile config bites.
func t143Exempt(rel string) bool {
	rel = filepath.ToSlash(rel)
	return strings.HasPrefix(rel, "internal/gitfixture/") || rel == "internal/testgit/testgit_test.go"
}

// t143TestOnly are the test-only packages whose non-test files AC-2 scans
// beside every _test.go file.
var t143TestOnly = []string{"cmd/factory/internal/factorytest/", "internal/testgit/"}

// t143Shell is a shell line starting git init or git clone, as a fake
// session's script or a sh -c line would hold it.
var t143Shell = regexp.MustCompile(`\bgit\s+(-C\s+\S+\s+)?((-c|--git-dir|--work-tree)[\s=]\S+\s+)*(init|clone)\b`)

// t143MessageFlags are the git flags whose next argument is a commit
// message, so an "init" after one is no git init.
var t143MessageFlags = map[string]bool{"-m": true, "-qm": true, "-am": true, "-mq": true, "--message": true}

// t143Report are the calls whose string arguments are a message for a
// person (a failure, a log line), never a command.
var t143Report = map[string]bool{
	"Fatal": true, "Fatalf": true, "Error": true, "Errorf": true, "Log": true, "Logf": true,
	"Skip": true, "Skipf": true,
}

// t143Hit is one place a scanned file starts git init or git clone.
type t143Hit struct {
	pos  string
	what string
}

// t143ModuleRoot is the directory holding the module's go.mod, found up
// from the package's own directory.
func t143ModuleRoot(t *testing.T) string {
	t.Helper()
	d, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		up := filepath.Dir(d)
		if up == d {
			t.Fatal("no go.mod above the package's directory")
		}
		d = up
	}
}

// t143Files lists, repository-relative, the Go files of the module under
// root: no testdata, vendor, dot directory or nested module.
func t143Files(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if p != root {
				if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") && d.Type().IsRegular() {
			rel, _ := filepath.Rel(root, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	return files
}

// t143Scanned says whether AC-2 holds rel to the rule: every _test.go file
// and the non-test files of the test-only packages, the exempt ones aside.
func t143Scanned(rel string) bool {
	if t143Exempt(rel) {
		return false
	}
	if strings.HasSuffix(rel, "_test.go") {
		return true
	}
	for _, p := range t143TestOnly {
		if strings.HasPrefix(rel, p) && !strings.Contains(strings.TrimPrefix(rel, p), "/") {
			return true
		}
	}
	return false
}

// t143Str is lit's string value, or false when lit is no string literal.
func t143Str(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return s, true
}

// t143FuncName is the name a call calls: Fatalf for t.Fatalf, run for run.
func t143FuncName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// t143Args finds, in one argument list or one composite literal's
// elements, each "init" or "clone" that is a git argument: a string literal
// standing as an argument or element, not the message after a commit's
// message flag.
func t143Args(fset *token.FileSet, rel string, list []ast.Expr) []t143Hit {
	var hits []t143Hit
	for i, e := range list {
		s, ok := t143Str(e)
		if !ok || (s != "init" && s != "clone") {
			continue
		}
		if i > 0 {
			if prev, ok := t143Str(list[i-1]); ok && t143MessageFlags[prev] {
				continue
			}
		}
		p := fset.Position(e.Pos())
		hits = append(hits, t143Hit{fmt.Sprintf("%s:%d", rel, p.Line), `"` + s + `" as a git argument`})
	}
	return hits
}

// t143Scan returns every place in the file at path (rel to the module's
// root) that starts git init or git clone: a "init" or "clone" argument of
// a call or element of a list, or a string literal holding a shell line
// `git init` or `git clone`, outside a message for a person or a subtest's
// name.
func t143Scan(t *testing.T, path, rel string) []t143Hit {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	var hits []t143Hit
	// Literals that are a message or a subtest's name, which no shell runs.
	quiet := map[ast.Expr]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			name := t143FuncName(n)
			if t143Report[name] {
				for _, a := range n.Args {
					quiet[a] = true
				}
				return true
			}
			args := n.Args
			// A helper that commits takes its message as a bare argument, and a
			// path joined under a directory may be named clone: neither starts
			// a repository.
			if strings.Contains(strings.ToLower(name), "commit") || name == "Join" {
				return true
			}
			if name == "Run" && len(args) > 0 {
				quiet[args[0]] = true
				args = args[1:]
			}
			hits = append(hits, t143Args(fset, rel, args)...)
		case *ast.CompositeLit:
			hits = append(hits, t143Args(fset, rel, n.Elts)...)
		}
		return true
	})
	ast.Inspect(f, func(n ast.Node) bool {
		e, ok := n.(ast.Expr)
		if !ok || quiet[e] {
			return !ok || !quiet[e]
		}
		s, ok := t143Str(e)
		if !ok {
			return true
		}
		if m := t143Shell.FindString(s); m != "" {
			p := fset.Position(e.Pos())
			hits = append(hits, t143Hit{fmt.Sprintf("%s:%d", rel, p.Line), fmt.Sprintf("the shell line %q", m)})
		}
		return true
	})
	return hits
}

// t143ScanModule scans every file AC-2 holds to the rule under root.
func t143ScanModule(t *testing.T, root string) []t143Hit {
	t.Helper()
	var hits []t143Hit
	for _, rel := range t143Files(t, root) {
		if t143Scanned(rel) {
			hits = append(hits, t143Scan(t, filepath.Join(root, rel), rel)...)
		}
	}
	return hits
}

// t143Untemplated returns each git init in the fixture's non-test files
// whose function passes no --template.
func t143Untemplated(t *testing.T, root string) (inits int, bad []t143Hit) {
	t.Helper()
	dir := filepath.Join(root, "internal", "gitfixture")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, ent := range ents {
		name := ent.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		rel := "internal/gitfixture/" + name
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			templated := false
			var found []t143Hit
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				var list []ast.Expr
				switch n := n.(type) {
				case *ast.CallExpr:
					list = n.Args
				case *ast.CompositeLit:
					list = n.Elts
				case *ast.BasicLit:
					if s, ok := t143Str(n); ok && strings.HasPrefix(s, "--template") {
						templated = true
					}
					return true
				default:
					return true
				}
				for _, h := range t143Args(fset, rel, list) {
					if strings.HasPrefix(h.what, `"init"`) {
						found = append(found, h)
					}
				}
				for _, e := range list {
					if s, ok := t143Str(e); ok && t143Shell.MatchString(s) && strings.Contains(s, "init") {
						p := fset.Position(e.Pos())
						found = append(found, t143Hit{fmt.Sprintf("%s:%d", rel, p.Line), "a shell git init"})
					}
				}
				return true
			})
			inits += len(found)
			if !templated {
				for _, h := range found {
					h.what = "git init with no --template= in " + fn.Name.Name
					bad = append(bad, h)
				}
			}
		}
	}
	return inits, bad
}

func TestAcceptanceT143Source(t *testing.T) {
	t.Parallel()
	t.Run("T-143 AC-2: only internal/gitfixture's non-test files start git init or git clone in the module's test code (factorytest, testgit's non-test files, every other _test.go file and tools/* tests are held to it, gitfixture's own tests and internal/testgit/testgit_test.go exempt), the scan names each offender's file and line, and every git init the fixture runs passes --template=", func(t *testing.T) {
		t.Parallel()

		// The scan finds what it must and passes what it must, on planted
		// files, so a clean module is a clean scan, not a blind one.
		plant := t.TempDir()
		write := func(rel, body string) {
			t.Helper()
			p := filepath.Join(plant, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("go.mod", "module example.com/plant\n\ngo 1.22\n")
		write("a/a_test.go", "package a\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {\n\t_ = exec.Command(\"git\", \"init\", \"-q\")\n\t_ = []string{\"clone\", \"-q\", \"o\", \"w\"}\n\t_ = exec.Command(\"sh\", \"-c\", \"cd x && git -C y clone -q o w\")\n}\n")
		write("b/b_test.go", "package b\n\nimport (\n\t\"os/exec\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestB(t *testing.T) {\n\t_ = exec.Command(\"git\", \"commit\", \"-qm\", \"init\")\n\t_ = exec.Command(\"git\", \"commit\", \"-m\", \"clone\")\n\t_ = `{\"type\":\"system\",\"subtype\":\"init\"}`\n\tcommit(\"init\")\n\tr.commit(1, \"init\")\n\t_ = filepath.Join(\"d\", \"clone\")\n\tt.Run(\"clone\", func(t *testing.T) {})\n\tif false {\n\t\tt.Fatalf(\"git init: %v\", nil)\n\t}\n}\n\nfunc commit(string) {}\n\ntype rr struct{}\n\nfunc (rr) commit(int, string) {}\n\nvar r rr\n")
		write("b/b.go", "package b\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"git\", \"init\")\n")
		write("internal/gitfixture/g_test.go", "package gitfixture\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"git\", \"init\")\n")
		write("internal/testgit/testgit_test.go", "package testgit\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"git\", \"init\")\n")
		write("internal/testgit/env.go", "package testgit\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"git\", \"clone\")\n")
		write("cmd/factory/internal/factorytest/claim.go", "package factorytest\n\nfunc g(...string) {}\n\nfunc f() { g(\"x\", \"init\", \"-q\", \"--bare\") }\n")
		write("tools/x/testdata/t_test.go", "package t\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"git\", \"init\")\n")
		got := map[string]bool{}
		for _, h := range t143ScanModule(t, plant) {
			got[h.pos] = true
		}
		want := []string{"a/a_test.go:9", "a/a_test.go:10", "a/a_test.go:11", "internal/testgit/env.go:5", "cmd/factory/internal/factorytest/claim.go:5"}
		for _, w := range want {
			if !got[w] {
				t.Errorf("the scan missed the planted git init or clone at %s; it found %v", w, got)
			}
		}
		if len(got) != len(want) {
			t.Errorf("the scan found %d places, want exactly %v: %v (a commit message, a JSON string, a subtest's name, a failure message, a non-test file outside the test-only packages, the exempt files and testdata are no git init)", len(got), want, got)
		}

		root := t143ModuleRoot(t)
		if hits := t143ScanModule(t, root); len(hits) > 0 {
			sort.Slice(hits, func(i, j int) bool { return hits[i].pos < hits[j].pos })
			var b strings.Builder
			for _, h := range hits {
				fmt.Fprintf(&b, "\n  %s: %s", h.pos, h.what)
			}
			t.Errorf("%d places start git init or git clone themselves instead of asking internal/gitfixture:%s", len(hits), b.String())
		}

		inits, bad := t143Untemplated(t, root)
		if inits == 0 {
			t.Errorf("internal/gitfixture's non-test files run no git init; the shared fixture must build the repositories")
		}
		for _, h := range bad {
			t.Errorf("%s: %s", h.pos, h.what)
		}
	})
}
