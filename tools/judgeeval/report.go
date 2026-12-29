package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"
)

// Report is report.json: one judge (or the build), one set, one run. Its
// top-level counts are the baseline's, the current step's (T-051 reads
// them); each arm's are under arms (T-071, D-135).
type Report struct {
	Judge     string    `json:"judge"`
	Set       string    `json:"set"`
	Arm       string    `json:"arm"` // baseline
	Started   time.Time `json:"started"`
	Finished  time.Time `json:"finished"`
	BudgetUSD float64   `json:"budget_usd"`
	// TotalCostUSD is every session of the run, every arm's: what BUDGET
	// bounds.
	TotalCostUSD    float64 `json:"total_cost_usd"`
	GraderHash      string  `json:"grader_hash,omitempty"`
	BuildGraderHash string  `json:"build_grader_hash,omitempty"`
	Tally

	Problems []string     `json:"problems,omitempty"` // cases of the set that did not read
	Cases    []CaseResult `json:"cases"`
	Arms     []ArmReport  `json:"arms,omitempty"`
}

// Tally is one arm's counts over its cases.
type Tally struct {
	CostUSD     float64 `json:"cost_usd"`
	MeanCostUSD float64 `json:"mean_cost_usd"` // over the cases it ran
	// What the cases ran with, from each case's factory brief --json
	// (T-039); "mixed" when the cases differ.
	StepHash string `json:"step_hash"`
	Release  string `json:"release"`
	Model    string `json:"model"`
	Effort   string `json:"effort"`

	Recall         Count `json:"recall"`       // incidents flagged and named, of the incidents run
	WrongReason    int   `json:"wrong_reason"` // incidents flagged, not named
	NamedNotFailed int   `json:"named_not_failed"`
	FalseFlags     Count `json:"false_flags"` // controls flagged, of the controls run
	// Build cases only: the runs graded right (fix on a fix case, declined
	// on a decline case) of those run, and the regressions apart (AC-4).
	GradedRight *Right `json:"graded_right,omitempty"`
	Regressions *int   `json:"regressions,omitempty"`
	Skipped     int    `json:"skipped"`
	Errors      int    `json:"errors"`
}

// Right is n graded right of m run.
type Right struct {
	N  int `json:"n"`
	Of int `json:"of"`
}

// ArmReport is one arm's run beside the baseline.
type ArmReport struct {
	Name    string `json:"name"`
	Step    string `json:"step"`
	Overlay string `json:"overlay"` // model or text
	Tally
	Cases []CaseResult `json:"cases"` // each with the baseline's result beside it
}

// Count is n of m.
type Count struct {
	Flagged int `json:"flagged"`
	Of      int `json:"of"`
}

// CaseResult is one case's line.
type CaseResult struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Item      string   `json:"item"`
	Commit    string   `json:"commit"`
	Verdict   string   `json:"verdict,omitempty"`
	Findings  []string `json:"findings"`
	AnswerKey string   `json:"answer_key,omitempty"`
	Finding   string   `json:"finding,omitempty"` // a build case's
	Named     string   `json:"named,omitempty"`   // the grader's yes or no; incidents and fix cases
	// Result is flagged, "flagged, wrong reason", "named, not failed",
	// missed, "false flag", clean, skipped or error; a build case's fix,
	// "wrong fix", declined or regression.
	Result   string  `json:"result"`
	Baseline string  `json:"baseline,omitempty"` // an arm's case: the baseline's result
	Reason   string  `json:"reason,omitempty"`   // why skipped or error
	StepHash string  `json:"step_hash,omitempty"`
	Release  string  `json:"release,omitempty"`
	Model    string  `json:"model,omitempty"`
	Effort   string  `json:"effort,omitempty"`
	ModelID  string  `json:"model_id,omitempty"` // the exact model the case's session said it started on (T-146)
	CostUSD  float64 `json:"cost_usd"`
}

// flags says whether a verdict is the judge's way of flagging the work
// (D-113 §4).
func flags(judge, verdict string) bool {
	switch judge {
	case "questions":
		return verdict == "owner"
	case "owner":
		return verdict == "supersede" || verdict == "person"
	}
	return verdict == "fail"
}

// result is a judged case's result.
func result(judge, kind, verdict string, named bool) string {
	f := flags(judge, verdict)
	if kind == "control" {
		if f {
			return "false flag"
		}
		return "clean"
	}
	switch {
	case f && named:
		return "flagged"
	case f:
		return "flagged, wrong reason"
	case named:
		return "named, not failed"
	}
	return "missed"
}

