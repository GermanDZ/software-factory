package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/steps"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// baseline is the name of the run with the current steps.
const baseline = "baseline"

// run is one replay: its flags, what setup read, and what it spent.
type run struct {
	env            []string
	stdout, stderr io.Writer
	budget         float64
	max            int
	reference      bool

	module, factory, src, until, out string
	arms                             []evalcase.Arm
	cases                            []replaycase.Case

	spent float64
	bins  map[string]armBin // a text or a joined arm's binary and plugin
}

type armBin struct{ bin, plugin, hash string }

func stepNames() []string {
	all, _ := steps.All()
	var out []string
	for _, s := range all {
		out = append(out, s.Step)
	}
	return out
}

func (r *run) logf(f string, a ...any) { fmt.Fprintf(r.stderr, "replay: "+f+"\n", a...) }

// all runs every case, case by case, the baseline then each arm, and writes
// the report.
func (r *run) all() error {
	rep := &Report{Source: r.src, Until: r.until, Budget: r.budget, Max: r.max, Reference: r.reference}
	r.bins = map[string]armBin{}
	for _, a := range r.arms {
		info := ArmInfo{Name: a.Name, Step: a.Step, Join: a.Join, Overlay: a.Overlay(), Model: a.Model, Effort: a.Effort}
		if st, err := steps.Get(a.Step); err == nil {
			info.StepHash = st.Hash
		}
		if !a.IsModel() {
			r.logf("building the %s arm %s", a.Overlay(), a.Name)
			step, build := a.Step, evalcase.PrepareText
			if a.IsJoin() {
				step, build = evalcase.JoinedStep, evalcase.PrepareJoin
			}
			bin, plugin, err := build(r.environ(), a, r.module, r.factory, filepath.Join(r.out, "arms", a.Name))
			if err != nil {
				info.Error = err.Error()
			} else {
				h, _ := replaycase.Git(plugin, "hash-object", filepath.Join("steps", step+".md"))
				if len(h) > 12 {
					h = h[:12]
				}
				info.StepHash = h
				r.bins[a.Name] = armBin{bin: bin, plugin: plugin, hash: h}
			}
		}
		rep.Arms = append(rep.Arms, info)
	}
	for _, c := range r.cases {
		cr := CaseReport{Item: c.Item, Merge: c.Merge}
		if r.reference {
			r.logf("%s: scoring its merge", c.Item)
			res := &Result{State: "merged"}
			s := r.score(c, r.src, c.Merge, filepath.Join(r.out, "reference", c.Item))
			res.apply(s)
			cr.Merged = res
		} else {
			cr.Runs = map[string]*Result{}
			cr.Runs[baseline] = r.replayCase(c, nil, filepath.Join(r.out, "cases", c.Item))
			for i := range r.arms {
				a := r.arms[i]
				cr.Runs[a.Name] = r.replayCase(c, &a, filepath.Join(r.out, "arms", a.Name, "cases", c.Item))
			}
		}
		rep.Cases = append(rep.Cases, cr)
	}
	rep.CostUSD = r.spent
	rep.total()
	if err := rep.write(filepath.Join(r.out, "report.json")); err != nil {
		return err
	}
	rep.print(r.stdout)
	return nil
}

// environ is the children's environment.
func (r *run) environ() []string {
	if r.env != nil {
		return append([]string{}, r.env...)
	}
	return os.Environ()
}

// factoryEnv is a factory command's environment under arm a: the binary's
// directory first on PATH, so a session's nested factory is the one under
// test, and a text arm's plugin.
func (r *run) factoryEnv(bin, plugin string) []string {
	env := r.environ()
	path := environ.Get(env, "PATH")
	env = append(env, "PATH="+filepath.Dir(bin)+string(os.PathListSeparator)+path)
	if plugin != "" {
		env = append(env, "FACTORY_PLUGIN_DIR="+plugin)
	}
	return env
}

type itemState struct {
	State  string `json:"state"`
	Next   string `json:"next"`
	Branch string `json:"branch"`
}

