package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// Report is report.json.
type Report struct {
	Source    string       `json:"source"`
	Until     string       `json:"until"`
	Budget    float64      `json:"budget_usd"`
	Max       int          `json:"max_steps"`
	Reference bool         `json:"reference"`
	CostUSD   float64      `json:"cost_usd"`
	Arms      []ArmInfo    `json:"arms"`
	Cases     []CaseReport `json:"cases"`
}

// ArmInfo is one arm as the run read it.
type ArmInfo struct {
	Name     string   `json:"name"`
	Step     string   `json:"step"`
	Join     []string `json:"join,omitempty"`
	Overlay  string   `json:"overlay"`
	Model    string   `json:"model,omitempty"`
	Effort   string   `json:"effort,omitempty"`
	StepHash string   `json:"step_hash,omitempty"`
	Error    string   `json:"error,omitempty"`
}

// CaseReport is one case: a run per arm (the baseline's under baseline),
// or, with -reference, its merge scored.
type CaseReport struct {
	Item   string             `json:"item"`
	Merge  string             `json:"merge"`
	Runs   map[string]*Result `json:"runs,omitempty"`
	Merged *Result            `json:"merged,omitempty"`
}

// Result is one case under one arm: the state reached, the steps, the
// sessions and their cost from the case's run log, and the held-out score.
// Joined counts the steps run as plan and build in one session; Split says
// where the first of them that did not reach built ended (T-145).
type Result struct {
	State    string    `json:"state"`
	Next     string    `json:"next,omitempty"`
	Steps    int       `json:"steps"`
	Sessions int       `json:"sessions"`
	CostUSD  float64   `json:"cost_usd"`
	Seconds  float64   `json:"seconds"`
	Overlay  string    `json:"overlay,omitempty"`
	StepHash string    `json:"step_hash,omitempty"`
	Joined   int       `json:"joined,omitempty"`
	Split    string    `json:"split,omitempty"`
	Scored   string    `json:"scored,omitempty"`
	Own      *Count    `json:"own,omitempty"`
	Bug      *Count    `json:"bug,omitempty"`
	Failing  []Failing `json:"failing,omitempty"`
	Note     string    `json:"note,omitempty"`
}

func (res *Result) apply(s Score) {
	own, bug := s.Own, s.Bug
	res.Own, res.Bug, res.Failing = &own, &bug, s.Failing
	if s.Err != nil {
		res.Own, res.Bug = nil, nil
		res.Note = strings.TrimSpace(res.Note + " score: " + s.Err.Error())
	}
}

func (rep *Report) write(p string) error {
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}

// columns are the report's runs in order: merged for a reference, else the
// baseline and each arm.
func (rep *Report) columns() []string {
	if rep.Reference {
		return []string{"merged"}
	}
	cols := []string{baseline}
	for _, a := range rep.Arms {
		cols = append(cols, a.Name)
	}
	return cols
}

func (c CaseReport) result(col string) *Result {
	if col == "merged" {
		return c.Merged
	}
	return c.Runs[col]
}

// print writes the table: one row a case, each column one run's state,
// own and bug held-out counts, sessions and cost, then a total row.
func (rep *Report) print(w io.Writer) {
	cols := rep.columns()
	tw := tabwriter.NewWriter(w, 2, 8, 2, ' ', 0)
	head := []string{"CASE"}
	for _, c := range cols {
		head = append(head, c+": STATE", "OWN", "BUG", "SESSIONS", "COST")
	}
	fmt.Fprintln(tw, strings.Join(head, "\t"))
	type tot struct {
		own, bug Count
		sessions int
		cost     float64
	}
	totals := make([]tot, len(cols))
	for _, cr := range rep.Cases {
		row := []string{cr.Item}
		for i, col := range cols {
			res := cr.result(col)
			if res == nil {
				row = append(row, "-", "-", "-", "-", "-")
				continue
			}
			row = append(row, res.State, res.Own.String(), res.Bug.String(), fmt.Sprint(res.Sessions), fmt.Sprintf("$%.2f", res.CostUSD))
			t := &totals[i]
			if res.Own != nil {
				t.own.Passed += res.Own.Passed
				t.own.Total += res.Own.Total
			}
			if res.Bug != nil {
				t.bug.Passed += res.Bug.Passed
				t.bug.Total += res.Bug.Total
			}
			t.sessions += res.Sessions
			t.cost += res.CostUSD
		}
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	row := []string{"total"}
	for i := range cols {
		t := totals[i]
		row = append(row, "", t.own.String(), t.bug.String(), fmt.Sprint(t.sessions), fmt.Sprintf("$%.2f", t.cost))
	}
	fmt.Fprintln(tw, strings.Join(row, "\t"))
	tw.Flush()
}
