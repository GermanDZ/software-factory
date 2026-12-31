package main_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// T-153's acceptance tests, written before its build from the item, D-288
// and its plan's contract. They run the bridge's binary against real factory
// dashboards, or an answer of theirs served, and read the board as a person
// would. AC-7 is a person's try. The columns' names here are this item's
// own: T-151's and T-152's tests keep theirs.

const (
	atBacklog  = "Backlog" // the status planned, which is no column
	atToDo     = "To Do"
	atProgress = "In Progress"
	atReview   = "In Review"
	atDone     = "Done"

	assignOwner = "  assignee: " + owner + "\n"
)

// spot is where a card stands and what it says there.
type spot struct{ Place, State, Next, Assignee, Labels string }

// spots are a project's cards, by their factory id, or by their title when a
// person's own. Two of one name fail the test.
func (f *fakeKaneo) spots(t *testing.T, key string) map[string]spot {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]spot{}
	for _, k := range f.tasks {
		p := f.project(k.Project)
		if p.Slug != key {
			continue
		}
		c := f.cardOf(p, k)
		s := spot{Place: c.Column, State: c.State, Next: c.Next, Assignee: k.User}
		if k.Status == "planned" {
			s.Place = atBacklog
		}
		var ls []string
		for _, l := range k.Labels {
			ls = append(ls, l.Name)
		}
		slices.Sort(ls)
		s.Labels = strings.Join(ls, ",")
		id := c.FactoryID
		if id == "" {
			id = c.Title
		}
		if _, twice := out[id]; twice {
			t.Errorf("%s has two cards for %s", key, id)
		}
		out[id] = s
	}
	return out
}

// sameSpots fails naming each card that differs.
func sameSpots(t *testing.T, when string, got, want map[string]spot) {
	t.Helper()
	for _, id := range slices.Sorted(maps.Keys(want)) {
		if g, ok := got[id]; !ok {
			t.Errorf("%s: no card for %s", when, id)
		} else if g != want[id] {
			t.Errorf("%s: %s's card is %+v, want %+v", when, id, g, want[id])
		}
	}
	for id := range got {
		if _, ok := want[id]; !ok {
			t.Errorf("%s: a card for %s, want none", when, id)
		}
	}
}

