package main_test

// T-128's acceptance tests, written before the build from the item and its
// plan alone (T-127). They reach make bench B=replay from outside: the
// Makefile's own command line (make -s -n), the tool built from
// ./tools/replay and run as a process with that line's flags, the factory
// binary built from ./cmd/factory, a fake claude and a fake gh first on
// PATH, a fixture source repository built here with git, and what the run
// leaves on disk (report.json, the table on stdout, the case's origin.git
// and repo). They are an external test package (main_test), so they call
// no name the build adds, and they declare no TestMain, which the build's
// own tests of package main may: every git and every tool they start gets
// internal/testgit's environment through testgit.Env.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// accRoot is the module's root, two levels up from tools/replay.
func accRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// accGoEnv reads go env values the sessions and the tool keep while HOME
// moves.
func accGoEnv(t *testing.T, keys ...string) []string {
	t.Helper()
	b, err := exec.Command("go", append([]string{"env"}, keys...)...).Output()
	if err != nil {
		t.Fatalf("go env: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var out []string
	for i, k := range keys {
		out = append(out, k+"="+strings.TrimSpace(lines[i]))
	}
	return out
}

// accEnv is the environment the tool runs in: the fake claude and gh first
// on PATH, a temp HOME, the module as the plugin, the operator's Go caches,
// and testgit's git config last.
func accEnv(t *testing.T, fakeDir string) []string {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch {
		case k == "PATH", k == "HOME", k == "FACTORY_PLUGIN_DIR", k == "CLAUDE_CONFIG_DIR",
			k == "CLAUDE_CODE_PLUGIN_CACHE_DIR", k == "CLAUDE_CODE_PLUGIN_DIRS",
			k == "GOCACHE", k == "GOMODCACHE", k == "GOPATH", k == "GOTOOLCHAIN", k == "GOFLAGS",
			k == "GIT_CONFIG_PARAMETERS", k == "GIT_CONFIG_COUNT",
			strings.HasPrefix(k, "GIT_CONFIG_KEY_"), strings.HasPrefix(k, "GIT_CONFIG_VALUE_"),
			k == "TEST_P", k == "TEST_PARALLEL":
		default:
			env = append(env, kv)
		}
	}
	env = append(env, accGoEnv(t, "GOCACHE", "GOMODCACHE", "GOPATH")...)
	env = append(env,
		"PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+t.TempDir(),
		"FACTORY_PLUGIN_DIR="+accRoot(t),
		"GOTOOLCHAIN=local",
	)
	return append(env, testgit.Env()...)
}

// accGit runs git in dir with testgit's config and returns its trimmed
// stdout.
func accGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := accGitErr(dir, args...)
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return out
}

func accGitErr(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), testgit.Env()...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if err != nil {
		return so.String() + se.String(), err
	}
	return strings.TrimSpace(so.String()), nil
}

