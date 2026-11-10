package runner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"time"
)

// Row is one item's line of the run log report (D-013): what its sessions
// did and cost, folded from every Entry with its id.
type Row struct {
	Item string `json:"item"`
	// Steps counts entries with attempt 1: every step starts there.
	Steps int `json:"steps"`
	// First counts steps whose first attempt advanced.
	First int `json:"first"`
	// Retries counts entries with attempt above 1.
	Retries int     `json:"retries"`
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

// Report folds entries into one row per item, ordered by first session and
// then id. It depends on no line order: start is a minimum, shipped a maximum.
func Report(entries []Entry) []Row {
	by := map[string]*Row{}
	for _, e := range entries {
		row := by[e.Item]
		if row == nil {
			row = &Row{Item: e.Item, Start: e.Time}
			by[e.Item] = row
		}
		if e.Attempt == 1 {
			row.Steps++
			if e.Outcome == "advanced" || e.Outcome == "sent back" {
				row.First++
			}
		} else if e.Attempt > 1 {
			row.Retries++
		}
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

// Totals sums the rows' counts, cost, seconds and tokens into a row named "total".
func Totals(rows []Row) Row {
	t := Row{Item: "total"}
	for _, r := range rows {
		t.Steps += r.Steps
		t.First += r.First
		t.Retries += r.Retries
		t.CostUSD += r.CostUSD
		t.Seconds += r.Seconds
		if r.Tokens != nil {
			addTokens(&t.Tokens, *r.Tokens)
		}
		t.Untokened += r.Untokened
	}
	return t
}
