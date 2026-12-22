// Command judgeeval measures one judge against past incidents and clean
// merges (T-056, D-113): for each case of one set under
// evals/judges/<judge>/<set>/, it makes a bare origin outside the factory
// checkout whose main is the case's base and whose item branch is the case's
// commit, clones it, and runs the judge's step there with the factory binary
// under test (factory --offline step <ID> --step sf-judge-<judge>). An
// incident's findings are graded against its answer key by a grading
// session. It writes report.json, recall and false flags for the judge and
// the step_hash it ran with, and a table. It is a tool of this repository,
// run by make judge-eval; nothing in the engine reads what it writes (D-001).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/tools/internal/scratch"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

func main() {
	if err := judgeEval(os.Args[1:], nil, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "judge-eval:", err)
		os.Exit(2)
	}
}

const usage = "usage: make judge-eval J=<spec|questions|tests|owner|build> SET=<tune|test> [A=arm,...] [O=dir] [BUDGET=usd]"

func known(list []string, s string) bool {
	for _, k := range list {
		if k == s {
			return true
		}
	}
	return false
}

// subject is one case of the set, a judge's or a build case, and how one
// arm runs it.
type subject struct {
	name string
	line CaseResult
	run  func(ev *eval, dir string, left float64, res *CaseResult)
}

