package runner

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// target is what a pass runs: an item's or a decision's own next step, or
// the step named; a discussion's reply names its issue too, since an id
// may have several.
type target struct {
	id, step string
	issue    int
}

// key names a target in the run's skips: a stuck reply is not its item's
// own step, nor the other way round.
func (t target) key() string {
	if t.step == "" {
		return t.id
	}
	return fmt.Sprintf("%s %s #%d", t.id, t.step, t.issue)
}

// replyKey is the key of id's reply on issue n; n 0 holds all of them.
func replyKey(id string, n int) string { return target{id, brief.Discuss, n}.key() }

// pickReply is the first reply owed on a discussion, lowest issue first,
// that skip does not hold; none when the discussions were not read.
func pickReply(e *state.Engine, skip map[string]bool) target {
	list, _ := e.Discussions()
	for _, d := range list {
		if d.State == state.ReplyOwed && !skip[replyKey(d.ID, 0)] && !skip[replyKey(d.ID, d.Issue.Number)] {
			return target{d.ID, brief.Discuss, d.Issue.Number}
		}
	}
	return target{}
}

// stillOwed says whether t's step is still a session's after a wait: a
// reply still unwritten, or an item whose next is a skill and whose
// discussion, if it has one, holds nothing, nor does a change agreed there
// and not merged yet.
func stillOwed(e *state.Engine, t target) bool {
	if t.step != "" {
		row, err := e.Reply(t.id, t.issue)
		return err == nil && row != nil
	}
	if _, ok := e.AgreedPending(t.id); ok {
		return false
	}
	list, err := e.Discussions()
	if err != nil && !errors.Is(err, state.ErrOffline) && e.Items[t.id].Issue > 0 { // pick says why it waits
		return false
	}
	for _, d := range list {
		if d.ID == t.id && d.State != state.Settled {
			return false
		}
	}
	s, err := e.Of(t.id)
	return err == nil && strings.HasPrefix(s.Next, "sf-")
}

// talkWaits is the line an item its discussion holds prints once per run.
func talkWaits(s state.State, now time.Time) string {
	if s.State == state.ReplyOwed {
		return fmt.Sprintf("%s waits: a reply is owed on issue #%d; no other step starts on it", s.ID, s.Issue)
	}
	age := ""
	if s.WaitingSince != nil {
		age = " (" + state.Age(*s.WaitingSince, now) + ")"
	}
	return fmt.Sprintf("%s waits: issue #%d waits on a person%s; no step starts on it", s.ID, s.Issue, age)
}

// leaveStuckReplies is left with every reply an earlier run left stuck
// added, left itself unchanged: a discussion whose newest reply line is
// stuck at the comment still its newest. A new comment brings it back.
// Each not yet in noted prints its line once.
func (r *Runner) leaveStuckReplies(e *state.Engine, entries []Entry, left, noted map[string]bool) map[string]bool {
	stuck := map[string]Entry{}
	for _, en := range entries {
		key := replyKey(en.Item, en.Issue)
		if l, ok := stuck[key]; en.Step == brief.Discuss && (!ok || !en.Time.Before(l.Time)) {
			stuck[key] = en
		}
	}
	out := left
	for _, key := range slices.Sorted(maps.Keys(stuck)) {
		en := stuck[key]
		id := en.Item
		if en.Outcome != "stuck" || en.Tip == "" || left[key] {
			continue
		}
		row, err := e.Reply(id, en.Issue)
		if err != nil || row == nil || commentTip(*row) != en.Tip {
			continue
		}
		if out = maps.Clone(out); out == nil {
			out = map[string]bool{}
		}
		out[key] = true
		if noted != nil && !noted[key] {
			r.logf("%s is stuck at %s (last tried %s), no new comment on issue #%d since; `factory step %s --step %s` tries it again", id, en.Step, en.Time.Format(time.DateTime), row.Issue, id, brief.Discuss)
			noted[key] = true
		}
	}
	return out
}

// What a discussion's reply (T-149, D-272) does differently from an
// item's step: its worktree, how it is read again and what a retry says.

