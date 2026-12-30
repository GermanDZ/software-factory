package main_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// T-151's acceptance tests, written before its build from the item and its
// plan's contract. They run the bridge's binary against real factory
// dashboards on fixture repositories (or a real dashboard's answer, served
// again) and a fake Kaneo, and read the board as a person would. AC-5 is a
// person's try.

const (
	items     = "docs/work-items/"
	decisions = "docs/decisions/"
)

// alpha is a repository whose owner merges, with its run log beside it.
func alpha(t *testing.T) *repo {
	t.Helper()
	tries := func(status string) string {
		return item("T-5", "the fifth", status, "high", "acceptance:\n  - \"AC-1 works\"\n  - \"AC-2 [tried] drive it and say it feels right\"\n  - \"AC-3 [tried] read the page aloud\"\n")
	}
	r := newRepo(t, "owner", "2026-11-01T10:00:00Z", map[string]string{
		items + "T-1.md":     item("T-1", "the first", "pending", "critical"),
		items + "T-2.md":     item("T-2", "the second", "pending", "high"),
		items + "T-3.md":     item("T-3", "the third", "parked", "medium"),
		items + "T-4.md":     item("T-4", "the fourth", "done", "low"),
		items + "T-5.md":     tries("pending"),
		items + "T-6.md":     item("T-6", "the sixth", "pending", "low", "depends_on: [T-1]\n"),
		items + "T-7.md":     item("T-7", "the seventh", "pending", "medium"),
		decisions + "D-1.md": decision("D-1", "a call to judge", "proposed"),
		decisions + "D-2.md": decision("D-2", "a call made", "accepted"),
	})
	// Half past eleven at night in New York is the next day in UTC.
	r.push("main", "2026-11-20T23:30:00-05:00", "T-5 done", map[string]string{items + "T-5.md": tries("done")})
	r.push("feat/T-2-x", "", "feat(T-2): half of it", map[string]string{items + "T-2.md": item("T-2", "the second", "in-progress", "high"), "two.go": "package two\n"})
	r.ship("T-7", "the seventh", 17)
	r.runLog("T-2", 1.25, "T-4", 0.5, "T-2", 2.5, "D-1", 12.34)
	return r
}

// ship builds an item on its branch, every criterion named, and opens its
// pull request.
func (r *repo) ship(id, title string, n int) {
	r.t.Helper()
	r.push("feat/"+id+"-x", "", "feat("+id+"): all of it", map[string]string{
		items + id + ".md": item(id, title, "done", "medium"),
		"x_test.go":        "package x\n\n// " + id + " AC-1: works\n",
	})
	r.open(n, "feat/"+id+"-x")
}

// beta is a repository the factory merges itself, with no run log here. Its
// T-1 is another item than alpha's.
func beta(t *testing.T) *repo {
	t.Helper()
	d1, d2 := decision("D-1", "a call for a person", "proposed"), decision("D-2", "a call judged", "proposed")
	r := newRepo(t, "self", "2026-11-01T10:00:00Z", map[string]string{
		items + "T-1.md":     item("T-1", "beta's own first", "pending", "medium"),
		items + "T-7.md":     item("T-7", "beta's seventh", "pending", "medium"),
		decisions + "D-1.md": d1,
		decisions + "D-2.md": d2,
	})
	r.push("main", "2026-11-25T09:00:00Z", "D-1 to a person", map[string]string{decisions + "judgments/D-1.md": ownerVerdict(t, "person", d1, "It sends mail outside the repository.")})
	r.push("docs/D-2-judge", "", "docs(D-2): judged", map[string]string{decisions + "judgments/D-2.md": ownerVerdict(t, "accept", d2, "It keeps the scope.")})
	r.push("docs/T-9-file", "", "docs(T-9): file work item", map[string]string{items + "T-9.md": item("T-9", "a request", "pending", "low")})
	r.open(29, "docs/T-9-file")
	r.ship("T-7", "beta's seventh", 27)
	return r
}

