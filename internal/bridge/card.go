package bridge

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// column is one of the board's: the name Kaneo gives it, the slug a card's
// status holds, and the name this bridge once gave it (D-278), when another.
type column struct{ name, slug, was string }

// The places a card stands in: Kaneo's own four columns, and its Backlog.
const (
	backlog    = "Backlog"
	toDo       = "To Do"
	inProgress = "In Progress"
	inReview   = "In Review"
	done       = "Done"
)

// planned is the status of a card in Backlog, which is no column.
const planned = "planned"

// columns are the four a new project has, in order. A slug never changes on
// a rename.
var columns = []column{
	{toDo, "to-do", "Ready"},
	{inProgress, "in-progress", "In progress"},
	{inReview, "in-review", "In review"},
	{done, "done", ""},
}

// byState is the place of each state (D-288 §2).
var byState = map[string]string{
	"filing": backlog, "unready": backlog, "blocked": backlog, "parked": backlog,
	"ready":   toDo,
	"claimed": inProgress, "questioned": inProgress, "needs-owner": inProgress, "needs-person": inProgress, "planned": inProgress, "building": inProgress, "refuted": inProgress,
	"built": inReview, "verified": inReview, "shipped": inReview, "commented": inReview, "conflicted": inReview, "proposed": inReview, "judged": inReview,
	"try":  inReview, // a done item's, beside it in the queue
	"done": done, "decided": done,
}

// labels name, on a card in Backlog, why it is there: Kaneo's page of it
// shows no custom field. On the bridge's own cards these names are the
// bridge's, whoever put one there; it touches no other (D-291).
var labels = map[string]string{"blocked": "blocked", "parked": "parked", "filing": "request", "unready": "request"}

// waitsOnPerson says whether something about a row waits on a person, and
// not on the owner judge.
func waitsOnPerson(r row, inQueue bool, merge string) bool {
	return inQueue || r.Next == "owner" || r.Next == "person" || r.OwnerReads || r.MergeHeld || r.Next == "merge" && merge != "self"
}

// columnOf is the place of a row: its state's, but for a done one that still
// waits on a person, which Kaneo's My tasks would leave out in Done. known is
// false for a state this bridge has never heard of, which goes to In Progress.
func columnOf(r row, waits bool) (name string, known bool) {
	name, known = byState[r.State]
	switch {
	case !known:
		name = inProgress
	case name == done && waits:
		name = inReview
	}
	return name, known
}

// says is the State and the Next step of a row's card: the engine's words,
// but for the tries of a merged item, each named, and an answer owed on an
// issue, which nothing goes on without (T-149).
func says(r row, waits []queued) (state, next string) {
	state = r.State
	var steps []string
	answer := false
	for _, q := range waits {
		switch {
		case q.Kind == "try" && r.State == "done":
			state = "done, to try"
			steps = append(steps, "try "+q.AC)
		case q.Kind == "discussion":
			answer = true
		}
	}
	if len(steps) == 0 && r.Next != "" && (!answer || r.Next == "person" || r.Next == "owner") {
		steps = append(steps, r.Next)
	}
	if answer {
		steps = append(steps, "answer")
	}
	if len(steps) == 0 {
		return state, "none"
	}
	return state, strings.Join(steps, ", ")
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
	label                                    string            // one of labels, or none
	waits                                    bool              // on a person
	values                                   map[string]string // by the field's name
}

// cardOf is the card of a row, with the queue's entries for its id.
func cardOf(r row, waits []queued, a *answer) (c card, known bool) {
	c = card{id: r.ID, title: strings.TrimSpace(r.ID + " " + r.Title), priority: "no-priority", description: describe(r, waits)}
	if p, ok := priorities[r.Priority]; ok {
		c.priority = p
	}
	c.label, c.waits = labels[r.State], waitsOnPerson(r, len(waits) > 0, a.Merge)
	c.column, known = columnOf(r, c.waits)
	state, next := says(r, waits)
	c.values = map[string]string{fieldID: r.ID, fieldState: state, fieldNext: next, fieldCost: "not known", fieldSince: since(waits)}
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
	Status      string `json:"status"` // its column's slug, or archived, or planned for Backlog
	Priority    string `json:"priority"`
	Created     string `json:"createdAt"`
	UserID      string `json:"userId"` // the assignee, empty with none

	Labels []kLabel `json:"labels"`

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
// an item that went. It is done, unless a question on its issue still waits.
// The rest of the card stays as it was.
func (t task) gone(id string, waits []queued) card {
	state := "not listed"
	if strings.HasPrefix(id, "D-") {
		state = "decided"
	}
	c := card{id: id, title: t.Title, description: t.Description, priority: t.Priority, column: done, waits: len(waits) > 0}
	if c.waits {
		c.column = inReview
	}
	state, next := says(row{State: state}, waits)
	c.values = map[string]string{fieldID: id, fieldState: state, fieldNext: next, fieldCost: t.values[fieldCost], fieldSince: since(waits)}
	return c
}
