package process

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// T-144's acceptance test for AC-4, written before the build from the item
// and its plan. The plan names the run's directory FACTORY_TEST_BIN_DIR
// (decision D-B): make test and its siblings make it and remove it after,
// the first test package to ask builds cmd/factory into <dir>/bin/factory
// under a lock, and every other package uses it. The test reaches that
// through the Makefile's dry run, through go test on two command-test
// packages and then a third with the variable set and a logging go first
// on PATH, and through the test files' source.

const t144BinVar = "FACTORY_TEST_BIN_DIR"

func t144MakeDry(t *testing.T, target string) string {
	t.Helper()
	cmd := exec.Command("make", "-s", "-n", target)
	cmd.Dir = root
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "MAKEFLAGS=") || strings.HasPrefix(e, "GO=") || strings.HasPrefix(e, t144BinVar+"=") {
			continue
		}
		env = append(env, e)
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -s -n %s: %v\n%s", target, err, out)
	}
	return string(out)
}

// t144Builds is the logged go invocations that built cmd/factory.
func t144Builds(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var l []string
	for _, s := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if s != "" {
			l = append(l, s)
		}
	}
	return l
}

// t144GoBuildsFactory reports whether call is exec.Command("go", "build", …)
// naming cmd/factory, unstamped (no -ldflags).
func t144GoBuildsFactory(call *ast.CallExpr, text func(ast.Node) string) bool {
	if sel, ok := call.Fun.(*ast.SelectorExpr); !ok || text(sel) != "exec.Command" && text(sel) != "exec.CommandContext" {
		return false
	}
	var lits []string
	for _, a := range call.Args {
		if bl, ok := a.(*ast.BasicLit); ok && bl.Kind == token.STRING {
			s, err := strconv.Unquote(bl.Value)
			if err == nil {
				lits = append(lits, s)
			}
		}
	}
	if len(lits) < 2 || lits[0] != "go" || lits[1] != "build" {
		return false
	}
	factory := false
	for _, s := range lits {
		if strings.Contains(s, "-ldflags") {
			return false
		}
		if strings.HasSuffix(s, "cmd/factory") {
			factory = true
		}
	}
	return factory
}

