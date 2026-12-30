package main_test

// T-145's acceptance tests, written before the build from the item and its
// plan alone (T-127). They reach the joined arm from outside, as T-128's do
// and with their helpers: arm files on disk read by the call make check
// makes, and the Makefile's own bench line run with the tool and the factory
// built here, a fixture source repository, and a fake claude that logs every
// brief it gets. What they assert is read from that log, from the case
// repositories, from report.json and from the table.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// joinArm is the arm of the plan's stage 1, whole.
const joinArm = "---\njoin: [plan, build]\n---\n"

// joinStepNames is every step's name, what make check and the tool allow a
// replay arm to overlay.
func joinStepNames(t *testing.T) []string {
	t.Helper()
	all, err := steps.All()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range all {
		out = append(out, s.Step)
	}
	return out
}

func TestAcceptanceT145JoinedArm(t *testing.T) {
	t.Parallel()
	t.Run("T-145 AC-1: a replay arm can say that a feature's plan and build run as one session: make check accepts such an arm under benchmarks/replay/arms/, and names as a problem one that also changes a step's model or text", func(t *testing.T) {
		// make check reads the replay's arms through LoadArmsFor with every
		// step allowed (TestReplayCasesPinned); so does the tool.
		every := joinStepNames(t)

		// The repository's own joined arm is there and reads.
		own, problems := evalcase.LoadArmsFor(filepath.Join(accRoot(t), "benchmarks", "replay"), every)
		if len(problems) > 0 {
			t.Errorf("benchmarks/replay/arms has problems: %v", problems)
		}
		found := false
		for _, a := range own {
			found = found || a.Name == "joined"
		}
		if !found {
			t.Errorf("benchmarks/replay/arms/ holds no joined arm that reads")
		}

		// A joining arm beside a one-step arm: both read.
		dir := t.TempDir()
		accWrite(t, dir, "arms/both.md", joinArm)
		accWrite(t, dir, "arms/one.md", "---\nstep: build\nmodel: sonnet\n---\n")
		arms, problems := evalcase.LoadArmsFor(dir, every)
		if len(problems) > 0 || len(arms) != 2 {
			t.Errorf("a joining arm and a model arm read as %d arms, want 2; problems %v", len(arms), problems)
		}

		// Each arm that joins and does anything else, or joins anything but
		// a plan and the build after it, is a problem naming its file and
		// saying it is about the joining, not that the arm lacks a step.
		for name, body := range map[string]string{
			"with-model":         "---\njoin: [plan, build]\nmodel: sonnet\n---\n",
			"with-model-effort":  "---\njoin: [plan, build]\nmodel: opus\neffort: high\n---\n",
			"with-effort":        "---\njoin: [plan, build]\neffort: high\n---\n",
			"with-text":          joinArm + "\nPlan in one page.\n",
			"with-step":          "---\njoin: [plan, build]\nstep: build\n---\n",
			"with-step-model":    "---\njoin: [plan, build]\nstep: build\nmodel: sonnet\n---\n",
			"with-step-text":     "---\njoin: [plan, build]\nstep: build\n---\n\nBuild it small.\n",
			"with-replace":       "---\njoin: [plan, build]\nreplace: \"Plan\"\n---\n",
			"reversed":           "---\njoin: [build, plan]\n---\n",
			"alone":              "---\njoin: [plan]\n---\n",
			"three":              "---\njoin: [plan, build, ship]\n---\n",
			"other-steps":        "---\njoin: [build, ship]\n---\n",
			"twice-the-same-one": "---\njoin: [build, build]\n---\n",
		} {
			d := t.TempDir()
			accWrite(t, d, "arms/"+name+".md", body)
			arms, problems := evalcase.LoadArmsFor(d, every)
			if len(arms) != 0 || len(problems) != 1 {
				t.Errorf("%s: read as %d arms with problems %v, want one problem", name, len(arms), problems)
				continue
			}
			file := name + ".md"
			at := strings.Index(problems[0], file)
			if at < 0 {
				t.Errorf("%s: the problem does not name its file: %s", name, problems[0])
				continue
			}
			if said := strings.ToLower(problems[0][at+len(file):]); !strings.Contains(said, "join") {
				t.Errorf("%s: the problem does not speak of the joining: %s", name, problems[0])
			}
		}

		// make judge-eval has no plan to join: the same arm is a problem there.
		if arms, problems := evalcase.LoadArms(dir); len(arms) != 1 || len(problems) != 1 || !strings.Contains(problems[0], "both.md") {
			t.Errorf("under make judge-eval's steps the joining arm reads as %d arms, problems %v; want the model arm alone and a problem naming both.md", len(arms), problems)
		}

		// The run refuses such an arm too, exit 2, naming it, before any
		// session or case.
		s := joinSource(t)
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s.accSource, s.feature, s.bug)
		accWrite(t, benchDir, "replay/arms/mixed.md", "---\njoin: [plan, build]\nmodel: sonnet\n---\n")
		fake := joinFakes(t, "whole")
		out := filepath.Join(t.TempDir(), "run")
		so, se, code := accRun(t, accEnv(t, fake), cases, accVars(out, benchDir, "ARM=mixed"))
		at := strings.Index(se, "mixed.md")
		if code != 2 || at < 0 || !strings.Contains(strings.SplitN(se[max(at, 0):], "\n", 2)[0], "join") {
			t.Errorf("ARM=mixed: exit %d, want 2 with the problem of mixed.md\nstdout:\n%s\nstderr:\n%s", code, so, se)
		}
		if calls := joinCalls(t, fake); len(calls) > 0 {
			t.Errorf("ARM=mixed: %d sessions ran before the refusal", len(calls))
		}
		if pairs := accCaseDirs(t, out); len(pairs) > 0 {
			t.Errorf("ARM=mixed: cases were prepared before the refusal: %v", pairs)
		}
	})
}

