package dashboard

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"gopkg.in/yaml.v3"
)

// View is what /api/state gives and the page renders: read again on every
// request, kept nowhere (T-033, D-064).
type View struct {
	Base     string         `json:"base"`
	Running  []runner.Entry `json:"running"`
	Items    []Item         `json:"items"`
	Timeline []Event        `json:"timeline"`
	Verdicts []Verdict      `json:"verdicts"`
	Burn     Burn           `json:"burn"`
	Queue    []Queued       `json:"queue"`
	Paused   *Paused        `json:"paused"`
	// RunLog says this clone's run log was read and holds a line. Without
	// one every cost_usd is 0 and none of them is known (T-151).
	RunLog bool `json:"run_log"`
	// Merge is who merges a green pull request: self, the factory, or
	// owner. A row's next step does not say: filing and judged read merge
	// under both (T-151).
	Merge string   `json:"merge"`
	Notes []string `json:"notes,omitempty"`
	// Since is the request's ?since=: the decisions' verdicts listed are
	// those judged after it (T-092, D-169).
	Since string `json:"since,omitempty"`
	// calls are the owner judge's decisions as the engine listed them,
	// before any ?since= cut.
	calls []state.OwnerCall
}

// Item is a row of factory status --all --json and its cost so far.
type Item struct {
	runner.StatusRow
	CostUSD float64 `json:"cost_usd"`
}

// Event is one line of the timeline: a session, a refusal, a wait, a
// session that ended with no line, or a merged pull request.
type Event struct {
	Time    time.Time  `json:"time"`
	Kind    string     `json:"kind"` // session, refused, wait, orphan, merge
	Item    string     `json:"item,omitempty"`
	Step    string     `json:"step,omitempty"`
	Model   string     `json:"model,omitempty"`
	CostUSD float64    `json:"cost_usd,omitempty"`
	Seconds float64    `json:"seconds,omitempty"`
	Outcome string     `json:"outcome,omitempty"`
	Status  int        `json:"status,omitempty"`
	Reset   *time.Time `json:"reset,omitempty"`
	Reason  string     `json:"reason,omitempty"`
	Until   *time.Time `json:"until,omitempty"`
	PR      int        `json:"pr,omitempty"`
	Branch  string     `json:"branch,omitempty"`
}

// Verdict is one owner judge verdict file.
type Verdict struct {
	ID      string   `json:"id"` // the decision or item it judged
	Verdict string   `json:"verdict"`
	Reasons string   `json:"reasons"`
	Read    []string `json:"read"`
	Path    string   `json:"path"`
	Ref     string   `json:"ref"`
	// Title and Date are a decision's (T-092): its heading's title and
	// the day its verdict was last written; an item's verdict has neither.
	Title string `json:"title,omitempty"`
	Date  string `json:"date,omitempty"`
}

// Refresh is the page's refresh attribute: every 30 seconds, to the same
// ?since= (D-171). Only a date is carried, so nothing needs escaping;
// any other value refreshes to the plain page.
func (v *View) Refresh() template.HTMLAttr {
	if v.Since == "" || state.ParseSince(v.Since) != nil {
		return `content="30"`
	}
	return template.HTMLAttr(`content="30;url=/?since=` + v.Since + `"`)
}

// IsDecision says the verdict is a decision's, for the page's two tables.
func (v Verdict) IsDecision() bool { return strings.HasPrefix(v.ID, "D-") }

// Burn is the factory's spend and, when a limit asks for it, the account's.
type Burn struct {
	Hour      float64 `json:"hour_usd"`
	Day       float64 `json:"day_usd"`
	HourlyUSD float64 `json:"hourly_usd,omitempty"`
	DailyUSD  float64 `json:"daily_usd,omitempty"`
	Block     *Window `json:"block,omitempty"`
	Week      *Window `json:"week,omitempty"`
	Note      string  `json:"note,omitempty"`
}

// Window is one account window: the usage command's cost (the total
// shown), the run log's share since its start, and the rest.
type Window struct {
	Start       time.Time `json:"start"`
	Cost        float64   `json:"cost_usd"`
	Limit       float64   `json:"limit_usd,omitempty"`
	Factory     float64   `json:"factory_usd"`
	Interactive float64   `json:"interactive_usd"`
}

