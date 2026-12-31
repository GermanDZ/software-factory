package bridge

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// column is one of the board's: its name, the slug a card's status holds,
// and the name Kaneo gives it in a new project, when it makes it.
type column struct{ name, slug, was string }

const (
	requests   = "Requests"
	ready      = "Ready"
	blocked    = "Blocked"
	inProgress = "In progress"
	inReview   = "In review"
	needsYou   = "Needs you"
	parked     = "Parked"
	done       = "Done"
)

// columns are the board's, in order. A slug never changes on a rename, so
// Ready keeps the one Kaneo gave "To Do".
var columns = []column{
	{requests, "requests", ""},
	{ready, "to-do", "To Do"},
	{blocked, "blocked", ""},
	{inProgress, "in-progress", "In Progress"},
	{inReview, "in-review", "In Review"},
	{needsYou, "needs-you", ""},
	{parked, "parked", ""},
	{done, "done", ""},
}

// byState is the column of each state that waits on no person.
var byState = map[string]string{
	"filing": requests, "unready": requests,
	"ready":   ready,
	"blocked": blocked,
	"claimed": inProgress, "questioned": inProgress, "needs-owner": inProgress, "planned": inProgress, "building": inProgress, "refuted": inProgress,
	"built": inReview, "verified": inReview, "shipped": inReview, "commented": inReview, "conflicted": inReview, "proposed": inReview, "judged": inReview,
	"parked": parked,
	"done":   done, "decided": done,
	// Always in the queue, or next a person's.
	"needs-person": needsYou, "try": needsYou,
}

// columnOf is the column of a row; known is false for a state this bridge
// has never heard of, which goes to In progress.
func columnOf(r row, inQueue bool, merge string) (name string, known bool) {
	name, known = byState[r.State]
	if !known {
		name = inProgress
	}
	if inQueue || r.Next == "owner" || r.Next == "person" || r.OwnerReads || r.MergeHeld || r.Next == "merge" && merge != "self" {
		name = needsYou
	}
	return name, known
}

// The card's custom fields, by name.
const (
	fieldID    = "Factory id"
	fieldState = "State"
	fieldNext  = "Next step"
	fieldCost  = "Cost"
	fieldSince = "Waiting since"
)

// fields are the custom fields with their Kaneo types, in order. Cost is a
// text, for "not known" is not a number.
var fields = []struct{ name, kind string }{
	{fieldID, "text"}, {fieldState, "text"}, {fieldNext, "text"}, {fieldCost, "text"}, {fieldSince, "date"},
}

var priorities = map[string]string{"critical": "urgent", "high": "high", "medium": "medium", "low": "low"}

// card is what a row's card must say.
type card struct {
	id, title, description, priority, column string
	values                                   map[string]string // by the field's name
}

// cardOf is the card of a row, with the queue's entries for its id.
func cardOf(r row, waits []queued, a *answer) (c card, known bool) {
	c = card{id: r.ID, title: strings.TrimSpace(r.ID + " " + r.Title), priority: "no-priority", description: describe(r, waits)}
	if p, ok := priorities[r.Priority]; ok {
		c.priority = p
	}
	c.column, known = columnOf(r, len(waits) > 0, a.Merge)
	c.values = map[string]string{fieldID: r.ID, fieldState: r.State, fieldNext: r.Next, fieldCost: "not known", fieldSince: since(waits)}
	if r.Next == "" {
		c.values[fieldNext] = "none"
	}
	if a.RunLog {
		c.values[fieldCost] = fmt.Sprintf("$%.2f", r.CostUSD)
	}
	return c, known
}

// since is the UTC day the oldest of the waits began, empty when none says.
// A day, not an age: an age would rewrite every waiting card daily.
func since(waits []queued) string {
	var oldest *time.Time
	for _, q := range waits {
		if w := q.WaitingSince; w != nil && (oldest == nil || w.Before(*oldest)) {
			oldest = w
		}
	}
	if oldest == nil {
		return ""
	}
	return oldest.UTC().Format(time.DateOnly)
}

