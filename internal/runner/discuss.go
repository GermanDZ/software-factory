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
// the step named, a discussion's reply.
type target struct{ id, step string }

// key names a target in the run's skips: a stuck reply is not its item's
// own step, nor the other way round.
func (t target) key() string {
	if t.step == "" {
		return t.id
	}
	return t.id + " " + t.step
}

func replyKey(id string) string { return target{id, brief.Discuss}.key() }

// pickReply is the first reply owed on a discussion, lowest issue first,
// that skip does not hold; none when the discussions were not read.
func pickReply(e *state.Engine, skip map[string]bool) target {
	list, _ := e.Discussions()
	for _, d := range list {
		if d.State == state.ReplyOwed && !skip[replyKey(d.ID)] {
			return target{d.ID, brief.Discuss}
		}
	}
	return target{}
}

// stillOwed says whether t's step is still a session's after a wait: a
// reply still unwritten, or an item whose next is a skill and whose
// discussion, if it has one, holds nothing.
func stillOwed(e *state.Engine, t target) bool {
	if t.step != "" {
		row, err := e.Reply(t.id)
		return err == nil && row != nil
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
		if l, ok := stuck[en.Item]; en.Step == brief.Discuss && (!ok || !en.Time.Before(l.Time)) {
			stuck[en.Item] = en
		}
	}
	out := left
	for _, id := range slices.Sorted(maps.Keys(stuck)) {
		en, key := stuck[id], replyKey(id)
		if en.Outcome != "stuck" || en.Tip == "" || left[key] {
			continue
		}
		row, err := e.Reply(id)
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
	ref, _ := e.Ref(id)
	return tools.DiscussWorktree(r.Root, e.Adapter, id, ref)
}

// hasReply says whether id's discussion worktree still holds a reply.
func (r *Runner) hasReply(e *state.Engine, id string) bool {
	root, err := tools.MainWorktree(r.Root)
	return err == nil && tools.HasReply(root, e.Adapter, id)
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
