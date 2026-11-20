package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"
)

// Report is report.json: one judge, one set, one run.
type Report struct {
	Judge     string    `json:"judge"`
	Set       string    `json:"set"`
	Started   time.Time `json:"started"`
	Finished  time.Time `json:"finished"`
	BudgetUSD float64   `json:"budget_usd"`
	CostUSD   float64   `json:"cost_usd"`
	// What the cases ran with, from each case's factory brief --json
	// (T-039); "mixed" when the cases differ.
	StepHash   string `json:"step_hash"`
	Release    string `json:"release"`
	Model      string `json:"model"`
	Effort     string `json:"effort"`
	GraderHash string `json:"grader_hash"`

	Recall         Count `json:"recall"`       // incidents flagged and named, of the incidents run
	WrongReason    int   `json:"wrong_reason"` // incidents flagged, not named
	NamedNotFailed int   `json:"named_not_failed"`
	FalseFlags     Count `json:"false_flags"` // controls flagged, of the controls run
	Skipped        int   `json:"skipped"`
	Errors         int   `json:"errors"`

	Problems []string     `json:"problems,omitempty"` // cases of the set that did not read
	Cases    []CaseResult `json:"cases"`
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
	Named     string   `json:"named,omitempty"` // the grader's yes or no; incidents only
	// Result is flagged, "flagged, wrong reason", "named, not failed",
	// missed, "false flag", clean, skipped or error.
	Result   string  `json:"result"`
	Reason   string  `json:"reason,omitempty"` // why skipped or error
	StepHash string  `json:"step_hash,omitempty"`
	Release  string  `json:"release,omitempty"`
	Model    string  `json:"model,omitempty"`
	Effort   string  `json:"effort,omitempty"`
	CostUSD  float64 `json:"cost_usd"`
}

// flags says whether a verdict is the judge's way of flagging the work
// (D-NNN-a §4).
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

// fold counts the cases and sets the run's four values.
func (r *Report) fold() {
	one := func(cur *string, v string, first bool) {
		if first {
			*cur = v
		} else if *cur != v {
			*cur = "mixed"
		}
	}
	first := true
	for _, c := range r.Cases {
		switch c.Result {
		case "skipped":
			r.Skipped++
			continue
		case "error":
			r.Errors++
			continue
		case "flagged":
			r.Recall.Flagged++
		case "flagged, wrong reason":
			r.WrongReason++
		case "named, not failed":
			r.NamedNotFailed++
		case "false flag":
			r.FalseFlags.Flagged++
		}
		if c.Kind == "incident" {
			r.Recall.Of++
		} else {
			r.FalseFlags.Of++
		}
		one(&r.StepHash, c.StepHash, first)
		one(&r.Release, c.Release, first)
		one(&r.Model, c.Model, first)
		one(&r.Effort, c.Effort, first)
		first = false
	}
}

func (r *Report) write(dir string) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.json"), append(b, '\n'), 0o644)
}

func (r *Report) print(w io.Writer) error {
	fmt.Fprintf(w, "judge %s  set %s  step_hash %s  release %s  model %s  effort %s  grader %s\n", r.Judge, r.Set, r.StepHash, r.Release, r.Model, r.Effort, r.GraderHash)
	fmt.Fprintf(w, "recall %d/%d  false flags %d/%d  wrong reason %d  named, not failed %d  skipped %d  errors %d  cost $%.2f\n\n",
		r.Recall.Flagged, r.Recall.Of, r.FalseFlags.Flagged, r.FalseFlags.Of, r.WrongReason, r.NamedNotFailed, r.Skipped, r.Errors, r.CostUSD)
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "CASE\tKIND\tITEM\tVERDICT\tRESULT\tREASON")
	for _, c := range r.Cases {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", c.Name, c.Kind, c.Item, c.Verdict, c.Result, c.Reason)
	}
	return tw.Flush()
}
