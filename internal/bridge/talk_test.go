package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/quick"
	"time"
	"unicode/utf16"
)

func TestCut(t *testing.T) {
	t.Parallel()
	if err := quick.Check(func(text string, n uint8) bool {
		most := int(n) + 1
		text = strings.ToValidUTF8(text, "?")
		got := cut(text, most)
		short := len(utf16.Encode([]rune(text))) <= most
		return short && got == text || !short && len(utf16.Encode([]rune(got))) <= most+1 && strings.HasSuffix(got, "…")
	}, nil); err != nil {
		t.Error(err)
	}
}

func TestSteeringConfig(t *testing.T) {
	t.Parallel()
	const accounts = "  accounts: [u1]\n"
	for _, c := range []struct{ name, kaneo, repo, says string }{
		{"all of it", accounts, "    relay_from: 2026-12-31\n    start: true\n", ""},
		{"accounts alone", accounts, "", ""},
		{"a day and nobody listed", "", "    relay_from: 2026-12-31\n", "kaneo.accounts"},
		{"start and no day", accounts, "    start: true\n", "relay_from"},
		{"no day", accounts, "    relay_from: yesterday\n", "YYYY-MM-DD"},
		{"an empty account", "  accounts: [u1, \"\"]\n", "", "empty user id"},
		{"no quiet time", accounts + "quiet: 0s\n", "", "quiet"},
	} {
		text := "kaneo:\n  url: http://k.test\n  workspace: w\n" + c.kaneo + "repositories:\n  - name: a\n    key: A\n    dashboard: \"http://127.0.0.1:7733\"\n" + c.repo
		cfg, err := readConfig(strings.NewReader(text), func(string) string { return "k" })
		if c.says == "" {
			if err != nil || cfg.Quiet != time.Minute || c.repo != "" && !cfg.Repositories[0].from.Equal(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("%s: %+v, %v", c.name, cfg, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to name %s", c.name, err, c.says)
		}
	}
}

// Without --once, a pass reads the comments of every card that is not done,
// has a thread or is named by the feed, and of 20 others in turn.
func TestOldCardsAreReadInTurn(t *testing.T) {
	t.Parallel()
	var read []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read = append(read, path.Base(r.URL.Path))
		io.WriteString(w, "[]")
	}))
	defer srv.Close()
	cfg := &config{}
	cfg.Kaneo.URL, cfg.Kaneo.PerMinute = srv.URL, 1_000_000
	b := &bridge{cfg: cfg, kaneo: newKaneo(cfg), stderr: io.Discard, turn: map[string]int{}}
	there, listed := map[string]task{}, map[string]card{}
	for i := range 50 {
		id := fmt.Sprintf("T-%02d", i)
		there[id], listed[id] = task{ID: "c" + id, Status: "done"}, card{column: done}
	}
	there["T-00"] = task{ID: "cT-00", Status: "to-do"}
	seen := map[string]int{}
	for range 3 {
		read = nil
		d := &desk{b: b, r: repository{Name: "a"}, p: &project{slugs: map[string]string{done: "done"}}, ear: &ear{named: map[string]bool{"cT-01": true}},
			threads: &threads{Threads: []thread{{ID: "T-02"}}}, talks: map[string]*talk{}}
		if err := d.comments(context.Background(), there, listed); err != nil {
			t.Fatal(err)
		}
		if len(read) != 3+oldCards || !slices.Contains(read, "cT-00") || !slices.Contains(read, "cT-01") || !slices.Contains(read, "cT-02") {
			t.Errorf("a pass read %d cards: %q", len(read), read)
		}
		for _, id := range read {
			seen[id]++
		}
	}
	if len(seen) != 50 {
		t.Errorf("three passes read %d of the 50 cards", len(seen))
	}
}

// Only a route's own words settle a comment: anything else at its address,
// a guard or a proxy, leaves it for a later pass.
func TestOnlyTheRoutesWordIsFinal(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code  int
		body  string
		final bool
	}{
		{409, `{"error":"claimed","reason":""}`, true},
		{404, `{"error":"no item"}`, true},
		{502, `{"error":"gh failed"}`, false},
		{403, "refused: Host is not 127.0.0.1:1\n", false},
		{404, "404 page not found\n", false},
		{302, "", false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(c.code); io.WriteString(w, c.body) }))
		d := newDashboard(srv.URL, time.Minute)
		_, _, err := d.post(context.Background(), "/x", nil)
		no, ok := err.(*refused)
		if !ok || no.final() != c.final {
			t.Errorf("%d %q: %v, want it final: %v", c.code, c.body, err, c.final)
		}
		d.close()
		srv.Close()
	}
}