// Queued is a row routed to a person (D-054 §2, D-055 §7).
type Queued struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Reasons string `json:"reasons"`
	// Kind is person (a needs-person row) or try (a [tried] criterion of
	// a done item, T-037); AC and Criterion are a try's.
	Kind      string `json:"kind"`
	AC        string `json:"ac,omitempty"`
	Criterion string `json:"criterion,omitempty"`
	// Issue and URL are a discussion's issue, whose last reply asks the
	// person something: they answer there (T-149).
	Issue int    `json:"issue,omitempty"`
	URL   string `json:"url,omitempty"`
	// WaitingSince is when the row began to wait, as the engine read it
	// from git (T-089); Age is it in whole days at the view's clock, for
	// the page.
	WaitingSince *time.Time `json:"waiting_since,omitempty"`
	Age          string     `json:"-"`
	// Ask is a person entry's Doing, Options, Recommendation and Blocked,
	// copied from the engine's row so status and the dashboard cannot
	// disagree (T-091, D-166); empty for a verdict without them.
	state.Ask
}

// Paused is the run's paused state on the base (stage 3).
type Paused struct {
	Since string `json:"since"`
}

var mergeSubject = regexp.MustCompile(`^Merge pull request #(\d+) from (\S+)`)

// view reads everything again: the engine, the run log, git, the usage.
// The server's own part is the fetch, the burn and the ?since= cut; the
// rest is readView, which factory board reads too (T-132, D-191).
func (s *Server) view(ctx context.Context, since string) (*View, error) {
	var notes []string
	if s.Fetch != nil {
		if err := s.Fetch(); err != nil {
			notes = append(notes, "fetch failed, reading the last fetched base: "+err.Error())
		}
	}
	e, err := s.Engine()
	if err != nil {
		return nil, err
	}
	entries, err := s.Runner.ReadLogFile()
	runLog := err == nil && len(entries) > 0
	if err != nil {
		notes = append(notes, "run log not read: "+err.Error())
	}
	now := s.now()
	v, err := readView(e, entries, now)
	if err != nil {
		return nil, err
	}
	if _, err := e.Discussions(); err != nil {
		notes = append(notes, "discussions not read: "+err.Error())
	}
	v.Since, v.Notes, v.RunLog, v.Merge = since, notes, runLog, "owner"
	if e.MergesSelf() {
		v.Merge = "self"
	}
	v.Burn = s.burn(ctx, e, entries, now)
	// The queue read every verdict; only now is the list cut, so a
	// person decision judged before since keeps its reasons there (D-171).
	if since != "" {
		keep := map[string]bool{}
		for _, c := range state.OwnerCallsSince(v.calls, since) {
			keep[c.ID] = true
		}
		cut := []Verdict{}
		for _, vd := range v.Verdicts {
			if !vd.IsDecision() || keep[vd.ID] {
				cut = append(cut, vd)
			}
		}
		v.Verdicts = cut
	}
	return v, nil
}

