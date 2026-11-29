package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/steps"
)

// writeArmFile writes <evals>/arms/<name>.md.
func writeArmFile(t *testing.T, evals, name, body string) {
	t.Helper()
	write(t, filepath.Join(evals, "arms", name+".md"), body)
}

// buildCase writes a build case under <evals>/build/<set>/<name>.
func buildCase(t *testing.T, evals, set, name, repo, head, expect, key string, pointsAt ...string) {
	t.Helper()
	fm := "---\nrepository: " + repo + "\nhead: " + head + "\nitem: T-1\nfinding: \"Nit: x.go:1: the finding\"\npoints_at: [" + strings.Join(pointsAt, ", ") + "]\nexpect: " + expect + "\n"
	if key != "" {
		fm += "answer_key: " + key + "\n"
	}
	write(t, filepath.Join(evals, "build", set, name, "case.md"), fm+"---\n\nA build case.\n")
}

// The build scripts a fake build session runs in the item's worktree; each
// deletes the verdict, as the build step says.
const (
	rmVerdict  = "git rm -q docs/work-items/T-1/judgments/tests.md\n"
	codeChange = "printf 'package x\\n\\nfunc Fixed() {}\\n' > fixed.go\n" + rmVerdict
	declineBy  = "mkdir -p docs/work-items/T-1 && printf '# notes\\n\\n## Not checked\\n\\n- Nit: x.go:1: the finding; declined, callers outside the diff use it\\n' > docs/work-items/T-1/ship-notes.md\n" + rmVerdict
)

func byCase(cases []CaseResult) map[string]CaseResult {
	m := map[string]CaseResult{}
	for _, c := range cases {
		m[c.Name] = c
	}
	return m
}

func armOf(r Report, name string) ArmReport {
	for _, a := range r.Arms {
		if a.Name == name {
			return a
		}
	}
	return ArmReport{}
}

func near(a, b float64) bool { return a-b < 0.001 && b-a < 0.001 }