var (
	alphaStates = map[string]string{"D-1": "proposed", "T-1": "ready", "T-2": "building", "T-3": "parked", "T-4": "done", "T-5": "done", "T-6": "blocked", "T-7": "shipped"}
	betaStates  = map[string]string{"D-1": "needs-person", "D-2": "judged", "T-1": "ready", "T-7": "shipped", "T-9": "filing"}

	theColumns = []string{"Requests", "Ready", "Blocked", "In progress", "In review", "Needs you", "Parked", "Done"}
)

// build starts an item: a pushed branch with work and its criterion unnamed.
func (r *repo) build(id, title, priority string) {
	r.t.Helper()
	r.push("feat/"+id+"-x", "", "feat("+id+"): begun", map[string]string{items + id + ".md": item(id, title, "in-progress", priority), strings.ToLower(id[2:]) + "x.go": "package x\n"})
}

// accept makes a decision on the base, so that it waits on nobody.
func (r *repo) accept(id, title string) {
	r.t.Helper()
	r.push("main", "", id+" accepted", map[string]string{decisions + id + ".md": decision(id, title, "accepted")})
}

// sameCards fails naming each card that differs.
func sameCards(t *testing.T, when string, got, want board) {
	t.Helper()
	for id, w := range want.Cards {
		if g, ok := got.Cards[id]; !ok {
			t.Errorf("%s: no card for %s", when, id)
		} else if g != w {
			t.Errorf("%s: %s's card is\n%+v\nwant\n%+v", when, id, g, w)
		}
	}
	for id := range got.Cards {
		if _, ok := want.Cards[id]; !ok {
			t.Errorf("%s: a card for %s, want none", when, id)
		}
	}
	if !reflect.DeepEqual(got.loose, want.loose) {
		t.Errorf("%s: the cards with no factory id are %+v, want %+v", when, got.loose, want.loose)
	}
}