// inPlaces holds each card's place alone.
func inPlaces(t *testing.T, when string, got map[string]spot, want map[string]string) {
	t.Helper()
	places := map[string]string{}
	for id, s := range got {
		places[id] = s.Place
	}
	for _, id := range slices.Sorted(maps.Keys(want)) {
		if places[id] != want[id] {
			t.Errorf("%s: %s's card is in %q, want %q", when, id, places[id], want[id])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: %d cards, want %d", when, len(got), len(want))
	}
}

// myTasks is Kaneo's page of that name for one project: the user's cards
// that are neither archived nor in a final column.
func (f *fakeKaneo) myTasks(key, user string) (ids []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range f.tasks {
		p := f.project(k.Project)
		if col := p.column(k.Status); p.Slug != key || k.User != user || k.Status == "archived" || col != nil && col.Final {
			continue
		}
		id, _, _ := strings.Cut(k.Title, " ")
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// columnsAre holds a project's columns, each "<name> (<slug>)", in order,
// with "final" after a final one's.
func (f *fakeKaneo) columnsAre(t *testing.T, when, key string, want ...string) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	var got []string
	for _, p := range f.projects {
		if p.Slug != key {
			continue
		}
		for _, c := range p.sorted() {
			s := c.Name + " (" + c.Slug + ")"
			if c.Final {
				s += " final"
			}
			got = append(got, s)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: %s's columns are %q, want %q", when, key, got, want)
	}
}

var kaneosOwn = []string{"To Do (to-do)", "In Progress (in-progress)", "In Review (in-review)", "Done (done) final"}

// writesTo are the writes whose path starts so.
func writesTo(ws []fkWrite, prefix string) (out []fkWrite) {
	for _, w := range ws {
		if strings.HasPrefix(w.Path, prefix) {
			out = append(out, w)
		}
	}
	return out
}

// person does something to a card in Kaneo itself.
func (f *fakeKaneo) person(t *testing.T, key, id string, do func(*fkTask)) {
	t.Helper()
	c := f.find(t, key, id)
	f.edit(func() { do(c) })
}

// stick puts a label of a person's on a card, in Kaneo itself.
func (f *fakeKaneo) stick(t *testing.T, key, id string, names ...string) {
	t.Helper()
	f.person(t, key, id, func(c *fkTask) {
		for _, n := range names {
			if _, there := f.labels[n]; !there {
				f.labels[n] = "#ff0000"
			}
			c.Labels = append(c.Labels, fkLabel{f.id("lbl"), n, f.labels[n]})
		}
	})
}

// own is a card a person makes, with no factory id.
func (f *fakeKaneo) own(key, title, status, user string, labels ...string) *fkTask {
	c := &fkTask{Title: title, Status: status, Priority: "low", Values: map[string]string{}, User: user}
	f.edit(func() {
		for _, p := range f.projects {
			if p.Slug == key {
				p.lastNumber++
				c.ID, c.Project, c.Number, c.Position = f.id("tsk"), p.ID, p.lastNumber, p.lastNumber
			}
		}
		for _, n := range labels {
			c.Labels = append(c.Labels, fkLabel{f.id("lbl"), n, "#ff0000"})
		}
		f.tasks = append(f.tasks, c)
	})
	return c
}

// js is a JSON object, of a row or a queue's entry.
type js map[string]any

// rowIs is a row of /api/state; more adds or replaces keys.
func rowIs(id, state, next string, more ...js) js {
	r := js{"id": id, "title": "the title", "state": state, "next": next, "priority": "medium"}
	for _, m := range more {
		maps.Copy(r, m)
	}
	return r
}

func tryOf(id, ac, text string) js { return js{"id": id, "kind": "try", "ac": ac, "criterion": text} }
func askedOf(id string) js         { return js{"id": id, "kind": "person", "reasons": "It asks a person."} }
func talkOf(id string) js {
	return js{"id": id, "kind": "discussion", "issue": 7, "url": "https://github.com/o/r/issues/7"}
}

// stateOf is a dashboard's answer.
func stateOf(merge string, rows []js, queue ...js) []byte {
	b, err := json.Marshal(js{"items": rows, "queue": append([]js{}, queue...), "run_log": true, "merge": merge})
	if err != nil {
		panic(err)
	}
	return b
}

// quietPass is a pass that must write nothing.
func quietPass(t *testing.T, when, cfg string, k *fakeKaneo) {
	t.Helper()
	k.wrote()
	pass(t, cfg)
	for _, w := range k.wrote() {
		t.Errorf("%s: a pass with nothing changed wrote %s", when, w)
	}
}

func TestAcceptanceT153FourColumnsAndBacklog(t *testing.T) {
	t.Parallel()
	t.Run("T-153 AC-1: in a new project one pass leaves Kaneo's own columns and no other, To Do, In Progress, In Review and Done, with the names Kaneo gave them, and each item's and decision's card is in the column, or in Backlog, that D-288 §2 gives its state", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		a, b := alpha(t).serve(), beta(t).serve()
		_, rows := apiState(t, a)
		inStates(t, rows, alphaStates)
		_, rows = apiState(t, b)
		inStates(t, rows, betaStates)
		k := newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, a).srv.URL}, source{"beta", "BB", newDoor(t, b).srv.URL})
		pass(t, cfg)
		for _, w := range writesTo(k.wrote(), "/api/column") {
			t.Errorf("a new project's columns are Kaneo's already, and the bridge wrote %s", w)
		}
		k.columnsAre(t, "one pass", "AA", kaneosOwn...)
		k.columnsAre(t, "one pass", "BB", kaneosOwn...)
		inPlaces(t, "alpha", k.spots(t, "AA"), map[string]string{
			"D-1": atReview, "T-1": atToDo, "T-2": atProgress, "T-3": atBacklog, "T-4": atDone, "T-5": atReview, "T-6": atBacklog, "T-7": atReview})
		inPlaces(t, "beta", k.spots(t, "BB"), map[string]string{
			"D-1": atProgress, "D-2": atReview, "T-1": atToDo, "T-7": atReview, "T-9": atBacklog})
		quietPass(t, "both repositories", cfg, k)
	})

	t.Run("every state, whatever waits on the row", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		// D-288 §2's table.
		table := map[string][]string{
			atBacklog:  {"filing", "unready", "blocked", "parked"},
			atToDo:     {"ready"},
			atProgress: {"claimed", "questioned", "needs-owner", "needs-person", "planned", "building", "refuted", "simmering"},
			atReview:   {"built", "verified", "shipped", "commented", "conflicted", "proposed", "judged"},
			atDone:     {"done"},
		}
		// Each way a row waits on a person, and none.
		ways := map[string]js{"none": {}, "queued": {}, "owner": {"next": "owner"}, "person": {"next": "person"}, "reads": {"owner_reads": true}, "held": {"merge_held": true}, "merge": {"next": "merge"}}
		for _, merge := range []string{"owner", "self"} {
			var rows, queue []js
			want, n := map[string]string{}, 0
			strange := ""
			for _, place := range slices.Sorted(maps.Keys(table)) {
				for _, state := range table[place] {
					for _, way := range slices.Sorted(maps.Keys(ways)) {
						more := ways[way]
						n++
						id := fmt.Sprintf("T-%d", n)
						if state == "proposed" || state == "judged" {
							id = fmt.Sprintf("D-%d", n)
						}
						if way == "queued" {
							queue = append(queue, askedOf(id))
						}
						if state == "simmering" {
							strange = id
						}
						rows, want[id] = append(rows, rowIs(id, state, "sf-build", more)), place
						if waits := way != "none" && (way != "merge" || merge == "owner"); state == "done" && waits {
							want[id] = atReview
						}
					}
				}
			}
			c := &canned{body: stateOf(merge, rows, queue...)}
			k := newKaneo(t)
			cfg := config(t, k.srv.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL})
			code, out := once(t, cfg)
			if code != 0 {
				t.Fatalf("exited %d, want 0:\n%s", code, out)
			}
			says(t, "a state the bridge does not know", out, "one", strange, "simmering", atProgress)
			inPlaces(t, "merge: "+merge, k.spots(t, "ONE"), want)
			k.columnsAre(t, "every state", "ONE", kaneosOwn...)
			quietPass(t, "every state", cfg, k)

			// What is no longer listed is done.
			gone := []string{rows[0]["id"].(string), "D-5000"}
			c.set(stateOf(merge, append(slices.Clone(rows[1:]), rowIs("D-5000", "proposed", "sf-judge-owner")), queue...))
			pass(t, cfg)
			c.set(stateOf(merge, rows[1:], queue...))
			pass(t, cfg)
			for i, state := range []string{"not listed", "decided"} {
				if gone[i][0] == 'D' {
					state = "decided"
				}
				if got := k.spots(t, "ONE")[gone[i]]; got.Place != atDone || got.State != state {
					t.Errorf("%s left the answer and its card is %+v, want in Done, %s", gone[i], got, state)
				}
			}
		}
	})

	t.Run("a column a person deleted is made again with Kaneo's name", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		c := &canned{body: stateOf("self", []js{rowIs("T-1", "ready", "sf-build")})}
		k := newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL})
		pass(t, cfg)
		k.edit(func() {
			p := k.projects[0]
			p.columns = slices.DeleteFunc(p.columns, func(c *fkColumn) bool { return c.Slug == "done" || c.Slug == "in-progress" || c.Slug == "in-review" })
			// They made one of the name again, and one of their own.
			p.columns = append(p.columns, &fkColumn{"col_again", atReview, "in-review-2", 7, false}, &fkColumn{"col_later", "Later", "later", 8, false})
		})
		c.set(stateOf("self", []js{rowIs("T-1", "done", ""), rowIs("T-2", "building", "sf-build"), rowIs("T-3", "built", "sf-ship")}))
		pass(t, cfg)
		k.columnsAre(t, "after the deletion", "ONE", "To Do (to-do)", "In Review (in-review-2)", "Later (later)", "In Progress (in-progress)", "Done (done) final")
		inPlaces(t, "after the deletion", k.spots(t, "ONE"), map[string]string{"T-1": atDone, "T-2": atProgress, "T-3": atReview})
		quietPass(t, "after the deletion", cfg, k)
	})
}

// waiting is an answer in which something waits on a person in each way
// there is, and the ids it waits on; free is the same with no wait left.
func waiting() (body, free []byte, ids []string) {
	rows := []js{
		rowIs("D-1", "needs-person", "person"),
		rowIs("T-1", "needs-person", "person"),
		rowIs("T-2", "building", "owner"),
		rowIs("T-3", "planned", "person"),
		rowIs("T-4", "built", "sf-ship", js{"owner_reads": true}),
		rowIs("T-5", "shipped", "sf-ship", js{"merge_held": true}),
		rowIs("T-6", "shipped", "merge"),
		rowIs("T-7", "done", ""),
		rowIs("T-8", "ready", "sf-build"),
		rowIs("T-9", "blocked", ""),
		rowIs("T-10", "filing", "merge"),
		rowIs("T-11", "done", ""),
	}
	for _, r := range rows {
		ids = append(ids, r["id"].(string))
	}
	slices.Sort(ids)
	still := []js{
		rowIs("D-2", "proposed", "sf-judge-owner"), // the owner judge's
		rowIs("T-20", "ready", "sf-build"),
		rowIs("T-21", "building", "sf-build"),
		rowIs("T-22", "done", ""),
		rowIs("T-23", "parked", ""),
	}
	body = stateOf("owner", append(rows, still...), askedOf("D-1"), askedOf("T-1"), tryOf("T-7", "AC-2", "AC-2 drive it"), talkOf("T-8"), talkOf("T-9"), talkOf("T-11"))
	free = stateOf("owner", append([]js{
		rowIs("T-1", "building", "sf-build"), rowIs("T-2", "building", "sf-build"), rowIs("T-3", "planned", "sf-build"), rowIs("T-4", "built", "sf-ship"),
		rowIs("T-5", "done", ""), rowIs("T-6", "done", ""), rowIs("T-7", "done", ""), rowIs("T-8", "ready", "sf-build"), rowIs("T-9", "ready", "sf-build"),
		rowIs("T-10", "ready", "sf-build"), rowIs("T-11", "done", ""),
	}, still...))
	return body, free, ids
}

