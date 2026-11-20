package process

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// runnerSerial lists the top-level tests of internal/runner that run
// alone, each because it, or a helper it calls, sets a variable the runner
// itself reads (the pace tests) or one the adopt flow's gh and scripts read
// (the adopt tests), which Runner.Env does not reach (T-060).
var runnerSerial = []string{
	"TestARunInterruptedBetweenSessions",
	"TestAdopt",
	"TestEveryWaitIsARunLogLine",
	"TestFactoryRunPacesToTheAccountsUsage",
	"TestFactoryRunPacesToTheBudgets",
	"TestFactoryRunWaitsOnA429",
}

// serialVars are the variables whose setting keeps a runner test serial.
var serialVars = []string{"FACTORY_USAGE_COMMAND", "FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD", "PATH", "ADOPT_OUT", "ADOPT_MODE"}

// fakeVar is a variable only a test fake reads: it goes through
// Runner.Env, never the test process's environment.
var fakeVar = regexp.MustCompile(`^(FAKE_.*|FAIL_.*|ARGV|Q)$`)

// envCalls are the calls that change the process's environment or
// directory, which keep a test from running in parallel.
var envCalls = map[string]bool{"Setenv": true, "Unsetenv": true, "Chdir": true}

type testFunc struct {
	decl  *ast.FuncDecl
	env   bool     // calls Setenv, Unsetenv or Chdir itself
	keys  []string // the variables it sets, where they can be read
	calls []string // the package functions it calls
}

// runnerProblems reads the test files in dir as internal/runner's and
// returns what breaks T-060's rules: a fake's variable set in the test
// process; a top-level test without t.Parallel() that neither sets the
// environment nor is listed in serial; a serial test not listed; a listed
// test that sets none of serialVars. The second result is the tests it
// exempts from t.Parallel().
func runnerProblems(dir string, serial []string) (problems, exempt []string) {
	fset := token.NewFileSet()
	paths, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	funcs := map[string]*testFunc{}
	var tests []*ast.FuncDecl
	for _, p := range paths {
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			tf := &testFunc{decl: fd}
			ranges := map[string][]string{} // a range variable over a literal list: its strings
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.RangeStmt:
					if v, ok := n.Value.(*ast.Ident); ok {
						if cl, ok := n.X.(*ast.CompositeLit); ok {
							for _, e := range cl.Elts {
								if s, ok := stringLit(e); ok {
									ranges[v.Name] = append(ranges[v.Name], s)
								}
							}
						}
					}
				case *ast.CallExpr:
					switch fn := n.Fun.(type) {
					case *ast.Ident:
						tf.calls = append(tf.calls, fn.Name)
					case *ast.SelectorExpr:
						if !envCalls[fn.Sel.Name] {
							tf.calls = append(tf.calls, fn.Sel.Name)
							break
						}
						tf.env = true
						if fn.Sel.Name == "Chdir" || len(n.Args) == 0 {
							break
						}
						var keys []string
						if s, ok := stringLit(n.Args[0]); ok {
							keys = []string{s}
						} else if id, ok := n.Args[0].(*ast.Ident); ok {
							keys = ranges[id.Name]
						}
						if len(keys) == 0 {
							problems = append(problems, fmt.Sprintf("%s: %s sets a variable whose name the check cannot read: write it as a literal", fset.Position(n.Pos()), fd.Name.Name))
						}
						for _, k := range keys {
							tf.keys = append(tf.keys, k)
							if fn.Sel.Name == "Setenv" && fakeVar.MatchString(k) {
								problems = append(problems, fmt.Sprintf("%s: %s sets %s, which only a test fake reads: pass it through Runner.Env", fset.Position(n.Pos()), fd.Name.Name, k))
							}
						}
					}
				}
				return true
			})
			if fd.Recv == nil {
				funcs[fd.Name.Name] = tf
			}
			if fd.Recv == nil && strings.HasPrefix(fd.Name.Name, "Test") && fd.Name.Name != "TestMain" {
				tests = append(tests, fd)
			}
		}
	}
	// What a function and every package function it calls set, and whether
	// any of them changes the environment.
	reach := func(name string) (env bool, keys []string) {
		seen := map[string]bool{}
		var walk func(string)
		walk = func(n string) {
			tf, ok := funcs[n]
			if !ok || seen[n] {
				return
			}
			seen[n] = true
			env = env || tf.env
			keys = append(keys, tf.keys...)
			for _, c := range tf.calls {
				walk(c)
			}
		}
		walk(name)
		return env, keys
	}
	for _, fd := range tests {
		name := fd.Name.Name
		env, _ := reach(name)
		parallel := false
		for _, s := range fd.Body.List {
			if es, ok := s.(*ast.ExprStmt); ok {
				if c, ok := es.X.(*ast.CallExpr); ok {
					if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Parallel" {
						parallel = true
					}
				}
			}
		}
		switch {
		case parallel:
		case !env:
			problems = append(problems, fmt.Sprintf("%s: %s lacks t.Parallel() and sets no environment", fset.Position(fd.Pos()), name))
		case !slices.Contains(serial, name):
			problems = append(problems, fmt.Sprintf("%s: %s runs alone but is not in the list of exempt tests", fset.Position(fd.Pos()), name))
		default:
			exempt = append(exempt, name)
		}
	}
	for _, name := range serial {
		if _, ok := funcs[name]; !ok {
			problems = append(problems, fmt.Sprintf("the exempt test %s is not in %s", name, dir))
			continue
		}
		_, keys := reach(name)
		if !slices.ContainsFunc(keys, func(k string) bool { return slices.Contains(serialVars, k) }) {
			problems = append(problems, fmt.Sprintf("the exempt test %s sets none of %s", name, strings.Join(serialVars, ", ")))
		}
	}
	sort.Strings(exempt)
	return problems, exempt
}

