package runner

// Pacing (T-032, D-054 §5): factory run waits, instead of stopping, for
// room in the adapter's hourly and daily budgets over the run log, for the
// account's usage limits as a usage command reports them, and for a 429's
// reset. Every wait is a run log line; nothing is kept in memory that a
// restart needs, since the windows are read from the log again.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/environ"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // a 429's zone reads on a machine with no zoneinfo

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Wait is a run log line's account of one wait factory run took.
type Wait struct {
	// Reason is budget (the run log's hourly or daily window), refused (a
	// 429's reset or back-off) or usage (the account's block or week).
	Reason string `json:"reason"`
	// Detail names the limit: "hourly budget $5.00", "429 reset", "block
	// $21.00 of $20.00".
	Detail      string    `json:"detail,omitempty"`
	Started     time.Time `json:"started"`
	Until       time.Time `json:"until"`
	Ended       time.Time `json:"ended"`
	Interrupted bool      `json:"interrupted,omitempty"`
}

// The wait reasons.
const (
	WaitBudget  = "budget"
	WaitRefused = "refused"
	WaitUsage   = "usage"
	WaitPaused  = "paused"
	WaitMerge   = "merge" // a check, or the forge, on an agreed change's pull request (T-150)
)

// PausedPath is the file on the base that pauses factory run: the
// dashboard's pause commits it, its resume removes it (T-033, D-065 §5).
const PausedPath = ".claude/factory-paused"

// unpaused fetches origin and builds the engine; while the base holds
// PausedPath it starts nothing, says so once, and fetches and reads it
// again each minute. Once it is gone it records one wait line, reason
// paused, for the whole pause, and returns the engine it read. A signal
// records the line interrupted and ends the run (D-065 §5).
func (r *Runner) unpaused(ctx context.Context, noted *bool) (*state.Engine, error) {
	var started time.Time
	for {
		if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil && !*noted {
			r.logf("fetch failed (%s); reading the last fetched base", firstLine(err.Error()))
			*noted = true
		}
		e, err := r.Engine()
		if err != nil {
			return nil, err
		}
		since, paused := e.Show(e.Adapter.Base, PausedPath)
		if !paused {
			if !started.IsZero() {
				ended := r.now()
				r.record(Entry{Time: started, Item: "-", Step: "wait", Attempt: 1, Outcome: "waited", Seconds: ended.Sub(started).Seconds(),
					Wait: &Wait{Reason: WaitPaused, Detail: "paused on " + adapter.Short(e.Adapter.Base), Started: started, Until: ended, Ended: ended}})
			}
			return e, nil
		}
		if started.IsZero() {
			started = r.now()
			r.logf("run paused on %s (%s); waiting for resume", adapter.Short(e.Adapter.Base), strings.TrimSpace(string(since)))
		}
		sleep := r.Sleep
		if sleep == nil {
			sleep = wallSleep
		}
		if err := sleep(ctx, time.Minute); err != nil {
			ended := r.now()
			r.record(Entry{Time: started, Item: "-", Step: "wait", Attempt: 1, Outcome: "waited", Seconds: ended.Sub(started).Seconds(),
				Wait: &Wait{Reason: WaitPaused, Detail: "paused on " + adapter.Short(e.Adapter.Base), Started: started, Until: ended, Ended: ended, Interrupted: true}})
			return nil, fmt.Errorf("interrupted while paused: %w", err)
		}
	}
}

// IsWait says whether a run log entry is a wait line, not a session's.
func IsWait(e Entry) bool { return e.Wait != nil }

// OutcomeStarted is a start line's outcome: written before the session
// runs, matched by its ending line's item, step, attempt and time (T-033).
const OutcomeStarted = "started"

// IsStart says whether a run log entry is a start line, not an attempt's end.
func IsStart(e Entry) bool { return e.Outcome == OutcomeStarted }

// Spent is the run log's cost over (now-span, now], the sum windowOpen
// compares with a budget.
func Spent(entries []Entry, now time.Time, span time.Duration) float64 {
	spent := 0.0
	for _, e := range entries {
		if e.Time.After(now.Add(-span)) && !e.Time.After(now) {
			spent += e.CostUSD
		}
	}
	return spent
}

// BudgetFor is the adapter's budget with env over it, as factory run paces
// by it; a nil env is the process's. The dashboard passes its runner's.
func BudgetFor(a *adapter.Adapter, env []string) adapter.Budget { return budgetFor(a, env) }

