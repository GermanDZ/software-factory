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
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/tools/internal/scratch"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

func main() {
	if err := judgeEval(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "judge-eval:", err)
		os.Exit(2)
	}
}

const usage = "usage: make judge-eval J=<spec|questions|tests|owner> SET=<tune|test> [O=dir] [BUDGET=usd]"

func known(list []string, s string) bool {
	for _, k := range list {
		if k == s {
			return true
		}
	}
	return false
}

// judgeEval is the command: progress goes to stderr, the table to stdout.
// It exits non-zero only when it cannot start (a bad judge or set, a refused
// output directory) or cannot write the report; the scores are in the report
// (as D-032).
func judgeEval(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("judge-eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	evals := fs.String("evals", "evals/judges", "where the eval cases are")
	judge := fs.String("judge", "", "the judge: spec, questions, tests or owner")
	set := fs.String("set", "", "the set: tune or test")
	outFlag := fs.String("out", "", "the output directory: new or empty, outside the factory checkout")
	budget := fs.Float64("budget", 20, "USD for every session of the run (0: no limit)")
	factory := fs.String("factory", "bin/factory", "the factory binary under test")
	if err := fs.Parse(args); err != nil {
		return errors.New(usage)
	}
	// Refused before any case is read or any process starts (AC-3).
	if !known(adapter.KnownJudges, *judge) || !known(evalcase.Sets, *set) || *outFlag == "" || fs.NArg() > 0 {
		return errors.New(usage)
	}
	bin, err := filepath.Abs(*factory)
	if err != nil {
		return err
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("no factory binary: %w", err)
	}
	evalsAbs, err := filepath.Abs(*evals)
	if err != nil {
		return err
	}
	out, err := scratch.OutDir(*outFlag, scratch.Checkouts(evalsAbs))
	if err != nil {
		return err
	}
	logf := func(format string, a ...any) { fmt.Fprintf(stderr, "judge-eval: "+format+"\n", a...) }

	// Only <evals>/<judge>/<set>/ is opened (AC-3).
	cases, problems := evalcase.LoadSet(evalsAbs, *judge, *set)
	rep := &Report{Judge: *judge, Set: *set, BudgetUSD: *budget, Started: time.Now().UTC(), GraderHash: graderHash()}
	for _, p := range problems {
		logf("%s", p)
		rep.Problems = append(rep.Problems, p)
	}
	ev := &eval{bin: bin, evals: evalsAbs, judge: *judge, stderr: stderr, logf: logf}
	for _, c := range cases {
		res := CaseResult{Name: c.Name, Kind: c.Kind, Item: c.Item, Commit: c.Commit, AnswerKey: c.AnswerKey}
		if *budget > 0 && rep.CostUSD >= *budget {
			res.Result, res.Reason = "skipped", "budget"
		} else {
			logf("case %s: %s %s at %s", c.Name, c.Kind, c.Item, c.Commit[:12])
			left := -1.0 // no limit
			if *budget > 0 {
				left = *budget - rep.CostUSD
			}
			ev.run(c, filepath.Join(out, "cases", c.Name), left, &res)
		}
		rep.CostUSD += res.CostUSD
		rep.Cases = append(rep.Cases, res)
	}
	rep.Finished = time.Now().UTC()
	rep.fold()
	if err := rep.write(out); err != nil {
		return fmt.Errorf("writing the report: %w", err)
	}
	logf("report %s", filepath.Join(out, "report.json"))
	return rep.print(stdout)
}

// eval runs cases for one judge.
type eval struct {
	bin, evals, judge string
	stderr            io.Writer
	logf              func(string, ...any)
}

// run judges one case in dir and fills res; what goes wrong is the case's
// skipped or error line, never the tool's failure. left is the budget the
// run has left, negative for no limit.
func (ev *eval) run(c evalcase.Case, dir string, left float64, res *CaseResult) {
	skip := func(why string) { res.Result, res.Reason = "skipped", why }
	fail := func(why string) { res.Result, res.Reason = "error", why }
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err.Error())
		return
	}
	src, err := ev.source(c, dir)
	if err != nil {
		skip(err.Error())
		return
	}
	// A commit whose tree holds the eval cases would let its judge read the
	// answer keys (D-114 §3).
	if b, err := gitOut(src, "ls-tree", c.Commit, "evals/judges"); err != nil {
		skip(fmt.Sprintf("commit %s: %v", c.Commit, err))
		return
	} else if strings.TrimSpace(b) != "" {
		skip("its commit's tree holds evals/judges/")
		return
	}
	base := c.Base
	if base == "" {
		if base, err = mergeBase(src, c.Commit); err != nil {
			skip(err.Error())
			return
		}
	}
	branch := c.Branch
	if branch == "" {
		branch = "eval/" + c.Item
	}
	origin, repo := filepath.Join(dir, "origin.git"), filepath.Join(dir, "repo")
	refs := []string{base + ":refs/heads/main"}
	if c.IsDecision() {
		// A decision is judged at the base, which is the case's commit.
		refs = []string{c.Commit + ":refs/heads/main"}
	} else {
		refs = append(refs, c.Commit+":refs/heads/"+branch)
	}
	for _, cmd := range [][]string{
		{"init", "-q", "--bare", "-b", "main", origin},
		// A push from the source, never a fetch by sha, and no hooks of the
		// operator's.
		append([]string{"-c", "core.hooksPath=/dev/null", "-C", src, "push", "-q", origin}, refs...),
		{"clone", "-q", origin, repo},
	} {
		if _, err := gitOut("", cmd...); err != nil {
			fail(err.Error())
			return
		}
	}
	for k, v := range map[string]string{"user.name": "judge-eval", "user.email": "judge-eval@localhost"} {
		if b, _ := gitOut(repo, "config", k); strings.TrimSpace(b) == "" {
			if _, err := gitOut(repo, "config", k, v); err != nil {
				fail(err.Error())
				return
			}
		}
	}
	skill := "sf-judge-" + ev.judge
	// What the report says it measured comes from the brief the binary
	// renders for this clone, never from the verdict the session writes.
	b, err := ev.factory(dir, repo, nil, "--offline", "--json", "brief", c.Item, "--step", skill)
	if err != nil {
		fail("factory brief: " + err.Error())
		return
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.json"), b, 0o644); err != nil {
		fail(err.Error())
		return
	}
	var br struct{ StepHash, Release, Model, Effort string }
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		fail("factory brief --json: " + err.Error())
		return
	}
	br.StepHash, br.Release, br.Model, br.Effort = str(raw["step_hash"]), str(raw["release"]), str(raw["model"]), str(raw["effort"])
	res.StepHash, res.Release, res.Model, res.Effort = br.StepHash, br.Release, br.Model, br.Effort

	stepLog, err := os.Create(filepath.Join(dir, "step.log"))
	if err != nil {
		fail(err.Error())
		return
	}
	_, stepErr := ev.factory(dir, repo, stepLog, "--offline", "step", c.Item, "--step", skill)
	stepLog.Close()
	if cost, err := logCost(repo); err == nil {
		res.CostUSD += cost
	}
	v, err := ev.verdict(c, repo, branch)
	if err != nil {
		why := err.Error()
		if stepErr != nil {
			why = "factory step: " + stepErr.Error() + "; " + why
		}
		fail(why)
		return
	}
	res.Verdict, res.Findings = v.Verdict, v.Findings()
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
		named, cost, err := grade(c, dir, res.Findings, left, ev.stderr)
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
	cmd := exec.Command(ev.bin, append([]string{"--repo", repo}, args...)...)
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
func (ev *eval) source(c evalcase.Case, dir string) (string, error) {
	if c.Repository == "self" {
		b, err := gitOut(ev.evals, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", fmt.Errorf("repository self: %v", err)
		}
		return strings.TrimSpace(b), nil
	}
	if fi, err := os.Stat(c.Repository); err == nil && fi.IsDir() {
		return c.Repository, nil
	}
	src := filepath.Join(dir, "src.git")
	if _, err := gitOut("", "clone", "-q", "--bare", "--no-tags", c.Repository, src); err != nil {
		return "", fmt.Errorf("repository %s cannot be cloned: %v", c.Repository, err)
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

// logCost is what the clone's run log says its sessions spent.
func logCost(repo string) (float64, error) {
	p, err := (&runner.Runner{Root: repo}).LogPath()
	if err != nil {
		return 0, err
	}
	f, err := os.Open(p)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	entries, _, err := runner.ReadLog(f)
	cost := 0.0
	for _, e := range entries {
		cost += e.CostUSD
	}
	return cost, err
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
