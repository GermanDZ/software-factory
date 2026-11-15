package runner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strings"
	"time"
)

// Row is one item's line of the run log report (D-013): what its sessions
// did and cost, folded from every Entry with its id.
type Row struct {
	Item string `json:"item"`
	// Steps counts the steps run: a step starts at an entry with attempt
	// 1, and counts once one of its attempts was not refused.
	Steps int `json:"steps"`
	// First counts steps whose first attempt the API did not refuse
	// advanced or sent the item back.
	First int `json:"first"`
	// Retries counts the attempts after a step's first that the API did
	// not refuse.
	Retries int `json:"retries"`
	// Refused counts the entries of sessions the API refused (IsRefused);
	// they are in no other count, and in cost, seconds and tokens (BUG-013).
	Refused int     `json:"refused"`
	CostUSD float64 `json:"cost_usd"`
	Seconds float64 `json:"seconds"`
	// Start is the item's earliest session start.
	Start time.Time `json:"start"`
	// Shipped is the end (time + seconds) of the latest ship that advanced.
	Shipped *time.Time `json:"shipped"`
	// CycleSeconds runs from Start to Shipped; nil until shipped.
	CycleSeconds *float64 `json:"cycle_seconds"`
	// Tokens sums the entries that have tokens; nil when none has, so an
	// item whose entries all predate T-020 reads as no count, not zero.
	Tokens *Tokens `json:"tokens"`
	// Untokened counts the entries with no tokens (D-026 §4).
	Untokened int `json:"untokened,omitempty"`
}

// addTokens sums u into t, starting t when it is nil.
func addTokens(t **Tokens, u Tokens) {
	if *t == nil {
		*t = &Tokens{}
	}
	(*t).Input += u.Input
	(*t).Output += u.Output
	(*t).CacheRead += u.CacheRead
	(*t).CacheCreation += u.CacheCreation
}

// ReadLog reads run log lines. A line that is not an Entry with an item (a
// partial line a kill left behind) is counted in skipped, never an error;
// err is only a read error.
func ReadLog(r io.Reader) (entries []Entry, skipped int, err error) {
	br := bufio.NewReader(r)
	for {
		line, rerr := br.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			var e Entry
			if json.Unmarshal(line, &e) != nil || e.Item == "" {
				skipped++
			} else {
				entries = append(entries, e)
			}
		}
		if errors.Is(rerr, io.EOF) {
			return entries, skipped, nil
		}
		if rerr != nil {
			return entries, skipped, rerr
		}
	}
}

// IsRefused says whether the entry is a session the API refused before it
// did the step's work (BUG-013, D-051): it did not advance or send the item
// back, and it carries an api_error; or it is a line from before that
// field, whose error names the refusal as BUG-012 wrote it, or is exactly
// the exit status 1 such a session ended with before BUG-012, after at most
// one turn and at no cost, since a session that did work has turns and cost.
func IsRefused(e Entry) bool {
	if e.Outcome == "advanced" || e.Outcome == "sent back" {
		return false
	}
	return e.APIStatus != 0 ||
		strings.HasPrefix(e.Error, "exit status 1: the API refused the session: API error ") ||
		(e.Error == "exit status 1" && e.Turns <= 1 && e.CostUSD == 0)
}

// Report folds entries into one row per item, ordered by first session and
// then id. It depends on no line order: start is a minimum, shipped a
// maximum, and a step's attempts are counted in time order (countSteps).
func Report(entries []Entry) []Row {
	by := map[string]*Row{}
	steps := map[[2]string][]Entry{} // by item and step
	for _, e := range entries {
		if IsWait(e) || IsStart(e) { // a wait is no item's: Waited sums it (D-060); a start line is no attempt (T-033)
			continue
		}
		row := by[e.Item]
		if row == nil {
			row = &Row{Item: e.Item, Start: e.Time}
			by[e.Item] = row
		}
		k := [2]string{e.Item, e.Step}
		steps[k] = append(steps[k], e)
		row.CostUSD += e.CostUSD
		row.Seconds += e.Seconds
		if e.Tokens != nil {
			addTokens(&row.Tokens, *e.Tokens)
		} else {
			row.Untokened++
		}
		if e.Time.Before(row.Start) {
			row.Start = e.Time
		}
		if e.Step == "ship" && e.Outcome == "advanced" {
			end := e.Time.Add(time.Duration(e.Seconds * float64(time.Second)))
			if row.Shipped == nil || end.After(*row.Shipped) {
				row.Shipped = &end
			}
		}
	}
	for k, es := range steps {
		countSteps(by[k[0]], es)
	}
	rows := make([]Row, 0, len(by))
	for _, row := range by {
		if row.Shipped != nil {
			c := row.Shipped.Sub(row.Start).Seconds()
			row.CycleSeconds = &c
		}
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].Start.Equal(rows[j].Start) {
			return rows[i].Start.Before(rows[j].Start)
		}
		return rows[i].Item < rows[j].Item
	})
	return rows
}

// countSteps adds one item's entries of one step to row's Steps, First,
// Retries and Refused. Ordered by time, ties by attempt, then outcome and
// session so that no line order decides (D-013 §2), a step starts at
// each entry with attempt 1; its first attempt is its first entry the API
// did not refuse, and the later ones it did not refuse are retries. A
// refused entry counts only in Refused, and a step whose every attempt was
// refused is not counted as run. An entry before any attempt 1 counts as a
// retry when its attempt is above 1, as before BUG-013.
func countSteps(row *Row, es []Entry) {
	sort.SliceStable(es, func(i, j int) bool {
		if !es[i].Time.Equal(es[j].Time) {
			return es[i].Time.Before(es[j].Time)
		}
		if es[i].Attempt != es[j].Attempt {
			return es[i].Attempt < es[j].Attempt
		}
		if es[i].Outcome != es[j].Outcome {
			return es[i].Outcome < es[j].Outcome
		}
		return es[i].Session < es[j].Session
	})
	started, counted := false, false
	for _, e := range es {
		if e.Attempt == 1 {
			started, counted = true, false
		}
		switch {
		case IsRefused(e):
			row.Refused++
		case started && !counted:
			counted = true
			row.Steps++
			if e.Outcome == "advanced" || e.Outcome == "sent back" {
				row.First++
			}
		case e.Attempt > 1:
			row.Retries++
		}
	}
}

// Totals sums the rows' counts, cost, seconds and tokens into a row named "total".
func Totals(rows []Row) Row {
	t := Row{Item: "total"}
	for _, r := range rows {
		t.Steps += r.Steps
		t.First += r.First
		t.Retries += r.Retries
		t.Refused += r.Refused
		t.CostUSD += r.CostUSD
		t.Seconds += r.Seconds
		if r.Tokens != nil {
			addTokens(&t.Tokens, *r.Tokens)
		}
		t.Untokened += r.Untokened
	}
	return t
}

// WaitTotals is the time factory run waited, in all and by reason
// (budget, refused, usage, paused), apart from the sessions' seconds (T-032).
type WaitTotals struct {
	Waits    int // the wait lines, an interrupted one included
	Seconds  float64
	ByReason map[string]float64
}

// Waited sums the wait lines' seconds.
func Waited(entries []Entry) WaitTotals {
	w := WaitTotals{ByReason: map[string]float64{}}
	for _, e := range entries {
		if IsWait(e) {
			w.Waits++
			w.Seconds += e.Seconds
			w.ByReason[e.Wait.Reason] += e.Seconds
		}
	}
	return w
}
