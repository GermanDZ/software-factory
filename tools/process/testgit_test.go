package process

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The names this test looks for are built, not written, so this file is
// not itself a place that sets them.
var (
	gitGlobalVar   = "GIT_CONFIG_" + "GLOBAL"
	gitNoSystemVar = "GIT_CONFIG_" + "NOSYSTEM"
)

// hostileConfigFiles are the two places that point the global git config at
// one of their own on purpose (T-068 AC-3): gitfixture's test that the base
// ignores the process's, and the test named T-068 AC-2.
var hostileConfigFiles = map[string]bool{
	"internal/gitfixture/gitfixture_test.go": true,
	"tools/process/testgithostile_test.go":   true,
}

// testOnlyPackages are the packages tests import to run git, beside the
// helper; a package whose tests import one runs git through it.
var testOnlyPackages = map[string]bool{
	module + "/internal/gitfixture":              true,
	module + "/cmd/factory/internal/factorytest": true,
}

// goPkg is one package of the module, as go list reads it.
type goPkg struct {
	ImportPath, Dir                    string
	GoFiles, TestGoFiles, XTestGoFiles []string
	TestImports, XTestImports          []string
}

// modulePackages lists the module's packages with their files and their
// tests' imports.
func modulePackages(t *testing.T) []goPkg {
	t.Helper()
	var pkgs []goPkg
	sep := "\x1f"
	f := strings.Join([]string{"{{.ImportPath}}", "{{.Dir}}", `{{join .GoFiles ","}}`, `{{join .TestGoFiles ","}}`, `{{join .XTestGoFiles ","}}`, `{{join .TestImports ","}}`, `{{join .XTestImports ","}}`}, sep)
	for _, line := range strings.Split(strings.TrimSpace(goCmd(t, "list", "-f", f, "./...")), "\n") {
		c := strings.Split(line, sep)
		if len(c) != 7 {
			t.Fatalf("go list line %q", line)
		}
		list := func(s string) []string {
			if s == "" {
				return nil
			}
			return strings.Split(s, ",")
		}
		pkgs = append(pkgs, goPkg{c[0], c[1], list(c[2]), list(c[3]), list(c[4]), list(c[5]), list(c[6])})
	}
	return pkgs
}

// startsGit reports whether a file starts git: it holds the string literal
// "git", which every exec.Command, sh or git helper of the tests passes.
func startsGit(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
			if s, err := strconv.Unquote(l.Value); err == nil && s == "git" {
				found = true
			}
		}
		return !found
	})
	return found
}

// callsIn reports whether the function named fn in f calls one of calls
// (each "pkg.Func").
func callsIn(f *ast.File, fn string, calls ...string) bool {
	found := false
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || fd.Name.Name != fn || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if ce, ok := n.(*ast.CallExpr); ok {
				if se, ok := ce.Fun.(*ast.SelectorExpr); ok {
					if id, ok := se.X.(*ast.Ident); ok {
						for _, c := range calls {
							if id.Name+"."+se.Sel.Name == c {
								found = true
							}
						}
					}
				}
			}
			return !found
		})
	}
	return found
}

// unwired lists the packages whose tests start git, themselves or through a
// test-only package, and whose TestMain does not take the environment from
// internal/testgit (testgit.Main or testgit.Setup, or factorytest.Main,
// which calls it); and the test-only packages whose own git does not.
func unwired(t *testing.T, pkgs []goPkg) (runsGit, missing []string) {
	t.Helper()
	parse := func(dir, name string) *ast.File {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	for _, p := range pkgs {
		rel := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, module), "/")
		if p.ImportPath == module+"/internal/testgit" {
			continue
		}
		if testOnlyPackages[p.ImportPath] {
			// Its own code starts git or sets up the binary's tests; that
			// code takes the helper's environment.
			wired := false
			for _, name := range p.GoFiles {
				f := parse(p.Dir, name)
				if callsIn(f, "build", "testgit.Env") || callsIn(f, "gitRun", "testgit.Env") || callsIn(f, "Main", "testgit.Setup", "testgit.Main") {
					wired = true
				}
			}
			runsGit = append(runsGit, rel)
			if !wired {
				missing = append(missing, rel)
			}
			continue
		}
		git := false
		for _, imp := range append(append([]string{}, p.TestImports...), p.XTestImports...) {
			if testOnlyPackages[imp] {
				git = true
			}
		}
		wired := false
		for _, name := range append(append([]string{}, p.TestGoFiles...), p.XTestGoFiles...) {
			f := parse(p.Dir, name)
			git = git || startsGit(f)
			wired = wired || callsIn(f, "TestMain", "testgit.Main", "testgit.Setup", "factorytest.Main")
		}
		if !git {
			continue
		}
		runsGit = append(runsGit, rel)
		if !wired {
			missing = append(missing, rel)
		}
	}
	return runsGit, missing
}

func TestEveryGitTestTakesTheSharedConfig(t *testing.T) {
	t.Parallel()
	t.Run("T-068 AC-3: every package whose tests start git or the factory binary takes its environment from internal/testgit, and no file outside it isolates git's config itself", func(t *testing.T) {
		runsGit, missing := unwired(t, modulePackages(t))
		// The scan finds the packages known to run git; a scan that found
		// none would pass any tree.
		found := map[string]bool{}
		for _, p := range runsGit {
			found[p] = true
		}
		for _, want := range []string{"internal/state", "internal/runner", "internal/items", "internal/brief", "internal/tools", "internal/gitcat", "internal/dashboard", "internal/gitfixture", "cmd/factory/internal/factorytest", "cmd/factory/claimtest", "tools/bench", "tools/process"} {
			if !found[want] {
				t.Errorf("the scan does not count %s among the packages whose tests run git", want)
			}
		}
		for _, p := range missing {
			t.Errorf("%s runs git in its tests and does not take its environment from internal/testgit (call testgit.Main in its TestMain)", p)
		}

		var files []string
		for _, f := range gitLines(t, "ls-files", "-co", "--exclude-standard", "--", "*.go") {
			if strings.HasPrefix(f, "internal/testgit/") || strings.Contains("/"+f, "/testdata/") {
				continue
			}
			files = append(files, f)
		}
		sort.Strings(files)
		if len(files) < 50 {
			t.Fatalf("read %d Go files, too few to be the module", len(files))
		}
		for _, f := range files {
			b, err := os.ReadFile(filepath.Join(root, f))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), gitNoSystemVar) {
				t.Errorf("%s sets %s itself; take testgit.Env or testgit.Main", f, gitNoSystemVar)
			}
			if strings.Contains(string(b), gitGlobalVar) && !hostileConfigFiles[f] {
				t.Errorf("%s sets %s itself; take testgit.Env or testgit.Main", f, gitGlobalVar)
			}
		}
	})
}
