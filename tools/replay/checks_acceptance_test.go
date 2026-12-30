package main_test

// T-148's acceptance tests, written before the build from the item and its
// plan alone (T-127). They reach the replay from outside, as T-128's do and
// with their helpers: the Makefile's bench line, the tool built here and run
// as a process, a fixture source repository, a fake claude and a fake gh, and
// what is left on disk and printed. The pins are read through replaycase.Load
// and Checker.Check, the calls make check and the tool make, and make check's
// own test is run on a copy of this repository's pins with some taken away.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// The fixture source: a command, cmd/factory, that knows no word at first.
// T-1 adds greet, bye and count; T-2, after it, adds shout. BUG-1 and BUG-2
// each change a line T-1 wrote; BUG-2's tests call a function its fix added.
const (
	chkMain = `package main

import (
	"fmt"
	"os"
)

var commands = map[string]func([]string) string{}

func main() {
	if len(os.Args) > 1 {
		if f, ok := commands[os.Args[1]]; ok {
			fmt.Println(f(os.Args[2:]))
			return
		}
	}
	fmt.Fprintln(os.Stderr, "unknown command")
	os.Exit(2)
}
`
	// The test file the base already has.
	chkStopTest = `package statustest

import "testing"

func TestStop(t *testing.T) {
	if len("stop") != 4 {
		t.Fatal("stop")
	}
}
`
	// What a build adds to it in AC-4: the name of the held-out helper.
	chkClash = `
func stopLoop(n int) int { return n + 1 }

func TestStopLoop(t *testing.T) {
	if stopLoop(1) != 2 {
		t.Fatal("stopLoop")
	}
}
`
	chkT1Cmd = `package main

import (
	"fmt"

	"example.com/tiny/cmd/factory/words"
)

func init() {
	commands["greet"] = func(a []string) string { return words.Greet(a[0]) }
	commands["bye"] = func(a []string) string { return words.Bye(a[0]) }
	commands["count"] = func(a []string) string { return fmt.Sprint(words.Count(a)) }
}
`
	chkWords = `package words

// Greet greets.
func Greet(name string) string {
	return "hello, " + name
}

// Bye says bye.
func Bye(name string) string {
	return "bye, " + name
}

// Count counts.
func Count(ws []string) int {
	return len(ws)
}
`
	// The merge's own test, beside the base's stop_test.go: it asserts the
	// merge's wording and declares the helper a build may declare too.
	chkOwnTest = `package statustest

import (
	"testing"

	"example.com/tiny/cmd/factory/words"
)

func stopLoop(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGreet(t *testing.T) {
	stopLoop(t, words.Greet("bob"), "hello, bob")
	stopLoop(t, words.Bye("bob"), "bye, bob")
}
`
	chkTrimTest = `package words

import "testing"

func TestGreetTrims(t *testing.T) {
	if Greet(" bob ") != Greet("bob") {
		t.Fatal(Greet(" bob "))
	}
}
`
	chkEachTest = `package PKG

import (
	"testing"

	"example.com/tiny/cmd/factory/words"
)

func TestEach_PKG(t *testing.T) {
	if len(words.Each("a", "b")) != 2 {
		t.Fatal("Each")
	}
}
`
	chkT2Cmd = `package main

import "strings"

func init() {
	commands["shout"] = func(a []string) string { return strings.ToUpper(a[0]) }
}
`
	chkShoutTest = `package statustest

import "testing"

func TestShout(t *testing.T) {}
`
)

var (
	chkOwn1  = "cmd/factory/statustest/greet_test.go"
	chkOwn2  = "cmd/factory/statustest/shout_test.go"
	chkTrim  = "cmd/factory/words/trim_test.go"
	chkEach  = []string{"cmd/factory/eacha/each_test.go", "cmd/factory/eachb/each_test.go"}
	chkT1Acs = []string{
		"AC-1 `greet <name>` prints a line that holds the name",
		"AC-2 `bye <name>` prints a line that holds the name",
		"AC-3 the messages read well",
		"AC-4 `count <word>...` prints how many words it was given",
		"AC-5 the help reads well",
	}
	chkT2Acs = []string{
		"AC-1 `shout <name>` prints the name in capitals",
		"AC-2 shouting is not rude",
	}
)

func chkItem(id, kind, status string, acs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %s\ntitle: the words of %s\nstatus: %s\nkind: %s\npriority: high\nmilestone: M1\nacceptance:\n", id, id, status, kind)
	for _, a := range acs {
		fmt.Fprintf(&b, "  - %q\n", a)
	}
	fmt.Fprintf(&b, "---\n\n# %s: the words of %s\n", id, id)
	return b.String()
}

type chkSource struct{ dir, t1, t2, bug1, bug2 string }