func stringLit(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	return s, err == nil
}

func TestRunnerTestsRunInParallel(t *testing.T) {
	t.Parallel()
	t.Run("T-060 AC-3: internal/runner's tests set no fake's variable in the process, and every top-level test runs in parallel but the listed ones that set the runner's, the adopt flow's or PATH", func(t *testing.T) {
		problems, exempt := runnerProblems(filepath.Join(root, "internal", "runner"), runnerSerial)
		for _, p := range problems {
			t.Error(p)
		}
		t.Logf("exempt from t.Parallel(): %s", strings.Join(exempt, ", "))
		if !slices.Equal(exempt, runnerSerial) {
			t.Errorf("exempt %v, want the listed %v", exempt, runnerSerial)
		}

		// The check fails on each thing it guards against.
		dir := t.TempDir()
		src := `package runner

import (
	"os"
	"testing"
)

func helper(t *testing.T) { t.Setenv("FACTORY_BLOCK_USD", "1") }

func chdir(t *testing.T) { os.Chdir(t.TempDir()) }

func TestFake(t *testing.T) {
	t.Parallel()
	t.Run("x", func(t *testing.T) { t.Setenv("FAKE_MODE", "x") })
}

func TestFail(t *testing.T) { os.Setenv("FAIL_GATE", "1") }

func TestArgv(t *testing.T) {
	for _, k := range []string{"ARGV", "Q"} {
		t.Setenv(k, "")
	}
}

func TestSerialListed(t *testing.T) { helper(t) }

func TestSerialUnlisted(t *testing.T) { helper(t) }

func TestChdirListed(t *testing.T) { chdir(t) }

func TestNoParallel(t *testing.T) {}

func TestDynamic(t *testing.T) {
	t.Parallel()
	k := "FAKE_" + "X"
	t.Run("y", func(t *testing.T) { t.Setenv(k, "1") })
}

func TestParallel(t *testing.T) { t.Parallel() }
`
		if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		got, ex := runnerProblems(dir, []string{"TestSerialListed", "TestChdirListed", "TestArgv", "TestFail", "TestGone"})
		joined := strings.Join(got, "\n")
		for _, want := range []string{
			"TestFake sets FAKE_MODE",
			"TestFail sets FAIL_GATE",
			"TestArgv sets ARGV",
			"TestArgv sets Q",
			"TestSerialUnlisted runs alone but is not in the list",
			"TestNoParallel lacks t.Parallel()",
			"the exempt test TestChdirListed sets none of",
			"the exempt test TestArgv sets none of",
			"the exempt test TestGone is not in",
			"TestDynamic sets a variable whose name the check cannot read",
		} {
			if !strings.Contains(joined, want) {
				t.Errorf("the check on a bad package does not report %q:\n%s", want, joined)
			}
		}
		for _, wrong := range []string{"TestSerialListed", "TestParallel"} {
			for _, p := range got {
				if strings.Contains(p, wrong+" ") {
					t.Errorf("the check reports %s: %s", wrong, p)
				}
			}
		}
		if want := []string{"TestArgv", "TestChdirListed", "TestFail", "TestSerialListed"}; !slices.Equal(ex, want) {
			t.Errorf("exempt %v, want %v", ex, want)
		}
	})
}