// judgeEval is the command: progress goes to stderr, the table to stdout.
// It exits non-zero only when it cannot start (a bad judge, set or arm, a
// refused output directory) or cannot write the report; the scores are in
// the report (as D-032). env is the environment its children see and
// where claude and go are looked up, nil for the process's own (T-085,
// D-153): a test passes its own, so tests run side by side.
func judgeEval(args []string, env []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("judge-eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	evals := fs.String("evals", "evals/judges", "where the eval cases are")
	judge := fs.String("judge", "", "the judge: spec, questions, tests or owner; or build, for the build cases")
	set := fs.String("set", "", "the set: tune or test")
	armsFlag := fs.String("arms", "", "arms under <evals>/arms/ to run beside the current step, comma-separated (tests and build only)")
	module := fs.String("module", "", "the factory module a text arm is built from (default: the module go env GOMOD names)")
	outFlag := fs.String("out", "", "the output directory: new or empty, outside the factory checkout")
	budget := fs.Float64("budget", 20, "USD for every session of the run, every arm's (0: no limit)")
	factory := fs.String("factory", "bin/factory", "the factory binary under test")
	if err := fs.Parse(args); err != nil {
		return errors.New(usage)
	}
	// Refused before any case is read or any process starts (AC-3).
	subjectOK := known(adapter.KnownJudges, *judge) || *judge == evalcase.BuildSubject
	if !subjectOK || !known(evalcase.Sets, *set) || *outFlag == "" || fs.NArg() > 0 {
		return errors.New(usage)
	}
	evalsAbs, err := filepath.Abs(*evals)
	if err != nil {
		return err
	}
	arms, err := pickArms(evalsAbs, *judge, *armsFlag)
	if err != nil {
		return err
	}
	bin, err := filepath.Abs(*factory)
	if err != nil {
		return err
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("no factory binary: %w", err)
	}
	out, err := scratch.OutDir(*outFlag, scratch.Checkouts(evalsAbs))
	if err != nil {
		return err
	}
	logf := func(format string, a ...any) { fmt.Fprintf(stderr, "judge-eval: "+format+"\n", a...) }

	rep := &Report{Judge: *judge, Set: *set, Arm: "baseline", BudgetUSD: *budget, Started: time.Now().UTC()}
	// Only <evals>/<judge>/<set>/ is opened (AC-3).
	var subjects []subject
	var problems []string
	if *judge == evalcase.BuildSubject {
		rep.BuildGraderHash = buildGraderHash()
		var cases []evalcase.BuildCase
		cases, problems = evalcase.LoadBuildSet(evalsAbs, *set)
		for _, c := range cases {
			c := c
			subjects = append(subjects, subject{c.Name, CaseResult{Name: c.Name, Kind: c.Expect, Item: c.Item, Commit: c.Head, AnswerKey: c.AnswerKey, Finding: c.Finding},
				func(ev *eval, dir string, left float64, res *CaseResult) { ev.runBuild(c, dir, left, res) }})
		}
	} else {
		rep.GraderHash = graderHash()
		var cases []evalcase.Case
		cases, problems = evalcase.LoadSet(evalsAbs, *judge, *set)
		for _, c := range cases {
			c := c
			subjects = append(subjects, subject{c.Name, CaseResult{Name: c.Name, Kind: c.Kind, Item: c.Item, Commit: c.Commit, AnswerKey: c.AnswerKey},
				func(ev *eval, dir string, left float64, res *CaseResult) { ev.run(c, dir, left, res) }})
		}
	}
	for _, p := range problems {
		logf("%s", p)
		rep.Problems = append(rep.Problems, p)
	}
	ev := &eval{bin: bin, evals: evalsAbs, judge: *judge, procEnv: env, stderr: stderr, logf: logf}

	// Each arm is set up once, before the cases (D-131); one that cannot be
	// built is an error on each of its cases, and the baseline still runs.
	armEvs := make([]*eval, len(arms))
	armErr := make([]string, len(arms))
	for i := range arms {
		a := arms[i]
		e := *ev
		e.arm = &a
		armEvs[i] = &e
		rep.Arms = append(rep.Arms, ArmReport{Name: a.Name, Step: a.Step, Overlay: a.Overlay()})
		if a.IsModel() {
			continue
		}
		mod := *module
		if mod == "" {
			if b, err := environ.Command(env, "go", "env", "GOMOD").Output(); err == nil && strings.TrimSpace(string(b)) != "" && strings.TrimSpace(string(b)) != os.DevNull {
				mod = filepath.Dir(strings.TrimSpace(string(b)))
			}
		}
		if mod == "" {
			armErr[i] = "no factory module to build the arm from (-module)"
			continue
		}
		logf("arm %s: building the factory with steps/%s.md overlaid", a.Name, a.Step)
		abin, plugin, err := evalcase.PrepareText(env, a, mod, bin, filepath.Join(out, "arms", a.Name))
		if err != nil {
			armErr[i] = "building the arm: " + err.Error()
			logf("arm %s: %s", a.Name, armErr[i])
			continue
		}
		e.bin, e.env = abin, []string{"FACTORY_PLUGIN_DIR=" + plugin}
	}

	// Cases one at a time, the baseline and then each arm on it; the budget
	// is checked before each case and bounds every arm's sessions (D-134).
	spent := 0.0
	for _, s := range subjects {
		started := !(*budget > 0 && spent >= *budget)
		one := func(e *eval, dir string) CaseResult {
			res := s.line
			if !started {
				res.Result, res.Reason = "skipped", "budget"
				return res
			}
			left := -1.0 // no limit
			if *budget > 0 {
				// An arm that starts a case the baseline overspent has
				// nothing left, never no limit: its grader is skipped.
				left = max(*budget-spent, 0)
			}
			s.run(e, dir, left, &res)
			spent += res.CostUSD
			return res
		}
		if started {
			logf("case %s: %s %s at %s", s.name, s.line.Kind, s.line.Item, s.line.Commit[:12])
		}
		base := one(ev, filepath.Join(out, "cases", s.name))
		rep.Cases = append(rep.Cases, base)
		for i, e := range armEvs {
			var res CaseResult
			if armErr[i] != "" && started {
				res = s.line
				res.Result, res.Reason = "error", armErr[i]
			} else {
				if started {
					logf("case %s: arm %s", s.name, arms[i].Name)
				}
				res = one(e, filepath.Join(out, "arms", arms[i].Name, "cases", s.name))
			}
			res.Baseline = base.Result
			rep.Arms[i].Cases = append(rep.Arms[i].Cases, res)
		}
	}
	rep.Finished = time.Now().UTC()
	rep.TotalCostUSD = spent
	rep.fold()
	if err := rep.write(out); err != nil {
		return fmt.Errorf("writing the report: %w", err)
	}
	logf("report %s", filepath.Join(out, "report.json"))
	return rep.print(stdout)
}

// eval runs cases for one judge, or the build, under one arm: the baseline
// (arm nil) or an arm with its own binary, environment and adapter.
type eval struct {
	bin, evals, judge string
	arm               *evalcase.Arm
	env               []string // added to each factory command's environment
	procEnv           []string // the environment every child starts from, nil for the process's
	config            string   // the case's --config, when the arm needs one
	stderr            io.Writer
	logf              func(string, ...any)
}

// prepare makes dir's bare origin, main at the base and the item branch at
// commit (main at commit for a decision), and its clone, and returns the
// clone. A case that cannot be run returns why; failed tells an error from
// a skip.
func (ev *eval) prepare(dir, repository, commit, base, branch string, decision bool) (repo, why string, failed bool) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err.Error(), true
	}
	src, err := ev.source(repository, dir)
	if err != nil {
		return "", err.Error(), false
	}
	// A commit whose tree holds the eval cases would let its session read
	// the answer keys (D-114 §3).
	if b, err := gitOut(src, "ls-tree", commit, "evals/judges"); err != nil {
		return "", fmt.Sprintf("commit %s: %v", commit, err), false
	} else if strings.TrimSpace(b) != "" {
		return "", "its commit's tree holds evals/judges/", false
	}
	if base == "" {
		if base, err = mergeBase(src, commit); err != nil {
			return "", err.Error(), false
		}
	}
	origin, repo := filepath.Join(dir, "origin.git"), filepath.Join(dir, "repo")
	refs := []string{base + ":refs/heads/main"}
	if decision {
		// A decision is judged at the base, which is the case's commit.
		refs = []string{commit + ":refs/heads/main"}
	} else {
		refs = append(refs, commit+":refs/heads/"+branch)
	}
	for _, cmd := range [][]string{
		{"init", "-q", "--bare", "-b", "main", origin},
		// A push from the source, never a fetch by sha, and no hooks of the
		// operator's.
		append([]string{"-c", "core.hooksPath=/dev/null", "-C", src, "push", "-q", origin}, refs...),
		{"clone", "-q", origin, repo},
	} {
		if _, err := gitOut("", cmd...); err != nil {
			return "", err.Error(), true
		}
	}
	for k, v := range map[string]string{"user.name": "judge-eval", "user.email": "judge-eval@localhost"} {
		if b, _ := gitOut(repo, "config", k); strings.TrimSpace(b) == "" {
			if _, err := gitOut(repo, "config", k, v); err != nil {
				return "", err.Error(), true
			}
		}
	}
	return repo, "", false
}

