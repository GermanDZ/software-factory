package dashboard

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
)

// listRows is how many rows the board's lists of merged items and of
// decisions hold (D-191 §9).
const listRows = 10

// Marks are a square's marks, in the legend's order (D-191 §7).
var Marks = []string{"done", "flight", "ready", "blocked", "person", "unready", "parked"}

var markNames = map[string]string{
	"done": "done", "flight": "in flight", "ready": "ready", "blocked": "blocked",
	"person": "waiting on a person", "unready": "unready", "parked": "parked",
}

// Board is factory board's page (T-132, D-191): the dashboard's reading
// with what a page of the factory at a glance adds, read once, offline.
type Board struct {
	*View
	// Day is the day the board was read; Tip the base's commit.
	Day       string
	Tip       string
	Groups    []Group
	Counts    []Count
	SpendUSD  float64
	Days      []Day
	Lines     Chart
	Bars      Chart
	Open      []OpenRow
	Merged    []MergedRow
	Decisions []DecisionRow
	// NoDecision is factory decisions' sentence when none is judged.
	NoDecision string
	Notes      []string
}

// Group is one milestone: its id, the name and sentence the adapter's
// milestones: gives it (Named false when it gives none, T-133, D-203 §1),
// and its items under the four headings, an empty one left out (§3).
type Group struct {
	Milestone      string
	Name, Delivers string
	Named          bool
	// None is the group of items with no milestone: field, which the
	// adapter cannot name.
	None     bool
	Sections []Section
	// Counts are how many of its items each section holds, by key, and
	// Recent the titles of up to recentRows of its items ready most
	// recently, newest first (D-203 §4).
	Counts map[string]int
	Recent []string
}

// noMilestone is the group of the items with no milestone: field.
const noMilestone = "no milestone"

// recentRows is how many titles a milestone's summary names as ready
// lately (D-203 §4).
const recentRows = 3

// Section is one of a group's four headings and its items in id order.
type Section struct {
	Key, Heading string
	Items        []Entry
}

// Entry is one item as a group lists it: its title, the words of where
// it stands (phaseOf), and its id.
type Entry struct {
	ID, Title, Words string
}

// sections are the group's headings in the page's order (D-203 §2).
var sections = []struct{ Key, Heading string }{
	{"ready", "Ready"}, {"progress", "In progress"}, {"coming", "Coming next"}, {"held", "Blocked or on hold"},
}

// phaseOf is the one place a state becomes words (T-133, D-203 §2): the
// section a row is listed under and the words after its title. waitsOn
// is a blocked row's undone dependencies by title. A try row and a
// decision's are no item: "".
func phaseOf(st state.State, waitsOn []string) (section, words string) {
	switch st.State {
	case state.Try, state.Proposed, state.Judged, state.Decided, state.ReplyOwed, state.Asked, state.Settled:
		return "", ""
	case state.Done:
		return "ready", ""
	case state.Parked:
		return "held", "on hold"
	case state.Blocked:
		if len(waitsOn) == 0 {
			return "held", "waits on another item"
		}
		return "held", "waits on " + strings.Join(waitsOn, " and ")
	case state.NeedsOwner, state.NeedsPerson:
		return "held", "waiting on the owner's call"
	}
	if st.Next == "owner" || st.Next == "person" {
		return "held", "waiting on the owner's call"
	}
	switch st.State {
	case state.Ready:
		return "coming", ""
	case state.Unready:
		return "coming", "being specified"
	case state.Claimed, state.Questioned, state.Planned, state.Filing:
		return "progress", "being planned"
	case state.Building, state.Refuted:
		return "progress", "being built"
	case state.Built, state.Verified:
		return "progress", "being checked"
	}
	// shipped, commented, conflicted: never read offline (D-191 §3).
	return "progress", "waiting to be merged"
}

// Count is how many squares carry a mark.
type Count struct {
	Mark, Name string
	N          int
}

// Day is one day of the charts: the running totals of items filed and
// done by its end, and the sessions' spend that day.
type Day struct {
	Date        string
	Filed, Done int
	SpendUSD    float64
}

// Chart holds the numbers the template draws, computed here so the
// template only places them (coordinates in attributes, D-191 §2).
type Chart struct {
	Width, Height int
	Filed, Done   string // polyline points
	Points        []Point
	Max           string
}

// Point is one day's mark on a chart.
type Point struct {
	Day            Day
	X, Y, Y2, W, H string
	USD            string
}

// OpenRow is one row of the open queue with its estimate.
type OpenRow struct {
	ID, Title string
	State     state.Name
	Next      string
	CostUSD   string
	Due       string
}