func TestAcceptanceT153WaitsAreAssigned(t *testing.T) {
	t.Parallel()
	assigned := func(k *fakeKaneo, key string) (ids []string) {
		for id, s := range k.spots(t, key) {
			if s.Assignee == owner {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		return ids
	}
	same := func(t *testing.T, what string, got, want []string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}

	t.Run("T-153 AC-2: a card that waits on a person is assigned to the account the configuration names, and is in no final column, so Kaneo's My tasks lists it; once nothing waits, the next pass takes that assignment away; a card assigned to anyone else keeps its assignee, and with no account named the bridge assigns nobody", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		ra, rb := alpha(t), beta(t)
		k := newKaneo(t)
		cfg := config(t, k.srv.URL, assignOwner, source{"alpha", "AA", newDoor(t, ra.serve()).srv.URL}, source{"beta", "BB", newDoor(t, rb.serve()).srv.URL})
		pass(t, cfg)
		// Two tries, and a merge that is alpha's owner's; a decision for a
		// person. beta merges itself.
		same(t, "assigned in alpha", assigned(k, "AA"), []string{"T-5", "T-7"})
		same(t, "My tasks, alpha's", k.myTasks("AA", owner), []string{"T-5", "T-7"})
		same(t, "assigned in beta", assigned(k, "BB"), []string{"D-1"})
		same(t, "My tasks, beta's", k.myTasks("BB", owner), []string{"D-1"})
		quietPass(t, "with an assignee", cfg, k)
		rb.accept("D-1", "a call for a person")
		pass(t, cfg)
		wroteOnly(t, "D-1 accepted", k.wrote(), k.find(t, "BB", "D-1"))
		same(t, "assigned in beta once D-1 is accepted", assigned(k, "BB"), nil)
	})

	t.Run("every kind of wait, and its end", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		body, free, ids := waiting()
		c, k := &canned{body: body}, newKaneo(t)
		cfg := config(t, k.srv.URL, assignOwner, source{"one", "ONE", newAnswer(t, c).srv.URL})
		pass(t, cfg)
		same(t, "assigned", assigned(k, "ONE"), ids)
		same(t, "My tasks", k.myTasks("ONE", owner), ids)
		quietPass(t, "every wait", cfg, k)

		// People assign too. Another's stays, waiting or not; the named
		// account's own is the bridge's to clear, on its own cards.
		k.own("ONE", "Mine to do", "to-do", owner)
		set := func(id, user string) { k.person(t, "ONE", id, func(c *fkTask) { c.User = user }) }
		set("T-1", stranger)
		set("T-20", stranger)
		set("T-22", robot)
		set("T-21", owner) // nothing waits there
		set("T-2", "")     // something waits there
		pass(t, cfg)
		wroteOnly(t, "after people assigned", k.wrote(), k.find(t, "ONE", "T-21"), k.find(t, "ONE", "T-2"))
		left := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == "T-1" })
		same(t, "assigned after people assigned", assigned(k, "ONE"), slices.Sorted(slices.Values(append(slices.Clone(left), "Mine to do"))))
		others := func(when string) {
			t.Helper()
			for id, user := range map[string]string{"T-1": stranger, "T-20": stranger, "T-22": robot, "Mine to do": owner} {
				if got := k.spots(t, "ONE")[id].Assignee; got != user {
					t.Errorf("%s: %s is assigned to %q, want %q, whom a person chose", when, id, got, user)
				}
			}
		}
		others("while they wait")

		c.set(free)
		pass(t, cfg)
		same(t, "assigned once nothing waits", assigned(k, "ONE"), []string{"Mine to do"})
		others("once nothing waits")
		// The person hears of no move of a card that was theirs: it is
		// taken from them first.
		order := func(id string, want ...string) {
			t.Helper()
			task, got := k.find(t, "ONE", id), []string{}
			for _, w := range k.wrote() {
				if w.Task == task.ID && (strings.HasPrefix(w.Path, "/api/task/assignee/") || strings.HasPrefix(w.Path, "/api/task/status/")) {
					got = append(got, strings.Split(w.Path, "/")[3])
				}
			}
			same(t, id+"'s writes", got, want)
		}
		order("T-6", "assignee", "status")
		quietPass(t, "nothing waits", cfg, k)

		// And assigned last, when a wait begins with a move.
		c.set(stateOf("owner", []js{rowIs("T-20", "ready", "sf-build"), rowIs("T-22", "done", ""), rowIs("T-11", "done", "")}, tryOf("T-11", "AC-1", "AC-1 try it"), tryOf("T-22", "AC-1", "AC-1 try it")))
		pass(t, cfg)
		order("T-11", "status", "assignee")
		others("when a wait begins")
		same(t, "My tasks when a wait begins", k.myTasks("ONE", owner), []string{"Mine", "T-11"})
	})

	t.Run("no account named", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		body, free, _ := waiting()
		for _, extra := range []string{"", "  assignee: \"\"\n"} {
			c, k := &canned{body: body}, newKaneo(t)
			cfg := config(t, k.srv.URL, extra, source{"one", "ONE", newAnswer(t, c).srv.URL})
			pass(t, cfg)
			for id, s := range k.spots(t, "ONE") {
				if s.Assignee != "" {
					t.Errorf("%s is assigned to %q, want nobody", id, s.Assignee)
				}
			}
			// What the card says asks for it all the same.
			if s := k.spots(t, "ONE")["T-7"]; s.Place != atReview || s.State != "done, to try" || s.Next != "try AC-2" {
				t.Errorf("with nobody named T-7's card is %+v, want in In Review, done, to try, try AC-2", s)
			}
			k.person(t, "ONE", "T-7", func(c *fkTask) { c.User = owner })
			k.person(t, "ONE", "T-20", func(c *fkTask) { c.User = owner })
			c.set(free)
			pass(t, cfg)
			for _, w := range writesTo(k.wrote(), "/api/task/assignee/") {
				t.Errorf("with no account named the bridge wrote %s", w)
			}
			same(t, "assigned by a person, with no account named", assigned(k, "ONE"), []string{"T-20", "T-7"})
		}

		// Only blanks is a mistake to say.
		k := newKaneo(t)
		_, src := answers(t, twoCards)
		if code, out := once(t, config(t, k.srv.URL, "  assignee: \"  \"\n", src)); code != 2 || !strings.Contains(out, "assignee") {
			t.Errorf("a blank assignee: exit %d, want 2 and a line that names it:\n%s", code, out)
		}
		if w := k.wrote(); len(w) != 0 {
			t.Errorf("a blank assignee: Kaneo was written: %v", w)
		}
	})

	t.Run("an account Kaneo refuses costs the assignments alone", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		body, _, ids := waiting()
		one, two, k := &canned{body: body}, &canned{body: body}, newKaneo(t)
		srcs := []source{{"one", "ONE", newAnswer(t, one).srv.URL}, {"two", "TWO", newAnswer(t, two).srv.URL}}
		cfg := config(t, k.srv.URL, "  assignee: usr_gone\n", srcs...)
		twin := newKaneo(t) // the board with nobody named
		pass(t, config(t, twin.srv.URL, "", srcs...))
		check := func(when string) {
			t.Helper()
			var refused []string
			k.edit(func() { k.refused = nil })
			code, out := once(t, cfg)
			k.edit(func() { refused = k.refused })
			if code != 1 {
				t.Errorf("%s: exited %d, want 1, for nobody is assigned", when, code)
			}
			for _, name := range []string{"one", "two"} {
				says(t, when, out, name+": nobody is assigned", "usr_gone", fkNoMember)
			}
			if n := strings.Count(out, "nobody is assigned"); n != 2 {
				t.Errorf("%s: said %d times, want once for each repository:\n%s", when, n, out)
			}
			if len(refused) != 2 {
				t.Errorf("%s: Kaneo refused %q, want one request for each repository", when, refused)
			}
			for _, key := range []string{"ONE", "TWO"} {
				sameSpots(t, when, k.spots(t, key), twin.spots(t, key))
			}
		}
		check("the first pass")
		// It moves the cards all the same. T-20 begins to wait.
		next := stateOf("owner", []js{rowIs("T-20", "building", "owner"), rowIs("T-8", "built", "sf-ship")})
		one.set(next)
		two.set(next)
		pass(t, config(t, twin.srv.URL, "", srcs...))
		check("a later pass")

		one.set(body)
		two.set(body)
		pass(t, config(t, k.srv.URL, assignOwner, srcs...))
		same(t, "assigned once the account is a member's", assigned(k, "ONE"), ids)
	})

	t.Run("a pass cut short after any of its writes, assignments and labels included", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		was := stateOf("owner", []js{rowIs("T-1", "blocked", ""), rowIs("T-2", "shipped", "merge"), rowIs("T-3", "blocked", ""), rowIs("T-4", "done", "")}, tryOf("T-4", "AC-2", "AC-2 drive it"))
		now := stateOf("owner", []js{rowIs("T-1", "ready", "sf-build"), rowIs("T-2", "done", ""), rowIs("T-3", "parked", ""), rowIs("T-4", "done", ""), rowIs("T-5", "filing", "merge")})
		want := map[string]spot{
			"T-1": {atToDo, "ready", "sf-build", "", ""}, "T-2": {atDone, "done", "none", "", ""}, "T-3": {atBacklog, "parked", "none", "", "parked"},
			"T-4": {atDone, "done", "none", "", ""}, "T-5": {atBacklog, "filing", "merge", owner, "request"},
		}
		c := &canned{}
		at := newAnswer(t, c).srv.URL
		// round is a board of the first answer, with the second to be read.
		round := func() (*fakeKaneo, string) {
			k := newKaneo(t)
			cfg := config(t, k.srv.URL, assignOwner, source{"one", "ONE", at})
			c.set(was)
			pass(t, cfg)
			c.set(now)
			k.wrote()
			return k, cfg
		}
		k, cfg := round()
		pass(t, cfg)
		sameSpots(t, "a whole pass", k.spots(t, "ONE"), want)
		writes := k.wrote()
		if len(writesTo(writes, "/api/label")) < 3 || len(writesTo(writes, "/api/task/assignee/")) != 3 {
			t.Fatalf("a whole pass wrote %v, want labels and assignees among it", writes)
		}
		for _, killed := range []bool{false, true} {
			for n := 1; n <= len(writes); n++ {
				when := fmt.Sprintf("cut at write %d of %d (%s), killed %v", n, len(writes), writes[n-1], killed)
				k, cfg := round()
				proc := make(chan *os.Process, 1)
				k.setCut(n, func() {
					if killed {
						(<-proc).Kill()
					}
				})
				if code, out := once(t, cfg, func(p *os.Process) { proc <- p }); !killed && code != 1 {
					t.Errorf("%s: exited %d, want 1:\n%s", when, code, out)
				}
				k.setCut(0, nil)
				pass(t, cfg)
				sameSpots(t, when, k.spots(t, "ONE"), want)
				quietPass(t, when, cfg, k)
			}
		}
	})
}