// brief writes brief.json for the skill and fills what the report says the
// case ran with from it, never from what a session writes; it returns the
// item's state, and false when the case failed.
func (ev *eval) brief(dir, repo, item, skill string, res *CaseResult) (string, bool) {
	b, err := ev.factory(dir, repo, nil, "--offline", "--json", "brief", item, "--step", skill)
	if err != nil {
		res.Result, res.Reason = "error", "factory brief: "+err.Error()
		return "", false
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.json"), b, 0o644); err != nil {
		res.Result, res.Reason = "error", err.Error()
		return "", false
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		res.Result, res.Reason = "error", "factory brief --json: "+err.Error()
		return "", false
	}
	res.StepHash, res.Release, res.Model, res.Effort = str(raw["step_hash"]), str(raw["release"]), str(raw["model"]), str(raw["effort"])
	st, _ := raw["state"].(map[string]any)
	return str(st["state"]), true
}

// step runs the skill's session on the item, its output in step.log, and
// adds what the clone's run log says of it to res: its cost and the exact
// model it ran on.
func (ev *eval) step(dir, repo, item, skill string, res *CaseResult) error {
	stepLog, err := os.Create(filepath.Join(dir, "step.log"))
	if err != nil {
		return err
	}
	_, stepErr := ev.factory(dir, repo, stepLog, "--offline", "step", item, "--step", skill)
	stepLog.Close()
	if cost, modelID, err := logged(repo, item, strings.TrimPrefix(skill, "sf-")); err == nil {
		res.CostUSD += cost
		res.ModelID = modelID
	}
	if stepErr != nil {
		if b, err := os.ReadFile(stepLog.Name()); err == nil && len(b) > 0 {
			stepErr = fmt.Errorf("%v: %s", stepErr, strings.ReplaceAll(lastLines(string(b), 3), "\n", " | "))
		}
	}
	return stepErr
}