// MergedRow is one of the latest merged items.
type MergedRow struct {
	ID, Title, Date string
	PR              int
}

// DecisionRow is one decision as factory decisions lists it.
type DecisionRow struct {
	ID, Date, Verdict, Title string
}

// markOf is a row's mark on the board (D-191 §7); "" for a decision's
// row and a try row, which are not squares.
func markOf(st state.State) string {
	switch st.State {
	case state.Done:
		return "done"
	case state.Parked:
		return "parked"
	case state.Blocked:
		return "blocked"
	case state.Ready:
		return "ready"
	case state.Unready:
		return "unready"
	case state.Try, state.Proposed, state.Judged, state.Decided, state.ReplyOwed, state.Asked, state.Settled:
		return ""
	case state.NeedsPerson:
		return "person"
	}
	if st.Next == "owner" || st.Next == "person" {
		return "person"
	}
	return "flight"
}

// ReadBoard reads the board: readView's reading, the items' filed and
// done days from the base's log, the run log's spend by day in loc, the
// queue, the latest merged items and the latest decisions.
func ReadBoard(e *state.Engine, entries []runner.Entry, now time.Time, loc *time.Location) (*Board, error) {
	v, err := readView(e, entries, now)
	if err != nil {
		return nil, err
	}
	day := func(t time.Time) string { return t.In(loc).Format("2006-01-02") }
	b := &Board{View: v, Day: day(now)}
	if out, err := git(e.Root, "rev-parse", "--short", e.Adapter.Base); err == nil {
		b.Tip = strings.TrimSpace(string(out))
	}
	filed, done, prs, err := itemDates(e)
	if err != nil {
		b.Notes = append(b.Notes, "item dates not read: "+err.Error())
	}

	// A done day counts only for an item done now: one reopened, or gone
	// from the base, is neither merged nor done.
	for id := range done {
		if st, ok := rowState(v, id); !ok || st != state.Done {
			delete(done, id)
		}
	}

	// Items, grouped by milestone, each under its section.
	type row struct {
		Entry
		section string
	}
	groups := map[string][]row{}
	counts := map[string]int{}
	var noFiled, noDone int
	for _, it := range v.Items {
		if e.IsDecision(it.ID) {
			continue
		}
		m := markOf(it.State)
		if m == "" {
			continue
		}
		ms := e.Items[it.ID].Milestone
		if ms == "" {
			ms = noMilestone
		}
		// The engine's own list of what a blocked row waits on: a
		// dependency counts once the base holds it done (BUG-032).
		var waits []string
		if it.State.State == state.Blocked {
			for _, dep := range it.State.Waiting {
				t := dep
				if d, ok := e.Items[dep]; ok && d.Title != "" {
					t = d.Title
				}
				waits = append(waits, t)
			}
		}
		if sec, words := phaseOf(it.State, waits); sec != "" {
			groups[ms] = append(groups[ms], row{Entry{ID: it.ID, Title: it.Title, Words: words}, sec})
		}
		counts[m]++
		if _, ok := filed[it.ID]; !ok {
			noFiled++
		}
		if _, ok := done[it.ID]; m == "done" && !ok {
			noDone++
		}
	}
	var names []string
	for ms := range groups {
		names = append(names, ms)
	}
	sort.Slice(names, func(i, j int) bool {
		ri, rj := items.MilestoneRank(names[i]), items.MilestoneRank(names[j])
		if ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
	for _, ms := range names {
		rows := groups[ms]
		list := make([]items.Item, len(rows))
		for i, r := range rows {
			list[i] = items.Item{ID: r.ID}
		}
		items.Sort(list, []string{"id"})
		at := map[string]row{}
		for _, r := range rows {
			at[r.ID] = r
		}
		g := Group{Milestone: ms, Counts: map[string]int{}, None: ms == noMilestone && e.Items[rows[0].ID].Milestone == ""}
		if m, ok := e.Adapter.Milestone(ms); ok {
			g.Name, g.Delivers, g.Named = m.Name, m.Delivers, true
		}
		for _, sec := range sections {
			x := Section{Key: sec.Key, Heading: sec.Heading}
			for _, it := range list {
				if r := at[it.ID]; r.section == sec.Key {
					x.Items = append(x.Items, r.Entry)
				}
			}
			if len(x.Items) > 0 {
				g.Sections = append(g.Sections, x)
			}
			g.Counts[sec.Key] = len(x.Items)
		}
		var recent []row // in id order, so a tie stays in it
		for _, it := range list {
			if r := at[it.ID]; r.section == "ready" {
				if _, ok := done[r.ID]; ok {
					recent = append(recent, r)
				}
			}
		}
		sort.SliceStable(recent, func(i, j int) bool { return done[recent[i].ID].After(done[recent[j].ID]) })
		for _, r := range recent[:min(len(recent), recentRows)] {
			g.Recent = append(g.Recent, r.Title)
		}
		b.Groups = append(b.Groups, g)
	}
	for _, m := range Marks {
		b.Counts = append(b.Counts, Count{Mark: m, Name: markNames[m], N: counts[m]})
	}
	if noFiled > 0 {
		b.Notes = append(b.Notes, fmt.Sprintf("%d item(s) with no filing commit on the base, left out of the filed curve", noFiled))
	}
	if noDone > 0 {
		b.Notes = append(b.Notes, fmt.Sprintf("%d done item(s) with no commit setting status: done on the base, left out of the done curve", noDone))
	}

	// Spend and days.
	spend := map[string]float64{}
	first := ""
	least := func(d string) {
		if first == "" || d < first {
			first = d
		}
	}
	for _, en := range entries {
		// A line with no time, or dated after the day read, is on no bar,
		// so it is not in the total either.
		if en.CostUSD == 0 || en.Time.IsZero() || day(en.Time) > b.Day {
			continue
		}
		d := day(en.Time)
		spend[d] += en.CostUSD
		b.SpendUSD += en.CostUSD
		least(d)
	}
	filedOn, doneOn := map[string]int{}, map[string]int{}
	for _, t := range filed {
		filedOn[day(t)]++
		least(day(t))
	}
	for _, t := range done {
		doneOn[day(t)]++
		least(day(t))
	}
	if first != "" && first <= b.Day {
		var f, dn int
		for d, _ := time.ParseInLocation("2006-01-02", first, loc); ; d = d.AddDate(0, 0, 1) {
			ds := d.Format("2006-01-02")
			if ds > b.Day {
				break
			}
			f += filedOn[ds]
			dn += doneOn[ds]
			b.Days = append(b.Days, Day{Date: ds, Filed: f, Done: dn, SpendUSD: spend[ds]})
		}
	}
	b.Lines, b.Bars = charts(b.Days)

	// The open queue, with status --json's estimates.
	est := map[string]Item{}
	for _, it := range v.Items {
		est[it.ID] = it
	}
	q, err := e.Queue()
	if err != nil {
		return nil, err
	}
	for _, st := range q {
		r := OpenRow{ID: st.ID, Title: st.Title, State: st.State, Next: st.Next, CostUSD: "-", Due: "-"}
		if x := est[st.ID].Estimate; x != nil {
			r.CostUSD = fmt.Sprintf("%.2f", x.CostUSD)
			if !x.Due.IsZero() {
				r.Due = day(x.Due)
			}
		}
		b.Open = append(b.Open, r)
	}

	// The latest merged items, newest first.
	var byID []items.Item
	for id := range done {
		byID = append(byID, items.Item{ID: id})
	}
	items.Sort(byID, []string{"id"}) // ties on one commit in id order
	sort.SliceStable(byID, func(i, j int) bool { return done[byID[i].ID].After(done[byID[j].ID]) })
	for _, it := range byID {
		id := it.ID
		if len(b.Merged) == listRows {
			break
		}
		b.Merged = append(b.Merged, MergedRow{ID: id, Title: e.Items[id].Title, Date: day(done[id]), PR: prs[id]})
	}

	// The latest decisions, as factory decisions lists them.
	for _, c := range v.calls {
		if len(b.Decisions) == listRows {
			break
		}
		d := c.Date
		if d == "" {
			d = "-"
		}
		b.Decisions = append(b.Decisions, DecisionRow{ID: c.ID, Date: d, Verdict: c.Verdict, Title: c.Title})
	}
	if len(v.calls) == 0 {
		b.NoDecision = "no decision judged in the owner's place"
		for _, d := range e.ProposedDecisions() {
			if len(b.Decisions) == listRows {
				break
			}
			b.Decisions = append(b.Decisions, DecisionRow{ID: d.ID, Date: "-", Verdict: string(state.Proposed), Title: d.Title})
		}
	}
	b.Notes = append(append([]string{}, v.Notes...), b.Notes...)
	return b, nil
}

// itemDates reads, from one walk of the base's first-parent history, the
// commit that added each item's file (filed) and the last one whose diff
// adds the line status: done to it (done), with the pull request number
// when that commit is GitHub's merge (D-191 §4, §5). The pathspec is a
// glob so a plan or a verdict under an item's directory is no filing.
func itemDates(e *state.Engine) (filed, done map[string]time.Time, prs map[string]int, err error) {
	filed, done, prs = map[string]time.Time{}, map[string]time.Time{}, map[string]int{}
	dir := e.Adapter.ItemsDir
	out, err := git(e.Root, "log", "--first-parent", "--diff-merges=first-parent", "--no-renames", "--reverse",
		"-p", "-U0", "--format=%x00%cI %s", e.Adapter.Base, "--", ":(glob)"+dir+"/*.md")
	if err != nil {
		return filed, done, prs, err
	}
	var when time.Time
	var pr int
	var path string
	var added bool
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "\x00"):
			stamp, subject, _ := strings.Cut(l[1:], " ")
			when, _ = time.Parse(time.RFC3339, stamp)
			pr = 0
			if m := mergeSubject.FindStringSubmatch(subject); m != nil {
				pr, _ = strconv.Atoi(m[1])
			}
			path = ""
		case strings.HasPrefix(l, "diff --git "):
			path, added = "", false
		case l == "--- /dev/null":
			added = true
		case strings.HasPrefix(l, "+++ b/"):
			path = strings.TrimPrefix(l, "+++ b/")
			id, ok := itemID(dir, path)
			if !ok {
				path = ""
				continue
			}
			if _, seen := filed[id]; added && !seen && !when.IsZero() {
				filed[id] = when
			}
		case path != "" && strings.TrimSpace(l) == "+status: done":
			if id, ok := itemID(dir, path); ok && !when.IsZero() {
				done[id], prs[id] = when, pr
			}
		}
	}
	return filed, done, prs, sc.Err()
}