func accWrite(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func accCommit(t *testing.T, dir, msg string) string {
	t.Helper()
	accGit(t, dir, "add", "-A")
	accGit(t, dir, "commit", "-q", "-m", msg)
	return accGit(t, dir, "rev-parse", "HEAD")
}

// The fixture source repository's files.
const (
	accAdapter = `base: origin/main
items_dir: docs/work-items
forge: github
merge: self
test_globs: ["*_test.go"]
skip_plan_kinds: [bug, chore]
judges: []
commands:
  gate: go test ./...
`
	accGreetBase = `package greet

// Other is not the item's.
func Other() string {
	return "other"
}
`
	accGreetT1 = accGreetBase + `
// Greet says hello.
func Greet(name string) string {
	return "hello, " + name
}
`
	// BUG-1 changes the line T-1's merge wrote and adds GreetAll.
	accGreetBug1 = `package greet

import "strings"

// Other is not the item's.
func Other() string {
	return "other"
}

// Greet says hello.
func Greet(name string) string {
	return "hello, " + strings.TrimSpace(name)
}

// GreetAll greets each.
func GreetAll(names ...string) []string {
	var out []string
	for _, n := range names {
		out = append(out, Greet(n))
	}
	return out
}
`
	accGreetTest = `package greet

import "testing"

func TestGreet(t *testing.T) {
	t.Run("T-1 AC-1: Greet says hello to the name", func(t *testing.T) {
		if got := Greet("bob"); got != "hello, bob" {
			t.Fatalf("Greet(bob) = %q", got)
		}
	})
}
`
	accFarewell = `package greet

// Farewell says bye.
func Farewell(name string) string {
	return "bye, " + name
}
`
	accFarewellTest = `package greet

import "testing"

func TestFarewell(t *testing.T) {
	t.Run("T-2 AC-1: Farewell says bye to the name", func(t *testing.T) {
		if got := Farewell("bob"); got != "bye, bob" {
			t.Fatalf("Farewell(bob) = %q", got)
		}
	})
}
`
	accTrimTest = `package greet

import "testing"

func TestGreetTrims(t *testing.T) {
	if got := Greet(" bob "); got != "hello, bob" {
		t.Fatalf("Greet( bob ) = %q", got)
	}
}
`
	accGreetAllTest = `package greetall_test

import (
	"testing"

	"example.com/tiny/cmd/factory/greet"
)

func TestGreetAll(t *testing.T) {
	if got := greet.GreetAll("a", "b"); len(got) != 2 {
		t.Fatalf("GreetAll = %v", got)
	}
}
`
	accOtherTest = `package greet

import "testing"

func TestOther(t *testing.T) {
	if Other() != "others" {
		t.Fatal(Other())
	}
}
`
	// A marker only a commit after the cases' parents holds.
	accLaterMarker = "replay-later-commit-marker-7f3c"
)

func accItem(id, kind, status, title, criterion string) string {
	return fmt.Sprintf("---\nid: %s\ntitle: %s\nstatus: %s\nkind: %s\npriority: high\nmilestone: M1\nacceptance: [%q]\n---\n\n# %s: %s\n", id, title, status, kind, criterion, id, title)
}

// accSource is the fixture source repository: main's first-parent history
// is init, T-1's merge, T-2's merge, a later commit, BUG-1's merge (which
// changes a line T-1's merge wrote and adds two cmd/factory tests, one of
// which cannot compile before it) and BUG-2's merge (which changes only a
// line init wrote, in the same file, and adds a test); a tag sits on the tip.
type accSource struct {
	dir                                    string
	init, t1, t2, later, bug1, bug2, until string
}

func accMakeSource(t *testing.T) accSource {
	t.Helper()
	d := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	s := accSource{dir: d}
	gitfixture.Init(t, d, "-b", "main")
	accGit(t, d, "config", "user.name", "Fixture")
	accGit(t, d, "config", "user.email", "fixture@example.com")
	accWrite(t, d, "go.mod", "module example.com/tiny\n\ngo 1.21\n")
	accWrite(t, d, ".claude/factory.yml", accAdapter)
	accWrite(t, d, "cmd/factory/greet/greet.go", accGreetBase)
	accWrite(t, d, "docs/work-items/T-1.md", accItem("T-1", "chore", "pending", "greet by name", "AC-1 Greet says hello to the name"))
	accWrite(t, d, "docs/work-items/T-2.md", accItem("T-2", "chore", "pending", "say bye", "AC-1 Farewell says bye to the name"))
	s.init = accCommit(t, d, "chore: init")

	accGit(t, d, "checkout", "-q", "-b", "chore/T-1-greet")
	accWrite(t, d, "cmd/factory/greet/greet.go", accGreetT1)
	accWrite(t, d, "cmd/factory/greet/greet_test.go", accGreetTest)
	accWrite(t, d, "docs/work-items/T-1.md", accItem("T-1", "chore", "done", "greet by name", "AC-1 Greet says hello to the name"))
	accCommit(t, d, "chore(greet): T-1 greet by name")
	accGit(t, d, "checkout", "-q", "main")
	accGit(t, d, "merge", "-q", "--no-ff", "-m", "Merge pull request #1 from o/chore/T-1-greet", "chore/T-1-greet")
	s.t1 = accGit(t, d, "rev-parse", "HEAD")

	accGit(t, d, "checkout", "-q", "-b", "chore/T-2-bye")
	accWrite(t, d, "cmd/factory/greet/farewell.go", accFarewell)
	accWrite(t, d, "cmd/factory/greet/farewell_test.go", accFarewellTest)
	accWrite(t, d, "docs/work-items/T-2.md", accItem("T-2", "chore", "done", "say bye", "AC-1 Farewell says bye to the name"))
	accCommit(t, d, "chore(greet): T-2 say bye")
	accGit(t, d, "checkout", "-q", "main")
	accGit(t, d, "merge", "-q", "--no-ff", "-m", "Merge pull request #2 from o/chore/T-2-bye", "chore/T-2-bye")
	s.t2 = accGit(t, d, "rev-parse", "HEAD")

	accWrite(t, d, "README.md", accLaterMarker+"\n")
	s.later = accCommit(t, d, "docs: a later commit")

	accGit(t, d, "checkout", "-q", "-b", "fix/BUG-1-trim")
	accWrite(t, d, "cmd/factory/greet/greet.go", accGreetBug1)
	accWrite(t, d, "cmd/factory/greet/trim_test.go", accTrimTest)
	accWrite(t, d, "cmd/factory/greetall/greetall_test.go", accGreetAllTest)
	accWrite(t, d, "docs/work-items/BUG-1.md", accItem("BUG-1", "bug", "done", "Greet keeps the spaces", "AC-1 Greet trims the name"))
	accCommit(t, d, "fix(greet): BUG-1 trim the name")
	accGit(t, d, "checkout", "-q", "main")
	accGit(t, d, "merge", "-q", "--no-ff", "-m", "Merge pull request #3 from o/fix/BUG-1-trim", "fix/BUG-1-trim")
	s.bug1 = accGit(t, d, "rev-parse", "HEAD")

	accGit(t, d, "checkout", "-q", "-b", "fix/BUG-2-other")
	other := strings.Replace(accGreetBug1, `return "other"`, `return "others"`, 1)
	accWrite(t, d, "cmd/factory/greet/greet.go", other)
	accWrite(t, d, "cmd/factory/greet/other_test.go", accOtherTest)
	accWrite(t, d, "docs/work-items/BUG-2.md", accItem("BUG-2", "bug", "done", "Other says other", "AC-1 Other says others"))
	accCommit(t, d, "fix(greet): BUG-2 others")
	accGit(t, d, "checkout", "-q", "main")
	accGit(t, d, "merge", "-q", "--no-ff", "-m", "Merge pull request #4 from o/fix/BUG-2-other", "fix/BUG-2-other")
	s.bug2 = accGit(t, d, "rev-parse", "HEAD")
	s.until = s.bug2
	accGit(t, d, "tag", "v9.9.9")
	return s
}

// The held-out files of the T-1 case: its own, and BUG-1's (BUG-2's fix
// changed no line T-1's merge wrote).
var (
	accT1Own  = []string{"cmd/factory/greet/greet_test.go"}
	accBug1   = []string{"cmd/factory/greet/trim_test.go", "cmd/factory/greetall/greetall_test.go"}
	accT2Own  = []string{"cmd/factory/greet/farewell_test.go"}
	accBug2   = []string{"cmd/factory/greet/other_test.go"}
	accAllOut = append(append(append(append([]string{}, accT1Own...), accBug1...), accT2Own...), accBug2...)
)

type accBugPin struct {
	item, merge string
	tests       []string
}

type accCasePin struct {
	item, merge string
	own         []string
	check       string // its check file, for its one criterion
	bugs        []accBugPin
}

// accCheck is a check file for AC-1 of a case whose result is a call of the
// greet package: what the call gives holds want.
func accCheck(call, want string) string {
	return fmt.Sprintf("package replaychecks\n\nimport (\n\t\"strings\"\n\t\"testing\"\n\n\t\"example.com/tiny/cmd/factory/greet\"\n)\n\nfunc TestAC1(t *testing.T) {\n\tif got := greet.%s; !strings.Contains(got, %q) {\n\t\tt.Fatal(got)\n\t}\n}\n", call, want)
}

func accYAMLList(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = fmt.Sprintf("%q", x)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// accWriteBench writes <dir>/replay/cases.yml with the given cases, their
// checks (their other build is never applied here: only -try reads it), and the
// arms the AC-4 test names under <dir>/replay/arms/; it returns cases.yml's
// path.
func accWriteBench(t *testing.T, dir string, s accSource, cases ...accCasePin) string {
	t.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, "source: %s\nuntil: %s\ncases:\n", s.dir, s.until)
	for _, c := range cases {
		fmt.Fprintf(&b, "  - item: %s\n    merge: %s\n    own: %s\n", c.item, c.merge, accYAMLList(c.own))
		b.WriteString("    other: {onto: merge, from: a fixture}\n")
		accWrite(t, dir, "replay/checks/"+c.item+"/check_test.go.txt", c.check)
		accWrite(t, dir, "replay/checks/"+c.item+"/other.patch", "not applied\n")
		if len(c.bugs) == 0 {
			b.WriteString("    bugs: []\n")
			continue
		}
		b.WriteString("    bugs:\n")
		for _, g := range c.bugs {
			fmt.Fprintf(&b, "      - item: %s\n        merge: %s\n        tests: %s\n", g.item, g.merge, accYAMLList(g.tests))
		}
	}
	accWrite(t, dir, "replay/cases.yml", b.String())
	accWrite(t, dir, "replay/arms/build-fake.md", "---\nstep: build\nmodel: sonnet\n---\n")
	accWrite(t, dir, "replay/arms/build-text.md", "---\nstep: build\n---\n\nReplay text arm marker: "+accTextMarker+".\n")
	return filepath.Join(dir, "replay", "cases.yml")
}

const accTextMarker = "ZQX-REPLAY-TEXT-ARM"

func accPinT1(s accSource) accCasePin {
	return accCasePin{item: "T-1", merge: s.t1, own: accT1Own, check: accCheck(`Greet("bob")`, "hello, bob"), bugs: []accBugPin{{item: "BUG-1", merge: s.bug1, tests: accBug1}}}
}

func accPinT2(s accSource) accCasePin {
	return accCasePin{item: "T-2", merge: s.t2, own: accT2Own, check: accCheck(`Farewell("bob")`, "bye, bob")}
}

// accFake is the fake claude. It logs one line per session to LOG: the
// brief's first line, whether the brief holds the text arm's marker, and
// its command line. With MODE=work, the build of T-1 writes Greet as T-1's
// merge did, the build of T-2 writes a Farewell that says ciao (breaking
// the behaviour its held-out test checks), each with a test naming the
// item's criterion; ship marks the item done, and the runner's gate, pr and
// merge finish it. With MODE=idle, it does nothing. Each session costs
// $0.25.
const accFake = `#!/bin/sh
p=$(cat)
head=$(printf '%s\n' "$p" | head -n 1)
marker=no
case "$p" in *` + accTextMarker + `*) marker=yes ;; esac
printf '%s|marker=%s|args=%s\n' "$head" "$marker" "$*" >> 'LOG'
if [ 'MODE' = work ]; then
case "$head" in
"# sf-build T-1"*)
  mkdir -p cmd/factory/greet
  cat > cmd/factory/greet/greet.go <<'EOF'
` + accGreetT1 + `EOF
  cat > cmd/factory/greet/built_t1_test.go <<'EOF'
package greet

import "testing"

func TestBuiltOne(t *testing.T) {
	t.Run("T-1 AC-1: Greet says hello to the name", func(t *testing.T) {
		if Greet("ann") != "hello, ann" {
			t.Fatal(Greet("ann"))
		}
	})
}
EOF
  git add -A && git commit -qm "chore(greet): T-1 greet" ;;
"# sf-build T-2"*)
  mkdir -p cmd/factory/greet
  cat > cmd/factory/greet/farewell.go <<'EOF'
package greet

// Farewell says ciao.
func Farewell(name string) string {
	return "ciao, " + name
}
EOF
  cat > cmd/factory/greet/built_t2_test.go <<'EOF'
package greet

import "testing"

func TestBuiltTwo(t *testing.T) {
	t.Run("T-2 AC-1: Farewell says bye to the name", func(t *testing.T) {
		_ = Farewell("ann")
	})
}
EOF
  git add -A && git commit -qm "chore(greet): T-2 bye" ;;
"# sf-ship "*)
  id=$(printf '%s\n' "$head" | sed -n 's/^# sf-ship \([A-Z]*-[0-9]*\).*/\1/p')
  sed -i.bak 's/status: in-progress/status: done/' "docs/work-items/$id.md" && rm -f "docs/work-items/$id.md.bak"
  git commit -qam "docs($id): done" ;;
esac
fi
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":0.25,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// accGH is a fake gh that records each call and fails: nothing in a replay
// may reach a forge.
const accGH = "#!/bin/sh\necho \"$*\" >> 'LOG'\nexit 1\n"

// accFakes writes the fake claude and gh into a new directory and returns
// it and the two logs.
func accFakes(t *testing.T, mode string) (dir, claudeLog, ghLog string) {
	t.Helper()
	dir = t.TempDir()
	claudeLog = filepath.Join(dir, "claude.log")
	ghLog = filepath.Join(dir, "gh.log")
	fake := strings.ReplaceAll(strings.Replace(accFake, "'LOG'", "'"+claudeLog+"'", 1), "'MODE'", "'"+mode+"'")
	if err := testbin.WriteFile(filepath.Join(dir, "claude"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := testbin.WriteFile(filepath.Join(dir, "gh"), []byte(strings.Replace(accGH, "'LOG'", "'"+ghLog+"'", 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, claudeLog, ghLog
}

func accLines(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// accMakeDry runs make -s -n bench with the given variables from the
// module's root and returns its output and exit status.
func accMakeDry(t *testing.T, vars ...string) string {
	t.Helper()
	root := accRoot(t)
	cmd := exec.Command("make", append([]string{"-s", "-n", "-f", filepath.Join(root, "Makefile"), "bench"}, vars...)...)
	cmd.Dir = root
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); k != "TEST_P" && k != "TEST_PARALLEL" && k != "ARM" && k != "B" {
			env = append(env, kv)
		}
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -s -n bench %v: %v\n%s", vars, err, out)
	}
	return string(out)
}

// accToolLine is the line of make's dry run that runs ./tools/replay, or "".
func accToolLine(dry string) string {
	for _, l := range strings.Split(dry, "\n") {
		if strings.Contains(l, "./tools/replay") {
			return l
		}
	}
	return ""
}

// accBuilds builds the factory binary (stamped v0.0.0-replay) and the
// replay tool into a temp directory.
func accBuilds(t *testing.T) (factoryBin, toolBin string) {
	t.Helper()
	root := accRoot(t)
	dir := t.TempDir()
	factoryBin = filepath.Join(dir, "bin", "factory")
	toolBin = filepath.Join(dir, "replay")
	b := exec.Command("go", "build", "-ldflags", "-X main.version=v0.0.0-replay", "-o", factoryBin, "./cmd/factory")
	b.Dir = root
	if out, err := b.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/factory: %v\n%s", err, out)
	}
	b = exec.Command("go", "build", "-o", toolBin, "./tools/replay")
	b.Dir = root
	if out, err := b.CombinedOutput(); err != nil {
		t.Fatalf("the replay tool does not build from ./tools/replay: %v\n%s", err, out)
	}
	return factoryBin, toolBin
}

var accGoRun = regexp.MustCompile(`\S*go run \./tools/replay/?(\s|$)`)
var accCasesFlag = regexp.MustCompile(`(-{1,2}cases[ =])('[^']*'|"[^"]*"|\S+)`)

// accRun runs make bench B=replay's tool line as the Makefile writes it,
// with vars (O=, BUDGET=, MAX=, ARM=, BENCH_DIR=) on make's command line,
// the tool and factory built here in place of go run and bin/factory, the
// fixture's cases.yml in place of the pinned one, and extra flags after.
// It returns stdout, stderr and the exit status.
func accRun(t *testing.T, env []string, cases string, vars []string, extra ...string) (string, string, int) {
	t.Helper()
	factoryBin, toolBin := accBuilds(t)
	dry := accMakeDry(t, append([]string{"B=replay"}, vars...)...)
	line := accToolLine(dry)
	if line == "" {
		t.Fatalf("make -s -n bench B=replay names no ./tools/replay:\n%s", dry)
	}
	root := accRoot(t) + string(filepath.Separator)
	if !strings.Contains(line, root+"bin/factory") {
		t.Fatalf("the tool line does not hand the tool the built %sbin/factory:\n%s", root, line)
	}
	line = strings.ReplaceAll(line, root+"bin/factory", factoryBin)
	line = accGoRun.ReplaceAllString(line, "'"+toolBin+"'$1")
	if accCasesFlag.MatchString(line) {
		line = accCasesFlag.ReplaceAllString(line, "${1}'"+cases+"'")
	}
	line += " " + strings.Join(extra, " ")
	cmd := exec.Command("sh", "-c", line)
	cmd.Env = env
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("sh -c %s: %v", line, err)
		}
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

// accVars is make's variables for a run over the fixture.
func accVars(out, benchDir string, more ...string) []string {
	return append([]string{"O=" + out, "BENCH_DIR=" + benchDir, "BUDGET=40", "MAX=12"}, more...)
}

func accReport(t *testing.T, out string) any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatalf("report.json: %v", err)
	}
	var r any
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("report.json does not parse: %v\n%s", err, b)
	}
	return r
}

