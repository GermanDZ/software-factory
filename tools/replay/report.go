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
	// Totals are the sums of each run, keyed as a case's runs are; merged
	// with -reference.
	Totals map[string]*Total `json:"totals"`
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
// how the first of them that did not both plan and reach built ended (T-145).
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

// Total is one run's sums over the cases; Cases is how many of them were
// scored, so a run the budget cut short does not read as a cheaper one
// (T-145).
type Total struct {
	Cases    int     `json:"cases"`
	Own      Count   `json:"own"`
	Bug      Count   `json:"bug"`
	Sessions int     `json:"sessions"`
	CostUSD  float64 `json:"cost_usd"`
	Seconds  float64 `json:"seconds"`
}

func (t *Total) add(res *Result) {
	if res.Own != nil {
		t.Cases++
		t.Own.Passed += res.Own.Passed
		t.Own.Total += res.Own.Total
	}
	if res.Bug != nil {
		t.Bug.Passed += res.Bug.Passed
		t.Bug.Total += res.Bug.Total
	}
	t.Sessions += res.Sessions
	t.CostUSD += res.CostUSD
	t.Seconds += res.Seconds
}

// total fills Totals from the cases, a Total for each column.
func (rep *Report) total() {
	rep.Totals = map[string]*Total{}
	for _, col := range rep.columns() {
		t := &Total{}
		for _, cr := range rep.Cases {
			if res := cr.result(col); res != nil {
				t.add(res)
			}
		}
		rep.Totals[col] = t
	}
}

// print writes the table: one row a case, each column one run's state, own
// and bug held-out counts, sessions, cost and seconds, then a total row; and
// under it a line for each run that split or has a note.
func (rep *Report) print(w io.Writer) {
	cols := rep.columns()
	tw := tabwriter.NewWriter(w, 2, 8, 2, ' ', 0)
	head := []string{"CASE"}
	for _, c := range cols {
		head = append(head, c+": STATE", "OWN", "BUG", "SESSIONS", "COST", "SECONDS")
	}
	fmt.Fprintln(tw, strings.Join(head, "\t"))
	spent := func(sessions int, cost, seconds float64) []string {
		return []string{fmt.Sprint(sessions), fmt.Sprintf("$%.2f", cost), fmt.Sprintf("%.0f", seconds)}
	}
	var notes []string
	for _, cr := range rep.Cases {
		row := []string{cr.Item}
		for _, col := range cols {
			res := cr.result(col)
			if res == nil {
				row = append(row, "-", "-", "-", "-", "-", "-")
				continue
			}
			row = append(row, res.State, res.Own.String(), res.Bug.String())
			row = append(row, spent(res.Sessions, res.CostUSD, res.Seconds)...)
			for _, n := range []string{res.Split, res.Note} {
				if n != "" {
					// A note may quote a command's output: one line here.
					notes = append(notes, fmt.Sprintf("note: %s (%s): %s", cr.Item, col, strings.Join(strings.Fields(n), " ")))
				}
			}
		}
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	row := []string{"total"}
	for _, col := range cols {
		t := rep.Totals[col]
		row = append(row, "", t.Own.String(), t.Bug.String())
		row = append(row, spent(t.Sessions, t.CostUSD, t.Seconds)...)
	}
	fmt.Fprintln(tw, strings.Join(row, "\t"))
	tw.Flush()
	for _, n := range notes {
		fmt.Fprintln(w, n)
	}
}