// itemID is the id of an item file directly under dir, <ID>.md or
// <ID>-<slug>.md (T-141).
func itemID(dir, p string) (string, bool) {
	rest, ok := strings.CutPrefix(p, dir+"/")
	if !ok || strings.Contains(rest, "/") {
		return "", false
	}
	return items.IDOf(rest)
}

const chartW, chartH = 640, 160

// charts computes the two charts' coordinates from the days.
func charts(days []Day) (lines, bars Chart) {
	lines = Chart{Width: chartW, Height: chartH}
	bars = Chart{Width: chartW, Height: chartH}
	if len(days) == 0 {
		return lines, bars
	}
	maxN, maxUSD := 1, 0.0
	for _, d := range days {
		maxN = max(maxN, d.Filed, d.Done)
		maxUSD = max(maxUSD, d.SpendUSD)
	}
	if maxUSD == 0 {
		maxUSD = 1
	}
	step := float64(chartW) / float64(len(days))
	num := func(f float64) string { return strconv.FormatFloat(f, 'f', 1, 64) }
	y := func(n int) float64 { return float64(chartH) - float64(n)/float64(maxN)*float64(chartH-8) }
	var fp, dp []string
	for i, d := range days {
		x := step*float64(i) + step/2
		fp = append(fp, num(x)+","+num(y(d.Filed)))
		dp = append(dp, num(x)+","+num(y(d.Done)))
		lines.Points = append(lines.Points, Point{Day: d, X: num(x), Y: num(y(d.Filed)), Y2: num(y(d.Done))})
		h := d.SpendUSD / maxUSD * float64(chartH-8)
		bars.Points = append(bars.Points, Point{Day: d, X: num(step * float64(i)), Y: num(float64(chartH) - h), W: num(max(step-1, 1)), H: num(h), USD: fmt.Sprintf("%.2f", d.SpendUSD)})
	}
	lines.Filed, lines.Done = strings.Join(fp, " "), strings.Join(dp, " ")
	lines.Max = strconv.Itoa(maxN)
	bars.Max = fmt.Sprintf("$%.2f", maxUSD)
	return lines, bars
}

//go:embed board.html
var boardHTML string

var boardPage = template.Must(template.New("board").Funcs(template.FuncMap{
	"usd": func(f float64) string { return fmt.Sprintf("$%.2f", f) },
}).Parse(boardHTML))

// Write renders the board as one self-contained HTML page.
func (b *Board) Write(w io.Writer) error {
	var buf bytes.Buffer
	if err := boardPage.Execute(&buf, b); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// rowState is the state of the view's row for id.
func rowState(v *View, id string) (state.Name, bool) {
	for _, it := range v.Items {
		if it.ID == id {
			return it.State.State, true
		}
	}
	return "", false
}
