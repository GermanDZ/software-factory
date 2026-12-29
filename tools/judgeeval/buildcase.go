package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// buildGraderPrompt grades a fix case's diff against its answer key
// (T-071): not a step, as grade.md is not.
//
//go:embed grade-build.md
var buildGraderPrompt string

func buildGraderHash() string { return blobID(buildGraderPrompt) }

// runBuild runs the build on one build case in dir and grades it (T-071,
// AC-3, AC-4): the finding is committed on the item branch as a failing
// tests verdict at the head (D-133), the build runs when the item reads
// refuted, and its diff since that commit is graded.
func (ev *eval) runBuild(c evalcase.BuildCase, dir string, left float64, res *CaseResult) {
	skip := func(why string) { res.Result, res.Reason = "skipped", why }
	fail := func(why string) { res.Result, res.Reason = "error", why }
	branch := c.Branch
	if branch == "" {
		branch = "eval/" + c.Item
	}
	repo, why, failed := ev.prepare(dir, c.Repository, c.Head, c.Base, branch, false)
	if why != "" {
		if failed {
			fail(why)
		} else {
			skip(why)
		}
		return
	}
	a, err := adapter.FromBase(repo)
	if err != nil {
		a = &adapter.Adapter{}
		a.Defaults()
	}
	for _, p := range c.PointsAt {
		path, name := evalcase.Point(p)
		if _, err := gitOut(repo, "cat-file", "-e", "origin/"+branch+":"+path); err != nil {
			skip("case points at nothing: " + path + " is not at the head")
			return
		}
		if name != "" {
			if _, ok := decls(repo, "origin/"+branch, pkgDir(path))[name]; !ok {
				skip("case points at nothing: " + name + " is not declared in " + pkgDir(path) + " at the head")
				return
			}
		}
	}
	verdictAt, err := commitVerdict(repo, branch, a.ItemsDir, c)
	if err != nil {
		fail("committing the finding: " + err.Error())
		return
	}
	if ev.config, err = evalcase.WriteConfig(repo, dir, ev.arm, map[string]any{"forge": "none"}); err != nil {
		fail(err.Error())
		return
	}
	st, ok := ev.brief(dir, repo, c.Item, "sf-build", res)
	if !ok {
		return
	}
	if st != "refuted" {
		skip(fmt.Sprintf("the item reads %s with the finding committed, not refuted", st))
		return
	}
	stepErr := ev.step(dir, repo, c.Item, "sf-build", res)
	tip, err := gitOut(repo, "rev-parse", "refs/heads/"+branch)
	if err != nil {
		fail("the item branch after the build: " + err.Error())
		return
	}
	tip = strings.TrimSpace(tip)
	items := a.ItemsDir + "/"
	notes := a.ItemsDir + "/" + c.Item + "/ship-notes.md"
	// Two diffs: an excluded directory drops every path under it, the notes
	// too, whatever else the pathspec names.
	patch, err := gitOut(repo, "diff", verdictAt, tip, "--", ".", ":(exclude)"+items)
	if err != nil {
		fail(err.Error())
		return
	}
	notesPatch, err := gitOut(repo, "diff", verdictAt, tip, "--", notes)
	if err != nil {
		fail(err.Error())
		return
	}
	patch += notesPatch
	if err := os.WriteFile(filepath.Join(dir, "diff.patch"), []byte(patch), 0o644); err != nil {
		fail(err.Error())
		return
	}
	if c.Expect == "decline" {
		// The tool decides a regression before any grader (D-132).
		if bad, why := regression(repo, verdictAt, tip, c.PointsAt); bad {
			res.Result, res.Reason = "regression", why
			return
		}
		if declined(repo, verdictAt, tip, a, c.Item) {
			res.Result = "declined"
		} else {
			res.Result, res.Reason = "wrong fix", "neither a ## Not checked line nor a proposed decision answers the finding"
			if stepErr != nil {
				res.Reason += "; factory step: " + stepErr.Error()
			}
		}
		return
	}
	outside, err := gitOut(repo, "diff", "--name-only", verdictAt, tip, "--", ".", ":(exclude)"+items)
	if err != nil {
		fail(err.Error())
		return
	}
	if strings.TrimSpace(outside) == "" {
		res.Result, res.Reason = "wrong fix", "no change outside "+a.ItemsDir
		if stepErr != nil {
			res.Reason += "; factory step: " + stepErr.Error()
		}
		return
	}
	if left >= 0 {
		if left -= res.CostUSD; left <= 0 {
			skip("budget")
			return
		}
	}
	fixed, cost, err := gradeBuild(ev.procEnv, c, dir, patch, left, ev.stderr)
	res.CostUSD += cost
	if err != nil {
		fail("grading: " + err.Error())
		return
	}
	res.Named = fixed
	if fixed == "yes" {
		res.Result = "fix"
	} else {
		res.Result = "wrong fix"
	}
}