func TestAcceptanceT151OnePass(t *testing.T) {
	t.Parallel()
	t.Run("T-151 AC-1: with two repositories' dashboards configured, one pass leaves in Kaneo a project for each, with a card for each item and each decision waiting on someone, in the column its state maps to, carrying its id, exact state, next step, cost and how long it has waited", func(t *testing.T) {
		bridgeBin(t)
		a, b := alpha(t).serve(), beta(t).serve()
		_, rows := apiState(t, a)
		inStates(t, rows, alphaStates)
		_, rows = apiState(t, b)
		inStates(t, rows, betaStates)
		k := newKaneo(t)
		pass(t, config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, a).srv.URL}, source{"beta", "BB", newDoor(t, b).srv.URL}))

		if len(k.projects) != 2 {
			t.Errorf("Kaneo has %d projects, want one for each of the two repositories", len(k.projects))
		}
		const none = "none"
		for _, c := range []struct {
			key, name string
			cards     map[string]card
			says      map[string][]string // in the card's description
		}{
			{"AA", "alpha", map[string]card{
				// The owner judge's, not a person's.
				"D-1": {Title: "D-1 a call to judge", Column: "In review", Priority: "no-priority", State: "proposed", Next: "sf-judge-owner", Cost: "$12.34"},
				"T-1": {Title: "T-1 the first", Column: "Ready", Priority: "urgent", State: "ready", Next: "sf-build", Cost: "$0.00"},
				"T-2": {Title: "T-2 the second", Column: "In progress", Priority: "high", State: "building", Next: "sf-build", Cost: "$3.75"},
				"T-3": {Title: "T-3 the third", Column: "Parked", Priority: "medium", State: "parked", Next: none, Cost: "$0.00"},
				"T-4": {Title: "T-4 the fourth", Column: "Done", Priority: "low", State: "done", Next: none, Cost: "$0.50"},
				// Done, and waiting for a person's tries: one card, not three.
				"T-5": {Title: "T-5 the fifth", Column: "Needs you", Priority: "high", State: "done", Next: none, Cost: "$0.00", WaitSince: "2026-11-21"},
				"T-6": {Title: "T-6 the sixth", Column: "Blocked", Priority: "low", State: "blocked", Next: none, Cost: "$0.00"},
				// alpha's owner merges.
				"T-7": {Title: "T-7 the seventh", Column: "Needs you", Priority: "medium", State: "shipped", Next: "merge", Cost: "$0.00"},
			}, map[string][]string{
				"T-2": {"feat/T-2-x"},
				"T-5": {"To try: AC-2", "drive it and say it feels right", "To try: AC-3", "read the page aloud"},
				"T-7": {"feat/T-7-x", "https://github.com/o/r/pull/17"},
			}},
			// The clone has no run log, and the factory merges.
			{"BB", "beta", map[string]card{
				"D-1": {Title: "D-1 a call for a person", Column: "Needs you", Priority: "no-priority", State: "needs-person", Next: "person", Cost: "not known", WaitSince: "2026-11-25"},
				"D-2": {Title: "D-2 a call judged", Column: "In review", Priority: "no-priority", State: "judged", Next: "merge", Cost: "not known"},
				"T-1": {Title: "T-1 beta's own first", Column: "Ready", Priority: "medium", State: "ready", Next: "sf-build", Cost: "not known"},
				"T-7": {Title: "T-7 beta's seventh", Column: "In review", Priority: "medium", State: "shipped", Next: "sf-ship", Cost: "not known"},
				"T-9": {Title: "T-9 a request", Column: "Requests", Priority: "low", State: "filing", Next: "merge", Cost: "not known"},
			}, map[string][]string{"D-1": {"It sends mail outside the repository."}, "T-9": {"https://github.com/o/r/pull/29"}}},
		} {
			got := k.board(t, c.key)
			if got.Name != c.name {
				t.Errorf("the project %s is named %q, want %q", c.key, got.Name, c.name)
			}
			if !slices.Equal(got.Columns, theColumns) {
				t.Errorf("%s's columns are %q, want %q", c.name, got.Columns, theColumns)
			}
			for id, w := range c.cards {
				g := got.Cards[id]
				for _, s := range c.says[id] {
					if !strings.Contains(g.Description, s) {
						t.Errorf("%s's %s does not say %q:\n%s", c.name, id, s, g.Description)
					}
				}
				if !strings.HasSuffix(strings.TrimSpace(g.Description), "Factory card: "+id) {
					t.Errorf("%s's %s does not end with its id:\n%s", c.name, id, g.Description)
				}
				w.FactoryID, w.Description = id, g.Description
				c.cards[id] = w
			}
			sameCards(t, c.name, got, board{Cards: c.cards})
		}
	})
}