// readView is the reading the dashboard and the board share, with no
// server in it: every row with its estimate and cost, what runs, the
// timeline, the owner verdicts, the person's queue and the pause. It runs
// no usage command and asks the forge only through the engine it is given.
func readView(e *state.Engine, entries []runner.Entry, now time.Time) (*View, error) {
	v := &View{Base: e.Adapter.Base}
	list, err := e.All(true)
	if err != nil {
		return nil, err
	}
	est, err := runner.StatusEstimates(entries, e, list, now)
	if err != nil {
		return nil, err
	}
	cost := map[string]float64{}
	for _, r := range runner.Report(entries) {
		cost[r.Item] = r.CostUSD
	}
	v.Items = []Item{}
	for _, st := range list {
		if st.State == state.Try {
			continue // the queue's, beside the done item (T-037)
		}
		if state.IsDiscussion(st) {
			continue // beside its item, or the queue's (T-149)
		}
		v.Items = append(v.Items, Item{runner.StatusRow{State: st, Estimate: est[st.ID]}, cost[st.ID]})
	}
	running, orphans := runner.Running(entries)
	v.Running = append([]runner.Entry{}, running...)
	v.Timeline = timeline(entries, orphans, merges(e))
	v.calls = e.OwnerCalls()
	v.Verdicts = verdicts(e, list, v.calls)
	v.Queue = []Queued{}
	for _, st := range list {
		if st.State == state.Try {
			v.Queue = append(v.Queue, Queued{ID: st.ID, Title: st.Title, Reasons: strings.Join(st.Notes, "\n"), Kind: "try", AC: st.Tried[0], Criterion: st.Criterion, WaitingSince: st.WaitingSince})
			continue
		}
		if st.State == state.Asked {
			v.Queue = append(v.Queue, Queued{ID: st.ID, Title: st.Title, Kind: "discussion", Issue: st.Issue, URL: st.Discussion.Issue.URL, WaitingSince: st.WaitingSince})
			continue
		}
		if st.State != state.NeedsPerson {
			continue
		}
		q := Queued{ID: st.ID, Title: st.Title, Reasons: strings.Join(st.Notes, "\n"), Kind: "person", WaitingSince: st.WaitingSince, Ask: st.Ask}
		for _, vd := range v.Verdicts {
			if vd.ID == st.ID && vd.Verdict == "person" {
				q.Reasons = vd.Reasons
			}
		}
		v.Queue = append(v.Queue, q)
	}
	// Oldest first, one list: the order is the queue's own, whatever
	// All's becomes (T-089).
	state.SortWaiting(v.Queue, func(q Queued) *time.Time { return q.WaitingSince })
	for i := range v.Queue {
		if w := v.Queue[i].WaitingSince; w != nil {
			v.Queue[i].Age = state.Age(*w, now)
		}
	}
	v.Paused = paused(e)
	return v, nil
}

func timeline(entries, orphans []runner.Entry, merged []Event) []Event {
	out := []Event{}
	for _, e := range entries {
		switch {
		case runner.IsStart(e):
		case runner.IsWait(e):
			u := e.Wait.Until
			out = append(out, Event{Time: e.Time, Kind: "wait", Reason: e.Wait.Reason, Until: &u, Seconds: e.Seconds, Outcome: e.Wait.Detail})
		case runner.IsRefused(e):
			out = append(out, Event{Time: e.Time, Kind: "refused", Item: e.Item, Step: e.Step, Model: e.Model, Status: e.APIStatus, Reset: e.Reset, Outcome: e.Outcome})
		default:
			out = append(out, Event{Time: e.Time, Kind: "session", Item: e.Item, Step: e.Step, Model: e.Model, CostUSD: e.CostUSD, Seconds: e.Seconds, Outcome: e.Outcome})
		}
	}
	for _, e := range orphans {
		out = append(out, Event{Time: e.Time, Kind: "orphan", Item: e.Item, Step: e.Step, Model: e.Model, Outcome: "ended with no line"})
	}
	out = append(out, merged...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out
}

// merges are the base's first-parent merge commits with GitHub's subject.
func merges(e *state.Engine) []Event {
	b, err := git(e.Root, "log", "--merges", "--first-parent", "--format=%H%x00%cI%x00%s", e.Adapter.Base, "--")
	if err != nil {
		return nil
	}
	var out []Event
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.SplitN(l, "\x00", 3)
		if len(f) != 3 {
			continue
		}
		m := mergeSubject.FindStringSubmatch(f[2])
		t, err := time.Parse(time.RFC3339, f[1])
		if m == nil || err != nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		out = append(out, Event{Time: t, Kind: "merge", PR: n, Branch: m[2]})
	}
	return out
}

