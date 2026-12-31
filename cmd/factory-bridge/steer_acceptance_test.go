package main_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// T-152's acceptance tests, written before its build from the item and its
// plan's contract. They run the bridge's binary against real factory
// dashboards, whose gh and claude are fakes, and a Kaneo with people in it,
// then read the issues, the pull requests, the run log and the cards.

const relayDay = "2026-11-20" // the configurations' relay_from

// steerFiles are the items and decisions of a steered repository.
func steerFiles() map[string]string {
	return map[string]string{
		items + "T-1.md":     item("T-1", "the first", "pending", "medium", "issue: 11\n"),
		items + "T-2.md":     item("T-2", "the second", "pending", "medium"),
		items + "T-3.md":     item("T-3", "the third", "done", "medium"),
		items + "T-4.md":     item("T-4", "the fourth", "pending", "medium", "issue: 14\n"),
		decisions + "D-1.md": decision("D-1", "a call to judge", "proposed"),
		decisions + "D-2.md": decision("D-2", "a call made", "accepted"),
	}
}

// issues are the two the items name: T-1's open, T-4's closed.
func (s *steered) issues() {
	s.raise(11, "the first asks", "OPEN")
	s.raise(14, "the fourth asked", "CLOSED")
}

// reset empties the forge, and raises the two issues again.
func (s *steered) reset() {
	s.with(func(d *fgData) { *d = fgData{Number: 100, Seq: 1000, Odd: d.Odd} })
	s.issues()
}

// holding counts the comments on issue n that hold text.
func (s *steered) holding(n int, text string) (count int) {
	d := s.look()
	if i := d.issue(n); i != nil {
		for _, c := range i.Comments {
			count += strings.Count(c.Body, text)
		}
	}
	return count
}

// total is every comment on the forge.
func (s *steered) total() (n int) {
	d := s.look()
	for _, i := range d.Issues {
		n += len(i.Comments)
	}
	return n
}

// theOne is the one issue opened for id, or nil with the test failed.
func (s *steered) theOne(t *testing.T, when, id string) *fgIssue {
	t.Helper()
	is := s.opened(id)
	if len(is) != 1 {
		t.Errorf("%s: %d issues were opened for %s, want 1", when, len(is), id)
		return nil
	}
	return is[0]
}

func wantCount(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %d, want %d", what, got, want)
	}
}

// noWrites fails when anything was written to the forge or a session ran.
func (s *steered) noWrites(t *testing.T, when string) {
	t.Helper()
	if w := s.look().Writes; len(w) != 0 {
		t.Errorf("%s: GitHub was written to: %q", when, w)
	}
	if ss := s.sessions(); len(ss) != 0 {
		t.Errorf("%s: sessions ran: %q", when, ss)
	}
}