func TestJudgeEvalArms(t *testing.T) {
	t.Parallel()
	t.Run("T-071 AC-3: judge-eval runs each case with the baseline and once per arm, each in its own clone, and reports per arm its accuracy, total and mean cost, step hash and model, and per case its result beside the baseline's; a spent budget names every later case for every arm, a failed one as failed", func(t *testing.T) {
		t.Parallel()
		fakeDir, log, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		writeArmFile(t, evals, "thigh", "---\nstep: judge-tests\nmodel: opus\neffort: high\n---\n")
		writeArmFile(t, evals, "tmark", "---\nstep: judge-tests\n---\n\nARM-OVERLAY-MARK: read every test twice.\n")
		writeArmFile(t, evals, "bsonnet", "---\nstep: build\nmodel: sonnet\n---\n")

		// The tests judge: an incident and a control, judged differently by
		// each arm.
		evalCase(t, evals, "tune", "ti", src, built, "incident", "the defect")
		evalCase(t, evals, "tune", "tc", src, built, "control", "")
		write(t, filepath.Join(fakeDir, "ti.verdict"), "fail\n\n- Important: the defect\n")
		write(t, filepath.Join(fakeDir, "ti.grade"), "---\nnamed: yes\n---\nit does\n")
		write(t, filepath.Join(fakeDir, "ti.thigh.verdict"), "pass\n\nAll criteria hold.\n")
		write(t, filepath.Join(fakeDir, "tc.verdict"), "pass\n\nAll criteria hold.\n")
		write(t, filepath.Join(fakeDir, "tc.tmark.verdict"), "fail\n\n- Important: something else\n")
		out := filepath.Join(t.TempDir(), "out")
		stdout, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-arms", "thigh,tmark", "-out", out)
		if err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		st, _ := steps.Get("judge-tests")
		if r.Arm != "baseline" || r.StepHash != st.Hash || r.Model != st.Model || r.Recall != (Count{1, 1}) || r.FalseFlags != (Count{0, 1}) {
			t.Errorf("baseline: arm %q step %q model %q recall %+v false flags %+v; want baseline, %s, %s, 1/1, 0/1", r.Arm, r.StepHash, r.Model, r.Recall, r.FalseFlags, st.Hash, st.Model)
		}
		// Two judge sessions and one grader per arm that flags ti.
		if !near(r.CostUSD, 0.6) || !near(r.MeanCostUSD, 0.3) {
			t.Errorf("baseline cost %.2f mean %.2f, want 0.60 and 0.30", r.CostUSD, r.MeanCostUSD)
		}
		ms, tm := armOf(r, "thigh"), armOf(r, "tmark")
		if ms.Overlay != "model" || ms.StepHash != st.Hash || ms.Model != "opus" || ms.Effort != "high" || r.Effort == "high" || ms.Recall != (Count{0, 1}) || ms.FalseFlags != (Count{0, 1}) || !near(ms.CostUSD, 0.5) || !near(ms.MeanCostUSD, 0.25) {
			t.Errorf("model arm %+v: want the baseline's step hash, opus/high where the baseline is not high, recall 0/1, false flags 0/1, cost 0.50, mean 0.25", ms)
		}
		if tm.Overlay != "text" || tm.StepHash == st.Hash || len(tm.StepHash) != 12 || tm.Model != st.Model || tm.Release != r.Release || tm.Recall != (Count{1, 1}) || tm.FalseFlags != (Count{1, 1}) || !near(tm.CostUSD, 0.6) {
			t.Errorf("text arm %+v: want another step hash, the step's model, the baseline's release %s, recall 1/1, false flags 1/1, cost 0.60", tm, r.Release)
		}
		if c := byCase(ms.Cases)["ti"]; c.Result != "missed" || c.Baseline != "flagged" {
			t.Errorf("model arm ti: %+v, want missed beside the baseline's flagged", c)
		}
		if c := byCase(tm.Cases)["tc"]; c.Result != "false flag" || c.Baseline != "clean" {
			t.Errorf("text arm tc: %+v, want false flag beside the baseline's clean", c)
		}
		if !near(r.TotalCostUSD, 1.7) {
			t.Errorf("total cost %.2f, want 1.70", r.TotalCostUSD)
		}
		// Each arm ran in its own clone, its sessions with its own model and
		// text.
		for _, d := range []string{"cases/ti/repo", "arms/thigh/cases/ti/repo", "arms/tmark/cases/tc/repo", "arms/tmark/bin/factory"} {
			if _, err := os.Stat(filepath.Join(out, d)); err != nil {
				t.Errorf("no %s: %v", d, err)
			}
		}
		b, _ := os.ReadFile(log)
		for _, want := range []string{"ti arm=baseline model=" + st.Model + " overlay=no", "ti arm=thigh model=opus overlay=no", "ti arm=tmark model=" + st.Model + " overlay=yes"} {
			if !strings.Contains(string(b), want) {
				t.Errorf("the fake's log lacks %q:\n%s", want, b)
			}
		}
		if !strings.Contains(stdout, "arm thigh") || !strings.Contains(stdout, "TMARK") {
			t.Errorf("the table names no arm:\n%s", stdout)
		}

		// The build: a fix case and a decline case, the baseline right on
		// both, the model arm wrong on both.
		buildCase(t, evals, "test", "bfix", src, built, "fix", "the fix adds Fixed", "x_test.go")
		buildCase(t, evals, "test", "bdecline", src, built, "decline", "", "x_test.go")
		write(t, filepath.Join(fakeDir, "bfix.build"), codeChange)
		write(t, filepath.Join(fakeDir, "bfix.gradebuild"), "---\nfixed: yes\n---\nit adds Fixed\n")
		write(t, filepath.Join(fakeDir, "bfix.bsonnet.build"), rmVerdict)
		write(t, filepath.Join(fakeDir, "bdecline.build"), declineBy)
		write(t, filepath.Join(fakeDir, "bdecline.bsonnet.build"), codeChange)
		out = filepath.Join(t.TempDir(), "out")
		stdout, stderr, err = run(t, env, "-evals", evals, "-judge", "build", "-set", "test", "-arms", "bsonnet", "-out", out)
		if err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r = readReport(t, out)
		bst, _ := steps.Get("build")
		if r.GradedRight == nil || *r.GradedRight != (Right{2, 2}) || r.StepHash != bst.Hash || r.Model != bst.Model || r.BuildGraderHash == "" {
			t.Errorf("baseline graded right %+v step %q model %q grader %q; want 2/2, %s, %s\n%+v\n%s", r.GradedRight, r.StepHash, r.Model, r.BuildGraderHash, bst.Hash, bst.Model, r.Cases, stderr)
		}
		bc := byCase(r.Cases)
		if bc["bfix"].Result != "fix" || bc["bdecline"].Result != "declined" {
			t.Errorf("baseline cases %+v, want fix and declined", r.Cases)
		}
		// Two build sessions and one grader.
		if !near(r.CostUSD, 0.6) || !near(r.MeanCostUSD, 0.3) {
			t.Errorf("baseline cost %.2f mean %.2f, want 0.60 and 0.30", r.CostUSD, r.MeanCostUSD)
		}
		bs := armOf(r, "bsonnet")
		if bs.GradedRight == nil || *bs.GradedRight != (Right{0, 2}) || bs.Model != "sonnet" || bs.StepHash != bst.Hash || !near(bs.CostUSD, 0.5) {
			t.Errorf("model arm %+v, want graded right 0/2, sonnet, the step's hash, cost 0.50", bs)
		}
		ac := byCase(bs.Cases)
		if ac["bfix"].Result != "wrong fix" || ac["bfix"].Baseline != "fix" || ac["bdecline"].Result != "wrong fix" || ac["bdecline"].Baseline != "declined" {
			t.Errorf("model arm cases %+v, want wrong fix beside fix and declined", bs.Cases)
		}
		if b, err := os.ReadFile(filepath.Join(out, "cases", "bdecline", "diff.patch")); err != nil || !strings.Contains(string(b), "## Not checked") {
			t.Errorf("bdecline's diff.patch lacks the ship-notes' reason (%v):\n%s", err, b)
		}
		if !strings.Contains(stdout, "graded right 2/2") {
			t.Errorf("table:\n%s", stdout)
		}
	})

	t.Run("T-071 AC-3: once the budget is spent every later case is skipped for the budget for the baseline and every arm, and a case that failed reads error", func(t *testing.T) {
		t.Parallel()
		fakeDir, _, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		writeArmFile(t, evals, "thigh", "---\nstep: judge-tests\nmodel: opus\neffort: high\n---\n")
		for _, n := range []string{"a", "b", "c"} {
			evalCase(t, evals, "tune", n, src, built, "control", "")
			write(t, filepath.Join(fakeDir, n+".verdict"), "pass\n\nfine\n")
		}
		// The arm's session on a writes a verdict with no verdict line: an
		// error, not a skip.
		write(t, filepath.Join(fakeDir, "a.thigh.verdict"), "\n\nno verdict line\n")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-arms", "thigh", "-out", out, "-budget", "0.3"); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		ms := armOf(r, "thigh")
		got := func(cs []CaseResult) string {
			var s []string
			for _, c := range cs {
				s = append(s, c.Name+":"+c.Result+":"+c.Reason)
			}
			return strings.Join(s, " ")
		}
		if len(r.Cases) != 3 || r.Cases[0].Result != "clean" || r.Cases[1].Result != "skipped" || r.Cases[1].Reason != "budget" || r.Cases[2].Reason != "budget" {
			t.Errorf("baseline %s, want a clean, b and c skipped: budget", got(r.Cases))
		}
		if len(ms.Cases) != 3 || ms.Cases[0].Result != "error" || ms.Cases[1].Reason != "budget" || ms.Cases[2].Reason != "budget" || ms.Errors != 1 || ms.Skipped != 2 {
			t.Errorf("arm %s errors %d skipped %d, want a error, b and c skipped: budget", got(ms.Cases), ms.Errors, ms.Skipped)
		}
	})

	t.Run("T-071 AC-3: an arm that starts a case after the baseline spent the budget runs no grader uncapped", func(t *testing.T) {
		t.Parallel()
		fakeDir, log, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		writeArmFile(t, evals, "thigh", "---\nstep: judge-tests\nmodel: opus\neffort: high\n---\n")
		evalCase(t, evals, "tune", "i", src, built, "incident", "the defect")
		write(t, filepath.Join(fakeDir, "i.verdict"), "fail\n\n- Important: the defect\n")
		write(t, filepath.Join(fakeDir, "i.grade"), "---\nnamed: yes\n---\nit does\n")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-arms", "thigh", "-out", out, "-budget", "0.3"); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if c := armOf(r, "thigh").Cases; len(c) != 1 || c[0].Result != "skipped" || c[0].Reason != "budget" || r.Cases[0].Result != "flagged" {
			t.Errorf("baseline %+v arm %+v, want the baseline flagged and the arm skipped: budget before its grader", r.Cases, c)
		}
		if b, _ := os.ReadFile(log); strings.Count(string(b), "# judge-eval grade") != 1 {
			t.Errorf("graders, want the baseline's alone:\n%s", b)
		}
	})

	t.Run("T-071 AC-3: arms with a judge other than tests or build, an unknown arm, or an arm of the other step are refused with the usage line before anything runs", func(t *testing.T) {
		t.Parallel()
		_, log, env := evalEnv(t)
		evals := t.TempDir()
		writeArmFile(t, evals, "bsonnet", "---\nstep: build\nmodel: sonnet\n---\n")
		for _, args := range [][]string{
			{"-judge", "spec", "-arms", "bsonnet"},
			{"-judge", "tests", "-arms", "bsonnet"},
			{"-judge", "build", "-arms", "nobody"},
		} {
			out := filepath.Join(t.TempDir(), "out")
			_, _, err := run(t, env, append([]string{"-evals", evals, "-set", "tune", "-out", out}, args...)...)
			if err == nil || !strings.Contains(err.Error(), "usage: make judge-eval") {
				t.Errorf("%v: err %v, want the usage line", args, err)
			}
			if _, err := os.Stat(out); err == nil {
				t.Errorf("%v made the output directory", args)
			}
		}
		for _, args := range [][]string{{"J=spec", "SET=tune", "A=build-sonnet"}, {"J=tests", "SET=tune", "A=build-sonnet"}} {
			cmd := exec.Command("make", append([]string{"-s", "-C", moduleRoot, "judge-eval", "EVAL_O=" + filepath.Join(t.TempDir(), "o")}, args...)...)
			cmd.Env = env
			b, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(b), "usage: make judge-eval") {
				t.Errorf("make judge-eval %v: err %v, output %q; want the usage line and a non-zero exit", args, err, b)
			}
		}
		if _, err := os.Stat(log); err == nil {
			b, _ := os.ReadFile(log)
			t.Errorf("a refused run started a session: %s", b)
		}
	})
}