// verdicts are the decisions' owner calls, as state.Engine.OwnerCalls
// lists them (newest first, titled and dated, T-092), then the items'
// owner verdict files on the base and on each row's branch, a file on both
// listed once, from the branch, in the order they are found.
func verdicts(e *state.Engine, list []state.State, calls []state.OwnerCall) []Verdict {
	out := []Verdict{}
	for _, c := range calls {
		v := verdictBody(c.Body)
		v.ID, v.Verdict, v.Path, v.Ref, v.Title, v.Date = c.ID, c.Verdict, c.Path, c.Ref, c.Title, c.Date
		out = append(out, v)
	}
	type src struct{ ref, path, id string }
	var srcs []src
	add := func(ref, dir string) {
		b, err := git(e.Root, "ls-tree", "-r", "--name-only", ref, "--", dir)
		if err != nil {
			return
		}
		for _, p := range strings.Fields(string(b)) {
			if strings.HasPrefix(p, e.Adapter.ItemsDir+"/") && strings.HasSuffix(p, "/judgments/owner.md") {
				srcs = append(srcs, src{ref, p, path.Base(path.Dir(path.Dir(p)))})
			}
		}
	}
	for _, st := range list {
		if e.IsDecision(st.ID) {
			continue
		}
		if ref, _ := e.Ref(st.ID); ref != "" && ref != e.Adapter.Base {
			add(ref, e.Adapter.ItemsDir+"/"+st.ID+"/judgments/owner.md")
		}
	}
	add(e.Adapter.Base, e.Adapter.ItemsDir)
	seen := map[string]bool{}
	for _, s := range srcs {
		if seen[s.path] {
			continue
		}
		b, ok := e.Show(s.ref, s.path)
		if !ok {
			continue
		}
		v, ok := parseVerdict(b)
		if !ok {
			continue
		}
		seen[s.path] = true
		v.ID, v.Path, v.Ref = s.id, s.path, s.ref
		out = append(out, v)
	}
	return out
}

// parseVerdict reads a judge: owner file's verdict, Reasons and Read.
func parseVerdict(b []byte) (Verdict, bool) {
	parts := strings.SplitN(string(b), "---", 3)
	if len(parts) != 3 || strings.TrimSpace(parts[0]) != "" {
		return Verdict{}, false
	}
	var fm struct{ Judge, Verdict string }
	if yaml.Unmarshal([]byte(parts[1]), &fm) != nil || fm.Judge != "owner" {
		return Verdict{}, false
	}
	v := verdictBody(parts[2])
	v.Verdict = fm.Verdict
	return v, true
}

// verdictBody reads a verdict body's Reasons and Read sections.
func verdictBody(body string) Verdict {
	v := Verdict{Read: []string{}}
	v.Reasons = strings.TrimSpace(section(body, "Reasons"))
	for _, l := range strings.Split(section(body, "Read"), "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(l), "- "); ok {
			v.Read = append(v.Read, p)
		}
	}
	return v
}

func section(body, name string) string {
	_, rest, ok := strings.Cut("\n"+body, "\n## "+name+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

func (s *Server) burn(ctx context.Context, e *state.Engine, entries []runner.Entry, now time.Time) Burn {
	b := runner.BudgetFor(e.Adapter, s.Runner.Environ)
	out := Burn{Hour: runner.Spent(entries, now, time.Hour), Day: runner.Spent(entries, now, 24*time.Hour), HourlyUSD: b.HourlyUSD, DailyUSD: b.DailyUSD}
	if b.BlockUSD <= 0 && b.WeeklyUSD <= 0 {
		out.Note = "account usage not read: block_usd and weekly_usd are unset (D-061)"
		return out
	}
	blocks, err := runner.ReadUsage(ctx, s.Runner.Environ, b.UsageCommand)
	if err != nil {
		out.Note = "account usage not read: " + firstLine(err.Error())
		return out
	}
	window := func(start time.Time, cost, limit float64) *Window {
		f := runner.Spent(entries, now, now.Sub(start)+time.Nanosecond)
		return &Window{Start: start, Cost: cost, Limit: limit, Factory: f, Interactive: max(cost-f, 0)}
	}
	for _, bl := range blocks {
		if bl.Active && !bl.Gap && bl.End.After(now) {
			out.Block = window(bl.Start, bl.Cost, b.BlockUSD)
		}
	}
	week, total, oldest := 7*24*time.Hour, 0.0, time.Time{}
	for _, bl := range blocks {
		if bl.Gap || !bl.Start.After(now.Add(-week)) || bl.Start.After(now) {
			continue
		}
		total += bl.Cost
		if oldest.IsZero() || bl.Start.Before(oldest) {
			oldest = bl.Start
		}
	}
	if oldest.IsZero() {
		oldest = now.Add(-week)
	}
	out.Week = window(oldest, total, b.WeeklyUSD)
	return out
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