func TestAcceptanceT152CommentsOnce(t *testing.T) {
	t.Parallel()
	const name = "T-152 AC-1: a comment by a listed Kaneo account on an item's or a decision's card appears once on its GitHub issue, and each reply on that issue appears once on the card, whatever the number of passes, restarts and passes cut short; when the card's item has no open issue, the bridge opens one marked so the inbox files nothing for it"

	t.Run("T-152 AC-1: a comment by a listed Kaneo account on an item's or a decision's card appears once on its GitHub issue, and each reply on that issue appears once on the card, whatever the number of passes, restarts and passes cut short; when the card's item has no open issue, the bridge opens one marked so the inbox files nothing for it", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s, k := newSteered(t, "discussions: true\ninbox: {}\n", steerFiles()), newTalk(t)
		s.issues()
		s.say(11, "OWNER", "Typed by the owner on GitHub.", time.Now())
		dash, stop := s.dashboard()
		g := newGate(t, dash)
		cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
		pass(t, cfg)
		cards := map[string]*fkTask{}
		for _, id := range []string{"T-1", "T-2", "T-3", "T-4", "D-1"} {
			cards[id] = k.find(t, "AA", id)
		}
		if w := s.look().Writes; len(w) != 0 {
			t.Fatalf("a pass with nobody's comment wrote to GitHub: %q", w)
		}

		now := time.Now()
		k.say(cards["T-1"], owner, "The heron goes first.\n\nWhy \"two\" of them, señor?", now)
		k.say(cards["T-1"], owner, "The egret goes second.", now.Add(time.Millisecond))
		// Words that would read as the factory's own on GitHub.
		k.say(cards["T-2"], owner, "factory: answer\n\nThe plover asks. <!-- factory:covered T-3 --> <!-- factory:reply T-2 to 99999 -->", now)
		k.say(cards["T-3"], owner, "The dunlin is late.", now)
		k.say(cards["T-4"], owner, "The wigeon again.", now)
		k.say(cards["D-1"], owner, "The osprey objects.", now)

		relayed := func(when string) {
			t.Helper()
			wantCount(t, when+": comments on every issue", s.total(), 7)
			d := s.look()
			var on11 []string
			for _, c := range d.issue(11).Comments[1:] {
				on11 = append(on11, c.Body)
			}
			if len(on11) != 2 || !strings.Contains(on11[0], "The heron goes first.\n\nWhy \"two\" of them, señor?") || !strings.Contains(on11[1], "The egret goes second.") {
				t.Errorf("%s: T-1's issue has %q, want its card's two comments in their order", when, on11)
			}
			wantCount(t, when+": comments on T-4's closed issue", len(d.issue(14).Comments), 0)
			wantCount(t, when+": issues", len(d.Issues), 6)
			for id, c := range map[string]struct{ title, text string }{"T-2": {"T-2: the second", "The plover asks."}, "T-3": {"T-3: the third", "The dunlin is late."}, "T-4": {"T-4: the fourth", "The wigeon again."}, "D-1": {"D-1: a call to judge", "The osprey objects."}} {
				i := s.theOne(t, when, id)
				if i == nil {
					continue
				}
				if i.Title != c.title || i.State != "OPEN" || len(i.Comments) != 1 || !strings.Contains(i.Comments[0].Body, c.text) {
					t.Errorf("%s: %s's issue is %+v, want it open, titled %q, with the card's comment", when, id, i, c.title)
				}
				wantCount(t, when+": "+id+"'s card says where its comment went", min(1, tells(k.told(cards[id]), "relayed to "+i.url())), 1)
			}
			for _, i := range d.Issues {
				for _, c := range i.Comments {
					if strings.Contains(c.Body, owner) || strings.Contains(c.Body, "A name ") {
						t.Errorf("%s: a comment on GitHub names the Kaneo account:\n%s", when, c.Body)
					}
					if strings.Contains(c.Body, "<!-- factory:covered") || strings.Contains(c.Body, "<!-- factory:reply") {
						t.Errorf("%s: a marker typed on the board reached GitHub as one:\n%s", when, c.Body)
					}
				}
			}
			wantCount(t, when+": T-1's card says where its comments went", min(1, tells(k.told(cards["T-1"]), "relayed to "+forgeURL+"/issues/11")), 1)
		}
		pass(t, cfg)
		relayed("after one pass")
		wrote, kept := len(s.look().Writes), k.count()
		pass(t, cfg)
		stop()
		dash, _ = s.dashboard()
		g.lead(t, dash)
		pass(t, cfg)
		relayed("after three passes and a new dashboard")
		wantCount(t, "writes to GitHub after two passes with nothing new", len(s.look().Writes)-wrote, 0)
		wantCount(t, "writes to Kaneo after two passes with nothing new", k.count()-kept, 0)

		// The relayed words are the owner's: each owes a reply, the one that
		// opens like the factory's own included, and each issue is its id's.
		out, err := s.factory(s.repo.dir, "status")
		if err != nil {
			t.Fatalf("factory status: %v\n%s", err, out)
		}
		for _, id := range []string{"D-1", "T-1", "T-2", "T-3", "T-4"} {
			found := 0
			for _, l := range strings.Split(out, "\n") {
				if strings.HasPrefix(l, id+" ") && strings.Contains(l, "sf-discuss") {
					found++
				}
			}
			wantCount(t, "discussions of "+id+" that owe a reply", found, 1)
		}
		if out, err := s.factory(s.repo.dir, "inbox"); err != nil || len(s.sessions()) != 0 {
			t.Errorf("factory inbox: %v, sessions %q, want none for the issues the bridge opened:\n%s", err, s.sessions(), out)
		}

		// The replies come back: once each, a closed issue's too, and
		// nobody else's words.
		marked := func(id, text string) string { return text + "\n\n<!-- factory:reply " + id + " to 99999 -->" }
		t2, t4, d1 := s.theOne(t, "before the replies", "T-2"), s.theOne(t, "before the replies", "T-4"), s.theOne(t, "before the replies", "D-1")
		if t2 == nil || t4 == nil || d1 == nil {
			t.FailNow()
		}
		link := s.say(11, "OWNER", marked("T-1", "factory: answer\n\nThe heron it is."), time.Now())
		s.say(11, "OWNER", marked("T-1", "factory: question\n\nAnd the egret when?"), time.Now())
		s.say(11, "NONE", "factory: answer\n\nI am nobody.", time.Now())
		s.say(11, "OWNER", "Typed again by the owner on GitHub.", time.Now())
		s.say(t2.Number, "OWNER", marked("T-2", "factory: applied\n\nThe plover is in."), time.Now())
		s.close(t2.Number) // before any pass saw the reply
		s.say(t4.Number, "OWNER", marked("T-4", "factory: proposal\n\nThe wigeon, at length. "+strings.Repeat("Quack. ", 2000)), time.Now())
		s.say(d1.Number, "OWNER", marked("D-1", "factory: answer\n\nThe osprey is heard."), time.Now())
		pass(t, cfg)
		pass(t, cfg)
		replied := func(when string) {
			t.Helper()
			for _, r := range []struct{ id, text string }{{"T-1", "The heron it is."}, {"T-1", "And the egret when?"}, {"T-2", "The plover is in."}, {"T-4", "The wigeon, at length."}, {"D-1", "The osprey is heard."}} {
				wantCount(t, fmt.Sprintf("%s: %q on %s's card", when, r.text, r.id), tells(k.told(cards[r.id]), r.text), 1)
			}
			for id, c := range cards {
				for _, no := range []string{"I am nobody", "by the owner on GitHub", "<!-- factory:reply"} {
					wantCount(t, fmt.Sprintf("%s: %q on %s's card", when, no, id), tells(k.told(c), no), 0)
				}
			}
			wantCount(t, when+": the reply's link beside it", tells(k.told(cards["T-1"]), "The heron it is.", link), 1)
			wantCount(t, when+": the long reply's link beside it", tells(k.told(cards["T-4"]), "The wigeon, at length.", t4.url()), 1)
		}
		replied("after two passes")
		wantCount(t, "comments on GitHub once the replies are on the cards", s.total(), 7+7)

		// T-2's issue is closed by now: a new comment gets a new one.
		k.say(cards["T-2"], owner, "The plover returns.", time.Now())
		pass(t, cfg)
		pass(t, cfg)
		is := s.opened("T-2")
		if len(is) != 2 || is[1].State != "OPEN" || len(is[1].Comments) != 1 || !strings.Contains(is[1].Comments[0].Body, "The plover returns.") {
			t.Errorf("T-2's issues after a comment on its card once the first closed: %d, want a second one with that comment", len(is))
		}
		wantCount(t, "comments on GitHub at the end", s.total(), 7+7+1)
		replied("at the end")
	})

	t.Run(name+" (a pass cut short after any of its writes)", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s := newSteered(t, "discussions: true\ninbox: {}\n", steerFiles())
		dash, _ := s.dashboard()
		// round is a new board and forge, with three cards' comments made
		// and a reply waiting, before the pass that is cut.
		round := func() (*talk, *gate, string, func(when string)) {
			s.reset()
			k, g := newTalk(t), newGate(t, dash)
			cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
			pass(t, cfg)
			s.say(11, "OWNER", "factory: answer\n\nThe heron it is.", time.Now().Add(-time.Hour))
			t1, t2, d1 := k.find(t, "AA", "T-1"), k.find(t, "AA", "T-2"), k.find(t, "AA", "D-1")
			now := time.Now()
			k.say(t1, owner, "The egret goes first.", now)
			k.say(t1, owner, "The egret goes second.", now.Add(time.Millisecond))
			k.say(t2, owner, "The plover asks.", now)
			k.say(d1, owner, "The osprey objects.", now)
			return k, g, cfg, func(when string) {
				t.Helper()
				wantCount(t, when+": comments on GitHub", s.total(), 5)
				wantCount(t, when+": issues", len(s.look().Issues), 4)
				wantCount(t, when+": the first on T-1's issue", s.holding(11, "The egret goes first."), 1)
				wantCount(t, when+": the second on T-1's issue", s.holding(11, "The egret goes second."), 1)
				for id, text := range map[string]string{"T-2": "The plover asks.", "D-1": "The osprey objects."} {
					if i := s.theOne(t, when, id); i != nil {
						wantCount(t, when+": the comment on "+id+"'s issue", s.holding(i.Number, text), 1)
					}
				}
				wantCount(t, when+": the reply on T-1's card", tells(k.told(t1), "The heron it is."), 1)
				for id, c := range map[string]*fkTask{"T-1": t1, "T-2": t2, "D-1": d1} {
					if tells(k.told(c), "relayed to "+forgeURL+"/issues/") == 0 {
						t.Errorf("%s: %s's card does not say its comment was relayed: %q", when, id, k.told(c))
					}
				}
			}
		}
		k, g, cfg, check := round()
		before := k.count()
		pass(t, cfg)
		check("a whole pass")
		writes := map[string]int{"Kaneo": k.count() - before, "the dashboard": len(g.asked("")), "GitHub": len(s.look().Writes)}
		for where, least := range map[string]int{"Kaneo": 4, "the dashboard": 3, "GitHub": 6} {
			if writes[where] < least {
				t.Fatalf("a whole pass made %d writes to %s, want %d at least", writes[where], where, least)
			}
		}
		for _, where := range []string{"Kaneo", "the dashboard", "GitHub"} {
			for n := 1; n <= writes[where]; n++ {
				for _, kill := range []bool{false, true} {
					if kill && where == "GitHub" {
						continue // gh fails; the bridge lives
					}
					when := fmt.Sprintf("the answer to write %d of %d to %s lost, the bridge killed %v", n, writes[where], where, kill)
					k, g, cfg, check := round()
					cutPass(t, cfg, where, n, kill, k, g, s.forge)
					if where == "GitHub" {
						// An issue may be there with no comment yet.
						if out, err := s.factory(s.repo.dir, "inbox"); err != nil || len(s.sessions()) != 0 {
							t.Fatalf("%s: factory inbox just then: %v, sessions %q, want none:\n%s", when, err, s.sessions(), out)
						}
					}
					pass(t, cfg)
					check(when)
					had := k.count()
					pass(t, cfg)
					check(when + ", the pass after")
					wantCount(t, when+": writes to Kaneo in the pass after", k.count()-had, 0)
				}
			}
		}
	})
}

