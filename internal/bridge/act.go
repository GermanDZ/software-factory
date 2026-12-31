package bridge

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"syscall"
	"time"
)

// What a card's State says of a request, a card of a person's own.
const (
	stateFiling   = "filing" // a session may have been started for it
	stateAsked    = "requested"
	stateNotAsked = "not requested"
)

// act takes up what a person did to an item's card, a priority changed or
// the card moved to Backlog: it asks the dashboard, once, and says on the
// card what came of it. The board never sets a value (D-272 §10): the card
// is put back after, by the update every card gets. later says to leave the
// card alone, for a pass that can ask.
func (d *desk) act(ctx context.Context, t task, want card) (later bool, err error) {
	if d == nil {
		return false, nil
	}
	type change struct {
		event, is, what, route string
		form                   url.Values
	}
	var changes []change
	if t.Priority != want.priority {
		c := change{"priority_changed", t.Priority, "priority " + t.Priority, "priority", url.Values{}}
		for ours, theirs := range priorities {
			if theirs == t.Priority {
				c.what = "priority " + ours
				c.form.Set("priority", ours)
			}
		}
		changes = append(changes, c)
	}
	// Where the bridge last wrote one of Backlog's states, the item was there
	// and has left: whoever moved the card, it is no wish to park.
	if t.Status == d.p.slugs[backlog] && want.column != backlog && byState[t.values[fieldState]] != backlog {
		changes = append(changes, change{"status_changed", t.Status, "park it", "park", url.Values{}})
	}
	if len(changes) == 0 {
		return false, nil
	}
	if d.threads == nil {
		return true, nil
	}
	events, err := d.b.kaneo.events(ctx, t.ID)
	if err != nil {
		return false, err
	}
	for _, c := range changes {
		by, was := lastEdit(events, c.event, d.ear.me)
		if by == nil {
			continue // it is the repository that changed
		}
		said, err := d.talk(ctx, t.ID)
		if err != nil {
			return false, err
		}
		if said.settled[markAct+" "+by.ID] {
			continue
		}
		if _, to := by.change(); to != "" && to != c.is {
			later = true // edited since the card was listed
			continue
		}
		if was == c.is {
			continue // people's edits cancel out: here too the repository changed
		}
		var text string
		switch {
		case by.UserID == "":
			text = "Not done: no account is named as who asked for " + c.what + "."
		case !d.ear.hears(by.UserID):
			text = "Not done: the account " + by.UserID + " is not listed in the bridge's configuration."
		case c.route == "priority" && !c.form.Has("priority"):
			text = "Not done: an item always has a priority: critical (urgent here), high, medium or low."
		default:
			c.form.Set("key", by.ID)
			_, did, err := d.dash.post(ctx, "/items/"+url.PathEscape(want.id)+"/"+c.route, c.form)
			var no *refused
			switch {
			case errors.As(err, &no) && no.why != "":
				// Also when it could not: the forge may refuse it each time.
				text = "Not done: " + sentence(no.why)
			case err != nil:
				return later, err
			default:
				where := did.URL
				if where == "" {
					where = did.Done
				}
				text = "Asked: " + c.what + ". Pending in " + where + "; the card changes once it merges."
			}
		}
		if err := d.tell(ctx, t.ID, text, markAct, by.ID); err != nil {
			return false, err
		}
	}
	return later, nil
}

// lastEdit is the newest event of the kind, given newest first, when a
// person's, and the value the card had before people last began to edit it,
// after the bridge's own write; nil when the bridge wrote last.
func lastEdit(events []kEvent, kind, me string) (by *kEvent, was string) {
	for i, e := range events {
		if e.Type != kind {
			continue
		}
		if e.UserID == me {
			break
		}
		if by == nil {
			by = &events[i]
		}
		was, _ = e.change()
	}
	return by, was
}

// requests takes up the cards people made in To Do, or moved there, once
// each: the card's State says so, and stays the person's otherwise.
func (d *desk) requests(ctx context.Context) error {
	for _, t := range d.p.tasks {
		state := t.values[fieldState]
		if t.Status != d.p.slugs[toDo] || t.values[fieldID] != "" || t.markedID() != "" || state != "" && state != stateFiling {
			continue
		}
		if !d.r.from.IsZero() && t.created().Before(d.r.from) || time.Since(t.created()) < d.b.cfg.Quiet {
			continue
		}
		if err := d.passedBy("the request on card "+t.Title, d.request(ctx, t, state)); err != nil {
			return err
		}
	}
	return nil
}

func (d *desk) request(ctx context.Context, t task, state string) error {
	said, err := d.talk(ctx, t.ID)
	if err != nil {
		return err
	}
	switch { // told on the card, and cut short before its State
	case said.settled[markAsked+" "+t.ID]:
		return d.p.set(ctx, t.ID, fieldState, stateAsked)
	case said.settled[markNotAsked+" "+t.ID]:
		return d.p.set(ctx, t.ID, fieldState, stateNotAsked)
	}
	settle := func(text, word, state string) error {
		if err := d.tell(ctx, t.ID, text, word, t.ID); err != nil {
			return err
		}
		return d.p.set(ctx, t.ID, fieldState, state)
	}
	// Whoever put it there last asks. This is read with the State filing
	// too: a person can write that field.
	events, err := d.b.kaneo.events(ctx, t.ID)
	if err != nil {
		return err
	}
	by := ""
	if i := slices.IndexFunc(events, func(e kEvent) bool { return e.Type == "status_changed" || e.Type == "created" }); i >= 0 {
		by = events[i].UserID
	}
	// Any event counts: a description still being written is one.
	if state == "" && len(events) > 0 && time.Since(at(events[0].At)) < d.b.cfg.Quiet {
		return nil
	}
	if why := d.unheard(by, t.created()); why != "" {
		return settle("Not requested: "+sentence(why), markNotAsked, stateNotAsked)
	}
	form := url.Values{"sentence": {t.Title + "\n\n" + t.Description}, "key": {t.ID}}
	switch {
	case !d.r.Start:
		form.Set("sessions", "no")
	case state == stateFiling:
		form.Set("asked", "yes")
	default:
		// Before it is asked for: with no inbox the dashboard starts a paid
		// session, and an answer that is lost must not start a second.
		if err := d.p.set(ctx, t.ID, fieldState, stateFiling); err != nil {
			return err
		}
	}
	code, did, err := d.dash.post(ctx, "/request", form)
	var no *refused
	switch {
	case errors.As(err, &no) && no.final():
		return settle("Not requested: "+sentence(no.why), markNotAsked, stateNotAsked)
	case err != nil:
		// Refused by the route before it filed anything, or never heard:
		// the next pass asks anew. Any other loss may have started one.
		if state == "" && d.r.Start && (no != nil && no.why != "" || errors.Is(err, syscall.ECONNREFUSED)) {
			if err := d.p.set(ctx, t.ID, fieldState, ""); err != nil {
				return err
			}
		}
		return err
	case code == http.StatusAccepted:
		return nil // a later pass asks what came of it
	}
	return settle("Requested: "+did.Done+".", markAsked, stateAsked)
}
