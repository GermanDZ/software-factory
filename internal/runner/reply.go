package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Why a reply is not started now (T-152), as ReplyWait gives it.
const (
	ReplyNotOwed = "not-owed" // the issue owes none
	ReplyPaused  = "paused"   // the run is paused on the base
	ReplyBusy    = "busy"     // a session of this clone is running
	ReplyStuck   = "stuck"    // a session got stuck on it, and nobody wrote since
	ReplyRefused = "refused"  // the API refused the last session, until its reset
	ReplyBudget  = "budget"   // the budgets or the account's limits have no room
)

// Reply runs the discussion step that answers id's issue n, as factory run
// does; ReplyWait says first whether it may start.
func (r *Runner) Reply(id string, n int) (*Result, error) {
	return r.step(target{id, brief.Discuss, n})
}

// ReplyWait says why a reply on id's issue n may not start now, as a word
// and a sentence, both empty when it may: what holds factory run, and any
// session this clone's run log shows alive. e was built after a fetch. The
// hold on one item (Held) is not enough here, since it leaves out this
// process's own sessions.
func (r *Runner) ReplyWait(ctx context.Context, e *state.Engine, id string, n int) (word, why string, err error) {
	row, err := e.Reply(id, n)
	if err != nil {
		return "", "", fmt.Errorf("discussions not read: %w", err)
	}
	if row == nil {
		return ReplyNotOwed, fmt.Sprintf("no reply is owed on %s's issue #%d", id, n), nil
	}
	if _, paused := e.Show(e.Adapter.Base, PausedPath); paused {
		return ReplyPaused, "the run is paused", nil
	}
	entries, err := r.readLog()
	if err != nil {
		return "", "", err
	}
	if running, _ := Running(entries); len(running) > 0 {
		return ReplyBusy, fmt.Sprintf("a session is running: %s on %s, since %s", running[0].Step, running[0].Item, running[0].Time.Format(time.DateTime)), nil
	}
	if r.replyStuck(e, entries, *row) {
		return ReplyStuck, fmt.Sprintf("the last session on issue #%d got stuck, and there is no new comment", n), nil
	}
	if until := refusedUntil(entries); until.After(r.now()) {
		return ReplyRefused, "the API refused the last session; not before " + until.Format(time.DateTime), nil
	}
	b := budgetFor(e.Adapter, r.Environ)
	at, what, err := r.budgetOpen(e, target{id, brief.Discuss, n}, b)
	if err != nil {
		return "", "", err
	}
	if at.After(r.now()) { // a room there is now reads as open since a moment ago
		return ReplyBudget, fmt.Sprintf("no room in the %s before %s", what, at.Format(time.DateTime)), nil
	}
	if b.BlockUSD > 0 || b.WeeklyUSD > 0 {
		now := r.now()
		if blocks, err := readUsage(ctx, r.Environ, b.UsageCommand); err != nil {
			r.logf("account usage not read (%s); pacing on the run log's budgets", firstLine(err.Error()))
		} else if at, what := usageOpen(blocks, now, b.BlockUSD, b.WeeklyUSD); at.After(now) {
			return ReplyBudget, fmt.Sprintf("no room in the %s before %s", what, at.Format(time.DateTime)), nil
		}
	}
	return "", "", nil
}

// replyStuck says whether row's newest session got stuck at the comment
// still its newest: as factory run leaves it to later runs (by its tip),
// or, since nobody watches here, one that cost money and named no tip. One
// whose reply waits in the worktree is not: posting it costs nothing.
func (r *Runner) replyStuck(e *state.Engine, entries []Entry, row state.State) bool {
	if r.leaveStuckReplies(e, entries, nil, nil)[replyKey(row.ID, row.Issue)] {
		return true
	}
	var last Entry
	for _, en := range entries {
		if en.Step == brief.Discuss && en.Item == row.ID && en.Issue == row.Issue && !en.Time.Before(last.Time) {
			last = en
		}
	}
	if last.Outcome != "stuck" || last.Tip != "" || last.CostUSD == 0 || IsRefused(last) || r.hasReply(e, row.ID) {
		return false
	}
	for _, c := range row.Discussion.Issue.Comments {
		if row.Discussion.Unread(c.ID) && c.At.After(last.Time) {
			return false
		}
	}
	return true
}

// refusedUntil is when the API may take a session again: the reset the
// newest session's refusal named, else factory run's first back-off; the
// zero time when the newest was not refused.
func refusedUntil(entries []Entry) time.Time {
	var last Entry
	for _, en := range entries {
		if !IsStart(en) && !IsWait(en) && !en.Time.Before(last.Time) {
			last = en
		}
	}
	switch {
	case last.Time.IsZero() || !IsRefused(last):
		return time.Time{}
	case last.Reset != nil:
		return *last.Reset
	}
	return last.Time.Add(time.Duration(last.Seconds*float64(time.Second)) + backoffFirst)
}