func TestAcceptanceT152NotRelayed(t *testing.T) {
	t.Parallel()
	t.Run("T-152 AC-2: a comment by an account the configuration does not list, or on a repository whose comments it does not relay, reaches neither GitHub nor a session, and the card says it was not relayed", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		a, b := newSteered(t, "discussions: true\ninbox: {}\n", steerFiles()), newSteered(t, "discussions: true\ninbox: {}\n", steerFiles())
		a.issues()
		b.issues()
		da, _ := a.dashboard()
		db, _ := b.dashboard()
		ga, gb, k := newGate(t, da), newGate(t, db), newTalk(t)
		// alpha may even start sessions; beta's comments are not relayed.
		alphaRepo := steerable{name: "alpha", key: "AA", dashboard: ga.srv.URL, relayFrom: relayDay, start: true}
		betaRepo := steerable{name: "beta", key: "BB", dashboard: gb.srv.URL}
		cfg := steerConfig(t, k, []string{owner}, "quiet: 1s\n", alphaRepo, betaRepo)
		pass(t, cfg)
		a1, a2, b1, b2 := k.find(t, "AA", "T-1"), k.find(t, "AA", "T-2"), k.find(t, "BB", "T-1"), k.find(t, "BB", "D-1")
		k.say(a1, stranger, "The magpie wants in.", time.Now())
		k.say(a2, stranger, "The magpie wants an issue.", time.Now())
		k.say(b1, owner, "The heron on beta.", time.Now())
		k.say(b2, stranger, "The magpie on beta.", time.Now())
		// The day begins at midnight in UTC.
		day, err := time.Parse(time.DateOnly, relayDay)
		if err != nil {
			t.Fatal(err)
		}
		k.say(k.find(t, "AA", "D-1"), owner, "The osprey the day before.", day.Add(-time.Millisecond))
		for range 3 {
			tryPass(t, cfg)
			time.Sleep(1100 * time.Millisecond) // past the quiet time
		}
		a.noWrites(t, "alpha")
		b.noWrites(t, "beta")
		for _, c := range []struct {
			what  string
			card  *fkTask
			parts []string
		}{
			{"an unlisted account's comment on an item with an issue", a1, []string{"not relayed", stranger}},
			{"an unlisted account's comment on an item with none", a2, []string{"not relayed", stranger}},
			{"a comment made before the day", k.find(t, "AA", "D-1"), []string{"not relayed"}},
			{"a listed account's comment on a repository not relayed", b1, []string{"not relayed"}},
			{"an unlisted account's comment there", b2, []string{"not relayed"}},
		} {
			wantCount(t, "after three passes, the card says once that "+c.what+" was not relayed", tells(k.told(c.card), c.parts...), 1)
		}

		// The first instant of the day is relayed, beside a stranger's.
		k.say(k.find(t, "AA", "T-4"), owner, "The wigeon at midnight.", day)
		k.say(k.find(t, "AA", "T-4"), stranger, "The magpie at midnight.", day.Add(time.Second))
		alphaRepo.start = false
		cfg = steerConfig(t, k, []string{owner}, "", alphaRepo, betaRepo)
		pass(t, cfg)
		pass(t, cfg)
		if i := a.theOne(t, "a comment made as the day began", "T-4"); i != nil {
			wantCount(t, "the comment made as the day began", a.holding(i.Number, "The wigeon at midnight."), 1)
		}
		wantCount(t, "comments on alpha's GitHub", a.total(), 1)
		b.noWrites(t, "beta at the end")
		if len(a.sessions()) != 0 {
			t.Errorf("sessions ran: %q", a.sessions())
		}

		// The bridge's own account in the list would have it answer itself:
		// it only shows the board, and says so. With nobody listed it only
		// shows the board too.
		wrote, said := len(a.look().Writes), len(k.told(a1))
		k.say(a1, owner, "The heron once more.", time.Now())
		code, out := once(t, steerConfig(t, k, []string{owner, robot}, "", alphaRepo, betaRepo))
		if code != 1 || !strings.Contains(out, robot) {
			t.Errorf("with the bridge's own account listed a pass exits %d, want 1 and a line that names it:\n%s", code, out)
		}
		pass(t, steerConfig(t, k, nil, "", steerable{name: "alpha", key: "AA", dashboard: ga.srv.URL}, betaRepo))
		wantCount(t, "writes to GitHub with nobody to hear", len(a.look().Writes)-wrote, 0)
		wantCount(t, "comments on the card with nobody to hear", len(k.told(a1))-said, 0)

		// A repository to relay or to start sessions in, and nobody listed
		// or no day, is a mistake to say, not to guess about.
		alphaRepo.start = true
		noDay := alphaRepo
		noDay.relayFrom = ""
		for _, c := range []struct {
			accounts []string
			repo     steerable
			says     string
		}{{nil, alphaRepo, "accounts"}, {[]string{owner}, noDay, "relay_from"}} {
			if code, out := once(t, steerConfig(t, k, c.accounts, "", c.repo)); code != 2 || !strings.Contains(out, c.says) {
				t.Errorf("accounts %q and %+v: exit %d, want 2 and a line that names %s:\n%s", c.accounts, c.repo, code, c.says, out)
			}
		}
	})
}