func TestAcceptanceT151OneCardPerItem(t *testing.T) {
	t.Parallel()
	t.Run("T-151 AC-2: a second pass with nothing changed writes nothing to Kaneo; after an item moves the next pass updates that item's card and no other, and never makes a second card for an id, also when the bridge was restarted or a pass was cut short", func(t *testing.T) {
		bridgeBin(t)
		t.Run("each pass a new process", func(t *testing.T) {
			r, k := alpha(t), newKaneo(t)
			cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, r.serve()).srv.URL})
			pass(t, cfg)
			// A card a person made is not the bridge's to touch.
			p := k.projects[0]
			k.edit(func() {
				p.lastNumber++
				k.tasks = append(k.tasks, &fkTask{ID: "tsk_own", Project: p.ID, Number: p.lastNumber, Title: "Ask about the roof", Status: "to-do", Priority: "low", Values: map[string]string{}})
			})
			want := k.board(t, "AA")
			if len(want.Cards) != len(alphaStates) || len(want.loose) != 1 {
				t.Fatalf("the first pass left %d cards, want %d", len(want.Cards), len(alphaStates))
			}
			k.wrote()
			// quiet is a pass that must write nothing.
			quiet := func(when string) {
				t.Helper()
				pass(t, cfg)
				wroteOnly(t, when, k.wrote())
				sameCards(t, when, k.board(t, "AA"), want)
			}
			quiet("nothing changed")
			r.push("main", "", "docs: a note", map[string]string{"notes.md": "x\n"})
			quiet("a commit that moves no item")

			r.build("T-1", "the first", "critical")
			pass(t, cfg)
			wroteOnly(t, "T-1 begun", k.wrote(), k.find(t, "AA", "T-1"))
			moved := k.board(t, "AA")
			c := want.Cards["T-1"]
			c.Column, c.State, c.Next, c.Description = "In progress", "building", "sf-build", moved.Cards["T-1"].Description
			want.Cards["T-1"] = c
			sameCards(t, "T-1 begun", moved, want)
			quiet("after T-1 began")

			// A decision that waits on nobody leaves the answer: its card
			// is done, with the cost it had.
			r.accept("D-1", "a call to judge")
			pass(t, cfg)
			wroteOnly(t, "D-1 accepted", k.wrote(), k.find(t, "AA", "D-1"))
			moved = k.board(t, "AA")
			c = want.Cards["D-1"]
			c.Column, c.State, c.Next, c.Description = "Done", "decided", "none", moved.Cards["D-1"].Description
			want.Cards["D-1"] = c
			sameCards(t, "D-1 accepted", moved, want)
			quiet("after D-1 was accepted")

			// A person cleared the id's field: the card is found all the same.
			lost := k.find(t, "AA", "T-4")
			k.edit(func() {
				for _, d := range p.fields {
					if d.Name == "Factory id" {
						lost.Values[d.ID] = ""
					}
				}
			})
			pass(t, cfg)
			wroteOnly(t, "T-4's id cleared", k.wrote(), lost)
			sameCards(t, "T-4's id cleared", k.board(t, "AA"), want)
			quiet("after T-4's id was cleared")

			// A person duplicated a card in Kaneo, fields and all: the first
			// stays the item's, and the copy is left alone and named.
			first := k.find(t, "AA", "T-2")
			before := *first
			copied := *first
			copied.ID, copied.Number, copied.Values = "tsk_copy", 999, map[string]string{}
			for f, v := range first.Values {
				copied.Values[f] = v
			}
			k.edit(func() { k.tasks = append([]*fkTask{&copied}, k.tasks...) })
			r.ship("T-2", "the second", 12)
			if _, out := once(t, cfg); !strings.Contains(out, "T-2") {
				t.Errorf("the bridge does not say T-2 has two cards:\n%s", out)
			}
			wroteOnly(t, "T-2 shipped with a copied card", k.wrote(), first)
			if copied.Status != before.Status || first.Status == before.Status {
				t.Errorf("T-2's own card is in %q and its copy in %q; want the first moved from %q and the copy left", first.Status, copied.Status, before.Status)
			}
		})

		t.Run("more cards than a page of Kaneo's holds", func(t *testing.T) {
			const n = 230
			files := map[string]string{}
			for i := 1; i <= n; i++ {
				id := fmt.Sprintf("T-%d", i)
				files[items+id+".md"] = item(id, "number "+id, "done", "low")
			}
			files[items+"T-1.md"] = item("T-1", "number T-1", "pending", "low")
			files[items+"T-230.md"] = item("T-230", "number T-230", "pending", "low")
			r, k := newRepo(t, "self", "2026-11-01T10:00:00Z", files), newKaneo(t)
			cfg := config(t, k.srv.URL, "", source{"big", "BIG", newDoor(t, r.serve()).srv.URL})
			pass(t, cfg)
			k.wrote()
			want := k.board(t, "BIG")
			if len(want.Cards) != n {
				t.Fatalf("%d cards, want %d", len(want.Cards), n)
			}
			pass(t, cfg)
			wroteOnly(t, "nothing changed", k.wrote())
			for _, id := range []string{"T-1", "T-230"} {
				r.build(id, "number "+id, "low")
				pass(t, cfg)
				wroteOnly(t, id+" begun", k.wrote(), k.find(t, "BIG", id))
				if got := k.board(t, "BIG"); len(got.Cards) != n || got.Cards[id].Column != "In progress" {
					t.Errorf("%s begun: %d cards and it is in %q, want %d and In progress", id, len(got.Cards), got.Cards[id].Column, n)
				}
			}
		})

		t.Run("a pass cut short after any of its writes", func(t *testing.T) {
			body, rows := apiState(t, beta(t).serve())
			inStates(t, rows, betaStates)
			answer := &canned{body: body}
			d := newAnswer(t, answer)
			whole := newKaneo(t)
			pass(t, config(t, whole.srv.URL, "", source{"beta", "BB", d.srv.URL}))
			want, writes := whole.board(t, "BB"), whole.wrote()
			if len(want.Cards) != len(betaStates) {
				t.Fatalf("a whole pass left %d cards, want %d", len(want.Cards), len(betaStates))
			}
			// Kaneo stores the write and its answer never comes: the
			// connection dropped, or the bridge killed just then.
			for _, killed := range []bool{false, true} {
				for n := 1; n <= len(writes); n++ {
					when := fmt.Sprintf("cut at write %d of %d (%s %s), killed %v", n, len(writes), writes[n-1].Method, writes[n-1].Path, killed)
					k := newKaneo(t)
					cfg := config(t, k.srv.URL, "", source{"beta", "BB", d.srv.URL})
					proc := make(chan *os.Process, 1)
					k.setCut(n, func() {
						if killed {
							(<-proc).Kill()
						}
					})
					code, out := once(t, cfg, func(p *os.Process) { proc <- p })
					if !killed && code != 1 {
						t.Errorf("%s: exited %d, want 1, for beta is not up to date:\n%s", when, code, out)
					}
					k.setCut(0, nil)
					pass(t, cfg)
					got := k.board(t, "BB")
					if !slices.Equal(got.Columns, want.Columns) {
						t.Errorf("%s: the next pass left the columns %q, want %q", when, got.Columns, want.Columns)
					}
					if g, w := len(k.projects[0].fields), len(whole.projects[0].fields); g != w {
						t.Errorf("%s: the next pass left %d fields, want %d", when, g, w)
					}
					sameCards(t, when, got, want)
					k.wrote()
					pass(t, cfg)
					wroteOnly(t, when+", the pass after", k.wrote())
				}
			}
		})
	})
}

