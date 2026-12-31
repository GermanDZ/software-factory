package runner

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"syscall"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"
)

// Running are the start lines no ending line matches by item, step,
// attempt and time, newest first: the sessions in flight (T-033, D-064
// §2). One whose pid names no live process on this machine, or one that
// started after the line (aliveSince), is not running; orphans are those.
// A start line with no pid counts as running.
func Running(entries []Entry) (running, orphans []Entry) {
	type key struct {
		item, step string
		attempt    int
	}
	ended := map[key][]time.Time{}
	for _, e := range entries {
		if !IsStart(e) && !IsWait(e) {
			k := key{e.Item, e.Step, e.Attempt}
			ended[k] = append(ended[k], e.Time)
		}
	}
	for _, e := range entries {
		if !IsStart(e) {
			continue
		}
		done := false
		for _, t := range ended[key{e.Item, e.Step, e.Attempt}] {
			if t.Equal(e.Time) {
				done = true
				break
			}
		}
		switch {
		case done:
		case e.PID != 0 && !aliveSince(e.PID, e.Time):
			orphans = append(orphans, e)
		default:
			running = append(running, e)
		}
	}
	newest := func(es []Entry) {
		sort.SliceStable(es, func(i, j int) bool { return es[i].Time.After(es[j].Time) })
	}
	newest(running)
	newest(orphans)
	return running, orphans
}

// alive says whether pid is a process on this machine; a process another
// user owns (EPERM) is alive.
func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// startSlack is how much later than what it wrote a process may seem to
// have started and still be the run that wrote it: start times are coarse
// and the wall clock can be adjusted while a run is alive. A larger step
// makes a live run read as gone: known limit, D-266.
const startSlack = time.Minute

// aliveSince says whether pid is still the run that wrote something at the
// time written, a start line or its cache directory: a live process that
// started no later. One that started after it took the pid of a run that is
// gone (BUG-055). A start time the system does not give counts as the
// run's, since calling a live run dead starts a second session on its item.
func aliveSince(pid int, written time.Time) bool {
	if !alive(pid) {
		return false
	}
	start, ok := processStart(pid)
	return !ok || !start.After(written.Add(startSlack))
}

// StatusRow is a state with its estimate, as factory status --json and
// the dashboard's /api/state give it (T-032, T-033).
type StatusRow struct {
	state.State
	Estimate *ItemEstimate `json:"estimate,omitempty"`
}

// StatusEstimates are status's estimated cost and due date per open item,
// from entries, the queue's order and the adapter's budgets (T-032,
// D-062); an empty map with no run log, so every one reads "-". open is
// every open item, or nil to read them.
func StatusEstimates(entries []Entry, e *state.Engine, open []state.State, now time.Time) (map[string]*ItemEstimate, error) {
	if len(entries) == 0 {
		return map[string]*ItemEstimate{}, nil
	}
	if open == nil {
		var err error
		if open, err = e.All(false); err != nil {
			return nil, err
		}
	}
	return Estimates(entries, open, KindsOf(e), e.Adapter, now), nil
}

// HeldError is an item a live factory process of this clone holds: the
// run log's last line for it is a start line whose pid is running
// (BUG-039). No session starts on it.
type HeldError struct {
	Item string
	PID  int
}

func (e *HeldError) Error() string {
	return fmt.Sprintf("%s is held by pid %d, a live factory run in this clone; no session started", e.Item, e.PID)
}

// Held are the items a live factory process of this clone holds, each with
// its pid: a start line no ending line matches (Running) whose pid names a
// running process other than this one (BUG-039, D-194). With the item's
// last line such a start line, the item is held. A start line with no pid
// holds nothing, nor does one whose pid another process has taken since
// (aliveSince, BUG-055, D-266).
func Held(entries []Entry) map[string]int {
	running, _ := Running(entries)
	held := map[string]int{}
	self := os.Getpid()
	for _, e := range running { // newest first: the newest holder is named
		if _, ok := held[e.Item]; !ok && e.PID > 0 && e.PID != self {
			held[e.Item] = e.PID
		}
	}
	return held
}

// heldError is the hold on id read from this clone's run log, nil when
// none holds it.
func (r *Runner) heldError(id string) error {
	held, err := r.held()
	if err != nil {
		return err
	}
	if pid, ok := held[id]; ok {
		return &HeldError{Item: id, PID: pid}
	}
	return nil
}

// Busy is the hold on id a tool asks about before it commits to the
// item's branch (tools.Env.Busy, T-150).
func (r *Runner) Busy(id string) error { return r.heldError(id) }

// held reads this clone's run log for Held.
func (r *Runner) held() (map[string]int, error) {
	entries, err := r.readLog()
	if err != nil {
		return nil, err
	}
	return Held(entries), nil
}