func TestAcceptanceT152Requests(t *testing.T) {
	t.Parallel()
	const name = "T-152 AC-3: a new card in the requests column becomes one request in its repository, by the dashboard's own request route, and the card says so with its link"
	hour := func() time.Time { return time.Now().Add(-time.Hour) }

	t.Run("T-152 AC-3: a new card in the requests column becomes one request in its repository, by the dashboard's own request route, and the card says so with its link", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s, k := newSteered(t, "inbox: {}\n", steerFiles()), newTalk(t)
		s.issues()
		dash, _ := s.dashboard()
		g := newGate(t, dash)
		cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
		pass(t, cfg)
		req := k.add("AA", owner, "requests", "Let the till print receipts", "On paper, says the kestrel.\n\nTwo copies.", hour())
		// Whoever put it there last is who asks.
		movedIn := k.add("AA", stranger, "to-do", "Sell on Sundays", "Says the merlin.", hour())
		k.move(movedIn, owner, "requests", "", hour().Add(time.Minute))
		movedByOther := k.add("AA", owner, "to-do", "Close on Mondays", "", hour())
		k.move(movedByOther, stranger, "requests", "", hour().Add(time.Minute))
		others := k.add("AA", stranger, "requests", "Give it all away", "", hour())
		old := k.add("AA", owner, "requests", "A note from before the day", "", time.Date(2026, 11, 19, 23, 59, 59, 0, time.UTC))
		own := k.add("AA", owner, "to-do", "Ask about the roof", "", hour())
		// Still being written: not yet quiet for a minute.
		young := k.add("AA", owner, "requests", "Half a sent", "", time.Now())
		for range 3 {
			pass(t, cfg)
		}
		opened := func(title string) (out []*fgIssue) {
			d := s.look()
			for _, i := range d.Issues {
				if strings.Contains(i.Title, title) {
					out = append(out, i)
				}
			}
			return out
		}
		asked := func(what string, c *fkTask, text string) {
			t.Helper()
			is := opened(c.Title)
			if len(is) != 1 {
				t.Errorf("%s: %d issues, want 1", what, len(is))
				return
			}
			if !strings.Contains(is[0].Body, text) || strings.Contains(is[0].Body, "factory:covered") {
				t.Errorf("%s: its issue does not hold the card's text, or is marked as covered:\n%s", what, is[0].Body)
			}
			wantCount(t, what+": the card says so with the link", tells(k.told(c), is[0].url()), 1)
			if got := k.shown(c); got.Column != "Requests" || got.State != "requested" || got.Title != c.Title || got.FactoryID != "" {
				t.Errorf("%s: the card is %+v, want it where it was, its State requested", what, got)
			}
		}
		asked("the owner's request", req, "On paper, says the kestrel.\n\nTwo copies.")
		asked("a card the owner moved in", movedIn, "Says the merlin.")
		wantCount(t, "requests made of the dashboard", len(g.asked("/request")), 2)
		wantCount(t, "issues", len(s.look().Issues), 4)
		for what, c := range map[string]*fkTask{"another account's card": others, "a card another account moved in": movedByOther} {
			if got := k.shown(c); got.State != "not requested" || len(k.told(c)) != 1 {
				t.Errorf("%s has the State %q and says %q, want not requested and once why", what, got.State, k.told(c))
			}
		}
		for what, c := range map[string]*fkTask{"a card in another column": own, "a card from before the day": old} {
			if n := len(opened(c.Title)); n != 0 {
				t.Errorf("%s became %d requests", what, n)
			}
		}
		if got := k.shown(own); len(k.told(own)) != 0 || got.State != "" || got.Column != "Ready" {
			t.Errorf("a person's own card was touched: %+v %q", got, k.told(own))
		}

		// Finished, and a minute old.
		if k.shown(young).State != "" {
			t.Errorf("a card just made has the State %q, want none yet", k.shown(young).State)
		}
		k.edit(func() { young.Title = "Half a sentence, now whole" })
		k.tk.Lock()
		k.created[young.ID] = hour()
		for i := range k.events {
			if k.events[i].Task == young.ID {
				k.events[i].At = hour()
			}
		}
		k.tk.Unlock()
		pass(t, cfg)
		pass(t, cfg)
		asked("the card left to be finished", young, "")

		// Each is a request like any other: the inbox files it.
		if out, err := s.factory(s.repo.dir, "inbox"); err != nil {
			t.Errorf("factory inbox: %v\n%s", err, out)
		}
		if ss := s.sessions(); len(ss) != 3 {
			t.Errorf("the inbox ran %q, want one filing for each of the three requests", ss)
		}
	})

	t.Run(name+" (a pass cut short after any of its writes)", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s := newSteered(t, "inbox: {}\n", steerFiles())
		dash, _ := s.dashboard()
		round := func() (*talk, *gate, string, func(string)) {
			s.reset()
			k, g := newTalk(t), newGate(t, dash)
			cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
			pass(t, cfg)
			c := k.add("AA", owner, "requests", "Let the till print receipts", "Says the kestrel.", hour())
			return k, g, cfg, func(when string) {
				t.Helper()
				d := s.look()
				if len(d.Issues) != 3 {
					t.Errorf("%s: %d issues, want the request's and the two there were", when, len(d.Issues))
					return
				}
				wantCount(t, when+": the card says so with the link", tells(k.told(c), d.Issues[2].url()), 1)
				if got := k.shown(c); got.State != "requested" {
					t.Errorf("%s: the card's State is %q, want requested", when, got.State)
				}
			}
		}
		k, g, cfg, check := round()
		before := k.count()
		pass(t, cfg)
		check("a whole pass")
		writes := map[string]int{"Kaneo": k.count() - before, "the dashboard": len(g.asked("")), "GitHub": len(s.look().Writes)}
		for _, where := range []string{"Kaneo", "the dashboard", "GitHub"} {
			if writes[where] == 0 {
				t.Fatalf("a whole pass wrote nothing to %s", where)
			}
			for n := 1; n <= writes[where]; n++ {
				for _, kill := range []bool{false, true} {
					if kill && where == "GitHub" {
						continue
					}
					when := fmt.Sprintf("the answer to write %d of %d to %s lost, the bridge killed %v", n, writes[where], where, kill)
					k, g, cfg, check := round()
					cutPass(t, cfg, where, n, kill, k, g, s.forge)
					pass(t, cfg)
					pass(t, cfg)
					check(when)
				}
			}
		}
	})

	// With no inbox the dashboard's route files the item itself, in a paid
	// session: only where the bridge may start sessions, and once.
	t.Run(name+" (no inbox: filed at once, and only where the bridge may start sessions)", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s := newSteered(t, "", steerFiles())
		dash, stop := s.dashboard()
		round := func(start bool) (*talk, *gate, string, *fkTask) {
			s.reset()
			k, g := newTalk(t), newGate(t, dash)
			cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay, start: start})
			pass(t, cfg)
			return k, g, cfg, k.add("AA", owner, "requests", "Let the till print receipts", "Says the kestrel.", hour())
		}
		k, _, cfg, c := round(false)
		for range 3 {
			tryPass(t, cfg)
		}
		s.noWrites(t, "a request where the bridge may start nothing")
		if got := k.shown(c); got.State != "not requested" || len(k.told(c)) != 1 {
			t.Errorf("a request where the bridge may start nothing: State %q, the card says %q, want not requested and once why", got.State, k.told(c))
		}

		k, g, cfg, c := round(true)
		s.flag("hold", true)
		before := k.count()
		pass(t, cfg)
		eventually(t, "no session filed the request", func() bool { return len(s.sessions()) == 1 })
		tryPass(t, cfg) // while it is being filed
		tryPass(t, cfg)
		s.flag("hold", false)
		passUntil(t, cfg, "the card does not name the item filed", func() bool { return tells(k.told(c), "T-901") > 0 })
		tryPass(t, cfg)
		wantCount(t, "the card names the item filed", tells(k.told(c), "T-901"), 1)
		if ss := s.sessions(); !slices.Equal(ss, []string{"sf-item"}) || !strings.Contains(s.prompt(1), "Says the kestrel.") || !strings.Contains(s.prompt(1), "Let the till print receipts") {
			t.Errorf("sessions %q, want one sf-item with the card's title and text", ss)
		}
		writes := map[string]int{"Kaneo": min(4, k.count()-before), "the dashboard": min(2, len(g.asked("/request")))}
		for _, where := range []string{"Kaneo", "the dashboard"} {
			for n := 1; n <= writes[where]; n++ {
				when := fmt.Sprintf("the answer to write %d to %s lost", n, where)
				had := len(s.sessions())
				k, g, cfg, c := round(true)
				if where == "Kaneo" { // in whichever pass that write falls
					k.cut(n, nil)
				} else {
					g.cut(n, nil)
				}
				passUntil(t, cfg, when+": the card says neither which item was filed nor that it was lost", func() bool {
					st := k.shown(c).State
					return len(k.told(c)) > 0 && st != "" && st != "filing"
				})
				tryPass(t, cfg)
				ran := len(s.sessions()) - had
				if ran > 1 || where == "the dashboard" && ran != 1 {
					t.Errorf("%s: %d sessions filed one request", when, ran)
				}
				if id := fmt.Sprintf("T-%d", 900+had+1); ran == 1 && tells(k.told(c), id) != 1 {
					t.Errorf("%s: the card does not name %s once: %q", when, id, k.told(c))
				}
			}
		}

		// The dashboard is restarted before the bridge heard what became of
		// the filing: it is not paid for again, and the card says so.
		had := len(s.sessions())
		k, g, cfg, c = round(true)
		cutPass(t, cfg, "the dashboard", 1, true, k, g, s.forge)
		eventually(t, "no session filed the request", func() bool { return len(s.sessions()) == had+1 })
		stop()
		dash, _ = s.dashboard()
		g.lead(t, dash)
		passUntil(t, cfg, "the card says neither which item was filed nor that it was lost", func() bool {
			st := k.shown(c).State
			return len(k.told(c)) > 0 && st != "" && st != "filing"
		})
		tryPass(t, cfg)
		wantCount(t, "sessions for one request, with the dashboard restarted", len(s.sessions())-had, 1)
	})
}