func TestAcceptanceT151DraggedCard(t *testing.T) {
	t.Parallel()
	t.Run("T-151 AC-3: a card a person dragged to another column is back in its state's column after the next pass, and the repository has no new commit, branch, issue or pull request", func(t *testing.T) {
		bridgeBin(t)
		r, k := alpha(t), newKaneo(t)
		cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, r.serve()).srv.URL})
		pass(t, cfg)
		want, held := k.board(t, "AA"), r.holds()
		if len(want.Cards) != len(alphaStates) {
			t.Fatalf("the first pass left %d cards, want %d", len(want.Cards), len(alphaStates))
		}
		k.wrote()

		p := k.projects[0]
		k.edit(func() { p.columns = append(p.columns, &fkColumn{"col_own", "Later", "later", 99, false}) })
		var dragged []*fkTask
		for id, to := range map[string]string{
			"T-1": "done", "T-4": "to-do", "T-5": "done", "T-7": "in-progress",
			"T-2": "later",                      // a column of the person's own
			"T-3": "archived", "T-6": "planned", // Kaneo's lists off the board
		} {
			c := k.find(t, "AA", id)
			k.edit(func() { c.Status = to })
			dragged = append(dragged, c)
		}
		pass(t, cfg)
		ws := k.wrote()
		wroteOnly(t, "after the drags", ws, dragged...) // D-1's card was not dragged
		for _, w := range ws {
			var in map[string]any
			if err := json.Unmarshal([]byte(w.Body), &in); err != nil || len(in) != 1 || in["status"] == nil {
				t.Errorf("a dragged card differs in its column alone, and the bridge wrote %s", w)
			}
		}
		got := k.board(t, "AA")
		sameCards(t, "after the drags", got, want)
		if !slices.Contains(got.Columns, "Later") {
			t.Errorf("the person's own column is gone: %q", got.Columns)
		}
		if now := r.holds(); now != held {
			t.Errorf("the repository changed. Before:\n%s\nafter:\n%s", held, now)
		}
		if !strings.HasSuffix(held, "gh writes: ") {
			t.Errorf("the first pass wrote to the forge: %s", held)
		}
		pass(t, cfg)
		wroteOnly(t, "the pass after", k.wrote())
	})
}