// fold counts the baseline's cases and each arm's.
func (r *Report) fold() {
	build := r.Judge == "build"
	r.Tally.fold(r.Cases, build)
	for i := range r.Arms {
		r.Arms[i].Tally.fold(r.Arms[i].Cases, build)
	}
}

// fold counts the cases and sets the four values they ran with.
func (t *Tally) fold(cases []CaseResult, build bool) {
	one := func(cur *string, v string, first bool) {
		if first {
			*cur = v
		} else if *cur != v {
			*cur = "mixed"
		}
	}
	if build {
		t.GradedRight, t.Regressions = &Right{}, new(int)
	}
	first, ran := true, 0
	for _, c := range cases {
		t.CostUSD += c.CostUSD
		switch c.Result {
		case "skipped":
			t.Skipped++
			continue
		case "error":
			t.Errors++
			ran++
			continue
		}
		ran++
		if build {
			t.GradedRight.Of++
			switch {
			case c.Result == "regression":
				*t.Regressions++
			case c.Kind == "fix" && c.Result == "fix", c.Kind == "decline" && c.Result == "declined":
				t.GradedRight.N++
			}
		} else {
			switch c.Result {
			case "flagged":
				t.Recall.Flagged++
			case "flagged, wrong reason":
				t.WrongReason++
			case "named, not failed":
				t.NamedNotFailed++
			case "false flag":
				t.FalseFlags.Flagged++
			}
			if c.Kind == "incident" {
				t.Recall.Of++
			} else {
				t.FalseFlags.Of++
			}
		}
		one(&t.StepHash, c.StepHash, first)
		one(&t.Release, c.Release, first)
		one(&t.Model, c.Model, first)
		one(&t.Effort, c.Effort, first)
		first = false
	}
	if ran > 0 {
		t.MeanCostUSD = t.CostUSD / float64(ran)
	}
}

func (r *Report) write(dir string) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.json"), append(b, '\n'), 0o644)
}

func (t Tally) line(build bool) string {
	if build {
		return fmt.Sprintf("graded right %d/%d  regressions %d  skipped %d  errors %d  cost $%.2f  mean $%.2f",
			t.GradedRight.N, t.GradedRight.Of, *t.Regressions, t.Skipped, t.Errors, t.CostUSD, t.MeanCostUSD)
	}
	return fmt.Sprintf("recall %d/%d  false flags %d/%d  wrong reason %d  named, not failed %d  skipped %d  errors %d  cost $%.2f  mean $%.2f",
		t.Recall.Flagged, t.Recall.Of, t.FalseFlags.Flagged, t.FalseFlags.Of, t.WrongReason, t.NamedNotFailed, t.Skipped, t.Errors, t.CostUSD, t.MeanCostUSD)
}

func (r *Report) print(w io.Writer) error {
	build := r.Judge == "build"
	grader := r.GraderHash
	if build {
		grader = r.BuildGraderHash
	}
	fmt.Fprintf(w, "judge %s  set %s  step_hash %s  release %s  model %s  effort %s  grader %s\n", r.Judge, r.Set, r.StepHash, r.Release, r.Model, r.Effort, grader)
	fmt.Fprintf(w, "baseline  %s\n", r.Tally.line(build))
	for _, a := range r.Arms {
		fmt.Fprintf(w, "arm %s (%s %s, step_hash %s, model %s)  %s\n", a.Name, a.Step, a.Overlay, a.StepHash, a.Model, a.Tally.line(build))
	}
	if len(r.Arms) > 0 {
		fmt.Fprintf(w, "total cost $%.2f of budget $%.2f\n", r.TotalCostUSD, r.BudgetUSD)
	}
	fmt.Fprintln(w)
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	head := "CASE\tKIND\tITEM\tBASELINE"
	for _, a := range r.Arms {
		head += "\t" + strings.ToUpper(a.Name)
	}
	fmt.Fprintln(tw, head+"\tREASON")
	for i, c := range r.Cases {
		row := fmt.Sprintf("%s\t%s\t%s\t%s", c.Name, c.Kind, c.Item, c.Result)
		for _, a := range r.Arms {
			row += "\t" + a.Cases[i].Result
		}
		fmt.Fprintln(tw, row+"\t"+c.Reason)
	}
	return tw.Flush()
}