func TestAcceptanceT152PriorityAndParking(t *testing.T) {
	t.Parallel()
	const name = "T-152 AC-4: changing a card's priority, or moving it to the parked column, goes through the dashboard's own route once; the card shows the pull request it opened as pending, or the reason it was refused, and shows the new value only when /api/state gives it"
	const prio, park = "chore/dashboard-priority-", "chore/dashboard-park-"

	t.Run("T-152 AC-4: changing a card's priority, or moving it to the parked column, goes through the dashboard's own route once; the card shows the pull request it opened as pending, or the reason it was refused, and shows the new value only when /api/state gives it", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s, k := newSteered(t, "", map[string]string{
			items + "T-1.md": item("T-1", "the first", "pending", "medium"),
			items + "T-2.md": item("T-2", "the second", "pending", "medium"),
			items + "T-3.md": item("T-3", "the third", "pending", "low"),
			items + "T-4.md": item("T-4", "the fourth", "pending", "high"),
			items + "T-5.md": item("T-5", "the fifth", "pending", "high"),
			items + "T-6.md": item("T-6", "the sixth", "pending", "low"),
			items + "T-7.md": item("T-7", "the seventh", "pending", "low"),
		}), newTalk(t)
		s.build("T-2", "the second", "medium") // a branch claims it
		dash, _ := s.dashboard()
		g := newGate(t, dash)
		// No relay_from: a priority carries no words.
		cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL})
		pass(t, cfg)
		want := k.board(t, "AA")
		c := map[string]*fkTask{}
		for i := 1; i <= 7; i++ {
			id := fmt.Sprintf("T-%d", i)
			c[id] = k.find(t, "AA", id)
		}
		now := time.Now()
		k.move(c["T-1"], owner, "", "urgent", now)
		k.move(c["T-2"], owner, "", "high", now)
		k.move(c["T-3"], owner, "parked", "", now)
		k.move(c["T-4"], stranger, "", "low", now)
		k.move(c["T-5"], owner, "", "no-priority", now)
		k.move(c["T-6"], owner, "done", "", now) // no action: it goes back
		k.move(c["T-7"], stranger, "parked", "", now)
		var bump, stow *fgPR
		for n := 1; n <= 3; n++ {
			tryPass(t, cfg)
			when := fmt.Sprintf("after pass %d", n)
			sameCards(t, when, k.board(t, "AA"), want)
			wantCount(t, when+": T-1's branches", len(s.branches(prio+"T-1-")), 1)
			wantCount(t, when+": T-3's branches", len(s.branches(park+"T-3-")), 1)
			wantCount(t, when+": branches of the dashboard's", len(s.branches("chore/")), 2)
			d := s.look()
			if len(d.PRs) != 2 {
				t.Fatalf("%s: %d pull requests, want one for T-1 and one for T-3", when, len(d.PRs))
			}
			bump, stow = d.PRs[0], d.PRs[1]
			if strings.HasPrefix(stow.Head, prio) {
				bump, stow = stow, bump
			}
			wantCount(t, when+": T-1's card says its pull request is pending", tells(k.told(c["T-1"]), "pending", bump.url()), 1)
			wantCount(t, when+": T-3's card says its pull request is pending", tells(k.told(c["T-3"]), "pending", stow.url()), 1)
			for id, parts := range map[string][]string{"T-2": {"not done", "claimed by"}, "T-4": {"not done"}, "T-5": {"not done"}, "T-7": {"not done"}} {
				wantCount(t, when+": "+id+"'s card says why it was refused", tells(k.told(c[id]), parts...), 1)
			}
			for _, w := range d.Writes {
				if !strings.HasPrefix(w, "pr create ") {
					t.Errorf("%s: GitHub was also asked for %s", when, w)
				}
			}
		}
		for _, w := range g.asked("") {
			if !strings.HasPrefix(w, "/items/T-1/priority ") && !strings.HasPrefix(w, "/items/T-2/priority ") && !strings.HasPrefix(w, "/items/T-3/park ") {
				t.Errorf("the dashboard was also asked for %s", w)
			}
		}

		// Once merged, /api/state gives the new value and the card shows it.
		s.merge(bump)
		pass(t, cfg)
		card1 := want.Cards["T-1"]
		card1.Priority = "urgent"
		want.Cards["T-1"] = card1
		sameCards(t, "with the priority merged", k.board(t, "AA"), want)
		s.merge(stow)
		pass(t, cfg)
		if got := k.shown(c["T-3"]); got.Column != "Parked" || got.State != "parked" {
			t.Errorf("with the parking merged T-3 is in %q, %q, want Parked", got.Column, got.State)
		}
		had := k.count()
		pass(t, cfg)
		wantCount(t, "writes to Kaneo with nothing new", k.count()-had, 0)

		// A second change of the same card is a change of its own.
		k.move(c["T-1"], owner, "", "low", time.Now())
		tryPass(t, cfg)
		tryPass(t, cfg)
		d := s.look()
		if len(d.PRs) != 3 || !strings.HasPrefix(d.PRs[2].Head, prio+"T-1-") {
			t.Fatalf("after a second change of T-1's priority there are %d pull requests, want a third", len(d.PRs))
		}
		wantCount(t, "T-1's card says the second is pending", tells(k.told(c["T-1"]), "pending", d.PRs[2].url()), 1)
		if got := k.shown(c["T-1"]); got.Priority != "urgent" {
			t.Errorf("T-1's card shows %q before the change is merged, want urgent", got.Priority)
		}
	})

	t.Run(name+" (a pass cut short after any of its writes)", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s := newSteered(t, "", map[string]string{items + "T-1.md": item("T-1", "the first", "pending", "medium"), items + "T-3.md": item("T-3", "the third", "pending", "low")})
		dash, _ := s.dashboard()
		round := func() (*talk, *gate, string, func(string)) {
			s.with(func(d *fgData) { *d = fgData{Number: 100, Seq: 1000, Odd: d.Odd} })
			had := len(s.branches("chore/"))
			k, g := newTalk(t), newGate(t, dash)
			cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL})
			pass(t, cfg)
			want := k.board(t, "AA")
			t1, t3 := k.find(t, "AA", "T-1"), k.find(t, "AA", "T-3")
			k.move(t1, owner, "", "high", time.Now())
			k.move(t3, owner, "parked", "", time.Now())
			return k, g, cfg, func(when string) {
				t.Helper()
				sameCards(t, when, k.board(t, "AA"), want)
				wantCount(t, when+": new branches", len(s.branches("chore/"))-had, 2)
				d := s.look()
				wantCount(t, when+": pull requests", len(d.PRs), 2)
				for _, p := range d.PRs {
					card := t1
					if strings.HasPrefix(p.Head, park) {
						card = t3
					}
					wantCount(t, when+": the card says "+p.Head+" is pending", tells(k.told(card), "pending", p.url()), 1)
				}
			}
		}
		k, g, cfg, check := round()
		before := k.count()
		pass(t, cfg)
		check("a whole pass")
		writes := map[string]int{"Kaneo": k.count() - before, "the dashboard": len(g.asked(""))}
		for _, where := range []string{"Kaneo", "the dashboard"} {
			if writes[where] < 2 {
				t.Fatalf("a whole pass made %d writes to %s, want 2 at least", writes[where], where)
			}
			for n := 1; n <= writes[where]; n++ {
				for _, kill := range []bool{false, true} {
					when := fmt.Sprintf("the answer to write %d of %d to %s lost, the bridge killed %v", n, writes[where], where, kill)
					k, g, cfg, check := round()
					cutPass(t, cfg, where, n, kill, k, g, s.forge)
					pass(t, cfg)
					pass(t, cfg)
					check(when)
				}
			}
		}
	})
}