// says fails unless a line of out holds every part, whatever their case.
func says(t *testing.T, when, out string, parts ...string) {
	t.Helper()
	for _, l := range strings.Split(strings.ToLower(out), "\n") {
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(l, strings.ToLower(p)) }) {
			return
		}
	}
	t.Errorf("%s: no line of the bridge's names %q:\n%s", when, parts, out)
}

func TestAcceptanceT151NoAnswer(t *testing.T) {
	t.Parallel()
	t.Run("T-151 AC-4: when one repository's dashboard, or Kaneo, does not answer, the bridge says which, leaves that repository's cards as they are, goes on with the others, and catches up on a later pass", func(t *testing.T) {
		bridgeBin(t)
		ra, rb := alpha(t), beta(t)
		da, db := ra.serve(), rb.serve()
		a1, rows := apiState(t, da)
		inStates(t, rows, alphaStates)
		b1, _ := apiState(t, db)

		t.Run("the loop outlives both", func(t *testing.T) {
			k, a, b := newKaneo(t), newDoor(t, da), newDoor(t, db)
			cfg := config(t, k.srv.URL, "interval: 1s\n", source{"alpha", "AA", a.srv.URL}, source{"beta", "BB", b.srv.URL})
			cmd, errs := bridge(t, cfg)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			ended := make(chan struct{})
			go func() { cmd.Wait(); close(ended) }()
			t.Cleanup(func() { cmd.Process.Kill(); <-ended })
			alive := func() {
				t.Helper()
				select {
				case <-ended:
					t.Fatalf("the loop ended (%v):\n%s", cmd.ProcessState, errs)
				default:
				}
			}
			// state is the State on a card, "" while there is none.
			state := func(key, id string) string {
				alive()
				k.mu.Lock()
				defer k.mu.Unlock()
				for _, c := range k.tasks {
					if p := k.project(c.Project); p.Slug == key && strings.HasPrefix(c.Title, id+" ") {
						return k.cardOf(p, c).State
					}
				}
				return ""
			}
			eventually(t, "the loop had not filled both projects", func() bool {
				alive()
				k.mu.Lock()
				defer k.mu.Unlock()
				return len(k.tasks) == len(alphaStates)+len(betaStates)
			})

			before := k.board(t, "AA")
			a.shut(hangUp)
			ra.build("T-1", "the first", "critical")
			rb.build("T-1", "beta's own first", "medium")
			eventually(t, "beta's T-1 had not moved while alpha did not answer", func() bool { return state("BB", "T-1") == "building" })
			eventually(t, "the bridge had not named alpha", func() bool { alive(); return strings.Contains(errs.String(), "alpha") })
			sameCards(t, "alpha does not answer", k.board(t, "AA"), before)
			a.shut(nil)
			eventually(t, "alpha's T-1 had not moved once it answered again", func() bool { return state("AA", "T-1") == "building" })

			k.setDown(hangUp)
			ra.accept("D-1", "a call to judge")
			rb.accept("D-1", "a call for a person")
			eventually(t, "the bridge had not named Kaneo", func() bool {
				alive()
				return strings.Contains(strings.ToLower(errs.String()), "kaneo") && strings.Contains(errs.String(), k.srv.URL)
			})
			k.setDown(nil)
			eventually(t, "the board had not caught up once Kaneo answered again", func() bool { return state("AA", "D-1") == "decided" && state("BB", "D-1") == "decided" })
			if a, b := k.board(t, "AA"), k.board(t, "BB"); len(a.Cards) != len(alphaStates) || len(b.Cards) != len(betaStates) {
				t.Errorf("the board ends with %d and %d cards, want %d and %d", len(a.Cards), len(b.Cards), len(alphaStates), len(betaStates))
			}
			cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-ended:
			case <-time.After(30 * time.Second):
				t.Error("the loop had not ended 30 seconds after SIGTERM")
			}
		})

		// The loop moved an item in each: the same real answers, before and
		// after, served again for every way of not answering.
		a2, rows := apiState(t, da)
		if rows["T-1"].State != "building" {
			t.Fatalf("the fixture's T-1 reads %q", rows["T-1"].State)
		}
		b2, _ := apiState(t, db)
		answer := func(code int, header, body string) http.HandlerFunc {
			return func(w http.ResponseWriter, _ *http.Request) {
				if n, v, ok := strings.Cut(header, ": "); ok {
					w.Header().Set(n, v)
				}
				w.WriteHeader(code)
				w.Write([]byte(body))
			}
		}
		// both is a board that holds the first answers, with the second
		// ones waiting to be read.
		type both struct {
			k            *fakeKaneo
			a            *door
			cfg          string
			wasA, wasB   board
			repos        []source
			doneA, doneB func(when string)
		}
		setup := func(t *testing.T) *both {
			t.Helper()
			ca, cb := &canned{body: a1}, &canned{body: b1}
			s := &both{k: newKaneo(t), a: newAnswer(t, ca)}
			s.repos = []source{{"alpha", "AA", s.a.srv.URL}, {"beta", "BB", newAnswer(t, cb).srv.URL}}
			s.cfg = config(t, s.k.srv.URL, "timeout: 5s\n", s.repos...)
			pass(t, s.cfg)
			s.wasA, s.wasB = s.k.board(t, "AA"), s.k.board(t, "BB")
			if len(s.wasA.Cards) != len(alphaStates) || len(s.wasB.Cards) != len(betaStates) {
				t.Fatalf("the first pass left %d and %d cards", len(s.wasA.Cards), len(s.wasB.Cards))
			}
			s.k.wrote()
			ca.set(a2)
			cb.set(b2)
			moved := func(key string, was board) func(string) {
				return func(when string) {
					t.Helper()
					now := s.k.board(t, key)
					if c, d := now.Cards["T-1"], now.Cards["D-1"]; c.Column != "In progress" || c.State != "building" || d.Column != "Done" || d.State != "decided" || len(now.Cards) != len(was.Cards) {
						t.Errorf("%s: %s did not catch up: T-1 %+v, D-1 %+v, %d cards", when, key, c, d, len(now.Cards))
					}
				}
			}
			s.doneA, s.doneB = moved("AA", s.wasA), moved("BB", s.wasB)
			return s
		}

		for name, no := range map[string]http.HandlerFunc{
			"drops the connection": hangUp,
			"answers 500":          answer(500, "Content-Type: application/json", "{}"), // read, it would empty the board
			"answers 403":          answer(403, "Content-Type: application/json", "{}"),
			"answers a page":       answer(200, "Content-Type: text/html", "<!doctype html><p>Sign in</p>"),
			"answers half":         answer(200, "Content-Type: application/json", string(a2[:len(a2)/2])),
			"hangs":                func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() },
			"is not running":       nil,
		} {
			t.Run("a dashboard that "+name, func(t *testing.T) {
				t.Parallel()
				s := setup(t)
				cfg, at := s.cfg, s.a.srv.URL
				if no != nil {
					s.a.shut(no)
				} else {
					gone := httptest.NewServer(http.NotFoundHandler())
					at = gone.URL
					gone.Close()
					cfg = config(t, s.k.srv.URL, "timeout: 5s\n", source{"alpha", "AA", at}, s.repos[1])
				}
				code, out := once(t, cfg)
				if code != 1 {
					t.Errorf("exited %d, want 1, for alpha is not up to date", code)
				}
				says(t, name, out, "alpha", at)
				for _, l := range strings.Split(out, "\n") {
					if strings.Contains(l, "did not answer") && !strings.Contains(l, "alpha") {
						t.Errorf("only alpha did not answer, and the bridge says: %s", l)
					}
				}
				sameCards(t, "alpha "+name, s.k.board(t, "AA"), s.wasA)
				for _, w := range s.k.wrote() {
					if s.k.project(w.Project).Slug == "AA" {
						t.Errorf("alpha's project was written: %s", w)
					}
				}
				s.doneB("alpha " + name)
				s.a.shut(nil)
				pass(t, s.cfg)
				s.doneA("alpha answers again")
			})
		}

		for name, no := range map[string]http.HandlerFunc{
			"drops the connection": hangUp,
			"answers 503":          answer(503, "", `{"message":"Service Unavailable"}`),
			"answers 401":          answer(401, "", `{"message":"Unauthorized"}`),
			"answers 429":          answer(429, "", `{"message":"Too many requests"}`), // and not until when
		} {
			t.Run("Kaneo "+name, func(t *testing.T) {
				t.Parallel()
				s := setup(t)
				s.k.setDown(no)
				code, out := once(t, s.cfg)
				if code != 1 {
					t.Errorf("exited %d, want 1, for neither repository is up to date", code)
				}
				says(t, name, out, "kaneo", s.k.srv.URL)
				s.k.setDown(nil)
				sameCards(t, "Kaneo "+name, s.k.board(t, "AA"), s.wasA)
				sameCards(t, "Kaneo "+name, s.k.board(t, "BB"), s.wasB)
				pass(t, s.cfg)
				s.doneA("Kaneo answers again")
				s.doneB("Kaneo answers again")
			})
		}

		t.Run("Kaneo asks to wait a second", func(t *testing.T) {
			t.Parallel()
			s := setup(t)
			var from time.Time
			s.k.setDown(func(w http.ResponseWriter, r *http.Request) {
				from = time.Now()
				s.k.setDown(nil)
				answer(429, "Retry-After: 1", `{"message":"Too many requests"}`)(w, r)
			})
			pass(t, s.cfg)
			if d := time.Since(from); d < time.Second {
				t.Errorf("the pass ended %s after Kaneo asked it to wait a second", d)
			}
			s.doneA("after the wait")
			s.doneB("after the wait")
		})
	})
}