// ReadUsage runs the usage command with env and reads its blocks (D-058,
// D-061); a nil env is the process's.
func ReadUsage(ctx context.Context, env []string, command string) ([]Block, error) {
	return readUsage(ctx, env, command)
}

// wait prints until when and why, sleeps until then and records the wait
// line. Interrupted, it records the line too and returns the context's
// error; no session starts after it.
func (r *Runner) wait(ctx context.Context, reason, detail string, until time.Time) error {
	started := r.now()
	r.logf("waiting until %s (%s)", until.Format("2006-01-02 15:04 MST"), detail)
	sleep := r.Sleep
	if sleep == nil {
		sleep = wallSleep
	}
	err := sleep(ctx, until.Sub(started))
	ended := r.now()
	r.record(Entry{Time: started, Item: "-", Step: "wait", Attempt: 1, Outcome: "waited",
		Seconds: ended.Sub(started).Seconds(),
		Wait:    &Wait{Reason: reason, Detail: detail, Started: started, Until: until, Ended: ended, Interrupted: err != nil}})
	if err != nil {
		return fmt.Errorf("interrupted while waiting: %w", err)
	}
	return nil
}

// wallSleep waits d by the wall clock, in steps of at most a minute, since
// a Mac's monotonic clock stops while it sleeps and a 5-hour time.Sleep
// would outlast the reset by the time asleep. It returns the context's
// error when ctx ends first.
func wallSleep(ctx context.Context, d time.Duration) error {
	deadline := time.Now().Round(0).Add(d)
	for {
		left := deadline.Sub(time.Now().Round(0))
		if left <= 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(left, time.Minute)):
		}
	}
}

// budgetFor is the adapter's budget with the environment's account limits
// and usage command over it: they are the account's, not the repository's.
func budgetFor(a *adapter.Adapter, env []string) adapter.Budget {
	b := a.Budget
	if v, err := strconv.ParseFloat(environ.Get(env, "FACTORY_BLOCK_USD"), 64); err == nil {
		b.BlockUSD = v
	}
	if v, err := strconv.ParseFloat(environ.Get(env, "FACTORY_WEEKLY_USD"), 64); err == nil {
		b.WeeklyUSD = v
	}
	if c := environ.Get(env, "FACTORY_USAGE_COMMAND"); c != "" {
		b.UsageCommand = c
	}
	if b.UsageCommand == "" {
		b.UsageCommand = "ccusage blocks --json"
	}
	return b
}

// budgetOpen is when the adapter's hourly and daily budgets have room for
// t's step, at its median cost, and which of them holds it until then;
// the zero time with neither set.
func (r *Runner) budgetOpen(e *state.Engine, t target, b adapter.Budget) (at time.Time, why string, err error) {
	if b.HourlyUSD <= 0 && b.DailyUSD <= 0 {
		return at, "", nil
	}
	entries, err := r.readLog()
	if err != nil {
		return at, "", err
	}
	need, step := 0.0, t.step
	if s, err := e.Of(t.id); err == nil && step == "" {
		step = strings.TrimPrefix(s.Next, "sf-")
	}
	if step != "" {
		need, _, _, _ = NewMedians(entries, kindsOf(e)).Of(kindOf(e, t.id), step)
	}
	at, why = windowOpen(entries, r.now(), need, b)
	return at, why, nil
}

// windowOpen is the first time, from now, at which the rolling hour and
// the rolling 24 hours of the entries' cost each have room for need: need
// capped at the limit, or any spend at all (spent below the limit) when
// need is 0. It is now when both have room; why names the window that
// bound the later time (D-057).
func windowOpen(entries []Entry, now time.Time, need float64, b adapter.Budget) (at time.Time, why string) {
	at = now
	for _, w := range []struct {
		name  string
		span  time.Duration
		limit float64
	}{{"hourly", time.Hour, b.HourlyUSD}, {"daily", 24 * time.Hour, b.DailyUSD}} {
		if w.limit <= 0 {
			continue
		}
		var in []Entry
		spent := 0.0
		for _, e := range entries {
			if e.Time.After(now.Add(-w.span)) && !e.Time.After(now) && e.CostUSD > 0 {
				in = append(in, e)
				spent += e.CostUSD
			}
		}
		n := min(need, w.limit)
		room := func() bool {
			if n > 0 {
				return spent+n <= w.limit+1e-9
			}
			return spent < w.limit-1e-9
		}
		if room() {
			continue
		}
		sort.SliceStable(in, func(i, j int) bool { return in[i].Time.Before(in[j].Time) })
		open := now
		for _, e := range in {
			spent -= e.CostUSD
			open = e.Time.Add(w.span)
			if room() {
				break
			}
		}
		if open.After(at) {
			at, why = open, fmt.Sprintf("%s budget $%.2f", w.name, w.limit)
		}
	}
	return at, why
}