const (
	maxDescription = 16 << 10
	marker         = "Factory card: "
)

// describe is the card's description: the branch and pull request, what a
// person is asked, and last the line the card is found by when its id's
// field is lost. The engine's notes stay out: they change with each commit.
func describe(r row, waits []queued) string {
	var refs, parts []string
	if r.Branch != "" {
		refs = append(refs, "Branch: "+r.Branch)
	}
	if r.PR != "" {
		refs = append(refs, "Pull request: "+r.PR)
	}
	if len(refs) > 0 {
		parts = append(parts, strings.Join(refs, "\n\n"))
	}
	for _, q := range waits {
		text := strings.TrimSpace(q.Reasons)
		if q.Kind == "try" {
			text = strings.TrimSpace(q.Criterion)
			if !strings.HasPrefix(text, q.AC) {
				text = q.AC + " " + text
			}
			text = "To try: " + text
		}
		if q.Kind == "discussion" && q.URL != "" {
			text = "To answer: " + q.URL
		}
		if text != "" {
			parts = append(parts, text)
		}
	}
	last := marker + r.ID
	body := strings.Join(parts, "\n\n")
	if room := maxDescription - len(last) - len("…\n\n"); len(body) > room {
		for room > 0 && !utf8.RuneStart(body[room]) {
			room--
		}
		body = strings.TrimSpace(body[:room]) + "…"
	}
	if body == "" {
		return last
	}
	return body + "\n\n" + last
}

// task is a card as Kaneo holds it.
type task struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"` // its column's slug, or archived, or planned
	Priority    string `json:"priority"`
	Created     string `json:"createdAt"`

	values map[string]string // by the field's name
}

// markedID is the id in the description's last line.
func (t task) markedID() string {
	d := strings.TrimSpace(t.Description)
	id, ok := strings.CutPrefix(d[strings.LastIndex(d, "\n")+1:], marker)
	if !ok {
		return ""
	}
	return strings.TrimSpace(id)
}

// match gives each id its card: of several, the one with the lowest number,
// the others being copies. A card's id is its field's, or its description's
// when the field is empty; a card with neither is a person's own. Where the
// two differ one was changed by hand, so that card waits until the others
// have theirs, and takes whichever listed id is left.
func match(tasks []task, listed map[string]card) (byID map[string]task, copies []string) {
	byID = map[string]task{}
	tasks = slices.Clone(tasks)
	slices.SortStableFunc(tasks, func(a, b task) int { return a.Number - b.Number })
	take := func(id string, t task) {
		if first, twice := byID[id]; twice {
			copies = append(copies, fmt.Sprintf("%s has two cards, numbers %d and %d: the second is left as it is", id, first.Number, t.Number))
			return
		}
		byID[id] = t
	}
	var differ []task
	for _, t := range tasks {
		switch field, marked := t.values[fieldID], t.markedID(); {
		case field != "" && marked != "" && field != marked:
			differ = append(differ, t)
		case field != "":
			take(field, t)
		case marked != "":
			take(marked, t)
		}
	}
	for _, t := range differ {
		id := t.values[fieldID]
		for _, other := range []string{id, t.markedID()} {
			_, wanted := listed[other]
			if _, taken := byID[other]; wanted && !taken {
				id = other
				break
			}
		}
		take(id, t)
	}
	return byID, copies
}

// gone is the card of an id the answer no longer lists: a decision made, or
// an item that went. The rest of the card stays as it was.
func (t task) gone(id string) card {
	state := "not listed"
	if strings.HasPrefix(id, "D-") {
		state = "decided"
	}
	return card{id: id, title: t.Title, description: t.Description, priority: t.Priority, column: done,
		values: map[string]string{fieldID: id, fieldState: state, fieldNext: "none", fieldCost: t.values[fieldCost], fieldSince: ""}}
}