// chkMakeSource builds the source. T-1's file is filed with five criteria;
// its merge drops AC-5 from it and adds an AC-6, so that a reader of any
// commit but the merge's first parent reads other criteria.
func chkMakeSource(t *testing.T) chkSource {
	t.Helper()
	d := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	gitfixture.Init(t, d, "-b", "main")
	accGit(t, d, "config", "user.name", "Fixture")
	accGit(t, d, "config", "user.email", "fixture@example.com")
	n := 0
	merge := func(branch string, files map[string]string) string {
		n++
		accGit(t, d, "checkout", "-q", "-b", branch)
		for p, body := range files {
			accWrite(t, d, p, body)
		}
		accCommit(t, d, "chore: "+branch)
		accGit(t, d, "checkout", "-q", "main")
		accGit(t, d, "merge", "-q", "--no-ff", "-m", fmt.Sprintf("Merge pull request #%d from o/%s", n, branch), branch)
		return accGit(t, d, "rev-parse", "HEAD")
	}
	accWrite(t, d, "go.mod", "module example.com/tiny\n\ngo 1.21\n")
	accWrite(t, d, ".claude/factory.yml", accAdapter)
	accWrite(t, d, "cmd/factory/main.go", chkMain)
	accWrite(t, d, "cmd/factory/statustest/stop_test.go", chkStopTest)
	accWrite(t, d, "docs/work-items/T-1.md", chkItem("T-1", "chore", "pending", chkT1Acs))
	accWrite(t, d, "docs/work-items/T-2.md", chkItem("T-2", "chore", "pending", chkT2Acs))
	accCommit(t, d, "chore: init")

	s := chkSource{dir: d}
	s.t1 = merge("chore/T-1-words", map[string]string{
		"cmd/factory/t1.go":          chkT1Cmd,
		"cmd/factory/words/words.go": chkWords,
		chkOwn1:                      chkOwnTest,
		"docs/work-items/T-1.md":     chkItem("T-1", "chore", "done", append(slices.Clone(chkT1Acs[:4]), "AC-6 a later criterion")),
	})
	s.t2 = merge("chore/T-2-shout", map[string]string{
		"cmd/factory/t2.go":      chkT2Cmd,
		chkOwn2:                  chkShoutTest,
		"docs/work-items/T-2.md": chkItem("T-2", "chore", "done", chkT2Acs),
	})
	trimmed := strings.Replace(strings.Replace(chkWords, `"hello, " + name`, `"hello, " + strings.TrimSpace(name)`, 1),
		"package words\n", "package words\n\nimport \"strings\"\n", 1)
	s.bug1 = merge("fix/BUG-1-trim", map[string]string{
		"cmd/factory/words/words.go": trimmed,
		chkTrim:                      chkTrimTest,
		"docs/work-items/BUG-1.md":   chkItem("BUG-1", "bug", "done", []string{"AC-1 greet trims"}),
	})
	s.bug2 = merge("fix/BUG-2-each", map[string]string{
		"cmd/factory/words/words.go": strings.Replace(trimmed, "return len(ws)", "return len(Each(ws...))", 1) +
			"\n// Each lists.\nfunc Each(ws ...string) []string {\n\treturn ws\n}\n",
		chkEach[0]:                 strings.ReplaceAll(chkEachTest, "PKG", "eacha"),
		chkEach[1]:                 strings.ReplaceAll(chkEachTest, "PKG", "eachb"),
		"docs/work-items/BUG-2.md": chkItem("BUG-2", "bug", "done", []string{"AC-1 count lists"}),
	})
	return s
}

// chkPatch is a git patch from the commit at to that commit with files
// written over it.
func chkPatch(t *testing.T, s chkSource, at string, files map[string]string) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "other")
	gitfixture.Clone(t, s.dir, d, "-q")
	accGit(t, d, "checkout", "-q", "--detach", at)
	for p, body := range files {
		accWrite(t, d, p, body)
	}
	accGit(t, d, "add", "-A")
	cmd := exec.Command("git", "-C", d, "diff", "--cached", "--no-ext-diff", "--binary", "HEAD")
	cmd.Env = append(os.Environ(), testgit.Env()...)
	out, err := cmd.Output() // untrimmed: a patch ends as git ends it
	if err != nil || len(out) == 0 {
		t.Fatalf("git diff: %v, %d bytes", err, len(out))
	}
	return string(out)
}

// chkHead begins every check file: its own TestMain builds the tree's
// command, and stopLoop runs it.
const chkHead = `package replaychecks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
IMPORT)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "check")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "tiny")
	if out, err := exec.Command("go", "build", "-o", bin, "example.com/tiny/cmd/factory").CombinedOutput(); err != nil {
		fmt.Printf("%s", out)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func stopLoop(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command(bin, args...).Output()
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return string(out)
}
`

const chkUseWords = "\n\t\"example.com/tiny/cmd/factory/words\"\n"

func chkFile(imports string, funcs ...string) string {
	return strings.Replace(chkHead, "IMPORT", imports, 1) + "\n" + strings.Join(funcs, "\n")
}

// chkHolds is a criterion's check: what the command prints holds want.
func chkHolds(ac int, want string, args ...string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = fmt.Sprintf("%q", a)
	}
	return fmt.Sprintf("func TestAC%d(t *testing.T) {\n\tif got := stopLoop(t, %s); !strings.Contains(got, %q) {\n\t\tt.Fatal(got)\n\t}\n}\n", ac, strings.Join(q, ", "), want)
}

var (
	chkGreet = chkHolds(1, "bob", "greet", "bob")
	chkBye   = chkHolds(2, "bob", "bye", "bob")
	chkCount = chkHolds(4, "3", "count", "a", "b", "c")
	chkShout = chkHolds(1, "BOB", "shout", "bob")
)

// chkCase is one case's pin and its two files; an empty file is not written.
type chkCase struct {
	item, merge, onto string
	own               []string
	dropped           map[string]string
	bugs              []map[string]any
	check, patch      string
}