// replayCase prepares the case's repository in dir, steps its item with
// the factory under a, and scores what it reached. An arm that joins runs its
// own factory only for the step that stands where the item reads next
// sf-plan: every other step, and so every step of a case with no plan, is the
// baseline's (T-145).
func (r *run) replayCase(c replaycase.Case, a *evalcase.Arm, dir string) *Result {
	name := baseline
	res := &Result{}
	bin, plugin := r.factory, ""
	var join armBin
	joins := a != nil && a.IsJoin()
	if a != nil {
		name = a.Name
		res.Overlay = a.Overlay()
		if !a.IsModel() {
			b, ok := r.bins[a.Name]
			if !ok {
				res.State, res.Note = "error", "the "+a.Overlay()+" arm did not build"
				return res
			}
			if joins {
				join = b
			} else {
				bin, plugin, res.StepHash = b.bin, b.plugin, b.hash
			}
		} else if st, err := steps.Get(a.Step); err == nil {
			res.StepHash = st.Hash
		}
	}
	if r.spent >= r.budget {
		res.State, res.Note = "not run", "not run: budget"
		return res
	}
	r.logf("%s (%s): preparing", c.Item, name)
	p, err := prepare(r.environ(), r.src, c, a, dir)
	if err != nil {
		res.State, res.Note = "error", err.Error()
		return res
	}
	factoryAs := func(bin, plugin, config string, args ...string) ([]byte, error) {
		full := append([]string{"--repo", p.repo, "--config", config, "--offline"}, args...)
		cmd := environ.Command(r.factoryEnv(bin, plugin), bin, full...)
		cmd.Dir = p.repo
		cmd.Stderr = r.stderr
		return cmd.Output()
	}
	factory := func(args ...string) ([]byte, error) { return factoryAs(bin, plugin, p.config, args...) }
	before := r.spent
	var st itemState
	prev, same := "", 0
	joined := false // the step before was a joined one
	for {
		b, err := factory("--json", "state", c.Item)
		if err != nil {
			res.Note = fmt.Sprintf("factory state: %v", err)
			break
		}
		st = itemState{}
		if err := json.Unmarshal(b, &st); err != nil {
			res.Note = fmt.Sprintf("factory state: %v", err)
			break
		}
		if joined && res.Split == "" {
			if st.State != "built" && st.State != "shipped" {
				res.Split = fmt.Sprintf("the joined session ended at %s, next %s", st.State, st.Next)
			} else if !p.hasPlan(c.Item, st) {
				res.Split = fmt.Sprintf("the joined session ended at %s with no plan on its branch", st.State)
			}
		}
		if st.State == "done" || !strings.HasPrefix(st.Next, "sf-") {
			break
		}
		key := st.State + " " + st.Next
		if res.Steps > 0 && key == prev {
			if same++; same >= 2 {
				res.Note = "stopped: the same state and next after two steps"
				break
			}
		} else {
			same = 0
		}
		prev = key
		if res.Steps >= r.max {
			res.Note = fmt.Sprintf("stopped: %d steps", r.max)
			break
		}
		if r.spent >= r.budget {
			res.Note = "stopped: budget"
			break
		}
		r.logf("%s (%s): %s at %s", c.Item, name, st.Next, st.State)
		var out []byte
		if joined = joins && st.Next == "sf-plan"; joined {
			res.Joined++
			res.StepHash = join.hash
			out, err = factoryAs(join.bin, join.plugin, p.joined, "step", c.Item, "--step", evalcase.JoinedStep)
		} else {
			out, err = factory("step", c.Item)
		}
		r.stderr.Write(out)
		if err != nil {
			res.Note = fmt.Sprintf("factory step: %v", err)
		}
		res.Steps++
		res.CostUSD, res.Sessions, res.Seconds = logTotals(p.repo, c.Item)
		r.spent = before + res.CostUSD
	}
	res.State, res.Next = st.State, st.Next
	res.CostUSD, res.Sessions, res.Seconds = logTotals(p.repo, c.Item)
	r.spent = before + res.CostUSD

	from, rev := p.reached(st)
	if from == "" {
		res.Scored = "none"
		return res
	}
	res.Scored = rev
	res.apply(r.score(c, from, rev, dir))
	return res
}

// reached is the repository and the ref that hold what the item reached:
// main when it is done there, else its branch as origin holds it, else the
// clone's; "" when it has none.
func (p prepared) reached(st itemState) (from, rev string) {
	if st.State == "done" {
		return p.origin, "refs/heads/main"
	}
	if st.Branch == "" {
		return "", ""
	}
	rev = "refs/heads/" + strings.TrimPrefix(st.Branch, "origin/")
	for _, from := range []string{p.origin, p.repo} {
		if _, err := replaycase.Git(from, "rev-parse", "--verify", "-q", rev); err == nil {
			return from, rev
		}
	}
	return "", ""
}

// hasPlan says whether what the item reached holds its plan. Nothing in
// built asks for one: a build may start with none (T-145).
func (p prepared) hasPlan(item string, st itemState) bool {
	from, rev := p.reached(st)
	if from == "" {
		return false
	}
	files, err := replaycase.Git(from, "ls-tree", "-r", "--name-only", rev)
	if err != nil {
		return false
	}
	for _, f := range strings.Split(files, "\n") {
		if strings.HasSuffix(f, "/"+item+"/plan.md") {
			return true
		}
	}
	return false
}

// logTotals reads the case repository's run log: the item's cost, the
// sessions it started and their seconds. A session resumed is one session; an
// entry with turns and no id is one of its own (D-258 §7).
func logTotals(repo, item string) (cost float64, sessions int, seconds float64) {
	p, err := (&runner.Runner{Root: repo}).LogPath()
	if err != nil {
		return 0, 0, 0
	}
	f, err := os.Open(p)
	if err != nil {
		return 0, 0, 0
	}
	defer f.Close()
	entries, _, _ := runner.ReadLog(f)
	seen := map[string]bool{}
	for _, e := range entries {
		if e.Item != item {
			continue
		}
		cost += e.CostUSD
		seconds += e.Seconds
		if e.Session != "" && !seen[e.Session] || e.Session == "" && e.Turns > 0 {
			sessions++
		}
		seen[e.Session] = true
	}
	return cost, sessions, seconds
}
