package bridge

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/GermanDZ/software-factory/internal/state"
)

func TestColumnOfEveryState(t *testing.T) {
	t.Parallel()
	want := map[state.Name]string{
		state.Filing: backlog, state.Unready: backlog, state.Blocked: backlog, state.Parked: backlog, state.Ready: toDo,
		state.Claimed: inProgress, state.Questioned: inProgress, state.NeedsOwner: inProgress, state.NeedsPerson: inProgress, state.Planned: inProgress, state.Building: inProgress, state.Refuted: inProgress,
		state.Built: inReview, state.Verified: inReview, state.Shipped: inReview, state.Commented: inReview, state.Conflicted: inReview, state.Proposed: inReview, state.Judged: inReview, state.Try: inReview,
		state.Done: done, state.Decided: done,
	}
	for _, n := range state.Names() {
		if state.IsDiscussion(state.State{State: n}) {
			continue // never a card's row: it waits in the queue, beside its item (T-149)
		}
		if got, known := columnOf(row{State: string(n)}, false); !known || got != want[n] {
			t.Errorf("%s goes to %q (known %v), want %q", n, got, known, want[n])
		}
		waiting := want[n]
		if waiting == done {
			waiting = inReview
		}
		if got, _ := columnOf(row{State: string(n)}, true); got != waiting {
			t.Errorf("%s that waits on a person goes to %q, want %q", n, got, waiting)
		}
	}
	for _, waits := range []bool{false, true} {
		if got, known := columnOf(row{State: "simmering"}, waits); got != inProgress || known {
			t.Errorf("a state nobody told the bridge of goes to %q (known %v)", got, known)
		}
	}
}