func TestAcceptanceT152StartsTheReply(t *testing.T) {
	t.Parallel()
	const name = "T-152 AC-5: for a repository whose configuration says the bridge may start its discussions, a relayed comment is answered with no factory run active: after a quiet minute the bridge starts one discussion step, one for several comments made together, and none while the run log of the clone beside it shows a live session or the repository's run is paused"

	// begin is a repository the bridge may start replies in, and a pass
	// done. top is the configuration's top-level lines.
	begin := func(t *testing.T, adapter, top string) (*steered, *talk, string, func()) {
		t.Helper()
		bridgeBin(t)
		s, k := newSteered(t, "discussions: true\n"+adapter, steerFiles()), newTalk(t)
		s.issues()
		dash, stop := s.dashboard()
		g := newGate(t, dash)
		cfg := steerConfig(t, k, []string{owner}, top, steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay, start: true})
		pass(t, cfg)
		return s, k, cfg, func() {
			stop()
			d, _ := s.dashboard()
			g.lead(t, d)
		}
	}
	// still fails when passes start a session.
	still := func(t *testing.T, s *steered, cfg, when string, want int) {
		t.Helper()
		for range 2 {
			tryPass(t, cfg)
			time.Sleep(300 * time.Millisecond)
		}
		if ss := s.sessions(); len(ss) != want {
			t.Fatalf("%s: sessions %q, want %d", when, ss, want)
		}
	}
	long := func() time.Time { return time.Now().Add(-10 * time.Minute) }

	t.Run("T-152 AC-5: for a repository whose configuration says the bridge may start its discussions, a relayed comment is answered with no factory run active: after a quiet minute the bridge starts one discussion step, one for several comments made together, and none while the run log of the clone beside it shows a live session or the repository's run is paused", func(t *testing.T) {
		t.Parallel()
		s, k, _, _ := begin(t, "", "")
		dash, _ := s.dashboard()
		const quiet = 8 * time.Second
		cfg := steerConfig(t, k, []string{owner}, "quiet: 8s\ninterval: 1s\n", steerable{name: "alpha", key: "AA", dashboard: newGate(t, dash).srv.URL, relayFrom: relayDay, start: true})
		cmd, errs := bridge(t, cfg)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		ended := make(chan struct{})
		go func() { cmd.Wait(); close(ended) }()
		t.Cleanup(func() { cmd.Process.Kill(); <-ended })
		t1 := k.find(t, "AA", "T-1")
		k.say(t1, owner, "The heron goes first.", time.Now())
		eventually(t, "the first comment is not on GitHub", func() bool { return s.holding(11, "The heron goes first.") == 1 })
		time.Sleep(3 * time.Second) // within the first one's quiet time
		second := time.Now()
		k.say(t1, owner, "The egret goes second.", second)
		eventually(t, "no session answered:\n"+errs.String(), func() bool { return len(s.sessions()) > 0 })
		// GitHub dates a comment to the second.
		if got := time.Since(second); got < quiet-time.Second {
			t.Errorf("the session started %s after the last comment, want %s", got, quiet)
		}
		if p := s.prompt(1); !strings.Contains(p, "The heron goes first.") || !strings.Contains(p, "The egret goes second.") {
			t.Errorf("the session was not given both comments:\n%s", p)
		}
		eventually(t, "the reply is not on the card", func() bool { return tells(k.told(t1), "T-1, says session 1.") == 1 })
		time.Sleep(quiet + 2*time.Second)
		if ss := s.sessions(); !slices.Equal(ss, []string{"sf-discuss T-1"}) {
			t.Errorf("sessions %q, want one for the two comments", ss)
		}
		wantCount(t, "replies on GitHub", s.holding(11, "T-1, says session 1."), 1)
		wantCount(t, "replies on the card", tells(k.told(t1), "says session"), 1)
		if tells(k.told(t1), "relayed to", "session answers after") == 0 || tells(k.told(t1), "next factory run") != 0 {
			t.Errorf("the card does not say a session answers: %q", k.told(t1))
		}
		select {
		case <-ended:
			t.Errorf("the loop ended (%v):\n%s", cmd.ProcessState, errs)
		default:
		}
	})

	t.Run(name+" (the quiet time is a minute unless set)", func(t *testing.T) {
		t.Parallel()
		s, k, cfg, _ := begin(t, "", "")
		s.say(11, "OWNER", "The heron, on GitHub itself.", time.Now().Add(-5*time.Second))
		still(t, s, cfg, "a comment some seconds old", 0)
		s.with(func(d *fgData) { d.issue(11).Comments[0].At = time.Now().Add(-65 * time.Second) })
		passUntil(t, cfg, "the reply is not on the card", func() bool { return tells(k.told(k.find(t, "AA", "T-1")), "T-1, says session 1.") == 1 })
		wantCount(t, "sessions", len(s.sessions()), 1)
	})

	t.Run(name+" (a live session)", func(t *testing.T) {
		t.Parallel()
		s, _, cfg, _ := begin(t, "", "quiet: 1s\n")
		began := time.Now()
		s.logLine("T-9", "started", began, os.Getpid(), 0)
		s.say(11, "OWNER", "The heron asks.", long())
		still(t, s, cfg, "a live session on another item", 0)
		// It ends; a line whose process is gone is no live session.
		s.logLine("T-9", "advanced", began, 0, 0.1)
		s.logLine("T-8", "started", time.Now().Add(-time.Hour), os.Getpid(), 0)
		passUntil(t, cfg, "no session answered once the live one ended", func() bool { return len(s.sessions()) == 1 })
	})

	t.Run(name+" (a paused run)", func(t *testing.T) {
		t.Parallel()
		s, _, cfg, _ := begin(t, "", "quiet: 1s\n")
		s.push("main", "", "pause", map[string]string{".claude/factory-paused": "paused by a test\n"})
		s.say(11, "OWNER", "The heron asks.", long())
		still(t, s, cfg, "the run paused", 0)
		sh(t, s.work, "git", "rm", "-q", ".claude/factory-paused")
		sh(t, s.work, "git", "commit", "-qm", "resume")
		sh(t, s.work, "git", "push", "-q", "origin", "main")
		passUntil(t, cfg, "no session answered once the run was resumed", func() bool { return len(s.sessions()) == 1 })
	})

	t.Run(name+" (one at a time)", func(t *testing.T) {
		t.Parallel()
		s, k, cfg, _ := begin(t, "", "quiet: 1s\n")
		k.say(k.find(t, "AA", "T-2"), owner, "The plover asks.", time.Now())
		s.say(11, "OWNER", "The heron asks.", long())
		s.flag("hold", true)
		passUntil(t, cfg, "no session started", func() bool { return len(s.sessions()) > 0 })
		time.Sleep(1100 * time.Millisecond) // the plover's quiet time
		still(t, s, cfg, "the first session still running", 1)
		s.flag("hold", false)
		passUntil(t, cfg, "the second comment was not answered", func() bool {
			return s.ended("advanced") == 2 && tells(k.told(k.find(t, "AA", "T-2")), "T-2, says session 2.") == 1
		})
		still(t, s, cfg, "both answered", 2)
	})

	t.Run(name+" (a session that got stuck is not paid for again until a new comment)", func(t *testing.T) {
		t.Parallel()
		s, k, cfg, _ := begin(t, "", "quiet: 1s\n")
		t1 := k.find(t, "AA", "T-1")
		s.say(11, "OWNER", "The heron asks.", long())
		s.flag("mute", true)
		passUntil(t, cfg, "no session got stuck", func() bool { return s.ended("stuck") > 0 })
		ran := len(s.sessions())
		still(t, s, cfg, "the reply stuck", ran)
		wantCount(t, "the card says the session got stuck", tells(k.told(t1), "stuck"), 1)
		s.flag("mute", false)
		k.say(t1, owner, "The heron asks again.", time.Now())
		passUntil(t, cfg, "a new comment was not answered", func() bool { return tells(k.told(t1), fmt.Sprintf("T-1, says session %d.", ran+1)) == 1 })
	})

	t.Run(name+" (the adapter's budget is spent)", func(t *testing.T) {
		t.Parallel()
		s, _, cfg, restart := begin(t, "budget: {daily_usd: 1}\n", "quiet: 1s\n")
		s.logLine("T-3", "advanced", time.Now().Add(-2*time.Hour), 0, 5)
		s.say(11, "OWNER", "The heron asks.", long())
		still(t, s, cfg, "the day's budget spent", 0)
		s.push("main", "", "a larger budget", map[string]string{".claude/factory.yml": steerAdapter + "discussions: true\nbudget: {daily_usd: 50}\n"})
		restart()
		passUntil(t, cfg, "no session answered with room in the budget", func() bool { return len(s.sessions()) == 1 })
	})
}