func TestAcceptanceT153DoneToTry(t *testing.T) {
	t.Parallel()
	t.Run("T-153 AC-3: a merged item with criteria still to try is in In Review; its State says `done, to try` and its Next step names each open criterion, as `try AC-3`; once the last is accepted, the next pass puts the card in Done, with the State `done`", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		r, k := alpha(t), newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, r.serve()).srv.URL})
		pass(t, cfg)
		is := func(when string, want spot, texts ...string) {
			t.Helper()
			if got := k.spots(t, "AA")["T-5"]; got != want {
				t.Errorf("%s: T-5's card is %+v, want %+v", when, got, want)
			}
			d := k.board(t, "AA").Cards["T-5"].Description
			for _, s := range []string{"drive it and say it feels right", "read the page aloud"} {
				if strings.Contains(d, s) != slices.Contains(texts, s) {
					t.Errorf("%s: T-5's card should hold the open criteria %q alone:\n%s", when, texts, d)
				}
			}
		}
		is("two open", spot{Place: atReview, State: "done, to try", Next: "try AC-2, try AC-3"}, "drive it and say it feels right", "read the page aloud")
		accept := func(ac string) {
			r.push("main", "", "T-5 "+ac+" tried", map[string]string{items + "T-5/tried/" + ac + ".md": "---\nverdict: accepted\nby: someone\ndate: 2026-11-26\n---\n\nIt does.\n"})
			k.wrote()
			pass(t, cfg)
			wroteOnly(t, ac+" accepted", k.wrote(), k.find(t, "AA", "T-5"))
		}
		accept("AC-2")
		is("one open", spot{Place: atReview, State: "done, to try", Next: "try AC-3"}, "read the page aloud")
		accept("AC-3")
		is("none open", spot{Place: atDone, State: "done", Next: "none"})
		// One never tried has nothing to say of it.
		if got := k.spots(t, "AA")["T-4"]; got != (spot{Place: atDone, State: "done", Next: "none"}) {
			t.Errorf("T-4's card is %+v, want in Done, done, none", got)
		}
	})

	t.Run("beside a discussion that waits for an answer", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		k := newKaneo(t)
		c := &canned{body: stateOf("self", []js{
			rowIs("T-1", "done", ""), rowIs("T-2", "done", ""), rowIs("T-3", "building", "sf-build"), rowIs("T-4", "needs-person", "person"),
			rowIs("T-5", "building", "owner"), rowIs("T-6", "blocked", ""), rowIs("T-7", "done", ""),
		}, talkOf("T-1"), talkOf("T-2"), tryOf("T-2", "AC-4", "AC-4 look"), talkOf("T-3"), askedOf("T-4"), talkOf("T-4"), talkOf("T-5"), talkOf("T-6"),
			tryOf("T-7", "AC-10", "AC-10 first in the queue"), tryOf("T-7", "AC-9", "AC-9 second"))}
		pass(t, config(t, k.srv.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL}))
		sameSpots(t, "discussions", k.spots(t, "ONE"), map[string]spot{
			"T-1": {Place: atReview, State: "done", Next: "answer"},
			"T-2": {Place: atReview, State: "done, to try", Next: "try AC-4, answer"},
			"T-3": {Place: atProgress, State: "building", Next: "answer"},
			"T-4": {Place: atProgress, State: "needs-person", Next: "person, answer"},
			"T-5": {Place: atProgress, State: "building", Next: "owner, answer"},
			"T-6": {Place: atBacklog, State: "blocked", Next: "answer", Labels: "blocked"},
			"T-7": {Place: atReview, State: "done, to try", Next: "try AC-10, try AC-9"},
		})
		if d := k.board(t, "ONE").Cards["T-1"].Description; !strings.Contains(d, "https://github.com/o/r/issues/7") {
			t.Errorf("T-1's card does not hold its discussion's link:\n%s", d)
		}
	})
}