func TestWaitsOnPerson(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		row   row
		queue bool
		merge string
		want  bool
	}{
		{"a session's step", row{State: "ready", Next: "sf-build"}, false, "owner", false},
		{"in the queue", row{State: "done"}, true, "self", true},
		{"a person's step", row{State: "simmering", Next: "person"}, false, "self", true},
		{"the owner answers", row{State: "needs-owner", Next: "owner"}, false, "self", true},
		{"the owner judge answers", row{State: "needs-owner", Next: "sf-judge-owner"}, false, "owner", false},
		{"the gate left it to the owner", row{State: "shipped", OwnerReads: true}, false, "self", true},
		{"the merge judge held it", row{State: "shipped", MergeHeld: true}, false, "self", true},
		{"the factory merges", row{State: "judged", Next: "merge"}, false, "self", false},
		{"the owner merges", row{State: "judged", Next: "merge"}, false, "owner", true},
		{"a dashboard that does not say who merges", row{State: "filing", Next: "merge"}, false, "", true},
	} {
		if got := waitsOnPerson(c.row, c.queue, c.merge); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDescription(t *testing.T) {
	t.Parallel()
	for name, reasons := range map[string]string{"plain": strings.Repeat("a", 3*maxDescription), "wide": "a" + strings.Repeat("é", 2*maxDescription), "fits": "short"} {
		d := describe(row{ID: "T-10", Branch: "feat/T-10-x"}, []queued{{Kind: "person", Reasons: reasons}})
		if len(d) > maxDescription || !utf8.ValidString(d) || !strings.HasSuffix(d, "\n\nFactory card: T-10") || !strings.HasPrefix(d, "Branch: feat/T-10-x\n\n") {
			t.Errorf("%s: %d bytes, valid %v, ends %q", name, len(d), utf8.ValidString(d), d[len(d)-30:])
		}
		if got := (task{Description: d + "\n"}).markedID(); got != "T-10" {
			t.Errorf("%s: the id read back is %q", name, got)
		}
	}
	asked := []queued{{Kind: "discussion", URL: "https://example.test/issues/12"}}
	if d, want := describe(row{ID: "T-1"}, asked), "To answer: https://example.test/issues/12\n\nFactory card: T-1"; d != want {
		t.Errorf("a discussion's card reads %q, want %q", d, want)
	}
	if d := describe(row{ID: "T-1"}, nil); d != "Factory card: T-1" {
		t.Errorf("a row with nothing to say reads %q", d)
	}
}

func TestSinceIsTheOldestDay(t *testing.T) {
	t.Parallel()
	at := func(s string) *time.Time {
		w, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return &w
	}
	if got := since([]queued{{WaitingSince: at("2026-12-03T00:00:00Z")}, {}, {WaitingSince: at("2026-12-01T23:00:00-05:00")}}); got != "2026-12-02" {
		t.Errorf("since is %q, want 2026-12-02", got)
	}
	if got := since([]queued{{}}); got != "" {
		t.Errorf("an undated wait reads %q", got)
	}
}

// An id that was changed by hand to one nobody lists is not a reason for a
// second card while the description still says whose the card is.
func TestMatch(t *testing.T) {
	t.Parallel()
	listed := map[string]card{"T-1": {}, "T-2": {}}
	card := func(n int, field, marked string) task {
		return task{ID: field + marked, Number: n, Description: "x\n\nFactory card: " + marked, values: map[string]string{fieldID: field}}
	}
	own := task{ID: "own", Number: 9, Description: "ask about the roof", values: map[string]string{}}
	byID, copies := match([]task{card(7, "T-1", "T-1"), own, card(3, "", "T-1"), card(4, "T-22", "T-2"), card(5, "D-9", "D-9")}, listed)
	// Changed to another listed id, in either place, a card is still its own.
	for name, changed := range map[string]task{"its field": card(1, "T-2", "T-1"), "its description": card(1, "T-1", "T-2")} {
		byID, copies := match([]task{changed, card(2, "T-2", "T-2")}, listed)
		if byID["T-1"].Number != 1 || byID["T-2"].Number != 2 || len(copies) != 0 {
			t.Errorf("%s changed: matched %v, copies %q", name, byID, copies)
		}
	}
	got := map[string]int{}
	for id, c := range byID {
		got[id] = c.Number
	}
	if len(got) != 3 || got["T-1"] != 3 || got["T-2"] != 4 || got["D-9"] != 5 {
		t.Errorf("matched %v, want T-1:3 T-2:4 D-9:5", got)
	}
	if len(copies) != 1 || !strings.Contains(copies[0], "T-1") || !strings.Contains(copies[0], "7") {
		t.Errorf("copies: %q", copies)
	}
}

// The engine's words for a forge it could not read are the ones looked for.
func TestUnreadIsTheEnginesNote(t *testing.T) {
	t.Parallel()
	if !(row{Notes: []string{"a note", state.LookupFailedNote + "HTTP 401"}}).unread() {
		t.Error("a failed lookup is not seen")
	}
	if (row{Notes: []string{"criteria no test names: AC-1"}}).unread() {
		t.Error("another note reads as a failed lookup")
	}
}

func TestPacing(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	c := &config{}
	c.Kaneo.PerMinute = 80
	p := newKaneo(c).pace
	p.now = func() time.Time { return now }
	p.sleep = func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil }
	var sent []time.Time
	for i := range 400 {
		if i == 100 {
			now = now.Add(10 * time.Minute) // idle between passes saves up nothing
		}
		if err := p.wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		sent = append(sent, now)
		now = now.Add(time.Duration(i%7) * 100 * time.Millisecond) // Kaneo's own time
	}
	for i := range sent {
		n := 0
		for _, s := range sent[i:] {
			if s.Sub(sent[i]) < time.Minute {
				n++
			}
		}
		if n > 80 {
			t.Fatalf("%d requests in the minute from request %d, want at most 80", n, i)
		}
	}
	if sent[0] != time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC) {
		t.Error("the first request waited")
	}
}

func TestRetryAfter(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		header string
		want   time.Duration
		ok     bool
	}{
		{"7", 7 * time.Second, true}, {"0", 0, true}, {"-3", 0, true}, {"", 0, false}, {"soon", 0, false},
		{"99999999999999", time.Hour, true},
		{"Wed, 30 Dec 2026 10:00:20 GMT", 20 * time.Second, true}, {"Wed, 30 Dec 2026 09:00:00 GMT", 0, true},
	} {
		if got, ok := retryAfter(c.header, now); got != c.want || ok != c.ok {
			t.Errorf("%q: %s %v, want %s %v", c.header, got, ok, c.want, c.ok)
		}
	}
}

const goodConfig = `kaneo:
  url: http://127.0.0.1:5173/
  workspace: ws
repositories:
  - {name: one, key: ONE, dashboard: "http://127.0.0.1:7733"}
  - {name: two, key: TWO, dashboard: "http://127.0.0.1:7734"}
`