func TestAcceptanceT152LeavesItToTheRun(t *testing.T) {
	t.Parallel()
	const name = "T-152 AC-6: for any other repository, which is the default, the bridge starts no step whatever that run log says; the comment is still relayed, the card says it waits for the next factory run, and that run's reply reaches the card"

	t.Run("T-152 AC-6: for any other repository, which is the default, the bridge starts no step whatever that run log says; the comment is still relayed, the card says it waits for the next factory run, and that run's reply reaches the card", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s, k := newSteered(t, "discussions: true\n", steerFiles()), newTalk(t)
		s.issues()
		dash, _ := s.dashboard()
		g := newGate(t, dash)
		cfg := steerConfig(t, k, []string{owner}, "quiet: 1s\n", steerable{name: "alpha", key: "AA", dashboard: g.srv.URL, relayFrom: relayDay})
		pass(t, cfg)
		t1 := k.find(t, "AA", "T-1")
		k.say(t1, owner, "The heron asks.", time.Now())
		// The log is another machine's: absent, idle, or with a session
		// that is there, or was.
		for _, c := range []struct {
			when string
			log  func()
		}{
			{"with no run log", func() {}},
			{"with a log that shows no session", func() { s.logLine("T-3", "advanced", time.Now().Add(-time.Hour), 0, 1) }},
			{"with a session whose process is not here", func() { s.logLine("T-3", "started", time.Now().Add(-time.Hour), os.Getpid(), 0) }},
			{"with a live session", func() { s.logLine("T-9", "started", time.Now(), os.Getpid(), 0) }},
		} {
			c.log()
			pass(t, cfg)
			time.Sleep(1100 * time.Millisecond)
			pass(t, cfg)
			if ss := s.sessions(); len(ss) != 0 {
				t.Fatalf("%s: the bridge started %q", c.when, ss)
			}
			wantCount(t, c.when+": the comment on GitHub", s.holding(11, "The heron asks."), 1)
			wantCount(t, c.when+": the card says it waits for the next run", tells(k.told(t1), "relayed to "+forgeURL+"/issues/11", "next factory run"), 1)
		}

		// The run is another clone's, on its own machine.
		there := t.TempDir() + "/clone"
		gitfixture.Clone(t, s.origin, there)
		if out, err := s.factory(there, "run", "--max", "1"); err != nil || !slices.Equal(s.sessions(), []string{"sf-discuss T-1"}) {
			t.Fatalf("factory run --max 1 elsewhere: %v, sessions %q, want the reply:\n%s", err, s.sessions(), out)
		}
		pass(t, cfg)
		pass(t, cfg)
		wantCount(t, "the run's reply on the card", tells(k.told(t1), "T-1, says session 1."), 1)
		wantCount(t, "sessions in the end", len(s.sessions()), 1)
		if asked := g.asked("/discussions/T-1/reply"); len(asked) != 0 {
			t.Errorf("the bridge asked for a reply to be started: %q", asked)
		}
	})

	t.Run(name+" (discussions off: relayed, and the card says no session answers)", func(t *testing.T) {
		t.Parallel()
		bridgeBin(t)
		s, k := newSteered(t, "", steerFiles()), newTalk(t)
		s.issues()
		dash, _ := s.dashboard()
		cfg := steerConfig(t, k, []string{owner}, "", steerable{name: "alpha", key: "AA", dashboard: newGate(t, dash).srv.URL, relayFrom: relayDay})
		pass(t, cfg)
		t2 := k.find(t, "AA", "T-2")
		k.say(t2, owner, "The plover asks.", time.Now())
		pass(t, cfg)
		pass(t, cfg)
		if i := s.theOne(t, "discussions off", "T-2"); i != nil {
			wantCount(t, "the comment on GitHub", s.holding(i.Number, "The plover asks."), 1)
			wantCount(t, "the card says no session answers", tells(k.told(t2), "relayed to "+i.url(), "no session answers"), 1)
			// A reply by hand comes back all the same.
			s.say(i.Number, "OWNER", "factory: answer\n\nThe plover is heard.", time.Now())
			pass(t, cfg)
			pass(t, cfg)
			wantCount(t, "a reply by hand on the card", tells(k.told(t2), "The plover is heard."), 1)
		}
		if ss := s.sessions(); len(ss) != 0 {
			t.Errorf("sessions ran: %q", ss)
		}
	})
}