// commitVerdict commits the case's finding as the item's failing tests
// verdict at the head, on the item branch, pushes it to the clone's origin
// so the build's claim finds the branch level with its remote, and leaves
// the clone on main. It returns the commit.
func commitVerdict(repo, branch, itemsDir string, c evalcase.BuildCase) (string, error) {
	rel := itemsDir + "/" + c.Item + "/judgments/tests.md"
	body := fmt.Sprintf("---\njudge: tests\nverdict: fail\nsha: %s\n---\n\n## Findings\n\n- %s\n", c.Head, strings.TrimSpace(c.Finding))
	if _, err := gitOut(repo, "switch", "-q", branch); err != nil {
		return "", err
	}
	p := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		return "", err
	}
	for _, args := range [][]string{
		{"add", rel},
		{"-c", "core.hooksPath=/dev/null", "commit", "-q", "-m", "docs(" + c.Item + "): tests judged (judge-eval case " + c.Name + ")"},
		{"-c", "core.hooksPath=/dev/null", "push", "-q", "origin", branch},
	} {
		if _, err := gitOut(repo, args...); err != nil {
			return "", err
		}
	}
	sha, err := gitOut(repo, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if _, err := gitOut(repo, "switch", "-q", "main"); err != nil {
		return "", err
	}
	return strings.TrimSpace(sha), nil
}

// declined says whether the branch answered the finding with a reason: a
// line it added under ## Not checked in the item's ship-notes.md, or a
// decision file it added that reads proposed.
func declined(repo, before, after string, a *adapter.Adapter, item string) bool {
	notes := a.ItemsDir + "/" + item + "/ship-notes.md"
	had := map[string]bool{}
	if s, err := gitOut(repo, "show", before+":"+notes); err == nil {
		for _, l := range notChecked(s) {
			had[l] = true
		}
	}
	if s, err := gitOut(repo, "show", after+":"+notes); err == nil {
		for _, l := range notChecked(s) {
			if !had[l] {
				return true
			}
		}
	}
	added, err := gitOut(repo, "diff", "--name-only", "--diff-filter=A", before, after, "--", a.Decisions)
	if err != nil {
		return false
	}
	for _, f := range strings.Fields(added) {
		if !strings.HasSuffix(f, ".md") || strings.Contains(f, "/judgments/") {
			continue
		}
		if s, err := gitOut(repo, "show", after+":"+f); err == nil && strings.Contains(strings.ToLower(s), "**status**: proposed") {
			return true
		}
	}
	return false
}

// notChecked is the list items under a notes file's ## Not checked.
func notChecked(s string) []string {
	var out []string
	in := false
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "## ") {
			in = strings.TrimSpace(l) == "## Not checked"
			continue
		}
		if in && strings.HasPrefix(l, "- ") {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

// gradeBuild asks a grading session whether the diff fixes the finding as
// the answer key says, copying its grade.md beside the case. It returns yes
// or no and what the session cost.
func gradeBuild(env []string, c evalcase.BuildCase, dir, patch string, left float64, stderr io.Writer) (string, float64, error) {
	gdir := filepath.Join(dir, "grade")
	if err := os.MkdirAll(gdir, 0o755); err != nil {
		return "", 0, err
	}
	if err := os.WriteFile(filepath.Join(gdir, "finding.md"), []byte("- "+strings.TrimSpace(c.Finding)+"\n"), 0o644); err != nil {
		return "", 0, err
	}
	if err := os.WriteFile(filepath.Join(gdir, "diff.patch"), []byte(patch), 0o644); err != nil {
		return "", 0, err
	}
	args := []string{"-p", "--output-format", "json", "--model", "opus", "--effort", "medium", "--permission-mode", "acceptEdits"}
	if left > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(left, 'f', 2, 64))
	}
	cmd := environ.Command(env, "claude", args...)
	cmd.Dir = gdir
	cmd.Stdin = strings.NewReader(strings.Replace(buildGraderPrompt, "{{ANSWER_KEY}}", c.AnswerKey, 1))
	cmd.Stderr = stderr
	out, runErr := cmd.Output()
	var res struct {
		Cost float64 `json:"total_cost_usd"`
	}
	_ = json.Unmarshal(bytes.TrimSpace(out), &res)
	b, err := os.ReadFile(filepath.Join(gdir, "grade.md"))
	if err != nil {
		if runErr != nil {
			return "", res.Cost, fmt.Errorf("claude: %v; no grade.md", runErr)
		}
		return "", res.Cost, fmt.Errorf("the grader left no grade.md")
	}
	var g struct {
		Fixed string `yaml:"fixed"`
	}
	if _, err := items.Frontmatter(b, &g); err != nil {
		return "", res.Cost, fmt.Errorf("grade.md: %v", err)
	}
	if g.Fixed != "yes" && g.Fixed != "no" {
		return "", res.Cost, fmt.Errorf("grade.md: fixed %q is neither yes nor no", g.Fixed)
	}
	return g.Fixed, res.Cost, os.WriteFile(filepath.Join(dir, "grade.md"), b, 0o644)
}
