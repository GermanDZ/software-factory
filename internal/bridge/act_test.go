package bridge

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// actDesk is a desk whose Kaneo gives the events and whose dashboard
// answers with the status and body; asked and wrote are what each was sent.
func actDesk(t *testing.T, events []map[string]any, code int, body string) (d *desk, asked, wrote *[]string) {
	t.Helper()
	asked, wrote = new([]string), new([]string)
	dash := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*asked = append(*asked, r.URL.Path+" "+string(b))
		w.WriteHeader(code)
		io.WriteString(w, body)
	}))
	t.Cleanup(dash.Close)
	board := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch b, _ := io.ReadAll(r.Body); {
		case r.Method != http.MethodGet:
			*wrote = append(*wrote, r.URL.Path+" "+string(b))
			io.WriteString(w, "{}")
		case strings.HasPrefix(r.URL.Path, "/api/activity/"):
			json.NewEncoder(w).Encode(events)
		default:
			io.WriteString(w, "[]")
		}
	}))
	t.Cleanup(board.Close)
	cfg := &config{Quiet: time.Minute}
	cfg.Kaneo.URL, cfg.Kaneo.PerMinute = board.URL, 1_000_000
	b := &bridge{cfg: cfg, kaneo: newKaneo(cfg), stderr: io.Discard, turn: map[string]int{}}
	p := &project{k: b.kaneo, slugs: map[string]string{backlog: planned, toDo: "to-do"}, fields: map[string]string{fieldState: "f"}}
	return &desk{b: b, r: repository{Name: "a", Start: true, RelayFrom: "2026-01-01", from: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, p: p,
		ear: &ear{me: "me", accounts: []string{"own"}}, dash: newDashboard(dash.URL, time.Minute), threads: &threads{}, talks: map[string]*talk{}}, asked, wrote
}

func event(id, kind, user, from, to string) map[string]any {
	what := map[string]string{"priority_changed": "Priority", "status_changed": "Status"}[kind]
	return map[string]any{"id": id, "type": kind, "userId": user, "createdAt": "2026-06-01T10:00:00.000Z", "eventData": map[string]string{"old" + what: from, "new" + what: to}}
}

// A difference is a person's only when their edits, back to the bridge's
// own last one, changed the card's value.
func TestActTellsAPersonsEditFromTheRepositorys(t *testing.T) {
	t.Parallel()
	const prio, status = "priority_changed", "status_changed"
	for _, c := range []struct {
		name     string
		events   []map[string]any // newest first
		is, want string           // the priority on the card, and the repository's
		in       string           // the card's column
		asks     string
		later    bool
	}{
		{"an edit", []map[string]any{event("e1", prio, "own", "low", "high")}, "high", "low", "to-do", "priority=high", false},
		{"two edits in a row", []map[string]any{event("e2", prio, "own", "high", "urgent"), event("e1", prio, "own", "low", "high")}, "urgent", "low", "to-do", "priority=critical", false},
		{"an edit taken back, and the repository changed since", []map[string]any{event("e2", prio, "own", "high", "low"), event("e1", prio, "own", "low", "high")}, "low", "urgent", "to-do", "", false},
		{"the repository changed", []map[string]any{event("e2", prio, "me", "high", "low"), event("e1", prio, "own", "low", "high")}, "low", "medium", "to-do", "", false},
		{"an edit made since the card was listed", []map[string]any{event("e2", prio, "own", "high", "urgent"), event("e1", prio, "own", "low", "high")}, "high", "low", "to-do", "", true},
		{"an event that does not say its values", []map[string]any{{"id": "e1", "type": prio, "userId": "own"}}, "high", "low", "to-do", "priority=high", false},
		{"a card parked", []map[string]any{event("e1", status, "own", "to-do", "planned")}, "low", "low", "planned", "/park ", false},
		{"a card moved out of Backlog and back, and the item unparked since", []map[string]any{event("e2", status, "own", "to-do", "planned"), event("e1", status, "own", "planned", "to-do")}, "low", "low", "planned", "", false},
	} {
		d, asked, _ := actDesk(t, c.events, 200, `{"done":"https://forge.test/1","url":"https://forge.test/1"}`)
		later, err := d.act(context.Background(), task{ID: "t", Priority: c.is, Status: c.in}, card{id: "T-1", priority: c.want, column: toDo})
		if err != nil || later != c.later || c.asks == "" && len(*asked) != 0 || c.asks != "" && (len(*asked) != 1 || !strings.Contains((*asked)[0], c.asks)) {
			t.Errorf("%s: asked %q, later %v, %v; want %q, %v", c.name, *asked, later, err, c.asks, c.later)
		}
	}
}

