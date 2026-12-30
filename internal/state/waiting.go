package state

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/items"
)

// A person's queue row (needs-person or try) carries the moment it began
// to wait, read from git (T-089, draft A): nothing routes on it.

// lastWrite is the committer date of the last commit at ref that wrote
// path; nil when git names none or fails.
func (e *Engine) lastWrite(ref, path string) *time.Time {
	out, err := git(e.Root, "log", "-1", "--no-show-signature", "--format=%cI", "--end-of-options", ref, "--", path)
	if err != nil {
		return nil
	}
	return parseWhen(string(out))
}

func parseWhen(s string) *time.Time {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	return &t
}

// doneSince is the committer date of the first-parent commit on the base
// that made id's item status: done: the oldest commit of the newest
// unbroken run of done versions. nil when the base's item is not done or
// git fails.
func (e *Engine) doneSince(id string) *time.Time {
	path := e.ItemPath(e.Adapter.Base, id)
	out, err := git(e.Root, "log", "--first-parent", "--no-show-signature", "--format=%H %cI", "--end-of-options", e.Adapter.Base, "--", path)
	if err != nil {
		return nil
	}
	var since *time.Time
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		c, when, ok := strings.Cut(line, " ")
		if !ok {
			break
		}
		b, ok := e.Show(c, path)
		if !ok {
			break
		}
		// Done as tryRows reads it: the parsed status, not a line match.
		if it, err := items.Parse(b); err != nil || it.Status != "done" {
			break
		}
		since = parseWhen(when)
	}
	return since
}

// Age is how long a row has waited at now: whole days, rounded down, as
// "<N>d", and "<1d" under a day or for a moment after now.
func Age(since, now time.Time) string {
	d := now.Sub(since)
	if d < 24*time.Hour {
		return "<1d"
	}
	return strconv.Itoa(int(d/(24*time.Hour))) + "d"
}

// WaitsOnPerson is a row of the person's queue: a needs-person or a try
// row. factory run counts them against person_queue (T-090).
func WaitsOnPerson(s State) bool {
	return s.State == NeedsPerson || s.State == Try
}

// personRow is a row listed among the person's: WaitsOnPerson's, and a
// discussion whose question or proposal waits, which counts toward no
// person_queue (T-149).
func personRow(s State) bool { return WaitsOnPerson(s) || s.State == Asked }

// personLast moves the person's rows (personRow) to the end of list,
// oldest first, rows with no moment after the dated ones; every other row
// and every tie keeps its order.
func personLast(list []State) []State {
	if !slices.ContainsFunc(list, personRow) {
		return list // nil stays nil: status --json prints null, as before
	}
	out := make([]State, 0, len(list))
	var person []State
	for _, s := range list {
		if personRow(s) {
			person = append(person, s)
		} else {
			out = append(out, s)
		}
	}
	SortWaiting(person, func(s State) *time.Time { return s.WaitingSince })
	return append(out, person...)
}

// SortWaiting sorts rows oldest first by the moment since gives, rows
// with none last, ties in their order.
func SortWaiting[T any](rows []T, since func(T) *time.Time) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := since(rows[i]), since(rows[j])
		switch {
		case a == nil:
			return false
		case b == nil:
			return true
		}
		return a.Before(*b)
	})
}