// A leaf of the report: its path from the root (keys and indexes,
// lower-cased, joined by /) and its value.
type accLeaf struct {
	path string
	val  any
}

func accLeaves(v any, path string, out *[]accLeaf) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			accLeaves(x[k], path+"/"+strings.ToLower(k), out)
		}
	case []any:
		for i, e := range x {
			accLeaves(e, fmt.Sprintf("%s/%d", path, i), out)
		}
	default:
		*out = append(*out, accLeaf{path, v})
	}
}

// A region of the report about one case: a map that holds the item's id
// as one of its own string values, with its path, its leaves (relative
// paths) and its context, the path and its own string values, in which an
// arm's name shows when the region is that arm's.
type accRegion struct {
	path    string
	leaves  []accLeaf
	context string
	m       map[string]any
}

func accRegions(v any, path, item string, out *[]accRegion) {
	switch x := v.(type) {
	case map[string]any:
		own := false
		var vals []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				vals = append(vals, s)
				if s == item {
					own = true
				}
			}
		}
		if own {
			var ls []accLeaf
			accLeaves(x, "", &ls)
			sort.Strings(vals)
			*out = append(*out, accRegion{path: path, leaves: ls, context: path + " " + strings.Join(vals, " "), m: x})
		}
		for k, e := range x {
			accRegions(e, path+"/"+strings.ToLower(k), item, out)
		}
	case []any:
		for i, e := range x {
			accRegions(e, fmt.Sprintf("%s/%d", path, i), item, out)
		}
	}
}