func TestAcceptanceT153BacklogLabels(t *testing.T) {
	t.Parallel()
	// labelsAre holds each card's labels, joined.
	labelsAre := func(t *testing.T, when string, k *fakeKaneo, key string, want map[string]string) {
		t.Helper()
		got := k.spots(t, key)
		for id, w := range want {
			if got[id].Labels != w {
				t.Errorf("%s: %s has the labels %q, want %q", when, id, got[id].Labels, w)
			}
		}
	}

	t.Run("T-153 AC-4: a card in Backlog carries one label of the bridge's, `blocked`, `parked` or `request`, and loses it on the pass that takes the card out of Backlog; labels a person put on a card stay", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		r, k := alpha(t), newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, r.serve()).srv.URL})
		pass(t, cfg)
		want := map[string]string{"D-1": "", "T-1": "", "T-2": "", "T-3": "parked", "T-4": "", "T-5": "", "T-6": "blocked", "T-7": ""}
		labelsAre(t, "alpha", k, "AA", want)
		k.stick(t, "AA", "T-6", "customer")
		k.stick(t, "AA", "T-1", "customer")
		quietPass(t, "a person's labels", cfg, k)
		r.push("main", "", "T-1 done", map[string]string{items + "T-1.md": item("T-1", "the first", "done", "critical")})
		pass(t, cfg)
		if got := k.spots(t, "AA")["T-6"].Place; got != atToDo {
			t.Errorf("T-6 waits on nothing now, and its card is in %q, want To Do", got)
		}
		want["T-1"], want["T-6"] = "customer", "customer"
		labelsAre(t, "T-6 unblocked", k, "AA", want)
	})

	t.Run("each state's label, and the bridge's names alone", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		k := newKaneo(t)
		k.labels["parked"] = "#00ff00" // the workspace has it already
		c := &canned{body: stateOf("self", []js{
			rowIs("T-1", "blocked", ""), rowIs("T-2", "blocked", ""), rowIs("T-3", "parked", ""), rowIs("T-4", "filing", "merge"), rowIs("T-5", "unready", "sf-revise-item"),
			rowIs("T-6", "ready", "sf-build"), rowIs("T-7", "building", "sf-build"), rowIs("T-8", "parked", ""),
		})}
		cfg := config(t, k.srv.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL})
		pass(t, cfg)
		labelsAre(t, "one pass", k, "ONE", map[string]string{"T-1": "blocked", "T-2": "blocked", "T-3": "parked", "T-4": "request", "T-5": "request", "T-6": "", "T-7": "", "T-8": "parked"})
		k.edit(func() {
			if want := map[string]string{"blocked": "#6b7280", "request": "#6b7280", "parked": "#00ff00"}; !maps.Equal(k.labels, want) {
				t.Errorf("the workspace's labels are %v, want %v", k.labels, want)
			}
		})
		quietPass(t, "one pass", cfg, k)

		// On a person's own card no label is the bridge's; on its own
		// cards its three names are, exactly so written, and no other.
		k.own("ONE", "Mine", "to-do", "", "blocked", "request")
		k.own("ONE", "Mine too", "planned", "", "parked")
		k.stick(t, "ONE", "T-1", "customer", "Blocked")
		k.stick(t, "ONE", "T-6", "customer", "parked")
		k.stick(t, "ONE", "T-3", "request")
		k.person(t, "ONE", "T-8", func(c *fkTask) { c.Labels = nil })
		pass(t, cfg)
		wroteOnly(t, "after people's labels", k.wrote(), k.find(t, "ONE", "T-6"), k.find(t, "ONE", "T-3"), k.find(t, "ONE", "T-8"))
		mine := map[string]string{"Mine": "blocked,request", "Mine too": "parked"}
		labelsAre(t, "after people's labels", k, "ONE", mine)
		labelsAre(t, "after people's labels", k, "ONE", map[string]string{"T-1": "Blocked,blocked,customer", "T-6": "customer", "T-3": "parked", "T-8": "parked"})

		// Out of Backlog, across it, and into it.
		c.set(stateOf("self", []js{
			rowIs("T-1", "ready", "sf-build"), rowIs("T-2", "parked", ""), rowIs("T-3", "blocked", ""), rowIs("T-4", "ready", "sf-build"), rowIs("T-5", "blocked", ""),
			rowIs("T-6", "blocked", ""), rowIs("T-7", "done", ""), // T-8 is no longer listed
		}))
		// The label is gone by the time the bridge takes it off.
		k.edit(func() { k.labelGone = true })
		pass(t, cfg)
		k.edit(func() { k.labelGone = false })
		labelsAre(t, "every state changed", k, "ONE", mine)
		labelsAre(t, "every state changed", k, "ONE", map[string]string{"T-1": "Blocked,customer", "T-2": "parked", "T-3": "blocked", "T-4": "", "T-5": "blocked", "T-6": "blocked,customer", "T-7": "", "T-8": ""})
		quietPass(t, "every state changed", cfg, k)
	})

	t.Run("more labels on a page of cards than Kaneo lists at once", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		var rows []js
		for i := 1; i <= 110; i++ { // two pages of cards
			rows = append(rows, rowIs(fmt.Sprintf("T-%d", i), "blocked", ""))
		}
		c, k := &canned{body: stateOf("self", rows)}, newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL})
		pass(t, cfg)
		k.edit(func() {
			for _, t := range k.tasks { // before the bridge's, as older ones are
				t.Labels = append([]fkLabel{{k.id("lbl"), "customer", "#ff0000"}, {k.id("lbl"), "late", "#ff0000"}}, t.Labels...)
			}
		})
		quietPass(t, "330 labels", cfg, k)
		var moved []*fkTask
		for _, i := range []int{1, 95, 110} {
			rows[i-1] = rowIs(fmt.Sprintf("T-%d", i), "ready", "sf-build")
			moved = append(moved, k.find(t, "ONE", fmt.Sprintf("T-%d", i)))
		}
		c.set(stateOf("self", rows))
		pass(t, cfg)
		wroteOnly(t, "three unblocked", k.wrote(), moved...)
		labelsAre(t, "three unblocked", k, "ONE", map[string]string{"T-1": "customer,late", "T-95": "customer,late", "T-110": "customer,late", "T-94": "blocked,customer,late"})
	})

	t.Run("a label Kaneo refuses costs itself alone", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		k := newKaneo(t)
		k.noLabels = true
		c := &canned{body: stateOf("owner", []js{rowIs("T-1", "blocked", ""), rowIs("T-2", "parked", ""), rowIs("T-3", "ready", "sf-build")}, talkOf("T-1"))}
		cfg := config(t, k.srv.URL, assignOwner, source{"one", "ONE", newAnswer(t, c).srv.URL})
		refusedFor := func(when string, ids ...string) {
			t.Helper()
			code, out := once(t, cfg)
			if code != 1 {
				t.Errorf("%s: exited %d, want 1, for a label was not written", when, code)
			}
			for _, id := range ids {
				says(t, when, out, "one: "+id+"'s label was not written", fkNoLabels)
			}
		}
		refusedFor("the first pass", "T-1", "T-2")
		sameSpots(t, "the first pass", k.spots(t, "ONE"), map[string]spot{
			"T-1": {Place: atBacklog, State: "blocked", Next: "answer", Assignee: owner}, "T-2": {Place: atBacklog, State: "parked", Next: "none"}, "T-3": {Place: atToDo, State: "ready", Next: "sf-build"}})
		k.edit(func() { k.noLabels = false })
		pass(t, cfg)
		labelsAre(t, "once it may", k, "ONE", map[string]string{"T-1": "blocked", "T-2": "parked", "T-3": ""})
		// Nor does one it cannot take off keep the card where it was.
		k.edit(func() { k.noLabels = true })
		c.set(stateOf("owner", []js{rowIs("T-1", "ready", "sf-build"), rowIs("T-2", "parked", ""), rowIs("T-3", "ready", "sf-build")}))
		refusedFor("a card out of Backlog", "T-1")
		if got := k.spots(t, "ONE")["T-1"]; got != (spot{Place: atToDo, State: "ready", Next: "sf-build", Labels: "blocked"}) {
			t.Errorf("T-1's card is %+v, want moved to To Do with all but its label written", got)
		}
	})
}