// What the bridge writes it reads back, and a marker that is not at the
// end, or in a person's comment, is nothing.
func TestTheCardIsTheMemory(t *testing.T) {
	t.Parallel()
	var kept []kComment
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var in struct{ Content string }
			json.NewDecoder(r.Body).Decode(&in)
			kept = append(kept, kComment{ID: "x", UserID: "me", Content: in.Content})
		}
		json.NewEncoder(w).Encode(kept)
	}))
	defer srv.Close()
	cfg := &config{}
	cfg.Kaneo.URL, cfg.Kaneo.PerMinute = srv.URL, 1_000_000
	kept = []kComment{{ID: "p", UserID: "someone", Content: "<!-- factory-bridge: relayed c9 -->"}, {ID: "q", UserID: "me", Content: "<!-- factory-bridge: relayed c8 -->\n\nmore"}}
	desk := func() *desk {
		return &desk{b: &bridge{cfg: cfg, kaneo: newKaneo(cfg), stderr: io.Discard}, ear: &ear{me: "me"}, talks: map[string]*talk{}}
	}
	if err := desk().tellAll(context.Background(), "t", "Relayed.", markRelayed, strings.Fields(strings.Repeat("c1 ", idsPerComment)+"c2-_")); err != nil {
		t.Fatal(err)
	}
	got, err := desk().talk(context.Background(), "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 4 || !got.settled["relayed c1"] || !got.settled["relayed c2-_"] || len(got.settled) != 2 || len(got.people) != 1 {
		t.Errorf("read back %+v from %q", got, kept)
	}
}

// The text of an issue its title links is comment 0 on every such issue
// (D-292), so what got stuck there is told apart by the issue.
func TestAStuckBodyHoldsItsIssueAlone(t *testing.T) {
	t.Parallel()
	kept := []kComment{}
	kaneo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var in struct{ Content string }
			json.NewDecoder(r.Body).Decode(&in)
			kept = append(kept, kComment{ID: "x", UserID: "me", Content: in.Content})
		}
		json.NewEncoder(w).Encode(kept)
	}))
	defer kaneo.Close()
	var asked []string
	dash := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.FormValue("issue"))
		w.WriteHeader(http.StatusConflict)
		io.WriteString(w, `{"error":"it got stuck","reason":"stuck"}`)
	}))
	defer dash.Close()
	cfg := &config{}
	cfg.Kaneo.URL, cfg.Kaneo.PerMinute = kaneo.URL, 1_000_000
	pass := func(comments string, issues ...int) []string {
		t.Helper()
		asked = nil
		d := &desk{b: &bridge{cfg: cfg, kaneo: newKaneo(cfg), stderr: io.Discard}, r: repository{Name: "a", Start: true}, ear: &ear{me: "me"},
			dash: newDashboard(dash.URL, time.Minute), threads: &threads{}, talks: map[string]*talk{}}
		defer d.dash.close()
		for _, n := range issues {
			var th thread
			if err := json.Unmarshal(fmt.Appendf(nil, `{"id":"T-5","issue":%d,"state":"reply-owed","owed_at":"2026-01-01T00:00:00Z","comments":%s}`, n, comments), &th); err != nil {
				t.Fatal(err)
			}
			d.threads.Threads = append(d.threads.Threads, th)
		}
		if err := d.start(context.Background(), map[string]task{"T-5": {ID: "c5"}}); err != nil {
			t.Fatal(err)
		}
		return asked
	}
	const body = `[{"id":0,"form":""}]`
	for _, c := range []struct {
		what, comments string
		issues         []int
		want           []string
	}{
		{"one body", body, []int{21}, []string{"21"}},
		{"the same again", body, []int{21}, nil},
		{"another issue's body", body, []int{21, 22}, []string{"22"}},
		{"a comment on the first", `[{"id":0,"form":""},{"id":7,"form":""}]`, []int{21}, []string{"21"}},
		{"that one again", `[{"id":0,"form":""},{"id":7,"form":""}]`, []int{21}, nil},
	} {
		if got := pass(c.comments, c.issues...); !slices.Equal(got, c.want) {
			t.Errorf("%s: asked for a reply on %q, want %q", c.what, got, c.want)
		}
	}
}