func accCaseRegions(t *testing.T, report any, item string) []accRegion {
	t.Helper()
	var rs []accRegion
	accRegions(report, "", item, &rs)
	if len(rs) == 0 {
		b, _ := json.MarshalIndent(report, "", "  ")
		t.Fatalf("report.json holds no case %s:\n%s", item, b)
	}
	return rs
}

func accDump(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func accNum(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

func accSegs(p string) []string { return strings.Split(strings.Trim(p, "/"), "/") }

// accFraction reads a passed/total pair for kind ("criteria" or "bug") from a
// region's leaves under the given context filter: numbers at paths with a
// segment starting with kind and a segment naming passed or total (or of),
// or a "p/t" string at a path with a segment starting with kind.
func accFraction(ls []accLeaf, kind string) (passed, total float64, ok bool) {
	var hasP, hasT bool
	for _, l := range ls {
		segs := accSegs(l.path)
		kindAt := -1
		for i, s := range segs {
			if strings.HasPrefix(s, kind) {
				kindAt = i
			}
		}
		if kindAt < 0 {
			continue
		}
		if s, isStr := l.val.(string); isStr {
			var p, q int
			if n, _ := fmt.Sscanf(s, "%d/%d", &p, &q); n == 2 {
				return float64(p), float64(q), true
			}
			continue
		}
		f, isNum := accNum(l.val)
		if !isNum {
			continue
		}
		last := segs[len(segs)-1]
		switch {
		case strings.Contains(last, "pass"):
			passed, hasP = f, true
		case strings.Contains(last, "total") || last == "of" || strings.HasSuffix(last, "_of"):
			total, hasT = f, true
		}
	}
	return passed, total, hasP && hasT
}

// accTestEntries lists the maps under v that name the test (top-level
// name, or package-qualified) as one of their string values, with every
// string under each, lower-cased.
func accTestEntries(v any, test string) [][]string {
	var out [][]string
	var walk func(any)
	names := func(s string) bool {
		return s == test || strings.HasSuffix(s, "."+test) || strings.HasSuffix(s, "/"+test) || strings.HasSuffix(s, " "+test)
	}
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			hit := false
			for _, e := range x {
				if s, ok := e.(string); ok && names(s) {
					hit = true
				}
			}
			if hit {
				var ls []accLeaf
				accLeaves(x, "", &ls)
				var strs []string
				for _, l := range ls {
					if s, ok := l.val.(string); ok {
						strs = append(strs, strings.ToLower(s))
					}
				}
				out = append(out, strs)
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}

func accHas(strs []string, want string) bool {
	for _, s := range strs {
		if s == want {
			return true
		}
	}
	return false
}

var accCauses = []string{"fail", "build", "missing"}

// accFailing reports whether the region lists test as failing with the
// given kind ("criterion" or "bug"), bug id ("" for a criterion) and cause.
func accFailing(region any, test, kind, bug, cause string) bool {
	for _, strs := range accTestEntries(region, test) {
		if accHas(strs, kind) && accHas(strs, cause) && (bug == "" || accHas(strs, strings.ToLower(bug))) {
			return true
		}
	}
	return false
}

// accListedFailing reports whether the region lists test with any failing
// cause.
func accListedFailing(region any, test string) bool {
	for _, strs := range accTestEntries(region, test) {
		for _, c := range accCauses {
			if accHas(strs, c) {
				return true
			}
		}
	}
	return false
}

// accStates lists the string values at a "state" key in the region's leaves
// whose context (region context plus the leaf's own path) does or does not
// name the arm.
func accStates(rs []accRegion, arm string, inArm bool) []string {
	var out []string
	for _, r := range rs {
		for _, l := range r.leaves {
			segs := accSegs(l.path)
			if !strings.Contains(segs[len(segs)-1], "state") {
				continue
			}
			s, ok := l.val.(string)
			if !ok {
				continue
			}
			ctx := r.context + " " + l.path
			if arm == "" || strings.Contains(ctx, arm) == inArm {
				out = append(out, s)
			}
		}
	}
	return out
}

// accRows lists the table's rows for a case: lines whose first field is
// the case's id and which hold a held-out count (n/m), so the factory's own
// progress and step tables, if passed through, are not taken for them.
func accRows(stdout, id string) []string {
	var rows []string
	for _, l := range strings.Split(stdout, "\n") {
		if f := strings.Fields(l); len(f) > 0 && f[0] == id && accFrac.MatchString(l) {
			rows = append(rows, l)
		}
	}
	return rows
}

var accFrac = regexp.MustCompile(`\b\d+/\d+\b`)

// accSourceRefs is the source's refs and their shas, to show nothing
// moved them.
func accSourceRefs(t *testing.T, s accSource) string {
	t.Helper()
	return accGit(t, s.dir, "for-each-ref", "--format=%(refname) %(objectname)")
}

// accCaseDirs finds every origin.git under out with a repo beside it: one
// pair per case and arm the run prepared.
func accCaseDirs(t *testing.T, out string) [][2]string {
	t.Helper()
	var pairs [][2]string
	err := filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "origin.git" {
			pairs = append(pairs, [2]string{p, filepath.Join(filepath.Dir(p), "repo")})
			return filepath.SkipDir
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return pairs
}

func TestAcceptanceT128Run(t *testing.T) {
	t.Parallel()
	t.Run("T-128 AC-1: make bench B=replay over pinned cases, with the sessions faked, writes a report with one row a case: the state reached, the sessions and cost, and how many of the case's held-out tests pass", func(t *testing.T) {
		// The Makefile's bench target runs the replay tool for B=replay,
		// with the budget and the max, and passes ARM= to it as -arms.
		dry := accMakeDry(t, "B=replay", "O=/nonexistent/replay-out", "BUDGET=13", "MAX=17")
		line := accToolLine(dry)
		if line == "" {
			t.Errorf("make -s -n bench B=replay runs no ./tools/replay:\n%s", dry)
		}
		for _, want := range []*regexp.Regexp{regexp.MustCompile(`\b13\b`), regexp.MustCompile(`\b17\b`), regexp.MustCompile(`/nonexistent/replay-out`)} {
			if !want.MatchString(line) {
				t.Errorf("the replay line does not pass %s:\n%s", want, line)
			}
		}
		if l := accToolLine(accMakeDry(t, "B=shareshed", "O=/nonexistent/x")); l != "" {
			t.Errorf("make bench B=shareshed runs the replay tool: %s", l)
		}

		// ARM= with another benchmark is refused with the usage line, exit 2,
		// before anything is built or run.
		rec := t.TempDir()
		goRec := filepath.Join(rec, "go")
		recLog := filepath.Join(rec, "go.log")
		if err := testbin.WriteFile(goRec, []byte("#!/bin/sh\necho \"$*\" >> '"+recLog+"'\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("make", "-s", "-f", filepath.Join(accRoot(t), "Makefile"), "bench", "B=shareshed", "ARM=x", "GO="+goRec, "O="+filepath.Join(rec, "out"))
		cmd.Dir = accRoot(t)
		outB, err := cmd.CombinedOutput()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
		if code != 2 || !strings.Contains(string(outB), "usage: make bench") {
			t.Errorf("make bench B=shareshed ARM=x: exit %d without the usage line, want it refused with the usage line, exit 2:\n%s", code, outB)
		}
		if calls := accLines(recLog); len(calls) > 0 {
			t.Errorf("make bench B=shareshed ARM=x ran go before refusing: %v", calls)
		}

		// The run: two cases, the sessions faked.
		s := accMakeSource(t)
		before := accSourceRefs(t, s)
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s, accPinT1(s), accPinT2(s))
		fakeDir, claudeLog, ghLog := accFakes(t, "work")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, code := accRun(t, accEnv(t, fakeDir), cases, accVars(out, benchDir))
		if code != 0 {
			t.Fatalf("replay exited %d, want 0 once the report is written\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		report := accReport(t, out)

		sessions := map[string]int{}
		for _, l := range accLines(claudeLog) {
			for _, id := range []string{"T-1", "T-2"} {
				if strings.Contains(l, " "+id+":") {
					sessions[id]++
				}
			}
		}
		for _, c := range []struct {
			id               string
			state            string
			critP, critT     float64
			bugP, bugT       float64
			critFail, causeF string
		}{
			{id: "T-1", state: "done", critP: 1, critT: 1, bugP: 0, bugT: 2},
			{id: "T-2", state: "done", critP: 0, critT: 1, bugP: 0, bugT: 0, critFail: "AC-1", causeF: "fail"},
		} {
			rs := accCaseRegions(t, report, c.id)
			if sessions[c.id] < 2 {
				t.Fatalf("%s: the fake ran %d sessions, want a build and a ship: %v\nstderr:\n%s", c.id, sessions[c.id], accLines(claudeLog), stderr)
			}
			if st := accStates(rs, "", true); !accHas(st, c.state) {
				t.Errorf("%s: states %v in the report, want %q:\n%s", c.id, st, c.state, accDump(rs[0].m))
			}
			wantCost := 0.25 * float64(sessions[c.id])
			var costOK, sessOK bool
			for _, r := range rs {
				for _, l := range r.leaves {
					segs := accSegs(l.path)
					last := segs[len(segs)-1]
					if f, ok := accNum(l.val); ok && strings.Contains(last, "cost") && math.Abs(f-wantCost) < 1e-6 {
						costOK = true
					}
					if f, ok := accNum(l.val); ok && strings.Contains(last, "session") && int(f) == sessions[c.id] {
						sessOK = true
					}
				}
				// Sessions listed as entries count by their length.
				for k, v := range r.m {
					if list, ok := v.([]any); ok && strings.Contains(strings.ToLower(k), "session") && len(list) == sessions[c.id] {
						sessOK = true
					}
				}
			}
			if !costOK {
				t.Errorf("%s: no cost of %.2f (the fake's %d sessions at $0.25) in the report:\n%s", c.id, wantCost, sessions[c.id], accDump(rs[0].m))
			}
			if !sessOK {
				t.Errorf("%s: the report does not give the %d sessions run:\n%s", c.id, sessions[c.id], accDump(rs[0].m))
			}
			var all []accLeaf
			for _, r := range rs {
				all = append(all, r.leaves...)
			}
			if p, q, ok := accFraction(all, "criteria"); !ok || p != c.critP || q != c.critT {
				t.Errorf("%s: criteria %v/%v (found %v), want %v/%v:\n%s", c.id, p, q, ok, c.critP, c.critT, accDump(rs[0].m))
			}
			if p, q, ok := accFraction(all, "bug"); !ok || p != c.bugP || q != c.bugT {
				t.Errorf("%s: bug held-out tests %v/%v (found %v), want %v/%v:\n%s", c.id, p, q, ok, c.bugP, c.bugT, accDump(rs[0].m))
			}
			if c.critFail != "" && !accFailing(rs[0].m, c.critFail, "criterion", "", c.causeF) {
				var found bool
				for _, r := range rs {
					found = found || accFailing(r.m, c.critFail, "criterion", "", c.causeF)
				}
				if !found {
					t.Errorf("%s: %s is not listed failing as a criterion with cause %s:\n%s", c.id, c.critFail, c.causeF, accDump(rs[0].m))
				}
			}
		}

		// The table: one row a case, with its state and its held-out counts.
		t1Rows, t2Rows := accRows(stdout, "T-1"), accRows(stdout, "T-2")
		if len(t1Rows) != 1 || len(t2Rows) != 1 {
			t.Errorf("the table has %d rows for T-1 and %d for T-2, want one each:\n%s", len(t1Rows), len(t2Rows), stdout)
		} else {
			if !strings.Contains(t1Rows[0], "done") || !strings.Contains(t1Rows[0], "1/1") || !strings.Contains(t1Rows[0], "0/2") {
				t.Errorf("T-1's row does not read done, criteria 1/1 and bug 0/2: %q", t1Rows[0])
			}
			if !strings.Contains(t2Rows[0], "0/1") {
				t.Errorf("T-2's row does not read criteria 0/1: %q", t2Rows[0])
			}
		}

		// Nothing reached a forge or the source.
		if calls := accLines(ghLog); len(calls) > 0 {
			t.Errorf("the replay ran gh: %v", calls)
		}
		if after := accSourceRefs(t, s); after != before {
			t.Errorf("the source's refs moved:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		for _, pair := range accCaseDirs(t, out) {
			for _, url := range strings.Fields(accGit(t, pair[1], "config", "--get-regexp", `^remote\..*\.(url|pushurl)$`)) {
				if strings.HasPrefix(url, "remote.") {
					continue
				}
				if rp, _ := filepath.EvalSymlinks(url); rp != "" {
					url = rp
				}
				op, _ := filepath.EvalSymlinks(pair[0])
				if url != op {
					t.Errorf("%s pushes to %s, not its origin.git", pair[1], url)
				}
			}
		}
	})
}

func TestAcceptanceT128Prepare(t *testing.T) {
	t.Parallel()
	t.Run("T-128 AC-2: a case's working repository is this repository at the first parent of the item's merge, with the item file as it was filed; it holds no later commit and none of the held-out tests", func(t *testing.T) {
		s := accMakeSource(t)
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s, accPinT1(s))
		fakeDir, _, _ := accFakes(t, "idle")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, code := accRun(t, accEnv(t, fakeDir), cases, accVars(out, benchDir, "MAX=3"))
		if code != 0 {
			t.Fatalf("replay exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		pairs := accCaseDirs(t, out)
		if len(pairs) == 0 {
			t.Fatalf("no origin.git under %s", out)
		}

		parent := accGit(t, s.dir, "rev-parse", s.t1+"^1")
		if parent != s.init {
			t.Fatalf("fixture: T-1's merge's first parent is %s, want init %s", parent, s.init)
		}
		// Every commit the source holds past the parent: the merge, the
		// later commits, the branches' commits.
		later := map[string]bool{}
		for _, c := range strings.Fields(accGit(t, s.dir, "rev-list", "--all", "^"+parent)) {
			later[c] = true
		}
		if len(later) < 6 {
			t.Fatalf("fixture: %d later commits", len(later))
		}
		// The held-out files' blobs, at every commit that holds them.
		heldBlobs := map[string]string{}
		for _, p := range append(append([]string{}, accT1Own...), accBug1...) {
			for _, at := range []string{s.t1, s.bug1, s.until} {
				if b, err := accGitErr(s.dir, "rev-parse", at+":"+p); err == nil {
					heldBlobs[b] = p
				}
			}
		}
		filed := accGit(t, s.dir, "show", parent+":docs/work-items/T-1.md")
		if !strings.Contains(filed, "status: pending") {
			t.Fatalf("fixture: T-1 at the parent: %s", filed)
		}

		for _, pair := range pairs {
			origin, repo := pair[0], pair[1]
			if b := accGit(t, origin, "rev-parse", "--is-bare-repository"); b != "true" {
				t.Errorf("%s is not bare", origin)
			}
			if got := accGit(t, origin, "rev-parse", "refs/heads/main"); got != parent {
				t.Errorf("%s: main is %s, want the merge's first parent %s", origin, got, parent)
			}
			if tags := accGit(t, origin, "for-each-ref", "refs/tags"); tags != "" {
				t.Errorf("%s holds tags: %s", origin, tags)
			}
			if got := accGit(t, origin, "show", "refs/heads/main:docs/work-items/T-1.md"); got != filed {
				t.Errorf("%s: the item file at main is\n%s\nwant it as filed:\n%s", origin, got, filed)
			}
			if _, err := os.Stat(repo); err != nil {
				t.Errorf("no repo beside %s: %v", origin, err)
				continue
			}
			for _, g := range []string{origin, repo} {
				for _, c := range strings.Fields(accGit(t, g, "rev-list", "--all")) {
					if later[c] {
						t.Errorf("%s holds %s, a commit past the merge's first parent", g, c)
					}
				}
				for _, l := range strings.Split(accGit(t, g, "rev-list", "--objects", "--all"), "\n") {
					sha, path, _ := strings.Cut(l, " ")
					for _, p := range accAllOut {
						if path == p {
							t.Errorf("%s reaches a held-out path: %s", g, l)
						}
					}
					if p, ok := heldBlobs[sha]; ok {
						t.Errorf("%s reaches %s's blob %s", g, p, sha)
					}
				}
				for _, l := range strings.Split(accGit(t, g, "cat-file", "--batch-all-objects", "--batch-check"), "\n") {
					sha, _, _ := strings.Cut(l, " ")
					if p, ok := heldBlobs[sha]; ok {
						t.Errorf("%s stores %s's blob %s", g, p, sha)
					}
					if later[sha] {
						t.Errorf("%s stores the later commit %s", g, sha)
					}
				}
			}
			for _, p := range accAllOut {
				if _, err := os.Stat(filepath.Join(repo, p)); err == nil {
					t.Errorf("%s's working tree holds the held-out %s", repo, p)
				}
			}
			if b, err := os.ReadFile(filepath.Join(repo, "README.md")); err == nil && strings.Contains(string(b), accLaterMarker) {
				t.Errorf("%s's working tree holds the later commit's README", repo)
			}
			remotes := strings.Fields(accGit(t, repo, "remote"))
			if len(remotes) != 1 || remotes[0] != "origin" {
				t.Errorf("%s's remotes are %v, want origin alone", repo, remotes)
				continue
			}
			url := accGit(t, repo, "remote", "get-url", "origin")
			ru, _ := filepath.EvalSymlinks(url)
			ro, _ := filepath.EvalSymlinks(origin)
			if ru != ro {
				t.Errorf("%s's origin is %s, want %s", repo, url, origin)
			}
		}
	})
}

func TestAcceptanceT128HeldOut(t *testing.T) {
	t.Parallel()
	t.Run("T-128 AC-3: a case's held-out tests are its merge's tests for its criteria and the tests of a later bug whose fix changed the same files, and the report says which of the two each failing test is", func(t *testing.T) {
		s := accMakeSource(t)
		fakeDir, claudeLog, _ := accFakes(t, "idle")
		env := accEnv(t, fakeDir)

		// The merged reference: each case's merge scored as it merged, with
		// no session. T-1's criterion passes; BUG-1's two fail on it, one by
		// its assertion and one because GreetAll is not there yet, each
		// labelled bug and BUG-1; BUG-2, whose fix changed only lines T-1's
		// merge did not write, is not held out.
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s, accPinT1(s), accPinT2(s))
		out := filepath.Join(t.TempDir(), "ref")
		stdout, stderr, code := accRun(t, env, cases, accVars(out, benchDir), "-reference")
		if code != 0 {
			t.Fatalf("replay -reference exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		if calls := accLines(claudeLog); len(calls) > 0 {
			t.Errorf("the reference started sessions: %v", calls)
		}
		report := accReport(t, out)
		t1 := accCaseRegions(t, report, "T-1")
		var t1All []any
		for _, r := range t1 {
			t1All = append(t1All, r.m)
		}
		if !accFailing(t1All, "TestGreetTrims", "bug", "BUG-1", "fail") {
			t.Errorf("T-1: TestGreetTrims not listed failing as bug BUG-1 with cause fail:\n%s", accDump(t1All))
		}
		if !accFailing(t1All, "TestGreetAll", "bug", "BUG-1", "build") {
			t.Errorf("T-1: TestGreetAll not listed failing as bug BUG-1 with cause build:\n%s", accDump(t1All))
		}
		if accListedFailing(t1All, "AC-1") {
			t.Errorf("T-1: AC-1 is listed failing on its own merge:\n%s", accDump(t1All))
		}
		if b, _ := json.Marshal(report); strings.Contains(string(b), "TestOther") || strings.Contains(string(b), "BUG-2") {
			t.Errorf("BUG-2's test is held out though its fix changed no line T-1's or T-2's merge wrote:\n%s", b)
		}
		var t1Leaves []accLeaf
		for _, r := range t1 {
			t1Leaves = append(t1Leaves, r.leaves...)
		}
		if p, q, ok := accFraction(t1Leaves, "criteria"); !ok || p != 1 || q != 1 {
			t.Errorf("T-1 on its merge: criteria %v/%v (found %v), want 1/1", p, q, ok)
		}
		if p, q, ok := accFraction(t1Leaves, "bug"); !ok || p != 0 || q != 2 {
			t.Errorf("T-1 on its merge: bug %v/%v (found %v), want 0/2", p, q, ok)
		}
		t2 := accCaseRegions(t, report, "T-2")
		var t2Leaves []accLeaf
		var t2All []any
		for _, r := range t2 {
			t2Leaves = append(t2Leaves, r.leaves...)
			t2All = append(t2All, r.m)
		}
		if p, q, ok := accFraction(t2Leaves, "criteria"); !ok || p != 1 || q != 1 {
			t.Errorf("T-2 on its merge: criteria %v/%v (found %v), want 1/1", p, q, ok)
		}
		if accListedFailing(t2All, "AC-1") || accListedFailing(t2All, "TestGreetTrims") {
			t.Errorf("T-2 lists a failing test on its own merge, or BUG-1's:\n%s", accDump(t2All))
		}

		// A pin that does not match the rule is refused, naming the case:
		// BUG-1 left out, BUG-2 added, an own path the merge did not add.
		withBug2 := accPinT1(s)
		withBug2.bugs = append(withBug2.bugs, accBugPin{item: "BUG-2", merge: s.bug2, tests: accBug2})
		noBug1 := accPinT1(s)
		noBug1.bugs = nil
		wrongOwn := accPinT1(s)
		wrongOwn.own = []string{"cmd/factory/greet/greet_test.go", "cmd/factory/greet/farewell_test.go"}
		for name, pin := range map[string]accCasePin{"BUG-1 left out": noBug1, "BUG-2 added": withBug2, "an own path the merge did not add": wrongOwn} {
			bd := t.TempDir()
			c := accWriteBench(t, bd, s, pin)
			o := filepath.Join(t.TempDir(), "bad")
			so, se, code := accRun(t, env, c, accVars(o, bd), "-reference")
			if code == 0 {
				t.Errorf("%s: replay -reference exited 0, want the pin refused\nstdout:\n%s\nstderr:\n%s", name, so, se)
			}
			if !strings.Contains(so+se, "T-1") {
				t.Errorf("%s: the refusal does not name the case T-1:\n%s%s", name, so, se)
			}
		}
	})
}

func TestAcceptanceT128Arms(t *testing.T) {
	t.Parallel()
	t.Run("T-128 AC-4: ARM= runs the same cases under an overlay of a step's text or model, as make judge-eval does, and the report sets the arms side by side", func(t *testing.T) {
		dry := accMakeDry(t, "B=replay", "O=/nonexistent/replay-out", "ARM=build-sonnet")
		line := accToolLine(dry)
		if line == "" || !regexp.MustCompile(`-{1,2}arms[ =]'?build-sonnet'?`).MatchString(line) {
			t.Errorf("make -s -n bench B=replay ARM=build-sonnet does not pass -arms build-sonnet to ./tools/replay:\n%s", dry)
		}

		s := accMakeSource(t)
		before := accSourceRefs(t, s)
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s, accPinT1(s), accPinT2(s))

		// An unknown arm, the baseline's name, or an arm named twice is a
		// usage error before any case runs.
		for _, arm := range []string{"no-such-arm", "baseline", "build-fake,build-fake"} {
			fakeDir, claudeLog, _ := accFakes(t, "work")
			out := filepath.Join(t.TempDir(), "bad")
			so, se, code := accRun(t, accEnv(t, fakeDir), cases, accVars(out, benchDir, "ARM="+arm))
			if code == 0 {
				t.Errorf("ARM=%s: replay exited 0, want a usage error\nstdout:\n%s\nstderr:\n%s", arm, so, se)
			}
			if calls := accLines(claudeLog); len(calls) > 0 {
				t.Errorf("ARM=%s: sessions ran before the refusal: %v", arm, calls)
			}
			if pairs := accCaseDirs(t, out); len(pairs) > 0 {
				t.Errorf("ARM=%s: cases were prepared before the refusal: %v", arm, pairs)
			}
		}

		// A model arm and a text arm of the build step, beside the baseline.
		fakeDir, claudeLog, ghLog := accFakes(t, "work")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, code := accRun(t, accEnv(t, fakeDir), cases, accVars(out, benchDir, "ARM=build-fake,build-text", "BUDGET=60"))
		if code != 0 {
			t.Fatalf("replay with two arms exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}

		// Each case's build ran three times: the baseline's (the step's own
		// model, opus, and text), the model arm's (sonnet), the text arm's
		// (the overlaid text, the step's model).
		type count struct{ builds, sonnet, marker, both int }
		per := map[string]*count{"T-1": {}, "T-2": {}}
		for _, l := range accLines(claudeLog) {
			for id, c := range per {
				if !strings.HasPrefix(l, "# sf-build "+id+":") {
					continue
				}
				c.builds++
				son := strings.Contains(l, "--model sonnet")
				mark := strings.Contains(l, "marker=yes")
				if son {
					c.sonnet++
				}
				if mark {
					c.marker++
				}
				if son && mark {
					c.both++
				}
			}
		}
		for id, c := range per {
			if c.builds != 3 || c.sonnet != 1 || c.marker != 1 || c.both != 0 {
				t.Errorf("%s: %d builds, %d with --model sonnet, %d with the text arm's overlay, %d with both; want 3, 1, 1, 0:\n%s", id, c.builds, c.sonnet, c.marker, c.both, strings.Join(accLines(claudeLog), "\n"))
			}
		}

		// The report holds the baseline and both arms for each case.
		report := accReport(t, out)
		for _, id := range []string{"T-1", "T-2"} {
			rs := accCaseRegions(t, report, id)
			if st := accStates(rs, "build-fake", true); !accHas(st, "done") {
				t.Errorf("%s: no state done under the arm build-fake in the report (states %v):\n%s", id, st, accDump(report))
			}
			if st := accStates(rs, "build-text", true); !accHas(st, "done") {
				t.Errorf("%s: no state done under the arm build-text in the report (states %v):\n%s", id, st, accDump(report))
			}
			var baseline []string
			for _, r := range rs {
				for _, l := range r.leaves {
					segs := accSegs(l.path)
					ctx := r.context + " " + l.path
					if st, ok := l.val.(string); ok && strings.Contains(segs[len(segs)-1], "state") && !strings.Contains(ctx, "build-fake") && !strings.Contains(ctx, "build-text") {
						baseline = append(baseline, st)
					}
				}
			}
			if !accHas(baseline, "done") {
				t.Errorf("%s: no baseline state in the report beside the arms:\n%s", id, accDump(report))
			}
		}

		// The table sets the arms side by side: one row a case holding each
		// arm's state, under a header naming the arms.
		var header bool
		for _, l := range strings.Split(stdout, "\n") {
			if strings.Contains(l, "build-fake") && strings.Contains(l, "build-text") {
				header = true
			}
		}
		rows := map[string][]string{"T-1": accRows(stdout, "T-1"), "T-2": accRows(stdout, "T-2")}
		if !header {
			t.Errorf("no table line names both arms:\n%s", stdout)
		}
		for _, id := range []string{"T-1", "T-2"} {
			if len(rows[id]) != 1 || strings.Count(rows[id][0], "done") < 3 {
				t.Errorf("%s: rows %q, want one row with the baseline's and both arms' done:\n%s", id, rows[id], stdout)
			}
		}

		if calls := accLines(ghLog); len(calls) > 0 {
			t.Errorf("the replay ran gh: %v", calls)
		}
		if after := accSourceRefs(t, s); after != before {
			t.Errorf("the source's refs moved:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})
}