func TestAcceptanceT153WhereTheBoardAsks(t *testing.T) {
	t.Parallel()
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }

	t.Run("T-153 AC-5: where accounts are listed, a listed person's own card in To Do becomes one request, and one in Backlog becomes none, however long it stays there; an item's card a listed person moves to Backlog asks once for the item to be parked, and goes back until that merges", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		const parks = "chore/dashboard-park-"
		s, k := newSteered(t, "inbox: {}\n", map[string]string{
			items + "T-1.md": item("T-1", "the first", "pending", "medium"),
			items + "T-2.md": item("T-2", "the second", "pending", "medium"),
			items + "T-3.md": item("T-3", "the third", "pending", "medium"),
			items + "T-4.md": item("T-4", "the fourth", "pending", "medium", "depends_on: [T-3]\n"),
			items + "T-5.md": item("T-5", "the fifth", "pending", "medium", "depends_on: [T-3]\n"),
			items + "T-6.md": item("T-6", "the sixth", "pending", "medium", "depends_on: [T-3]\n"),
			items + "T-7.md": item("T-7", "the seventh", "pending", "medium"),
		}), newTalk(t)
		s.build("T-2", "the second", "medium") // a branch claims it
		dash, _ := s.dashboard()
		g := newGate(t, dash)
		cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
		pass(t, cfg)
		start := map[string]string{"T-1": atToDo, "T-2": atProgress, "T-3": atToDo, "T-4": atBacklog, "T-5": atBacklog, "T-6": atBacklog, "T-7": atToDo}
		inPlaces(t, "the first pass", k.spots(t, "AA"), start)
		c := map[string]*fkTask{}
		for id := range start {
			c[id] = k.find(t, "AA", id)
		}
		k.edit(func() { // left from a board made before
			p := k.projects[0]
			p.columns = append(p.columns, &fkColumn{"col_req", "Requests", "requests", 9, false}, &fkColumn{"col_park", "Parked", "parked", 10, false})
		})

		wish := k.add("AA", owner, "to-do", "Let the till print receipts", "Says the kestrel.", ago(time.Hour))
		note := k.add("AA", owner, "planned", "Sell on Sundays", "Says the merlin.", ago(240*time.Hour))
		others := k.add("AA", stranger, "to-do", "Give it all away", "", ago(time.Hour))
		elsewhere := []*fkTask{}
		for _, col := range []string{"requests", "in-progress", "in-review", "done", "parked"} {
			elsewhere = append(elsewhere, k.add("AA", owner, col, "A card in "+col, "", ago(time.Hour)))
		}
		now := time.Now()
		k.move(c["T-1"], owner, "planned", "", now)
		k.move(c["T-2"], owner, "planned", "", now) // claimed: it cannot be
		k.move(c["T-7"], stranger, "planned", "", now)
		k.move(c["T-3"], owner, "parked", "", now) // the old column asks nothing
		k.move(c["T-4"], owner, "to-do", "", now)  // blocked: it goes back
		k.move(c["T-5"], owner, "done", "", now)   // and back again by hand
		k.move(c["T-5"], owner, "planned", "", now.Add(time.Millisecond))

		issued := func(when string, want ...*fkTask) {
			t.Helper()
			d := s.look()
			wantCount(t, when+": issues", len(d.Issues), len(want))
			wantCount(t, when+": requests made of the dashboard", len(g.asked("/request")), len(want))
			for i, w := range want {
				if i < len(d.Issues) && (!strings.Contains(d.Issues[i].Title+d.Issues[i].Body, w.Title) || !strings.Contains(d.Issues[i].Body, w.Description)) {
					t.Errorf("%s: issue %d is %q, want %q's", when, i+1, d.Issues[i].Title, w.Title)
				}
				if got := k.shown(w); got.State != "requested" || w.Status != "to-do" {
					t.Errorf("%s: %q has the State %q in %q, want requested, in to-do", when, w.Title, got.State, w.Status)
				}
			}
		}
		untouched := func(when string, cs ...*fkTask) {
			t.Helper()
			for _, c := range cs {
				if got := k.shown(c); got.State != "" || len(k.told(c)) != 0 {
					t.Errorf("%s: the card %q is no request, and has the State %q and the comments %q", when, c.Title, got.State, k.told(c))
				}
			}
		}
		var stow *fgPR
		for n := 1; n <= 3; n++ {
			tryPass(t, cfg)
			when := fmt.Sprintf("after pass %d", n)
			issued(when, wish)
			untouched(when, append(elsewhere, note)...)
			if note.Status != "planned" {
				t.Errorf("%s: the note left Backlog for %q", when, note.Status)
			}
			if got := k.shown(others); got.State != "not requested" || len(k.told(others)) != 1 {
				t.Errorf("%s: an unlisted account's card has the State %q and says %q, want not requested and once why", when, got.State, k.told(others))
			}

			spots := k.spots(t, "AA")
			for id, place := range start {
				if spots[id].Place != place {
					t.Errorf("%s: %s's card is in %q, want back in %q", when, id, spots[id].Place, place)
				}
			}
			wantCount(t, when+": branches of the dashboard's", len(s.branches("chore/")), 1)
			d := s.look()
			if len(d.PRs) != 1 || !strings.HasPrefix(d.PRs[0].Head, parks+"T-1-") {
				t.Fatalf("%s: the pull requests are %+v, want T-1's parking alone", when, d.PRs)
			}
			stow = d.PRs[0]
			wantCount(t, when+": T-1's card says its pull request is pending", tells(k.told(c["T-1"]), "pending", stow.url()), 1)
			wantCount(t, when+": T-2's card says why it was refused", tells(k.told(c["T-2"]), "not done", "claimed by"), 1)
			wantCount(t, when+": T-7's card says why it was refused", tells(k.told(c["T-7"]), "not done", stranger), 1)
			for _, id := range []string{"T-3", "T-4", "T-5", "T-6"} {
				wantCount(t, when+": comments on "+id+"'s card, which asks nothing", len(k.told(c[id])), 0)
			}
			for _, w := range g.asked("/items/") {
				if !strings.HasPrefix(w, "/items/T-1/park ") && !strings.HasPrefix(w, "/items/T-2/park ") {
					t.Errorf("%s: the dashboard was also asked for %s", when, w)
				}
			}
		}

		// Unblocked, the cards leave the Backlog the bridge, or nobody new,
		// had them in: no wish to park them.
		s.push("main", "", "T-3 done", map[string]string{items + "T-3.md": item("T-3", "the third", "done", "medium")})
		s.merge(stow)
		for range 2 {
			pass(t, cfg)
		}
		spots := k.spots(t, "AA")
		for id, place := range map[string]string{"T-1": atBacklog, "T-3": atDone, "T-4": atToDo, "T-5": atToDo, "T-6": atToDo} {
			if spots[id].Place != place {
				t.Errorf("with T-3 done and T-1's parking merged: %s's card is in %q, want %q", id, spots[id].Place, place)
			}
		}
		if got := spots["T-1"]; got.State != "parked" || got.Labels != "parked" {
			t.Errorf("with its parking merged T-1's card is %+v, want parked, with that label", got)
		}
		wantCount(t, "pull requests once the items are unblocked", len(s.look().PRs), 1)
		for _, id := range []string{"T-4", "T-5", "T-6"} {
			wantCount(t, "comments on "+id+"'s card once it is unblocked", len(k.told(c[id])), 0)
		}

		// The note becomes a request when it is moved to To Do; the wish,
		// put away and taken out again, is no second one.
		k.move(note, owner, "to-do", "", ago(30*time.Minute))
		k.move(wish, owner, "planned", "", ago(30*time.Minute))
		pass(t, cfg)
		k.move(wish, owner, "to-do", "", ago(20*time.Minute))
		pass(t, cfg)
		pass(t, cfg)
		issued("the note in To Do", wish, note)
		untouched("at the end", elsewhere...)
	})

	t.Run("no account listed", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		// The door lets GET /api/state through and nothing else.
		k := newTalk(t)
		c := &canned{body: stateOf("self", []js{rowIs("T-1", "ready", "sf-build")})}
		cfg := config(t, k.front.URL, "", source{"one", "ONE", newAnswer(t, c).srv.URL})
		pass(t, cfg)
		wish := k.add("ONE", owner, "to-do", "Let the till print receipts", "", ago(time.Hour))
		k.move(k.find(t, "ONE", "T-1"), owner, "planned", "", time.Now())
		pass(t, cfg)
		if got := k.spots(t, "ONE")["T-1"].Place; got != atToDo {
			t.Errorf("T-1's card is in %q, want back in To Do", got)
		}
		if got := k.shown(wish); got.State != "" || len(k.told(wish)) != 0 {
			t.Errorf("with nobody listed a person's own card was touched: %+v %q", got, k.told(wish))
		}
	})
}