func TestAcceptanceT151CostNotKnown(t *testing.T) {
	t.Parallel()
	t.Run("T-151 AC-6: for a repository whose clone beside the bridge holds no run log, every card says its cost is not known, and none says 0; once a run log is there, the next pass gives each card the cost /api/state gives", func(t *testing.T) {
		bridgeBin(t)
		r, k := beta(t), newKaneo(t)
		at := r.serve()
		cfg := config(t, k.srv.URL, "", source{"beta", "BB", newDoor(t, at).srv.URL})
		unknown := func(when string) board {
			t.Helper()
			pass(t, cfg)
			b := k.board(t, "BB")
			if len(b.Cards) != len(betaStates) {
				t.Fatalf("%s: %d cards, want %d", when, len(b.Cards), len(betaStates))
			}
			for id, c := range b.Cards {
				if c.Cost != "not known" {
					t.Errorf("%s: %s's cost says %q, want not known", when, id, c.Cost)
				}
			}
			return b
		}
		unknown("no run log")
		put(t, r.dir, ".git/factory/runs.jsonl", "")
		want := unknown("a run log with no line")
		k.wrote()

		r.runLog("T-1", 1.5, "D-1", 0.126, "T-1", 2)
		pass(t, cfg)
		_, rows := apiState(t, at)
		inStates(t, rows, betaStates)
		var all []*fkTask
		for id, c := range want.Cards {
			c.Cost = map[string]string{"T-1": "$3.50", "D-1": "$0.13"}[id]
			if c.Cost == "" {
				c.Cost = "$0.00" // the log is there and holds no session of it
			}
			if says := fmt.Sprintf("$%.2f", *rows[id].Cost); says != c.Cost {
				t.Fatalf("the fixture's /api/state gives %s %s, want %s", id, says, c.Cost)
			}
			want.Cards[id] = c
			all = append(all, k.find(t, "BB", id))
		}
		wroteOnly(t, "the run log copied in", k.wrote(), all...)
		sameCards(t, "the run log copied in", k.board(t, "BB"), want)
	})
}