// stepRun is one item's run of one step: the entries from one attempt 1 to
// the next, their cost and seconds summed.
type stepRun struct {
	item, step string
	cost, secs float64
}

// stepRuns folds the entries into step runs, leaving out wait lines and
// sessions the API refused (IsRefused): they say nothing of what a step
// costs (D-062).
func stepRuns(entries []Entry) []stepRun {
	by := map[[2]string][]Entry{}
	for _, e := range entries {
		if IsWait(e) || IsStart(e) || IsRefused(e) || e.Item == "-" {
			continue
		}
		k := [2]string{e.Item, e.Step}
		by[k] = append(by[k], e)
	}
	var runs []stepRun
	for k, es := range by {
		sort.SliceStable(es, func(i, j int) bool {
			if !es[i].Time.Equal(es[j].Time) {
				return es[i].Time.Before(es[j].Time)
			}
			return es[i].Attempt < es[j].Attempt
		})
		var cur *stepRun
		for _, e := range es {
			if e.Attempt == 1 || cur == nil {
				runs = append(runs, stepRun{item: k[0], step: k[1]})
				cur = &runs[len(runs)-1]
			}
			cur.cost += e.CostUSD
			cur.secs += e.Seconds
		}
	}
	return runs
}

// Medians are the run log's median cost and seconds of each step, by kind
// of item and over every kind.
type Medians struct {
	byKind map[[2]string][2]float64 // kind, step → cost, seconds
	all    map[string][2]float64
}

// NewMedians folds the run log's entries; kinds names each item's kind by
// id, and an id it lacks counts only toward every kind.
func NewMedians(entries []Entry, kinds map[string]string) Medians {
	kc, ks := map[[2]string][]float64{}, map[[2]string][]float64{}
	ac, as := map[string][]float64{}, map[string][]float64{}
	for _, r := range stepRuns(entries) {
		ac[r.step], as[r.step] = append(ac[r.step], r.cost), append(as[r.step], r.secs)
		if k, ok := kindFor(kinds, r.item); ok {
			key := [2]string{k, r.step}
			kc[key], ks[key] = append(kc[key], r.cost), append(ks[key], r.secs)
		}
	}
	m := Medians{byKind: map[[2]string][2]float64{}, all: map[string][2]float64{}}
	for k := range kc {
		m.byKind[k] = [2]float64{median(kc[k]), median(ks[k])}
	}
	for k := range ac {
		m.all[k] = [2]float64{median(ac[k]), median(as[k])}
	}
	return m
}

// Of is the median cost and seconds of step for kind; fromAll when the
// kind has no runs of it and every kind's were taken; ok false when no run
// of the step is in the log at all (it counts $0).
func (m Medians) Of(kind, step string) (cost, secs float64, fromAll, ok bool) {
	if v, found := m.byKind[[2]string{kind, step}]; found {
		return v[0], v[1], false, true
	}
	if v, found := m.all[step]; found {
		return v[0], v[1], true, true
	}
	return 0, 0, true, false
}

// kindFor is id's kind: the item's, or "decision" for a decision's id.
func kindFor(kinds map[string]string, id string) (string, bool) {
	if k, ok := kinds[id]; ok {
		return k, true
	}
	if isDecision(id) {
		return "decision", true
	}
	return "", false
}

// median of xs, the mean of the middle two for an even count; 0 for none.
func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if n := len(s); n%2 == 1 {
		return s[n/2]
	} else {
		return (s[n/2-1] + s[n/2]) / 2
	}
}

// resetRe reads a 429's reset from its result: "resets 6:40pm
// (Europe/Madrid)", "resets 8am (Europe/Madrid)".
var resetRe = regexp.MustCompile(`(?i)resets\s+(\d{1,2})(?::(\d{2}))?\s*([ap]m)\s*\(([A-Za-z_]+(?:/[A-Za-z0-9_+\-]+)*)\)`)