// boardBefore is a project as the bridge left it before T-153: its eight
// columns, Kaneo's four under the names given, and its five fields. The
// returned func adds a card of the old bridge's.
func boardBefore(k *fakeKaneo, key string, names map[string]string) (add func(id, slug, state, next string)) {
	p := &fkProject{Name: "one", Slug: key}
	k.edit(func() {
		p.ID = k.id("prj")
		for i, c := range [][2]string{{"requests", "Requests"}, {"to-do", "Ready"}, {"blocked", "Blocked"}, {"in-progress", "In progress"}, {"in-review", "In review"}, {"needs-you", "Needs you"}, {"parked", "Parked"}, {"done", "Done"}} {
			name := c[1]
			if n, ok := names[c[0]]; ok {
				name = n
			}
			p.columns = append(p.columns, &fkColumn{k.id("col"), name, c[0], i, c[0] == "done"})
		}
		for _, f := range [][2]string{{"Factory id", "text"}, {"State", "text"}, {"Next step", "text"}, {"Cost", "text"}, {"Waiting since", "date"}} {
			p.fields = append(p.fields, &fkField{k.id("fld"), f[0], f[1]})
		}
		k.projects = append(k.projects, p)
	})
	return func(id, slug, state, next string) {
		k.edit(func() {
			p.lastNumber++
			v := map[string]string{}
			for i, s := range []string{id, state, next, "$0.00"} {
				v[p.fields[i].ID] = s
			}
			k.tasks = append(k.tasks, &fkTask{ID: k.id("tsk"), Project: p.ID, Title: id + " the title", Description: "Factory card: " + id, Status: slug, Priority: "medium", Number: p.lastNumber, Position: p.lastNumber, Values: v})
		})
	}
}