// run judges one case in dir and fills res; what goes wrong is the case's
// skipped or error line, never the tool's failure. left is the budget the
// run has left, negative for no limit.
func (ev *eval) run(c evalcase.Case, dir string, left float64, res *CaseResult) {
	skip := func(why string) { res.Result, res.Reason = "skipped", why }
	fail := func(why string) { res.Result, res.Reason = "error", why }
	branch := c.Branch
	if branch == "" {
		branch = "eval/" + c.Item
	}
	repo, why, failed := ev.prepare(dir, c.Repository, c.Commit, c.Base, branch, c.IsDecision())
	if why != "" {
		if failed {
			fail(why)
		} else {
			skip(why)
		}
		return
	}
	var err error
	if ev.config, err = evalcase.WriteConfig(repo, dir, ev.arm, nil); err != nil {
		fail(err.Error())
		return
	}
	skill := "sf-judge-" + ev.judge
	if _, ok := ev.brief(dir, repo, c.Item, skill, res); !ok {
		return
	}
	stepErr := ev.step(dir, repo, c.Item, skill, res)
	v, err := ev.verdict(c, repo, branch)
	if err != nil {
		why := err.Error()
		if stepErr != nil {
			why = "factory step: " + stepErr.Error() + "; " + why
		}
		fail(why)
		return
	}
	res.Verdict, res.Findings = v.Verdict, v.Standing() // the verdict tool writes "- no findings" on a clean pass (T-112): not a finding
	if res.Findings == nil {
		res.Findings = []string{}
	}
	if c.Kind == "incident" {
		// left is negative when no budget is set; a budget the judge session
		// spent leaves no grader to run, and none runs uncapped.
		if left >= 0 {
			if left -= res.CostUSD; left <= 0 && len(res.Findings) > 0 {
				skip("budget")
				return
			}
		}
		named, cost, err := grade(ev.procEnv, c, dir, res.Findings, left, ev.stderr)
		res.CostUSD += cost
		if err != nil {
			fail("grading: " + err.Error())
			return
		}
		res.Named = named
	}
	res.Result = result(ev.judge, c.Kind, res.Verdict, res.Named == "yes")
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// factory runs the binary under test on repo from dir; with w nil it returns
// stdout, else it writes both streams to w.
func (ev *eval) factory(dir, repo string, w io.Writer, args ...string) ([]byte, error) {
	pre := []string{"--repo", repo}
	if ev.config != "" {
		pre = append(pre, "--config", ev.config)
	}
	cmd := environ.Command(slices.Concat(environ.Of(ev.procEnv), ev.env), ev.bin, append(pre, args...)...)
	cmd.Dir = dir
	if w != nil {
		cmd.Stdout, cmd.Stderr = w, w
		return nil, cmd.Run()
	}
	cmd.Stderr = ev.stderr
	return cmd.Output()
}

// source is the git directory the case's commits are pushed from: the
// repository that holds the evals for self, a local path as it is, else a
// bare clone of the URL into dir. One that cannot be read skips the case.
func (ev *eval) source(repository, dir string) (string, error) {
	if repository == "self" {
		b, err := gitOut(ev.evals, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", fmt.Errorf("repository self: %v", err)
		}
		return strings.TrimSpace(b), nil
	}
	if fi, err := os.Stat(repository); err == nil && fi.IsDir() {
		return repository, nil
	}
	src := filepath.Join(dir, "src.git")
	if _, err := gitOut("", "clone", "-q", "--bare", "--no-tags", repository, src); err != nil {
		return "", fmt.Errorf("repository %s cannot be cloned: %v", repository, err)
	}
	return src, nil
}

// mergeBase is the base the commit's item branch forked from, against the
// source's default branch (origin's HEAD when it records one, else the
// source's HEAD). Once the commit has merged, its plain merge-base with the
// default branch is the commit itself, and the item would read no work: so
// the base is its merge-base with the first parent of the first-parent
// commit that brought it in. A commit not merged takes its merge-base.
func mergeBase(src, commit string) (string, error) {
	def := "HEAD"
	if b, err := gitOut(src, "symbolic-ref", "-q", "refs/remotes/origin/HEAD"); err == nil && strings.TrimSpace(b) != "" {
		def = strings.TrimSpace(b)
	}
	against := def
	if _, err := gitOut(src, "merge-base", "--is-ancestor", commit, def); err == nil {
		// The merge is the oldest first-parent commit of the default branch
		// that descends from the commit.
		fp, err := gitOut(src, "rev-list", "--first-parent", commit+".."+def)
		if err != nil {
			return "", err
		}
		desc, err := gitOut(src, "rev-list", "--ancestry-path", commit+".."+def)
		if err != nil {
			return "", err
		}
		descends := map[string]bool{}
		for _, c := range strings.Fields(desc) {
			descends[c] = true
		}
		against = commit
		for _, c := range strings.Fields(fp) {
			if descends[c] {
				against = c + "^1"
			}
		}
	}
	b, err := gitOut(src, "merge-base", commit, against)
	if err != nil {
		return "", fmt.Errorf("no merge-base of %s and %s: %v", commit, against, err)
	}
	return strings.TrimSpace(b), nil
}

// verdict reads the judge's verdict from the clone: the local branch the
// session committed on first, then origin's, then the worktree's file.
func (ev *eval) verdict(c evalcase.Case, repo, branch string) (state.Verdict, error) {
	a, err := adapter.FromBase(repo)
	if err != nil {
		a = &adapter.Adapter{}
		a.Defaults()
	}
	path := a.ItemsDir + "/" + c.Item + "/judgments/" + ev.judge + ".md"
	refs := []string{branch, "origin/" + branch}
	if c.IsDecision() {
		path = a.Decisions + "/judgments/" + c.Item + ".md"
		refs = []string{"docs/" + c.Item + "-judge", "origin/docs/" + c.Item + "-judge"}
	}
	var b []byte
	for _, r := range refs {
		if s, err := gitOut(repo, "show", r+":"+path); err == nil {
			b = []byte(s)
			break
		}
	}
	if b == nil {
		wt := a.WorktreePath(repo, c.Item)
		if f, err := os.ReadFile(filepath.Join(wt, filepath.FromSlash(path))); err == nil {
			b = f
		}
	}
	if b == nil {
		return state.Verdict{}, fmt.Errorf("no verdict at %s", path)
	}
	var v state.Verdict
	body, err := items.Frontmatter(b, &v)
	if err != nil {
		return v, fmt.Errorf("verdict %s: %v", path, err)
	}
	v.Body = string(body)
	if v.Verdict == "" {
		return v, fmt.Errorf("verdict %s has no verdict line", path)
	}
	return v, nil
}

// logged is what the clone's run log says its sessions spent, and the exact
// model of the item's last attempt at the step, the one whose work the case
// reads (T-146): empty when that session named none, whatever an earlier
// attempt or a nested session named.
func logged(repo, item, step string) (cost float64, modelID string, err error) {
	p, err := (&runner.Runner{Root: repo}).LogPath()
	if err != nil {
		return 0, "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	entries, _, err := runner.ReadLog(f)
	for _, e := range entries {
		cost += e.CostUSD
		if e.Item == item && e.Step == step && !runner.IsStart(e) {
			modelID = e.ModelID
		}
	}
	return cost, modelID, err
}

// gitOut runs git, in dir when it is not empty, and returns its stdout.
func gitOut(dir string, args ...string) (string, error) {
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(b), nil
}
