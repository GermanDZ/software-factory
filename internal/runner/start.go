package runner

import (
	"errors"
	"sort"
	"syscall"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"
)

// Running are the start lines no ending line matches by item, step,
// attempt and time, newest first: the sessions in flight (T-033, D-064
// §2). One whose pid names no live process on this machine is not
// running; Orphans returns those. A start line with no pid counts as
// running.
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
		case e.PID != 0 && !alive(e.PID):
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