// A card whose State the bridge wrote as one of Backlog's stands there for
// its item's sake, whoever moved it: the item leaving is no wish to park it.
func TestAnItemThatLeavesBacklogIsNotParked(t *testing.T) {
	t.Parallel()
	moved := []map[string]any{event("e1", "status_changed", "own", "to-do", "planned")}
	for state, asks := range map[string]int{"ready": 1, "blocked": 0, "parked": 0, "filing": 0, "unready": 0} {
		d, asked, _ := actDesk(t, moved, 200, `{"done":"https://forge.test/1","url":"https://forge.test/1"}`)
		_, err := d.act(context.Background(), task{ID: "t", Priority: "low", Status: planned, values: map[string]string{fieldState: state}}, card{id: "T-1", priority: "low", column: toDo})
		if err != nil || len(*asked) != asks {
			t.Errorf("the card said %s: %v, asked %q, want %d", state, err, *asked, asks)
		}
	}
}

// A card deleted since the list was read costs itself, not the assignments
// after it.
func TestAssignTellsTheAccountFromTheCard(t *testing.T) {
	t.Parallel()
	for code, stops := range map[int]bool{http.StatusForbidden: true, http.StatusNotFound: false} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }))
		t.Cleanup(srv.Close)
		cfg := &config{}
		cfg.Kaneo.URL, cfg.Kaneo.PerMinute = srv.URL, 1_000_000
		p := &project{k: newKaneo(cfg), assignee: "own"}
		err := p.mark(context.Background(), task{ID: "t"}, card{id: "T-1", waits: true})
		if (err == nil) != stops || (p.assignee == "") != stops || (len(p.left) == 1) != stops {
			t.Errorf("%d: %v, then assigning to %q, said %q", code, err, p.assignee, p.left)
		}
	}
}

func TestRequestLeftForALaterPass(t *testing.T) {
	t.Parallel()
	ago := func(d time.Duration) string { return time.Now().Add(-d).UTC().Format(time.RFC3339Nano) }
	made := map[string]any{"id": "e1", "type": "created", "userId": "own", "createdAt": ago(time.Hour)}
	const set = "/api/custom-field/value "
	states := func(wrote []string) (out []string) {
		for _, w := range wrote {
			if v, ok := strings.CutPrefix(w, set); ok {
				var in kSetValue
				json.Unmarshal([]byte(v), &in)
				out = append(out, in.Value)
			}
		}
		return out
	}
	run := func(d *desk, state string) error {
		d.p.tasks = []task{{ID: "t", Title: "x", Status: "to-do", Created: ago(time.Hour), values: map[string]string{fieldState: state}}}
		return d.requests(context.Background())
	}

	// The dashboard could not, before any session: it is asked anew.
	d, asked, wrote := actDesk(t, []map[string]any{made}, 502, `{"error":"fetch: no network"}`)
	if err := run(d, ""); err != nil || len(*asked) != 1 || !slices.Equal(states(*wrote), []string{stateFiling, ""}) {
		t.Errorf("after a 502: %v, asked %q, the State went %q", err, *asked, states(*wrote))
	}
	// Nor was it there to hear.
	d, _, wrote = actDesk(t, []map[string]any{made}, 200, "")
	gone := httptest.NewServer(http.NotFoundHandler())
	d.dash.url = gone.URL
	gone.Close()
	if err := run(d, ""); err == nil || !slices.Equal(states(*wrote), []string{stateFiling, ""}) {
		t.Errorf("with no dashboard: %v, the State went %q", err, states(*wrote))
	}
	// One that may be filing stays so.
	d, asked, wrote = actDesk(t, []map[string]any{made}, 502, `{"error":"fetch: no network"}`)
	if err := run(d, stateFiling); err != nil || len(*asked) != 1 || !strings.Contains((*asked)[0], "asked=yes") || len(*wrote) != 0 {
		t.Errorf("a 502 while filing: %v, asked %q, wrote %q", err, *asked, *wrote)
	}
	// Still being written.
	d, asked, wrote = actDesk(t, []map[string]any{{"id": "e2", "type": "description_changed", "userId": "own", "createdAt": ago(time.Second)}, made}, 200, `{"done":"x"}`)
	if err := run(d, ""); err != nil || len(*asked)+len(*wrote) != 0 {
		t.Errorf("a card edited a second ago: %v, asked %q, wrote %q", err, *asked, *wrote)
	}
}