// chkCases are the two cases, their pins right: T-1 with three checks and
// two drops, its other build a patch onto the merge; T-2 with one of each,
// its other build a patch onto the merge's first parent.
func chkCases(t *testing.T, s chkSource) []chkCase {
	t.Helper()
	otherWords := strings.NewReplacer(`"hello, " + name`, `"Good day " + name + "!"`, `"bye, " + name`, `"so long " + name`, "Count", "Number").Replace(chkWords)
	otherCmd := strings.Replace(chkT1Cmd, "fmt.Sprint(words.Count(a))", `fmt.Sprintf("words given: %d", words.Number(a))`, 1)
	return []chkCase{
		{
			item: "T-1", merge: s.t1, onto: "merge", own: []string{chkOwn1},
			dropped: map[string]string{"AC-3": "reading well is no fact", "AC-5": "there is no help to read"},
			bugs: []map[string]any{
				{"item": "BUG-1", "merge": s.bug1, "tests": []string{chkTrim}},
				{"item": "BUG-2", "merge": s.bug2, "tests": chkEach, "left_out": "they call Each, which the fix added"},
			},
			check: chkFile("", chkGreet, chkBye, chkCount),
			patch: chkPatch(t, s, s.t1, map[string]string{"cmd/factory/words/words.go": otherWords, "cmd/factory/t1.go": otherCmd}),
		},
		{
			item: "T-2", merge: s.t2, onto: "parent", own: []string{chkOwn2},
			dropped: map[string]string{"AC-2": "rudeness is not printed"},
			check:   chkFile("", chkShout),
			patch: chkPatch(t, s, s.t2+"^1", map[string]string{
				"cmd/factory/t2.go": strings.Replace(chkT2Cmd, "return ", `return "LOUD: " + `, 1),
			}),
		},
	}
}

// chkWriteBench writes <dir>/replay: cases.yml, each case's checks and an
// arm on another model; it returns cases.yml's path.
func chkWriteBench(t *testing.T, dir string, s chkSource, cases ...chkCase) string {
	t.Helper()
	var list []map[string]any
	for _, c := range cases {
		m := map[string]any{"item": c.item, "merge": c.merge, "own": c.own, "bugs": c.bugs,
			"other": map[string]string{"onto": c.onto, "from": "by hand: every message"}}
		if len(c.dropped) > 0 {
			m["dropped"] = c.dropped
		}
		list = append(list, m)
		if c.check != "" {
			accWrite(t, dir, "replay/checks/"+c.item+"/check_test.go.txt", c.check)
		}
		if c.patch != "" {
			accWrite(t, dir, "replay/checks/"+c.item+"/other.patch", c.patch)
		}
	}
	b, err := yaml.Marshal(map[string]any{"source": s.dir, "until": s.bug2, "cases": list})
	if err != nil {
		t.Fatal(err)
	}
	accWrite(t, dir, "replay/cases.yml", string(b))
	accWrite(t, dir, "replay/arms/build-fake.md", "---\nstep: build\nmodel: sonnet\n---\n")
	return filepath.Join(dir, "replay", "cases.yml")
}