// discussWorktree is the discussion's own worktree, detached where id is
// read: its branch, or its base.
func (r *Runner) discussWorktree(e *state.Engine, id string) (string, error) {
	if f, err := e.For(id); err == nil {
		e = f // the item's own base (T-140)
	}
	return tools.DiscussWorktree(r.Root, e.Adapter, id, e.ReadAt(id))
}

// hasReply says whether id's discussion worktree still holds a reply.
func (r *Runner) hasReply(e *state.Engine, id string) bool {
	root, err := tools.MainWorktree(r.Root)
	return err == nil && tools.HasReply(root, e.Adapter, id)
}

// postKept posts a reply an earlier step left because the forge did not
// take it, and says whether that ends this step: the reply is on b's
// issue, or the forge still refuses it and no session is paid for the same
// words. A kept reply the tool now refuses, or one for another issue,
// leaves the step its session.
func (r *Runner) postKept(e *state.Engine, b *brief.Brief, res *Result) (done bool) {
	id, st := b.State.ID, b.Step
	if !r.hasReply(e, id) {
		return false
	}
	entry := Entry{Time: time.Now(), Item: id, Step: st.Step, Issue: b.State.Issue, Attempt: 1, Model: st.Model, Effort: st.Effort,
		From: string(b.State.State), Outcome: "stuck"}
	runs, err := r.runTools(id, st.After)
	if err != nil && !r.hasReply(e, id) {
		return false
	}
	now := b.State
	if err == nil {
		if now, err = r.rereadDiscussion(id, b.State.Issue); err == nil {
			if now.State == state.ReplyOwed && now.Discussion.Answered <= b.State.Discussion.Answered {
				return false
			}
			entry.Outcome, res.Advanced = "advanced", true
			if err := tools.DropDiscussWorktree(r.Root, e.Adapter, id); err != nil {
				r.logf("%s: removing the discussion's worktree: %v", id, err)
			}
		}
	} else {
		res.NotPosted = err
	}
	if err != nil {
		entry.Error = err.Error() // no tip: the next run tries it again
	}
	res.To = now.State
	entry.Reached, entry.Tools, entry.Seconds = string(now.State), runs, time.Since(entry.Time).Seconds()
	r.record(entry)
	r.logf("%s: %s with the reply an earlier session left; no session started", id, entry.Outcome)
	return true
}

// rereadDiscussion is issue n's row of id on a fresh engine, as the judge
// of the reply just run; settled when the issue is no longer open.
func (r *Runner) rereadDiscussion(id string, n int) (state.State, error) {
	e, err := r.Engine()
	if err != nil {
		return state.State{}, err
	}
	list, err := e.Discussions()
	if err != nil {
		return state.State{}, fmt.Errorf("discussions not read: %w", err)
	}
	for _, d := range list {
		if d.ID == id && d.Issue.Number == n {
			return e.Row(d), nil
		}
	}
	return state.State{ID: id, State: state.Settled, Issue: n}, nil
}

// commentTip is what a stuck reply's line records it stood at: the
// newest comment it was owed to; "" for an item's own row.
func commentTip(s state.State) string {
	if s.Discussion == nil {
		return ""
	}
	return "comment:" + strconv.FormatInt(s.Comment, 10)
}

// retryReply resumes a discussion's session that left no reply on the
// issue: what the tool said, and to write the file again.
func retryReply(id string, now state.State, runErr, toolErr error) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The factory read issue #%d after your turn, and your reply about %s is not on it.\n", now.Issue, id)
	if runErr != nil {
		fmt.Fprintf(&b, "The session ended with: %s.\n", runErr)
	}
	if toolErr != nil {
		fmt.Fprintf(&b, "After your turn the factory ran `factory discuss %s`, and it failed: %s.\n", id, toolErr)
	} else {
		b.WriteString("`factory discuss " + id + "` found no reply to post in the file the brief names.\n")
	}
	b.WriteString("Write the reply file again as the brief says, with the issue and comment numbers it gives, commit nothing, and end your turn. If you cannot, say exactly what blocks you.")
	return b.String()
}