func TestAcceptanceT145JoinedRun(t *testing.T) {
	t.Parallel()
	t.Run("T-145 AC-2: make bench B=replay ARM=<that arm>, with the session command replaced by a stub, runs each feature case with one session where the baseline runs a plan session and then a build session, and each bug case as the baseline does; the item still reaches the states the baseline's does, so the held-out tests score it the same way", func(t *testing.T) {
		s := joinSource(t)
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s.accSource, s.feature, s.bug)
		accWrite(t, benchDir, "replay/arms/joined.md", joinArm)
		fake := joinFakes(t, "whole")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, code := accRun(t, accEnv(t, fake), cases, accVars(out, benchDir, "ARM=joined"))
		if code != 0 {
			t.Fatalf("replay with the joined arm exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		calls := joinCalls(t, fake)
		show := func() string {
			var b strings.Builder
			for _, c := range calls {
				fmt.Fprintf(&b, "%s %s %s: %s at %s, plan part %v, plan on the branch %v\n", c.run, c.item, c.session, c.step, c.state, c.planPart, c.plan)
			}
			return b.String()
		}
		of := func(run, item string) []joinCall {
			var out []joinCall
			for _, c := range calls {
				if c.run == run && c.item == item {
					out = append(out, c)
				}
			}
			return out
		}
		stepsOf := func(cs []joinCall) string {
			var out []string
			for _, c := range cs {
				out = append(out, c.step)
			}
			return strings.Join(out, " ")
		}

		// The sessions of each case under each run, in order.
		for _, w := range []struct{ run, item, want string }{
			{"baseline", "T-3", "sf-plan sf-build sf-ship"},
			{"joined", "T-3", "sf-build sf-ship"},
			{"baseline", "BUG-3", "sf-build sf-ship"},
			{"joined", "BUG-3", "sf-build sf-ship"},
		} {
			if got := stepsOf(of(w.run, w.item)); got != w.want {
				t.Fatalf("%s under %s ran the sessions %q, want %q:\n%s\nstderr:\n%s", w.item, w.run, got, w.want, show(), stderr)
			}
		}
		base, arm := of("baseline", "T-3"), of("joined", "T-3")

		// The one session was asked for both: every line of the plan step
		// the baseline's plan session got, then every line of the build
		// step its build session got, and nothing telling it not to build.
		joined := arm[0].brief
		planEnd, buildStart := -1, len(joined)
		for _, l := range joinStepLines(t, "plan", "build", base[0].brief) {
			at := strings.Index(joined, l)
			if at < 0 {
				t.Errorf("the joined session's brief lacks the plan step's line %q", l)
				continue
			}
			planEnd = max(planEnd, at)
		}
		for _, l := range joinStepLines(t, "build", "plan", base[1].brief) {
			at := strings.Index(joined, l)
			if at < 0 {
				t.Errorf("the joined session's brief lacks the build step's line %q", l)
				continue
			}
			buildStart = min(buildStart, at)
		}
		if planEnd >= buildStart {
			t.Errorf("the joined session's brief does not give the plan part before the build part (plan ends at %d, build starts at %d)", planEnd, buildStart)
		}
		if !strings.Contains(base[0].brief, "Don't build") {
			t.Errorf("fixture: the plan step no longer says Don't build")
		}
		if strings.Contains(joined, "Don't build") {
			t.Errorf("the joined session is still told Don't build")
		}
		// Joining is the arm's one cause: the session's model and effort are
		// the ones the baseline built with.
		if arm[0].model != base[1].model || arm[0].effort != base[1].effort {
			t.Errorf("the joined session ran on %s/%s, the baseline's build on %s/%s", arm[0].model, arm[0].effort, base[1].model, base[1].effort)
		}

		// The same states: from a feature with no plan to one built with its
		// plan on the branch, which the ship finds in both runs.
		if arm[0].state != base[0].state {
			t.Errorf("the joined session started at %s, the baseline's plan session at %s", arm[0].state, base[0].state)
		}
		for run, cs := range map[string][]joinCall{"baseline": base, "joined": arm} {
			ship := cs[len(cs)-1]
			if ship.state != "built" || !ship.plan {
				t.Errorf("%s: the ship of T-3 started at %s with a plan on the branch %v, want built and true:\n%s", run, ship.state, ship.plan, show())
			}
		}

		// A bug case is the baseline's in both runs: the same build text,
		// model, effort and cost cap, from the same state, and no plan.
		bb, ab := of("baseline", "BUG-3"), of("joined", "BUG-3")
		for i := range bb {
			b, a := bb[i], ab[i]
			if a.planPart || b.planPart || a.plan || b.plan {
				t.Errorf("BUG-3's %s was asked for a plan or has one (baseline %v %v, joined %v %v)", b.step, b.planPart, b.plan, a.planPart, a.plan)
			}
			if a.state != b.state || a.model != b.model || a.effort != b.effort || a.cap != b.cap {
				t.Errorf("BUG-3's %s ran at %s on %s/%s under a cap of %q with the arm, at %s on %s/%s under %q in the baseline", b.step, a.state, a.model, a.effort, a.cap, b.state, b.model, b.effort, b.cap)
			}
			step := strings.TrimPrefix(b.step, "sf-")
			for _, l := range joinStepLines(t, step, "", b.brief) {
				if !strings.Contains(a.brief, l) {
					t.Errorf("BUG-3's %s under the arm lacks the step's line %q", b.step, l)
				}
			}
		}

		// What the case repositories hold: the plan on main in both runs of
		// the feature, in neither of the bug.
		for run, dir := range map[string]string{"baseline": filepath.Join(out, "cases"), "joined": filepath.Join(out, "arms", "joined", "cases")} {
			if _, err := accGitErr(filepath.Join(dir, "T-3", "origin.git"), "cat-file", "-e", "main:docs/work-items/T-3/plan.md"); err != nil {
				t.Errorf("%s: T-3's main holds no plan.md", run)
			}
			if _, err := accGitErr(filepath.Join(dir, "BUG-3", "origin.git"), "cat-file", "-e", "main:docs/work-items/BUG-3/plan.md"); err == nil {
				t.Errorf("%s: BUG-3's main holds a plan.md", run)
			}
		}

		// The same code scores the same under both runs.
		rep := joinReadReport(t, out)
		for _, w := range []struct {
			item          string
			criteria, bug joinCount
		}{
			{"T-3", joinCount{1, 1}, joinCount{0, 1}},
			{"BUG-3", joinCount{1, 1}, joinCount{0, 0}},
		} {
			for _, run := range []string{"baseline", "joined"} {
				r := rep.run(t, w.item, run)
				if r.State != "done" || r.Criteria == nil || *r.Criteria != w.criteria || r.Bug == nil || *r.Bug != w.bug {
					t.Errorf("%s under %s: state %s, criteria %v, bug %v; want done, %v, %v", w.item, run, r.State, r.Criteria, r.Bug, w.criteria, w.bug)
				}
			}
		}
	})
}

func TestAcceptanceT145Report(t *testing.T) {
	t.Parallel()
	t.Run("T-145 AC-3: the replay report gives, for the baseline and for the arm, per case and in total, the held-out tests passed, the sessions, the cost in USD and the seconds, so the two can be compared on quality and on cost from the report alone", func(t *testing.T) {
		s := joinSource(t)

		// The joined session stops at its plan once and is resumed (one
		// session, two turns of the fake), and what it builds passes the
		// later bug's test, which the baseline's does not.
		benchDir := t.TempDir()
		cases := accWriteBench(t, benchDir, s.accSource, s.feature, s.bug)
		accWrite(t, benchDir, "replay/arms/joined.md", joinArm)
		fake := joinFakes(t, "stops")
		out := filepath.Join(t.TempDir(), "run")
		stdout, stderr, code := accRun(t, accEnv(t, fake), cases, accVars(out, benchDir, "ARM=joined"))
		if code != 0 {
			t.Fatalf("replay with the joined arm exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		// How long the fake slept in each case, at the least.
		slept := map[string]float64{}
		resumed := 0
		for _, c := range joinCalls(t, fake) {
			slept[c.run+" "+c.item] += joinSleep
			if c.step == "resumed" {
				resumed++
			}
		}
		if resumed != 1 {
			t.Fatalf("the fake was resumed %d times, want once, in the joined session\nstderr:\n%s", resumed, stderr)
		}

		rep := joinReadReport(t, out)
		table := joinReadTable(t, stdout)
		// The fake's prices: plan 1.00, build 2.00, the joined session 2.50
		// in all, a bug's build 0.75, a ship 0.50.
		for _, w := range []struct {
			item, run     string
			criteria, bug joinCount
			sessions      int
			cost          float64
		}{
			{"T-3", "baseline", joinCount{1, 1}, joinCount{0, 1}, 3, 3.50},
			{"T-3", "joined", joinCount{1, 1}, joinCount{1, 1}, 2, 3.00},
			{"BUG-3", "baseline", joinCount{1, 1}, joinCount{0, 0}, 2, 1.25},
			{"BUG-3", "joined", joinCount{1, 1}, joinCount{0, 0}, 2, 1.25},
		} {
			r := rep.run(t, w.item, w.run)
			name := w.item + " under " + w.run
			r.want(t, name, w.criteria, w.bug, w.sessions, w.cost)
			if least := slept[w.run+" "+w.item]; r.Seconds == nil || *r.Seconds < least {
				t.Errorf("%s: %s seconds in report.json, want at least the %.1f its sessions slept", name, joinShow(r.Seconds), least)
			}
			table.want(t, w.item, w.run, r)
		}
		for _, w := range []struct {
			run           string
			criteria, bug joinCount
			sessions      int
			cost          float64
		}{
			{"baseline", joinCount{2, 2}, joinCount{0, 1}, 5, 4.75},
			{"joined", joinCount{2, 2}, joinCount{1, 1}, 4, 4.25},
		} {
			tot := rep.Totals[w.run]
			if tot == nil {
				t.Errorf("report.json has no totals for %s", w.run)
				continue
			}
			tot.want(t, "the total of "+w.run, w.criteria, w.bug, w.sessions, w.cost)
			if tot.Cases == nil || *tot.Cases != 2 {
				t.Errorf("the total of %s covers %s cases, want 2", w.run, joinShow(tot.Cases))
			}
			var sum float64
			for _, item := range []string{"T-3", "BUG-3"} {
				if r := rep.run(t, item, w.run); r.Seconds != nil {
					sum += *r.Seconds
				}
			}
			if tot.Seconds == nil || math.Abs(*tot.Seconds-sum) > 0.01 {
				t.Errorf("the total of %s is %s seconds, its cases' sum %.3f", w.run, joinShow(tot.Seconds), sum)
			}
			table.want(t, "total", w.run, tot)
		}

		// A run the budget did not reach does not read as a cheaper arm: the
		// totals say how many cases they cover, and the table says why.
		benchDir = t.TempDir()
		cases = accWriteBench(t, benchDir, s.accSource, s.feature, s.bug)
		accWrite(t, benchDir, "replay/arms/joined.md", joinArm)
		fake = joinFakes(t, "whole")
		out = filepath.Join(t.TempDir(), "short")
		stdout, stderr, code = accRun(t, accEnv(t, fake), cases, accVars(out, benchDir, "ARM=joined", "BUDGET=3.5"))
		if code != 0 {
			t.Fatalf("replay with BUDGET=3.5 exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		rep = joinReadReport(t, out)
		if r := rep.run(t, "T-3", "baseline"); r.State != "done" {
			t.Fatalf("BUDGET=3.5: the baseline's T-3 reached %s, want done within it\nstderr:\n%s", r.State, stderr)
		}
		for run, want := range map[string]int{"baseline": 1, "joined": 0} {
			if tot := rep.Totals[run]; tot == nil || tot.Cases == nil || *tot.Cases != want {
				t.Errorf("BUDGET=3.5: the total of %s does not say it covers %d cases: %+v", run, want, tot)
			}
		}
		for _, want := range []string{"note: T-3 (joined): ", "note: BUG-3 (baseline): ", "note: BUG-3 (joined): "} {
			said := false
			for _, l := range strings.Split(stdout, "\n") {
				said = said || strings.HasPrefix(l, want) && strings.Contains(l, "budget")
			}
			if !said {
				t.Errorf("BUDGET=3.5: no line %q saying the budget stopped it:\n%s", want, stdout)
			}
		}
		if strings.Contains(stdout, "note: T-3 (baseline)") {
			t.Errorf("BUDGET=3.5: a note on the baseline's T-3, which finished:\n%s", stdout)
		}
	})
}

// joinSrc is the fixture source: main's first-parent history is init, T-3's
// merge (a feature), BUG-3's merge (a bug, on a line init wrote) and BUG-4's
// merge, a later bug on the line T-3's merge wrote. The cases are T-3 and
// BUG-3.
type joinSrc struct {
	accSource
	feature, bug accCasePin
}

const (
	joinGreet = `package greet

// Greet says hello.
func Greet(name string) string {
	return "hello, " + name
}
`
	joinGreetTrims = `package greet

import "strings"

// Greet says hello.
func Greet(name string) string {
	return "hello, " + strings.TrimSpace(name)
}
`
)

func joinSource(t *testing.T) joinSrc {
	t.Helper()
	d := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	gitfixture.Init(t, d, "-b", "main")
	accGit(t, d, "config", "user.name", "Fixture")
	accGit(t, d, "config", "user.email", "fixture@example.com")
	accWrite(t, d, "go.mod", "module example.com/tiny\n\ngo 1.21\n")
	accWrite(t, d, ".claude/factory.yml", accAdapter+"session:\n  max_budget_usd: 10\n")
	accWrite(t, d, "cmd/factory/greet/other.go", accGreetBase)
	feature := func(status string) string {
		return accItem("T-3", "feature", status, "greet by name", "AC-1 Greet says hello to the name")
	}
	bug := func(status string) string {
		return accItem("BUG-3", "bug", status, "Other says other", "AC-1 Other says others")
	}
	accWrite(t, d, "docs/work-items/T-3.md", feature("pending"))
	accWrite(t, d, "docs/work-items/BUG-3.md", bug("pending"))
	accCommit(t, d, "chore: init")

	merge := func(n int, branch, msg string, files map[string]string) string {
		accGit(t, d, "checkout", "-q", "-b", branch)
		for p, body := range files {
			accWrite(t, d, p, body)
		}
		accCommit(t, d, msg)
		accGit(t, d, "checkout", "-q", "main")
		accGit(t, d, "merge", "-q", "--no-ff", "-m", fmt.Sprintf("Merge pull request #%d from o/%s", n, branch), branch)
		return accGit(t, d, "rev-parse", "HEAD")
	}
	t3 := merge(1, "feat/T-3-greet", "feat(greet): T-3 greet by name", map[string]string{
		"cmd/factory/greet/greet.go":      joinGreet,
		"cmd/factory/greet/greet_test.go": strings.ReplaceAll(accGreetTest, "T-1 AC-1", "T-3 AC-1"),
		"docs/work-items/T-3.md":          feature("done"),
	})
	bug3 := merge(2, "fix/BUG-3-other", "fix(greet): BUG-3 others", map[string]string{
		"cmd/factory/greet/other.go":      strings.Replace(accGreetBase, `"other"`, `"others"`, 1),
		"cmd/factory/greet/other_test.go": accOtherTest,
		"docs/work-items/BUG-3.md":        bug("done"),
	})
	bug4 := merge(3, "fix/BUG-4-trim", "fix(greet): BUG-4 trim the name", map[string]string{
		"cmd/factory/greet/greet.go":     joinGreetTrims,
		"cmd/factory/greet/trim_test.go": accTrimTest,
		"docs/work-items/BUG-4.md":       accItem("BUG-4", "bug", "done", "Greet keeps the spaces", "AC-1 Greet trims the name"),
	})
	return joinSrc{
		accSource: accSource{dir: d, until: bug4},
		feature: accCasePin{item: "T-3", merge: t3, own: []string{"cmd/factory/greet/greet_test.go"}, check: accCheck(`Greet("bob")`, "hello, bob"),
			bugs: []accBugPin{{item: "BUG-4", merge: bug4, tests: []string{"cmd/factory/greet/trim_test.go"}}}},
		bug: accCasePin{item: "BUG-3", merge: bug3, own: []string{"cmd/factory/greet/other_test.go"}, check: accCheck(`Other()`, "others")},
	}
}

// joinSleep is how long each call of the fake claude takes, at the least.
const joinSleep = 0.2

// joinFake is the fake claude. It keeps each prompt in DIR and logs a line
// for it. A plan session commits a plan; a build session whose prompt holds
// the plan step's part (the line in DIR/plan-line) commits the plan and then
// the build, any other the build alone; ship marks the item done. With
// MODE=stops, a build session asked for the plan stops at the plan until it
// is resumed, and builds a Greet that trims. A session's cost is its total
// so far, as claude reports a resumed one's.
const joinFake = `#!/bin/sh
dir='DIR'
f=$(mktemp "$dir/brief.XXXXXX")
cat > "$f"
sleep 0.2
where=baseline
case "$(pwd -P)" in */arms/joined/cases/*) where=joined ;; esac
sid="s-${f##*.}" resumed=no model= effort= cap= prev=
for a in "$@"; do
  case "$prev" in
  --resume) sid=$a resumed=yes ;;
  --model) model=$a ;;
  --effort) effort=$a ;;
  --max-budget-usd) cap=$a ;;
  esac
  prev=$a
done
id=$(basename "$(pwd -P)")
step=$(sed -n '1s/^# \(sf-[a-z-]*\) .*/\1/p' "$f")
[ $resumed = yes ] && step=resumed
state=$(sed -n 's/^- State: \([a-z-]*\).*/\1/p' "$f" | head -n 1)
part=no
grep -qF -f "$dir/plan-line" "$f" && part=yes
plan=no
[ -f "docs/work-items/$id/plan.md" ] && plan=yes
printf '%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\n' "$where" "$id" "$sid" "$step" "$state" "$part" "$plan" "$model" "$effort" "$cap" "$f" >> "$dir/calls.log"

write_plan() {
  mkdir -p "docs/work-items/$id"
  cat > "docs/work-items/$id/plan.md" <<'EOF'
# The plan

## Owner questions

None.

## Stages

One stage: AC-1.
EOF
  git add -A && git commit -qm "docs($id): plan"
}
write_greet() {
  if [ "$1" = trims ]; then
    cat > cmd/factory/greet/greet.go <<'EOF'
` + joinGreetTrims + `EOF
  else
    cat > cmd/factory/greet/greet.go <<'EOF'
` + joinGreet + `EOF
  fi
  cat > cmd/factory/greet/built_test.go <<'EOF'
package greet

import "testing"

func TestBuilt(t *testing.T) {
	t.Run("T-3 AC-1: Greet says hello to the name", func(t *testing.T) {
		if Greet("ann") != "hello, ann" {
			t.Fatal(Greet("ann"))
		}
	})
}
EOF
  git add -A && git commit -qm "feat(greet): T-3 greet"
}
write_other() {
  sed -i.bak 's/"other"/"others"/' cmd/factory/greet/other.go && rm -f cmd/factory/greet/other.go.bak
  cat > cmd/factory/greet/built_test.go <<'EOF'
package greet

import "testing"

func TestBuilt(t *testing.T) {
	t.Run("BUG-3 AC-1: Other says others", func(t *testing.T) {
		if Other() != "others" {
			t.Fatal(Other())
		}
	})
}
EOF
  git add -A && git commit -qm "fix(greet): BUG-3 others"
}
cost=0
case "$step $id" in
"sf-plan "*)
  write_plan
  cost=1.00 ;;
"sf-build T-3")
  if [ $part = no ]; then
    write_greet
    cost=2.00
  elif [ MODE = stops ]; then
    write_plan
    cost=1.00
  else
    write_plan
    write_greet
    cost=2.50
  fi ;;
"resumed T-3")
  write_greet trims
  cost=2.50 ;;
"sf-build BUG-3")
  write_other
  cost=0.75 ;;
"sf-ship "*)
  sed -i.bak 's/status: in-progress/status: done/' "docs/work-items/$id.md" && rm -f "docs/work-items/$id.md.bak"
  git commit -qam "docs($id): done"
  cost=0.50 ;;
esac >&2
echo "{\"session_id\":\"$sid\",\"total_cost_usd\":$cost,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// joinFakes writes the fake claude, a gh that fails, and the plan step's
// line the fake looks for into a new directory, and returns it.
func joinFakes(t *testing.T, mode string) string {
	t.Helper()
	dir := t.TempDir()
	st, err := steps.Get("plan")
	if err != nil {
		t.Fatal(err)
	}
	build, err := steps.Get("build")
	if err != nil {
		t.Fatal(err)
	}
	line := ""
	for _, l := range strings.Split(st.Body, "\n") {
		if strings.HasPrefix(l, "- `## ") && len(l) > 40 && !strings.Contains(l, "{{") && !strings.Contains(build.Body, l) {
			line = l
			break
		}
	}
	if line == "" {
		t.Fatal("steps/plan.md lists no section of the plan the fake can know it by")
	}
	accWrite(t, dir, "plan-line", line+"\n")
	fake := strings.NewReplacer("'DIR'", "'"+dir+"'", "[ MODE =", "[ "+mode+" =").Replace(joinFake)
	for name, body := range map[string]string{"claude": fake, "gh": "#!/bin/sh\nexit 1\n"} {
		if err := testbin.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// joinCall is one start of the fake claude, as it logged it: the run and the
// item by its worktree, the session, the step its prompt names (resumed for
// a resumed session), the state the brief gives, whether the prompt holds
// the plan step's part, whether a plan was on the branch when it started,
// its model, effort and cost cap, and the prompt.
type joinCall struct {
	run, item, session, step, state string
	planPart, plan                  bool
	model, effort, cap              string
	brief                           string
}

func joinCalls(t *testing.T, fakeDir string) []joinCall {
	t.Helper()
	var out []joinCall
	for _, l := range accLines(filepath.Join(fakeDir, "calls.log")) {
		f := strings.Split(l, "|")
		if len(f) != 11 {
			t.Fatalf("the fake logged %q", l)
		}
		b, err := os.ReadFile(f[10])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, joinCall{run: f[0], item: f[1], session: f[2], step: f[3], state: f[4],
			planPart: f[5] == "yes", plan: f[6] == "yes", model: f[7], effort: f[8], cap: f[9], brief: string(b)})
	}
	return out
}

// joinStepLines are the lines of a step's text that brief, a brief of that
// step, holds as they are written, and that the step other does not have:
// what a session given that step's text reads. Short lines are left out.
func joinStepLines(t *testing.T, step, other, brief string) []string {
	t.Helper()
	st, err := steps.Get(step)
	if err != nil {
		t.Fatal(err)
	}
	not := ""
	if other != "" {
		o, err := steps.Get(other)
		if err != nil {
			t.Fatal(err)
		}
		not = o.Body
	}
	var out []string
	for _, l := range strings.Split(st.Body, "\n") {
		if len(l) >= 40 && !strings.Contains(l, "{{") && strings.Contains(brief, l) && (not == "" || !strings.Contains(not, l)) {
			out = append(out, l)
		}
	}
	if len(out) < 5 {
		t.Fatalf("the brief of %s holds %d lines of its step", step, len(out))
	}
	return out
}

type joinCount struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

func (c joinCount) String() string { return fmt.Sprintf("%d/%d", c.Passed, c.Total) }

// joinResult is a run of a case, or a run's total, in report.json; a figure
// the report does not give is nil.
type joinResult struct {
	State    string     `json:"state"`
	Cases    *int       `json:"cases"`
	Criteria *joinCount `json:"criteria"`
	Bug      *joinCount `json:"bug"`
	Sessions *int       `json:"sessions"`
	Cost     *float64   `json:"cost_usd"`
	Seconds  *float64   `json:"seconds"`
}

func joinShow[T any](p *T) string {
	if p == nil {
		return "no"
	}
	return fmt.Sprint(*p)
}

func (r *joinResult) want(t *testing.T, name string, criteria, bug joinCount, sessions int, cost float64) {
	t.Helper()
	if r.Criteria == nil || *r.Criteria != criteria || r.Bug == nil || *r.Bug != bug {
		t.Errorf("%s: criteria %s, bug %s in report.json, want %v and %v", name, joinShow(r.Criteria), joinShow(r.Bug), criteria, bug)
	}
	if r.Sessions == nil || *r.Sessions != sessions {
		t.Errorf("%s: %s sessions in report.json, want %d", name, joinShow(r.Sessions), sessions)
	}
	if r.Cost == nil || math.Abs(*r.Cost-cost) > 1e-6 {
		t.Errorf("%s: a cost of %s in report.json, want %.2f", name, joinShow(r.Cost), cost)
	}
}

type joinReport struct {
	Cases []struct {
		Item string                 `json:"item"`
		Runs map[string]*joinResult `json:"runs"`
	} `json:"cases"`
	Totals map[string]*joinResult `json:"totals"`
}

func joinReadReport(t *testing.T, out string) joinReport {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatalf("report.json: %v", err)
	}
	var r joinReport
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("report.json: %v\n%s", err, b)
	}
	return r
}

func (rep joinReport) run(t *testing.T, item, run string) *joinResult {
	t.Helper()
	for _, c := range rep.Cases {
		if c.Item == item && c.Runs[run] != nil {
			return c.Runs[run]
		}
	}
	t.Fatalf("report.json has no run %s of %s", run, item)
	return nil
}

// joinTable is the printed table: its rows by first cell, each a map from
// "<run> <COLUMN>" to the cell under that heading.
type joinTable struct {
	text string
	rows map[string]map[string]string
}

var (
	joinCell   = regexp.MustCompile(`\S+(?: \S+)*`)
	joinNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

// joinReadTable reads the table by its header's columns: the header names a
// run at its STATE column, and the columns up to the next run are that
// run's.
func joinReadTable(t *testing.T, stdout string) joinTable {
	t.Helper()
	tab := joinTable{text: stdout, rows: map[string]map[string]string{}}
	var names []string
	var at []int
	for _, l := range strings.Split(stdout, "\n") {
		if names == nil {
			if !strings.HasPrefix(l, "CASE") || !strings.Contains(l, "baseline: STATE") {
				continue
			}
			run := ""
			for _, m := range joinCell.FindAllStringIndex(l, -1) {
				h := l[m[0]:m[1]]
				if r, col, ok := strings.Cut(h, ": "); ok {
					run, h = r, col
				}
				names, at = append(names, strings.TrimSpace(run+" "+h)), append(at, m[0])
			}
			continue
		}
		f := strings.Fields(l)
		if len(f) == 0 || !accFrac.MatchString(l) || strings.HasPrefix(l, "note:") {
			continue
		}
		row := map[string]string{}
		for i, n := range names {
			from, to := min(at[i], len(l)), len(l)
			if i+1 < len(at) {
				to = min(at[i+1], len(l))
			}
			row[n] = strings.TrimSpace(l[from:to])
		}
		tab.rows[f[0]] = row
	}
	if names == nil {
		t.Fatalf("no table with the baseline's columns:\n%s", stdout)
	}
	return tab
}

// want checks the row's figures for run against report.json's.
func (tab joinTable) want(t *testing.T, row, run string, r *joinResult) {
	t.Helper()
	cells := tab.rows[row]
	if cells == nil {
		t.Errorf("the table has no row %s:\n%s", row, tab.text)
		return
	}
	for col, want := range map[string]string{"CRITERIA": joinShow(r.Criteria), "BUG": joinShow(r.Bug), "SESSIONS": joinShow(r.Sessions)} {
		if got := cells[run+" "+col]; got != want {
			t.Errorf("the table's row %s gives %s %s as %q, report.json as %s:\n%s", row, run, col, got, want, tab.text)
		}
	}
	for col, c := range map[string]struct {
		want *float64
		off  float64
	}{"COST": {r.Cost, 0.006}, "SECONDS": {r.Seconds, 1}} {
		got, err := strconv.ParseFloat(joinNumber.FindString(cells[run+" "+col]), 64)
		if err != nil || c.want == nil || math.Abs(got-*c.want) > c.off {
			t.Errorf("the table's row %s gives %s %s as %q, report.json as %s:\n%s", row, run, col, cells[run+" "+col], joinShow(c.want), tab.text)
		}
	}
}