func TestAcceptanceT153ABoardMadeBefore(t *testing.T) {
	t.Parallel()
	t.Run("T-153 AC-6: on a project the bridge filled before this item, the first pass moves every card to its new place, makes no second card, gives the columns Kaneo made their names back unless a person renamed them, and deletes no column; a second pass with nothing changed writes nothing", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		for name, c := range map[string]struct {
			names   map[string]string // by slug, a person's
			columns []string
			renamed int
			assign  string
		}{
			"the bridge's names": {nil, []string{"Requests (requests)", "To Do (to-do)", "Blocked (blocked)", "In Progress (in-progress)", "In Review (in-review)", "Needs you (needs-you)", "Parked (parked)", "Done (done) final"}, 3, assignOwner},
			"some a person's": {map[string]string{"to-do": "READY", "in-review": "Checking", "done": "Shipped", "parked": "Ready"},
				[]string{"Requests (requests)", "READY (to-do)", "Blocked (blocked)", "In Progress (in-progress)", "Checking (in-review)", "Needs you (needs-you)", "Ready (parked)", "Shipped (done) final"}, 1, ""},
		} {
			k := newKaneo(t)
			add := boardBefore(k, "ONE", c.names)
			var rows []js
			for _, r := range []struct{ id, slug, state, next string }{
				{"T-1", "to-do", "ready", "sf-build"}, {"T-2", "blocked", "blocked", ""}, {"T-3", "in-progress", "building", "sf-build"}, {"T-4", "in-review", "shipped", "sf-ship"},
				{"T-5", "needs-you", "done", ""}, {"T-6", "parked", "parked", ""}, {"T-7", "done", "done", ""}, {"T-8", "requests", "filing", "merge"},
				{"T-9", "requests", "unready", "sf-revise-item"}, {"T-10", "needs-you", "building", "owner"}, {"D-1", "needs-you", "needs-person", "person"}, {"D-2", "in-review", "proposed", "sf-judge-owner"},
			} {
				next := r.next
				if next == "" {
					next = "none"
				}
				add(r.id, r.slug, r.state, next)
				rows = append(rows, rowIs(r.id, r.state, r.next))
			}
			add("D-9", "done", "decided", "none") // answered long ago
			// The item was renamed and raised since the last pass.
			k.person(t, "ONE", "T-4", func(c *fkTask) {
				c.Title, c.Description, c.Priority = "T-4 the old title", "Branch: feat/T-4-old\n\nFactory card: T-4", "low"
			})
			// People's own cards, wherever they stand, are theirs.
			mine := []*fkTask{k.own("ONE", "Ask about the roof", "to-do", ""), k.own("ONE", "A wish", "requests", ""), k.own("ONE", "Paint the door", "needs-you", stranger, "blocked")}
			held := map[string]string{} // each card's own id in Kaneo
			var before []fkTask
			k.edit(func() {
				for _, c := range k.tasks {
					held[c.ID] = c.Title
				}
				for _, c := range mine {
					before = append(before, *c)
				}
			})

			body := stateOf("self", rows, tryOf("T-5", "AC-2", "AC-2 drive it"), askedOf("D-1"))
			cfg := config(t, k.srv.URL, c.assign, source{"one", "ONE", newAnswer(t, &canned{body: body}).srv.URL})
			pass(t, cfg)
			ws := k.wrote()

			k.columnsAre(t, name, "ONE", c.columns...)
			if cs := writesTo(ws, "/api/column"); len(cs) != c.renamed || slices.ContainsFunc(cs, func(w fkWrite) bool { return w.Method != "PUT" || strings.Contains(w.Path, "reorder") }) {
				t.Errorf("%s: the bridge wrote the columns %v, want %d names given back and nothing else", name, cs, c.renamed)
			}
			called := func(place, slug string) string { // as the person named it
				if n, ok := c.names[slug]; ok {
					return n
				}
				return place
			}
			toDo, inProgress, inReview, done := called(atToDo, "to-do"), atProgress, called(atReview, "in-review"), called(atDone, "done")
			theirs := ""
			if c.assign != "" {
				theirs = owner
			}
			sameSpots(t, name, k.spots(t, "ONE"), map[string]spot{
				"T-1":  {toDo, "ready", "sf-build", "", ""},
				"T-2":  {atBacklog, "blocked", "none", "", "blocked"},
				"T-3":  {inProgress, "building", "sf-build", "", ""},
				"T-4":  {inReview, "shipped", "sf-ship", "", ""},
				"T-5":  {inReview, "done, to try", "try AC-2", theirs, ""},
				"T-6":  {atBacklog, "parked", "none", "", "parked"},
				"T-7":  {done, "done", "none", "", ""},
				"T-8":  {atBacklog, "filing", "merge", "", "request"},
				"T-9":  {atBacklog, "unready", "sf-revise-item", "", "request"},
				"T-10": {inProgress, "building", "owner", theirs, ""},
				"D-1":  {inProgress, "needs-person", "person", theirs, ""},
				"D-2":  {inReview, "proposed", "sf-judge-owner", "", ""},
				"D-9":  {done, "decided", "none", "", ""},

				"Ask about the roof": {toDo, "", "", "", ""},
				"A wish":             {"Requests", "", "", "", ""},
				"Paint the door":     {"Needs you", "", "", stranger, "blocked"},
			})
			k.edit(func() {
				if len(k.tasks) != len(held) {
					t.Errorf("%s: %d cards, want the %d there were", name, len(k.tasks), len(held))
				}
				for _, c := range k.tasks {
					if held[c.ID] != c.Title && held[c.ID] != "T-4 the old title" {
						t.Errorf("%s: the card %s is %q, and was %q", name, c.ID, c.Title, held[c.ID])
					}
				}
				for i, c := range mine {
					if fmt.Sprintf("%+v", *c) != fmt.Sprintf("%+v", before[i]) {
						t.Errorf("%s: a person's own card is %+v, and was %+v", name, *c, before[i])
					}
				}
			})
			if c := k.board(t, "ONE").Cards["T-4"]; c.Title != "T-4 the title" || c.Priority != "medium" || strings.Contains(c.Description, "feat/T-4-old") || !strings.HasSuffix(c.Description, "Factory card: T-4") {
				t.Errorf("%s: T-4's card is not up to date: %+v", name, c)
			}
			quietPass(t, name, cfg, k)
		}
	})
}