func TestAcceptanceT144SharedBinary(t *testing.T) {
	t.Parallel()
	t.Run("T-144 AC-4: one make test run builds cmd/factory once, under a lock, into a directory the run shares and removes after; a second command-test package's TestMain starts no go build, and tools/process's tests and PlugBuild build none of their own", func(t *testing.T) {
		t.Parallel()

		// The Makefile: every target that runs the suite makes the
		// directory, names it to go test, and removes it.
		for _, target := range []string{"test", "test-fast", "test-times", "test-churn"} {
			dry := t144MakeDry(t, target)
			if !strings.Contains(dry, t144BinVar+"=") {
				t.Errorf("make -s -n %s sets no %s for go test:\n%s", target, t144BinVar, dry)
			}
			if !strings.Contains(dry, "mktemp") || !strings.Contains(dry, "rm -") {
				t.Errorf("make -s -n %s does not make the run's directory (mktemp) and remove it after (rm):\n%s", target, dry)
			}
			if n := strings.Count(dry, " test -count=1"); n != 1 {
				t.Errorf("make -s -n %s runs go test %d times, want once:\n%s", target, n, dry)
			}
		}

		// The source: tools/process's tests and the command-test packages
		// build no unstamped factory of their own, nor does PlugBuild.
		fset := token.NewFileSet()
		scan := func(path string, only string) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			af, err := parser.ParseFile(fset, path, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			text := func(n ast.Node) string {
				return string(src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset])
			}
			for _, d := range af.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || only != "" && fd.Name.Name != only {
					continue
				}
				ast.Inspect(fd, func(n ast.Node) bool {
					if c, ok := n.(*ast.CallExpr); ok && t144GoBuildsFactory(c, text) {
						t.Errorf("%s: %s builds its own factory binary (%s) rather than run the run's shared one", fset.Position(c.Pos()), fd.Name.Name, text(c))
					}
					return true
				})
			}
		}
		var files []string
		for _, g := range []string{"tools/process/*_test.go", "cmd/factory/*test/*_test.go"} {
			m, err := filepath.Glob(filepath.Join(root, g))
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, m...)
		}
		for _, f := range files {
			if filepath.Base(f) == "sharedbin_acceptance_test.go" {
				continue
			}
			scan(f, "")
		}
		scan(filepath.Join(root, "cmd/factory/internal/factorytest/plugin.go"), "PlugBuild")

		// The behaviour: two command-test packages side by side, then a
		// third, against one directory, with every go their tests start
		// logged.
		realGo, err := exec.LookPath("go")
		if err != nil {
			t.Fatal(err)
		}
		tmp := t.TempDir()
		fake, log, shared := filepath.Join(tmp, "fakebin"), filepath.Join(tmp, "builds.log"), filepath.Join(tmp, "run")
		for _, d := range []string{fake, shared} {
			if err := os.Mkdir(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		script := "#!/bin/sh\nif [ \"$1\" = build ]; then case \"$*\" in *cmd/factory*) printf '%s\\n' \"$*\" >> '" + log + "';; esac; fi\nexec '" + realGo + "' \"$@\"\n"
		if err := testbin.WriteFile(filepath.Join(fake, "go"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		env := []string{}
		for _, e := range os.Environ() {
			if strings.HasPrefix(e, "PATH=") || strings.HasPrefix(e, t144BinVar+"=") || strings.HasPrefix(e, "FACTORY_TEST_CHURN=") {
				continue
			}
			env = append(env, e)
		}
		env = append(env, "PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"), t144BinVar+"="+shared)
		// The test binaries are compiled first and run directly: go test
		// would put GOROOT/bin before the logging go on their PATH.
		tests := filepath.Join(tmp, "tests")
		pkgs := []string{"statustest", "claimtest", "gatetest"}
		args := []string{"test", "-c", "-o", tests + string(os.PathSeparator)}
		for _, p := range pkgs {
			args = append(args, "./cmd/factory/"+p)
		}
		compile := exec.Command(realGo, args...)
		compile.Dir = root
		if out, err := compile.CombinedOutput(); err != nil {
			t.Fatalf("go test -c: %v\n%s", err, out)
		}
		start := func(p string) *exec.Cmd {
			t.Helper()
			cmd := exec.Command(filepath.Join(tests, p+".test"), "-test.run", "^$", "-test.count", "1")
			cmd.Dir = filepath.Join(root, "cmd", "factory", p)
			cmd.Env = env
			out := &strings.Builder{}
			cmd.Stdout, cmd.Stderr = out, out
			if err := cmd.Start(); err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			return cmd
		}
		wait := func(p string, cmd *exec.Cmd) {
			t.Helper()
			if err := cmd.Wait(); err != nil {
				t.Fatalf("%s's tests with %s set: %v\n%s", p, t144BinVar, err, cmd.Stdout)
			}
		}
		// Two packages at once, against the one empty directory.
		a, b := start(pkgs[0]), start(pkgs[1])
		wait(pkgs[0], a)
		wait(pkgs[1], b)
		builds := t144Builds(t, log)
		if len(builds) > 1 {
			t.Errorf("two command-test packages against one %s started %d builds of cmd/factory, want one:\n%s", t144BinVar, len(builds), strings.Join(builds, "\n"))
		}
		exe := filepath.Join(shared, "bin", "factory")
		fi, err := os.Lstat(exe)
		if err != nil {
			t.Fatalf("no shared binary at <%s>/bin/factory after two packages ran: %v", t144BinVar, err)
		}
		if !fi.Mode().IsRegular() || fi.Mode()&0o111 == 0 {
			t.Errorf("%s is %v, want an executable regular file (no symlink: cli.pluginDir resolves one)", exe, fi.Mode())
		}
		if _, err := os.Stat(filepath.Join(shared, ".claude-plugin")); err == nil {
			t.Errorf("the run's directory holds a .claude-plugin: the binary would read it as its plugin")
		}
		if out, err := exec.Command(exe, "version").CombinedOutput(); err != nil {
			t.Errorf("the shared binary does not run: %v\n%s", err, out)
		}
		ino := fi.Sys().(*syscall.Stat_t).Ino
		mod := fi.ModTime()

		wait(pkgs[2], start(pkgs[2]))
		if after := t144Builds(t, log); len(after) != len(builds) {
			t.Errorf("a third package, the binary already in %s, started a build of cmd/factory:\n%s", t144BinVar, strings.Join(after[len(builds):], "\n"))
		}
		fi2, err := os.Lstat(exe)
		if err != nil {
			t.Fatalf("the shared binary is gone after a third package ran: %v", err)
		}
		if fi2.Sys().(*syscall.Stat_t).Ino != ino || !fi2.ModTime().Equal(mod) {
			t.Errorf("a third package rebuilt or replaced the shared binary %s", exe)
		}

	})
}