// chkFake is the fake claude: a build copies DIR/builds/<ID>-<baseline|arm>
// over the case's clone, the arm's when it runs on sonnet; a ship marks the
// item done.
const chkFake = `#!/bin/sh
head=$(sed -n 1p)
echo "$head" >> 'DIR/claude.log'
id=$(printf '%s\n' "$head" | sed -n 's/^# sf-[a-z-]* \([A-Z]*-[0-9]*\).*/\1/p')
run=baseline
case "$*" in *"--model sonnet"*) run=arm ;; esac
case "$head" in
"# sf-build "*)
  cp -R "DIR/builds/$id-$run/." . && git add -A && git commit -qm "chore: $id build" ;;
"# sf-ship "*)
  sed -i.bak 's/status: in-progress/status: done/' "docs/work-items/$id.md" && rm -f "docs/work-items/$id.md.bak"
  git commit -qam "docs($id): done" ;;
esac >&2
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":0.25,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// chkFakes writes the fakes and the builds the fake claude copies, each with
// a test naming every criterion of its item, so that the item reads built.
func chkFakes(t *testing.T, builds map[string]map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, files := range builds {
		for p, body := range files {
			accWrite(t, dir, "builds/"+name+"/"+p, body)
		}
		id, _, _ := strings.Cut(strings.TrimPrefix(name, "T-"), "-")
		acs := chkT1Acs
		if id == "2" {
			acs = chkT2Acs
		}
		var b strings.Builder
		fmt.Fprintf(&b, "package main\n\nimport \"testing\"\n\nfunc TestBuilt%s(t *testing.T) {\n", id)
		for _, a := range acs {
			ac, text, _ := strings.Cut(a, " ")
			fmt.Fprintf(&b, "\tt.Run(%q, func(t *testing.T) {})\n", "T-"+id+" "+ac+": "+text)
		}
		b.WriteString("}\n")
		accWrite(t, dir, "builds/"+name+"/cmd/factory/built"+id+"_test.go", b.String())
	}
	for name, body := range map[string]string{
		"claude": strings.ReplaceAll(chkFake, "DIR", dir),
		"gh":     "#!/bin/sh\necho \"$*\" >> '" + dir + "/gh.log'\nexit 1\n",
	} {
		if err := testbin.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// The builds: words of their own, as a session would choose. A right build
// words everything unlike the merge; a wrong one says bye to nobody.
func chkBuildT1(right, trims bool) map[string]string {
	w := strings.NewReplacer(`"hello, " + name`, `"Hi " + name`, `"bye, " + name`, `name + " leaves"`).Replace(chkWords)
	if !right {
		w = strings.Replace(w, `name + " leaves"`, `"somebody leaves"`, 1)
	}
	if trims {
		w = strings.Replace(strings.Replace(w, `"Hi " + name`, `"Hi " + strings.TrimSpace(name)`, 1), "package words\n", "package words\n\nimport \"strings\"\n", 1)
	}
	return map[string]string{"cmd/factory/words/words.go": w, "cmd/factory/t1.go": chkT1Cmd}
}

// chkReport is what the tests read of report.json.
type chkReport struct {
	Dropped         int
	BugTestsLeftOut int `json:"bug_tests_left_out"`
	Totals          map[string]struct{ Criteria, Bug *chkPair }
	Cases           []struct {
		Item        string
		Dropped     []struct{ Criterion, Reason string }
		BugsLeftOut []struct {
			Item, Reason string
			Tests        []string
		} `json:"bugs_left_out"`
		Runs map[string]struct {
			State         string
			Criteria, Bug *chkPair
			Failing       []struct{ Kind, Criterion, Test, Bug, Cause string }
		}
	}
}

type chkPair struct{ Passed, Total int }

func (p *chkPair) String() string {
	if p == nil {
		return "none"
	}
	return fmt.Sprintf("%d/%d", p.Passed, p.Total)
}

// chkReplay runs the bench line over the fixture with the arm beside the
// baseline and returns the report, its text and the table.
func chkReplay(t *testing.T, s chkSource, fakes string, cases ...chkCase) (rep chkReport, text, stdout, out string) {
	t.Helper()
	benchDir := t.TempDir()
	yml := chkWriteBench(t, benchDir, s, cases...)
	out = filepath.Join(t.TempDir(), "run")
	stdout, stderr, code := accRun(t, accEnv(t, fakes), yml, accVars(out, benchDir, "ARM=build-fake"))
	if code != 0 {
		t.Fatalf("replay exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatalf("report.json does not read as the plan's format: %v\n%s", err, b)
	}
	if len(rep.Cases) != len(cases) {
		t.Fatalf("report.json has %d cases, want %d:\n%s", len(rep.Cases), len(cases), b)
	}
	return rep, string(b), stdout, out
}

func TestAcceptanceT148Score(t *testing.T) {
	t.Parallel()
	t.Run("T-148 AC-1: `make bench B=replay` over pinned cases, with the sessions faked, scores each run by its item's criteria: the table and `report.json` give, per case and in total, the criteria whose check passed, of those checked, and how many criteria were dropped; `report.json` names each dropped criterion with its reason, and each failed one", func(t *testing.T) {
		// The baseline misses T-1's AC-2 alone; the arm meets everything and
		// does not have BUG-1. Neither uses the merge's words.
		s := chkMakeSource(t)
		t2 := map[string]string{"cmd/factory/t2.go": strings.Replace(chkT2Cmd, "strings.ToUpper(a[0])", `strings.ToUpper(a[0]) + "!!"`, 1)}
		fakes := chkFakes(t, map[string]map[string]string{
			"T-1-baseline": chkBuildT1(false, false), "T-1-arm": chkBuildT1(true, true),
			"T-2-baseline": t2, "T-2-arm": t2,
		})
		rep, text, stdout, _ := chkReplay(t, s, fakes, chkCases(t, s)...)

		type want struct{ criteria, bug, failing string }
		for i, c := range []struct {
			item, dropped string
			runs          map[string]want
		}{
			{"T-1", "AC-3: reading well is no fact; AC-5: there is no help to read", map[string]want{
				"baseline": {"2/3", "0/1", "bug BUG-1 fail; criterion AC-2 fail"}, "build-fake": {"3/3", "1/1", ""}}},
			{"T-2", "AC-2: rudeness is not printed", map[string]want{
				"baseline": {"1/1", "0/0", ""}, "build-fake": {"1/1", "0/0", ""}}},
		} {
			got := rep.Cases[i]
			if got.Item != c.item {
				t.Fatalf("case %d is %s, want %s:\n%s", i, got.Item, c.item, text)
			}
			var dropped []string
			for _, d := range got.Dropped {
				dropped = append(dropped, d.Criterion+": "+d.Reason)
			}
			sort.Strings(dropped)
			if g := strings.Join(dropped, "; "); g != c.dropped {
				t.Errorf("%s: report.json's dropped criteria are %q, want %q", c.item, g, c.dropped)
			}
			for run, w := range c.runs {
				r, ok := got.Runs[run]
				if !ok || r.State != "done" {
					t.Errorf("%s %s: state %q, want done (the fixture's sessions finish it):\n%s", c.item, run, r.State, text)
				}
				if r.Criteria.String() != w.criteria || r.Bug.String() != w.bug {
					t.Errorf("%s %s: criteria %s and bug %s, want %s and %s", c.item, run, r.Criteria, r.Bug, w.criteria, w.bug)
				}
				var failing []string
				for _, f := range r.Failing {
					failing = append(failing, f.Kind+" "+f.Criterion+f.Bug+" "+f.Cause)
				}
				sort.Strings(failing)
				if g := strings.Join(failing, "; "); g != w.failing {
					t.Errorf("%s %s: failing %q, want %q", c.item, run, g, w.failing)
				}
			}
		}
		if rep.Dropped != 3 {
			t.Errorf("report.json counts %d dropped criteria in all, want 3", rep.Dropped)
		}
		for run, w := range map[string]string{"baseline": "3/4 0/1", "build-fake": "4/4 1/1"} {
			if g := rep.Totals[run].Criteria.String() + " " + rep.Totals[run].Bug.String(); g != w {
				t.Errorf("%s: totals of criteria and bug tests %s, want %s", run, g, w)
			}
		}

		// The bug tests no result can compile are counted, not scored.
		if rep.BugTestsLeftOut != 2 {
			t.Errorf("report.json counts %d bug tests left out, want BUG-2's 2", rep.BugTestsLeftOut)
		}
		if l := rep.Cases[0].BugsLeftOut; len(l) != 1 || l[0].Item != "BUG-2" || len(l[0].Tests) != 2 || l[0].Reason != "they call Each, which the fix added" {
			t.Errorf("T-1's bugs left out are %+v, want BUG-2, its two tests and the pin's reason", l)
		}

		// The table: a row a case and a total row, DROPPED once, then each
		// run's criteria and bug counts.
		var header string
		for _, l := range strings.Split(stdout, "\n") {
			if strings.HasPrefix(l, "CASE") {
				header = l
			}
		}
		if f := strings.Fields(header); !slices.Contains(f, "DROPPED") || strings.Count(header, "CRITERIA") != 2 || slices.Contains(f, "OWN") {
			t.Errorf("the table's header is %q, want DROPPED and a CRITERIA for each of the two runs", header)
		}
		for id, w := range map[string][]string{
			"T-1":   {"2", "2/3", "0/1", "3/3", "1/1"},
			"T-2":   {"1", "1/1", "0/0", "1/1", "0/0"},
			"total": {"3", "3/4", "0/1", "4/4", "1/1"},
		} {
			rows := accRows(stdout, id)
			if len(rows) != 1 {
				t.Errorf("the table has %d rows for %s, want 1:\n%s", len(rows), id, stdout)
				continue
			}
			if g := append([]string{strings.Fields(rows[0])[1]}, accFrac.FindAllString(rows[0], -1)...); !slices.Equal(g, w) {
				t.Errorf("%s's row gives dropped, then criteria and bug a run, as %v, want %v: %q", id, g, w, rows[0])
			}
		}
		if !regexp.MustCompile(`(?mi)^.*(\b2\b.*bug test|bug test.*\b2\b).*$`).MatchString(stdout) {
			t.Errorf("no line under the table says 2 bug tests were left out:\n%s", stdout)
		}
		if calls := accLines(filepath.Join(fakes, "gh.log")); len(calls) > 0 {
			t.Errorf("the replay ran gh: %v", calls)
		}
	})
}

var chkFault = regexp.MustCompile(`\b(T-\d+)\b.*\b(AC-\d+)\b.*\bon (?:the |its )?(merge|other|parent)\b`)

// chkFaults are the faults a try printed, "T-1 AC-1 other" each, sorted.
func chkFaults(out string) []string {
	var fs []string
	for _, l := range strings.Split(out, "\n") {
		if m := chkFault.FindStringSubmatch(l); m != nil && !strings.Contains(l, "note:") {
			fs = append(fs, strings.Join(m[1:], " "))
		}
	}
	sort.Strings(fs)
	return slices.Compact(fs)
}

func TestAcceptanceT148Try(t *testing.T) {
	t.Parallel()
	t.Run("T-148 AC-2: One command that starts no session tries every pinned check on three trees of its case: the item's merge, the other correct build pinned for it, and the merge's first parent. It exits non-zero and names the case, the criterion and the tree when a check fails, or does not compile, on either correct build, or passes on the first parent; it exits 0 when there is none of these", func(t *testing.T) {
		s := chkMakeSource(t)
		good := chkCases(t, s)
		_, tool := accBuilds(t)
		undefined := "func TestAC4(t *testing.T) {\n\tnotThere()\n}\n"
		mergesName := "func TestAC4(t *testing.T) {\n\tif words.Count([]string{\"a\"}) != 1 || !strings.Contains(stopLoop(t, \"count\", \"a\"), \"1\") {\n\t\tt.Fatal()\n\t}\n}\n"
		always := "func TestAC4(t *testing.T) {\n\tt.Log(bin)\n}\n"
		skips := "func TestAC2(t *testing.T) {\n\tt.Skip(\"not today\")\n}\n"
		for _, c := range []struct {
			name   string
			change func(t1, t2 *chkCase)
			only   string   // -case
			want   []string // the faults; none: exit 0
			trees  string   // trees on which the whole file fails, so any criterion of T-1 may be named
		}{
			{name: "every check is fair", change: func(_, _ *chkCase) {}},
			{name: "a check that asks for the merge's words fails on the other build",
				change: func(c, _ *chkCase) {
					c.check = chkFile("", chkHolds(1, "hello, bob", "greet", "bob"), chkBye, chkCount)
				},
				want: []string{"T-1 AC-1 other"}},
			{name: "a check that asks for the other build's words fails on the merge",
				change: func(c, _ *chkCase) {
					c.check = chkFile("", chkGreet, chkHolds(2, "so long bob", "bye", "bob"), chkCount)
				},
				want: []string{"T-1 AC-2 merge"}},
			{name: "a check that passes on anything passes on the parent",
				change: func(c, _ *chkCase) { c.check = chkFile("", chkGreet, chkBye, always) },
				want:   []string{"T-1 AC-4 parent"}},
			{name: "a check that skips has not passed on a correct build",
				change: func(c, _ *chkCase) { c.check = chkFile("", chkGreet, skips, chkCount) },
				want:   []string{"T-1 AC-2 merge", "T-1 AC-2 other"}},
			{name: "a check that compiles nowhere",
				change: func(c, _ *chkCase) { c.check = chkFile("", chkGreet, chkBye, undefined) },
				want:   []string{"T-1 AC-4 merge", "T-1 AC-4 other"}, trees: "merge other"},
			{name: "a check that calls the merge's code does not compile on the other build",
				change: func(c, _ *chkCase) { c.check = chkFile(chkUseWords, chkGreet, chkBye, mergesName) },
				want:   []string{"T-1 AC-4 other"}, trees: "other"},
			{name: "a check that does not compile on the parent alone does not pass there",
				change: func(c, _ *chkCase) {
					c.check = chkFile(chkUseWords, chkGreet, chkBye, chkCount, "var _ = words.Greet\n")
				}},
			{name: "another build whose patch does not apply",
				change: func(c, _ *chkCase) { c.patch = strings.ReplaceAll(c.patch, `"hello, "`, `"howdy, "`) },
				want:   []string{"T-1 AC-1 other", "T-1 AC-2 other", "T-1 AC-4 other"}},
			{name: "a fault in the second case",
				change: func(_, c *chkCase) { c.check = chkFile("", chkHolds(1, "LOUD", "shout", "bob")) },
				want:   []string{"T-2 AC-1 merge"}},
			{name: "a fault in the case -case leaves out",
				change: func(_, c *chkCase) { c.check = chkFile("", chkHolds(1, "LOUD", "shout", "bob")) },
				only:   "T-1"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				t1, t2 := good[0], good[1]
				c.change(&t1, &t2)
				yml := chkWriteBench(t, t.TempDir(), s, t1, t2)
				fakes := chkFakes(t, nil)
				args := []string{"-cases", yml, "-out", filepath.Join(t.TempDir(), "try"), "-try"}
				if c.only != "" {
					args = append(args, "-case", c.only)
				}
				cmd := exec.Command(tool, args...)
				cmd.Dir = accRoot(t)
				cmd.Env = accEnv(t, fakes)
				var so, se bytes.Buffer
				cmd.Stdout, cmd.Stderr = &so, &se
				err := cmd.Run()
				if _, exited := err.(*exec.ExitError); err != nil && !exited {
					t.Fatal(err)
				}
				both := fmt.Sprintf("stdout:\n%s\nstderr:\n%s", &so, &se)
				if ok := cmd.ProcessState.ExitCode() == 0; ok != (len(c.want) == 0) {
					t.Errorf("exit %d, want zero: %v\n%s", cmd.ProcessState.ExitCode(), len(c.want) == 0, both)
				}
				got := chkFaults(so.String() + "\n" + se.String())
				for _, w := range c.want {
					if !slices.Contains(got, w) {
						t.Errorf("no line names the case, the criterion and the tree %q; the faults read %q\n%s", w, got, both)
					}
				}
				for _, g := range got {
					tree := g[strings.LastIndex(g, " ")+1:]
					if !slices.Contains(c.want, g) && !(strings.HasPrefix(g, "T-1 ") && slices.Contains(strings.Fields(c.trees), tree)) {
						t.Errorf("a fault names %q, which is fair\n%s", g, both)
					}
				}
				// Every check was tried, and the drops counted.
				counts := []string{"T-1: 3 checked, 2 dropped"}
				if c.only == "" {
					counts = append(counts, "T-2: 1 checked, 1 dropped")
				}
				for _, w := range counts {
					if !strings.Contains(so.String(), w) {
						t.Errorf("stdout does not say %q\n%s", w, both)
					}
				}
				if len(c.want) == 0 {
					lines := strings.Split(strings.TrimSpace(so.String()), "\n")
					want := []string{"4", "3", "0"}
					if c.only != "" {
						want = []string{"3", "2", "0"}
					}
					if g := regexp.MustCompile(`\b\d+\b`).FindAllString(lines[len(lines)-1], -1); !slices.Equal(g, want) {
						t.Errorf("the last line %q gives checked, dropped and faults as %v, want %v", lines[len(lines)-1], g, want)
					}
				}
				for _, l := range []string{"claude.log", "gh.log"} {
					if calls := accLines(filepath.Join(fakes, l)); len(calls) > 0 {
						t.Errorf("the try started something (%s): %v", l, calls)
					}
				}
			})
		}
	})
}

// chkCheck is what make check and the tool do with a cases.yml: load it and
// check each case. It returns every fault.
func chkCheck(yml, module string) (string, error) {
	f, err := replaycase.Load(yml)
	if err != nil {
		return err.Error(), nil
	}
	src, err := replaycase.Resolve(f.Source, module)
	if err != nil {
		return "", err
	}
	k, err := replaycase.NewChecker(src, f.Until)
	if err != nil {
		return "", err
	}
	var bad []string
	for _, c := range f.Cases {
		if err := k.Check(c); err != nil {
			bad = append(bad, err.Error())
		}
	}
	return strings.Join(bad, "\n"), nil
}

// chkNames says whether one line of the faults names the case and the
// criterion.
func chkNames(faults, item, ac string) bool {
	re := regexp.MustCompile(`\b` + item + `\b.*\b` + ac + `\b`)
	return slices.ContainsFunc(strings.Split(faults, "\n"), re.MatchString)
}

func TestAcceptanceT148Pins(t *testing.T) {
	t.Parallel()
	t.Run("T-148 AC-3: `make check` fails, naming the case and the criterion, when a criterion of a pinned case's item, as filed at the merge's first parent, has neither a check with its other correct build nor a reason it was dropped; every criterion of the ten cases in `benchmarks/replay/cases.yml` has one or the other", func(t *testing.T) {
		s := chkMakeSource(t)
		good := chkCases(t, s)
		drop := func(ac, reason string) func(*chkCase) {
			return func(c *chkCase) {
				d := map[string]string{"AC-3": c.dropped["AC-3"], "AC-5": c.dropped["AC-5"]}
				if d[ac] = reason; reason == "gone" {
					delete(d, ac)
				}
				c.dropped = d
			}
		}
		for _, c := range []struct {
			name   string
			change func(*chkCase)
			want   []string // T-1's criteria named; the others are not
		}{
			{"every criterion has a check or a reason", func(*chkCase) {}, nil},
			{"every criterion dropped, with no check", func(c *chkCase) {
				c.check, c.patch = "", ""
				c.dropped = map[string]string{"AC-1": "r", "AC-2": "r", "AC-3": "r", "AC-4": "r", "AC-5": "r"}
			}, nil},
			{"a check taken away", func(c *chkCase) { c.check = chkFile("", chkGreet, chkBye) }, []string{"AC-4"}},
			{"a check of another number", func(c *chkCase) {
				c.check = strings.Replace(c.check, "func TestAC4(", "func TestAC40(", 1)
			}, []string{"AC-4"}},
			{"a drop taken away", drop("AC-3", "gone"), []string{"AC-3"}},
			{"a drop the merge's item file no longer needs", drop("AC-5", "gone"), []string{"AC-5"}},
			{"a drop with an empty reason", drop("AC-3", ""), []string{"AC-3"}},
			{"a drop with a blank reason", drop("AC-3", "  "), []string{"AC-3"}},
			{"no check file", func(c *chkCase) { c.check = "" }, []string{"AC-1", "AC-2", "AC-4"}},
			{"no other build", func(c *chkCase) { c.patch = "" }, []string{"AC-1", "AC-2", "AC-4"}},
		} {
			t1 := good[0]
			c.change(&t1)
			faults, err := chkCheck(chkWriteBench(t, t.TempDir(), s, t1, good[1]), ".")
			if err != nil {
				t.Fatal(err)
			}
			if len(c.want) == 0 && faults != "" {
				t.Errorf("%s: the pins are refused:\n%s", c.name, faults)
			}
			for _, ac := range []string{"AC-1", "AC-2", "AC-3", "AC-4", "AC-5"} {
				if named, want := chkNames(faults, "T-1", ac), slices.Contains(c.want, ac); named != want {
					t.Errorf("%s: a fault names T-1 and %s: %v, want %v; the faults:\n%s", c.name, ac, named, want, faults)
				}
			}
			if strings.Contains(faults, "T-2") {
				t.Errorf("%s: a fault names T-2, whose pins are right:\n%s", c.name, faults)
			}
		}

		// This repository's ten cases, read here without the tool's reader.
		root := accRoot(t)
		if accGit(t, root, "rev-parse", "--is-shallow-repository") == "true" {
			t.Log("a shallow clone holds no history to read the ten items at")
			return
		}
		dir := filepath.Join(root, "benchmarks", "replay")
		b, err := os.ReadFile(filepath.Join(dir, "cases.yml"))
		if err != nil {
			t.Fatal(err)
		}
		var pins map[string]any
		if err := yaml.Unmarshal(b, &pins); err != nil {
			t.Fatal(err)
		}
		cases, _ := pins["cases"].([]any)
		if len(cases) != 10 {
			t.Fatalf("%d cases pinned, want ten", len(cases))
		}
		number := regexp.MustCompile(`^AC-(\d+)\b`)
		criteria := 0
		var checkItem, checkN, dropItem, dropAC string // one of each, to take away below
		for _, e := range cases {
			c := e.(map[string]any)
			id, at := c["item"].(string), c["merge"].(string)+"^1"
			front := strings.SplitN(accGit(t, root, "show", at+":"+replaycase.ItemFile(root, at, id)), "---\n", 3)
			if len(front) != 3 {
				t.Fatalf("%s at %s has no frontmatter", id, at)
			}
			var item struct{ Acceptance []string }
			if err := yaml.Unmarshal([]byte(front[1]), &item); err != nil {
				t.Fatal(err)
			}
			check, _ := os.ReadFile(filepath.Join(dir, "checks", id, "check_test.go.txt"))
			patch, _ := os.ReadFile(filepath.Join(dir, "checks", id, "other.patch"))
			dropped, _ := c["dropped"].(map[string]any)
			for _, a := range item.Acceptance {
				m := number.FindStringSubmatch(a)
				if m == nil {
					t.Fatalf("%s: a criterion with no number: %s", id, a)
				}
				criteria++
				checked := strings.Contains(string(check), "\nfunc TestAC"+m[1]+"(t *testing.T)")
				reason, _ := dropped[m[0]].(string)
				switch reason = strings.TrimSpace(reason); {
				case checked && len(bytes.TrimSpace(patch)) == 0:
					t.Errorf("%s %s has a check and no other correct build", id, m[0])
				case checked:
					checkItem, checkN = id, m[1]
				case reason == "":
					t.Errorf("%s %s has neither a check nor a reason it was dropped", id, m[0])
				case strings.Contains(reason, "not written yet"):
					t.Errorf("%s %s is put off, not dropped: %q", id, m[0], reason)
				default:
					dropItem, dropAC = id, m[0]
				}
			}
		}
		if criteria != 36 {
			t.Errorf("read %d criteria in the ten items as filed, want 36", criteria)
		}
		if checkItem == "" {
			t.Fatal("no criterion of the ten cases has a check")
		}

		// make check runs tools/process's TestReplayCasesPinned: run it in a
		// clone of this repository on a copy of the pins, whole and then with
		// one check, and one drop when there is any, taken away.
		pinned := filepath.Join(t.TempDir(), "process.test")
		build := exec.Command("go", "test", "-c", "-o", pinned, "./tools/process")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go test -c ./tools/process: %v\n%s", err, out)
		}
		clone := filepath.Join(t.TempDir(), "clone")
		gitfixture.Clone(t, root, clone, "-q", "--shared", "--no-checkout")
		if err := os.CopyFS(filepath.Join(clone, "benchmarks", "replay"), os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(clone, "tools", "process"), 0o755); err != nil {
			t.Fatal(err)
		}
		run := func() (string, error) {
			cmd := exec.Command(pinned, "-test.run", "^TestReplayCasesPinned$", "-test.v")
			cmd.Dir = filepath.Join(clone, "tools", "process")
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
		if out, err := run(); err != nil || !strings.Contains(out, "--- PASS: TestReplayCasesPinned") {
			t.Errorf("make check's test of the pins fails on them as they are: %v\n%s", err, out)
		}
		p := "benchmarks/replay/checks/" + checkItem + "/check_test.go.txt"
		body, err := os.ReadFile(filepath.Join(clone, p))
		if err != nil {
			t.Fatal(err)
		}
		accWrite(t, clone, p, strings.Replace(string(body), "\nfunc TestAC"+checkN+"(", "\nfunc takenAway"+checkN+"(", 1))
		if dropItem != "" {
			for _, e := range cases {
				if c := e.(map[string]any); c["item"] == dropItem {
					delete(c["dropped"].(map[string]any), dropAC)
				}
			}
			b, err := yaml.Marshal(pins)
			if err != nil {
				t.Fatal(err)
			}
			accWrite(t, clone, "benchmarks/replay/cases.yml", string(b))
		}
		out, err := run()
		if err == nil {
			t.Errorf("make check's test of the pins passes with a check and a drop taken away:\n%s", out)
		}
		if !chkNames(out, checkItem, "AC-"+checkN) {
			t.Errorf("make check does not name %s and AC-%s, whose check is gone:\n%s", checkItem, checkN, out)
		}
		if dropItem != "" && !chkNames(out, dropItem, dropAC) {
			t.Errorf("make check does not name %s and %s, whose reason is gone:\n%s", dropItem, dropAC, out)
		}
	})
}

func TestAcceptanceT148Clash(t *testing.T) {
	t.Parallel()
	t.Run("T-148 AC-4: A build that adds, to a test file its base already had, a helper with the same name as one in a held-out check is still scored by that check: on a fixture, a correct build that does so passes it, where today the package does not compile and the test reads `build`", func(t *testing.T) {
		// Both builds add stopLoop, the check's helper, to the base's
		// stop_test.go. The baseline is right; the arm misses AC-2, and the
		// check has to say so by its assertion.
		s := chkMakeSource(t)
		right, wrong := chkBuildT1(true, false), chkBuildT1(false, false)
		const stop = "cmd/factory/statustest/stop_test.go"
		right[stop], wrong[stop] = chkStopTest+chkClash, chkStopTest+chkClash
		fakes := chkFakes(t, map[string]map[string]string{"T-1-baseline": right, "T-1-arm": wrong})
		rep, text, _, out := chkReplay(t, s, fakes, chkCases(t, s)[0])

		pairs := accCaseDirs(t, out)
		if len(pairs) != 2 {
			t.Fatalf("%d case repositories, want the baseline's and the arm's", len(pairs))
		}
		for _, p := range pairs {
			if got := accGit(t, p[0], "show", "refs/heads/main:"+stop); !strings.Contains(got, "func stopLoop(") {
				t.Fatalf("fixture: the build in %s added no stopLoop to %s", p[0], stop)
			}
		}
		for run, w := range map[string][2]string{"baseline": {"3/3", ""}, "build-fake": {"2/3", "AC-2 fail"}} {
			r := rep.Cases[0].Runs[run]
			var failing []string
			for _, f := range r.Failing {
				if f.Kind != "bug" {
					failing = append(failing, strings.TrimSpace(f.Criterion+f.Test+" "+f.Cause))
				}
			}
			if g := strings.Join(failing, "; "); r.Criteria.String() != w[0] || g != w[1] {
				t.Errorf("%s: criteria %s, failing %q; want %s, failing %q:\n%s", run, r.Criteria, g, w[0], w[1], text)
			}
		}
	})
}