func TestConfig(t *testing.T) {
	t.Parallel()
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == KeyVar {
				return v
			}
			return ""
		}
	}
	c, err := readConfig(strings.NewReader(goodConfig), env("k1"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Interval != 5*time.Minute || c.Timeout != 2*time.Minute || c.Kaneo.PerMinute != 80 || c.Kaneo.URL != "http://127.0.0.1:5173" || c.key != "k1" || len(c.Repositories) != 2 {
		t.Errorf("the defaults read %+v", c)
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "key")
	if err := os.WriteFile(file, []byte("k2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	withFile := strings.Replace(goodConfig, "workspace: ws", "workspace: ws\n  key_file: "+file, 1)
	for want, v := range map[string]string{"k2": "", "k1": "k1"} { // the environment wins
		if c, err := readConfig(strings.NewReader(withFile), env(v)); err != nil || c.key != want {
			t.Errorf("with %s=%q: %v, %+v; want the key %s", KeyVar, v, err, c, want)
		}
	}

	edit := func(old, new string) string {
		if !strings.Contains(goodConfig, old) {
			t.Fatalf("the configuration has no %q", old)
		}
		return strings.Replace(goodConfig, old, new, 1)
	}
	for name, c := range map[string]struct{ text, key, says string }{
		"empty":                  {"", "k", "empty"},
		"no key":                 {goodConfig, "", KeyVar},
		"two keys":               {goodConfig, "a\nb", KeyVar},
		"a key for a file":       {strings.Replace(withFile, file, "abc-secret", 1), "", "key_file"},
		"a key in it":            {edit("workspace: ws", "workspace: ws\n  key: abc-secret"), "k", "field key not found"},
		"an unknown field":       {goodConfig + "every: 5m\n", "k", "every"},
		"a second document":      {goodConfig + "---\n" + goodConfig, "k", "more than one"},
		"no workspace":           {edit("workspace: ws", "workspace: ''"), "k", "workspace"},
		"no address":             {edit("url: http://127.0.0.1:5173/", "url: 127.0.0.1:5173"), "k", "kaneo.url"},
		"a password in it":       {edit("http://127.0.0.1:5173/", "http://me:abc-secret@h/"), "k", "kaneo.url"},
		"no repositories":        {edit(goodConfig[strings.Index(goodConfig, "repositories:"):], "repositories: []\n"), "k", "repositories"},
		"no name":                {edit("name: one", "name: ''"), "k", "name"},
		"one name twice":         {edit("name: two", "name: One"), "k", "same name"},
		"one key twice":          {edit("key: TWO", "key: one"), "k", "same key"},
		"one dashboard twice":    {edit("7734", "7733"), "k", "same dashboard"},
		"localhost":              {edit("127.0.0.1:7734", "localhost:7734"), "k", "two"},
		"another address":        {edit("127.0.0.1:7734", "10.0.0.2:7734"), "k", "two"},
		"a path":                 {edit(":7734", ":7734/api/state"), "k", "two"},
		"no such port":           {edit(":7734", ":77340"), "k", "two"},
		"an interval of nothing": {goodConfig + "interval: 0s\n", "k", "interval"},
		"a number for a time":    {goodConfig + "timeout: 5\n", "k", "5"},
		"a timeout before now":   {goodConfig + "timeout: -1s\n", "k", "timeout"},
		"a blank assignee":       {edit("workspace: ws", "workspace: ws\n  assignee: \" \""), "k", "kaneo.assignee"},
		"no requests":            {edit("workspace: ws", "workspace: ws\n  requests_per_minute: 0"), "k", "requests_per_minute"},
	} {
		_, err := readConfig(strings.NewReader(c.text), env(c.key))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want an error that says %q", name, err, c.says)
		} else if strings.Contains(err.Error(), "abc-secret") {
			t.Errorf("%s: the secret is printed: %v", name, err)
		}
	}
}

// Every column a state can map to is one the board has.
func TestColumnsAreMade(t *testing.T) {
	t.Parallel()
	for s, name := range byState {
		if name != backlog && !slices.ContainsFunc(columns, func(c column) bool { return c.name == name }) {
			t.Errorf("%s maps to %q, which is no column", s, name)
		}
	}
}