// parseReset is the first time strictly after at that the result's
// "resets <h>[:<mm>]<am|pm> (<zone>)" names, in that zone (D-056);
// ok false when the wording does not parse.
func parseReset(result string, at time.Time) (time.Time, bool) {
	m := resetRe.FindStringSubmatch(result)
	if m == nil {
		return time.Time{}, false
	}
	h, _ := strconv.Atoi(m[1])
	mm := 0
	if m[2] != "" {
		mm, _ = strconv.Atoi(m[2])
	}
	if h < 1 || h > 12 || mm > 59 {
		return time.Time{}, false
	}
	if h == 12 {
		h = 0
	}
	if strings.ToLower(m[3]) == "pm" {
		h += 12
	}
	loc, err := time.LoadLocation(m[4])
	if err != nil {
		return time.Time{}, false
	}
	local := at.In(loc)
	t := time.Date(local.Year(), local.Month(), local.Day(), h, mm, 0, 0, loc)
	if !t.After(at) && at.Sub(t) < staleReset {
		// The limit reset as the session started: a day's wait would be
		// wrong, so the back-off takes it.
		return time.Time{}, false
	}
	for !t.After(at) {
		t = t.AddDate(0, 0, 1)
	}
	return t, true
}

// staleReset: a reset this little before the session's start is read as
// stale, not as tomorrow's.
const staleReset = 15 * time.Minute

// The back-off a 429 with no readable reset waits: 15 minutes, doubling on
// each consecutive one, up to the active block's end, or 5 hours without
// one (D-058 §7). A refusal with 500 or above keeps its own back-off from
// the same two, never capped at the block's end (BUG-043, D-198).
const (
	backoffFirst = 15 * time.Minute
	backoffMax   = 5 * time.Hour
	// serverRefusalsMax: the sessions refused in a row with 500 or above
	// that end factory run (BUG-043).
	serverRefusalsMax = 5
)

// inWords spells a small count, for a line a person reads.
func inWords(n int) string {
	if w := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}; n >= 0 && n < len(w) {
		return w[n]
	}
	return fmt.Sprint(n)
}

// Block is one 5-hour block of the account's usage, as the usage command
// reports it; nothing else of its output is kept (D-061).
type Block struct {
	Start  time.Time `json:"startTime"`
	End    time.Time `json:"endTime"`
	Active bool      `json:"isActive"`
	Gap    bool      `json:"isGap"`
	Cost   float64   `json:"costUSD"`
}

// readUsage runs the usage command and reads its blocks. Its output must
// be an object with a blocks array; other fields are ignored.
func readUsage(ctx context.Context, env []string, command string) ([]Block, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	if env != nil {
		// The given environment's PATH finds sh, as environ.Command does.
		p, err := environ.LookPath(environ.Get(env, "PATH"), "sh")
		cmd.Path, cmd.Err = p, err
		cmd.Env = env
	}
	cmd.WaitDelay = 5 * time.Second // a grandchild holding stdout does not outlast the timeout
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			err = fmt.Errorf("%w: %s", err, firstLine(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("%s: %w", command, err)
	}
	var doc struct {
		Blocks *[]Block `json:"blocks"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, fmt.Errorf("%s: its output does not parse: %v", command, err)
	}
	if doc.Blocks == nil {
		return nil, fmt.Errorf("%s: its output has no blocks", command)
	}
	return *doc.Blocks, nil
}

// usageOpen is when the account's usage leaves room for a session: now,
// unless the active block's cost is at or above blockUSD (until the
// block's end) or the blocks that started in the last 7 days cost at or
// above weeklyUSD (until the oldest of them is 7 days old); the later of
// the two. A gap block counts for neither. why names the limit.
func usageOpen(blocks []Block, now time.Time, blockUSD, weeklyUSD float64) (at time.Time, why string) {
	at = now
	if blockUSD > 0 {
		for _, b := range blocks {
			if b.Active && !b.Gap && b.End.After(now) && b.Cost >= blockUSD {
				if b.End.After(at) {
					at, why = b.End, fmt.Sprintf("block $%.2f of $%.2f", b.Cost, blockUSD)
				}
			}
		}
	}
	if weeklyUSD > 0 {
		week := 7 * 24 * time.Hour
		total := 0.0
		var oldest time.Time
		for _, b := range blocks {
			if b.Gap || !b.Start.After(now.Add(-week)) || b.Start.After(now) {
				continue
			}
			total += b.Cost
			if oldest.IsZero() || b.Start.Before(oldest) {
				oldest = b.Start
			}
		}
		if total >= weeklyUSD {
			if t := oldest.Add(week); t.After(at) {
				at, why = t, fmt.Sprintf("weekly $%.2f of $%.2f", total, weeklyUSD)
			}
		}
	}
	return at, why
}

// activeEnd is the active block's end, zero when none is active.
func activeEnd(blocks []Block, now time.Time) time.Time {
	for _, b := range blocks {
		if b.Active && !b.Gap && b.End.After(now) {
			return b.End
		}
	}
	return time.Time{}
}
