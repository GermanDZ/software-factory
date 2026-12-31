package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The cases of T-151 its acceptance tests leave out, on their fake Kaneo.

// twoCards is a dashboard's answer with a ready and a done item.
const twoCards = `{"items":[{"id":"T-1","title":"one","state":"ready","next":"sf-build","cost_usd":1},{"id":"T-2","title":"two","state":"done","cost_usd":2}],"queue":[],"run_log":true,"merge":"self"}`

// before stands in front of the fake: it answers the requests take says it
// did, and passes the rest on.
func before(t *testing.T, k *fakeKaneo, take func(w http.ResponseWriter, r *http.Request, body string) bool) string {
	t.Helper()
	u, err := url.Parse(k.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(u)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if !take(w, r, string(b)) {
			r.Body = io.NopCloser(strings.NewReader(string(b)))
			proxy.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func answers(t *testing.T, body string) (*canned, source) {
	c := &canned{body: []byte(body)}
	return c, source{"one", "ONE", newAnswer(t, c).srv.URL}
}

func TestOneCardRefused(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	_, src := answers(t, twoCards)
	at := before(t, k, func(w http.ResponseWriter, r *http.Request, body string) bool {
		if r.Method != "POST" || !strings.Contains(body, `"T-1 one"`) {
			return false
		}
		w.WriteHeader(422)
		io.WriteString(w, `{"message":"Title is\nunlucky, `+fkKey+`"}`)
		return true
	})
	code, out := once(t, config(t, at, "", src))
	if code != 1 {
		t.Errorf("exited %d, want 1", code)
	}
	says(t, "one card refused", out, "one", "T-1", "422", "Title is")
	if b := k.board(t, "ONE"); len(b.Cards) != 1 || b.Cards["T-2"].State != "done" {
		t.Errorf("the board holds %+v, want T-2 alone", b.Cards)
	}
}

// A list that does not add up stops the repository: a card not seen there
// would be made twice.
func TestAListThatDoesNotAddUp(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"fewer than the total": `{"data":{"columns":[],"archivedTasks":[],"plannedTasks":[]},"pagination":{"total":2,"totalPages":1}}`,
		"no total":             `{"data":{"columns":[]}}`,
		"null":                 `null`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newKaneo(t)
			_, src := answers(t, twoCards)
			pass(t, config(t, k.srv.URL, "", src))
			k.wrote()
			at := before(t, k, func(w http.ResponseWriter, r *http.Request, _ string) bool {
				if !strings.HasPrefix(r.URL.Path, "/api/task/tasks/") {
					return false
				}
				io.WriteString(w, body)
				return true
			})
			if code, out := once(t, config(t, at, "", src)); code != 1 {
				t.Errorf("exited %d, want 1:\n%s", code, out)
			}
			wroteOnly(t, name, k.wrote())
		})
	}
}

// The key goes to the configured address alone.
func TestARedirectIsNotFollowed(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	asked := 0
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked++
		mu.Unlock()
		io.WriteString(w, "[]")
	}))
	t.Cleanup(other.Close)
	k := newKaneo(t)
	k.setDown(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) })
	_, src := answers(t, twoCards)
	code, out := once(t, config(t, k.srv.URL, "", src))
	mu.Lock()
	defer mu.Unlock()
	if code != 1 || asked != 0 {
		t.Errorf("exited %d and asked the other address %d times, want 1 and 0", code, asked)
	}
	says(t, "a redirect", out, "kaneo", "302")
}

// A column a person deleted is made once, though its slug is now another.
func TestADeletedColumnIsMadeOnce(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	_, src := answers(t, twoCards)
	cfg := config(t, k.srv.URL, "", src)
	pass(t, cfg)
	k.edit(func() {
		p := k.projects[0]
		for i, c := range p.columns {
			if c.Slug == "to-do" {
				p.columns = append(p.columns[:i:i], p.columns[i+1:]...)
				break
			}
		}
		for _, c := range k.tasks {
			if c.Status == "to-do" {
				c.Status = "done"
			}
		}
	})
	pass(t, cfg)
	b := k.board(t, "ONE")
	if len(b.Columns) != len(theColumns) || b.Cards["T-1"].Column != "To Do" {
		t.Errorf("the columns are %q and T-1 is in %q", b.Columns, b.Cards["T-1"].Column)
	}
	k.wrote()
	pass(t, cfg)
	wroteOnly(t, "the pass after", k.wrote())
}

// Before T-153 the bridge made a deleted "to-do" again as Ready, whose slug
// is then its own: it is that column still, and no fifth one is made.
func TestAColumnTheOldBridgeMadeAgainIsToDo(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	_, src := answers(t, twoCards)
	cfg := config(t, k.srv.URL, "", src)
	pass(t, cfg)
	k.edit(func() {
		for _, c := range k.projects[0].columns {
			if c.Slug == "to-do" {
				c.Name, c.Slug = "Ready", "ready"
			}
		}
		for _, c := range k.tasks {
			if c.Status == "to-do" {
				c.Status = "ready"
			}
		}
	})
	pass(t, cfg)
	k.columnsAre(t, "after the update", "ONE", "To Do (ready)", "In Progress (in-progress)", "In Review (in-review)", "Done (done) final")
	if c := k.board(t, "ONE").Cards["T-1"]; c.Column != "To Do" {
		t.Errorf("T-1 is in %q, want To Do", c.Column)
	}
	quietPass(t, "after the update", cfg, k)
}

// A decision made is listed no more, but a question asked on its issue still
// waits for a person (T-149): its card must not be lost in Done.
func TestADecisionMadeThatStillWaits(t *testing.T) {
	t.Parallel()
	c, k := &canned{}, newKaneo(t)
	cfg := config(t, k.srv.URL, assignOwner, source{"one", "ONE", newAnswer(t, c).srv.URL})
	for _, step := range []struct {
		when string
		body []byte
		want spot
	}{
		{"proposed", stateOf("self", []js{rowIs("D-1", "proposed", "sf-judge-owner")}), spot{atReview, "proposed", "sf-judge-owner", "", ""}},
		{"decided, and a question on it", stateOf("self", []js{}, talkOf("D-1")), spot{atReview, "decided", "answer", owner, ""}},
		{"answered", stateOf("self", []js{}), spot{atDone, "decided", "none", "", ""}},
	} {
		c.set(step.body)
		pass(t, cfg)
		sameSpots(t, step.when, k.spots(t, "ONE"), map[string]spot{"D-1": step.want})
		quietPass(t, step.when, cfg, k)
	}
}

func TestWhatTheDashboardSaysIsPrinted(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	_, src := answers(t, `{"items":[{"id":"T-1","title":"one","state":"simmering"}],"queue":[],"notes":["fetch failed,\nreading the last fetched base"]}`)
	code, out := once(t, config(t, k.srv.URL, "", src))
	if code != 0 {
		t.Errorf("exited %d, want 0:\n%s", code, out)
	}
	says(t, "a note", out, "one", "fetch failed, reading the last fetched base")
	says(t, "an unknown state", out, "one", "T-1", "simmering", "In Progress")
	// A dashboard from before run_log and merge.
	if c := k.board(t, "ONE").Cards["T-1"]; c.Column != "In Progress" || c.Cost != "not known" || c.Next != "none" {
		t.Errorf("T-1 reads %+v", c)
	}
}

func TestBadCommandLines(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	good := config(t, k.srv.URL, "", source{"one", "ONE", "http://127.0.0.1:1"})
	bad := config(t, k.srv.URL, "color: red\n", source{"one", "ONE", "http://127.0.0.1:1"})
	for name, c := range map[string]struct {
		cfg  string
		args []string
	}{
		"an unknown flag":       {good, []string{"--twice"}},
		"an argument":           {good, []string{"--once", "now"}},
		"no such configuration": {filepath.Join(t.TempDir(), "none.yml"), []string{"--once"}},
		"an unknown field":      {bad, []string{"--once"}},
		"no configuration":      {"", []string{"--once"}},
	} {
		cmd, errs := bridge(t, c.cfg, c.args...)
		cmd.Run()
		if code := cmd.ProcessState.ExitCode(); code != 2 || errs.String() == "" {
			t.Errorf("%s: exited %d, want 2, and said %q", name, code, errs)
		}
	}
	if len(k.wrote()) != 0 {
		t.Error("Kaneo was written")
	}
}

// Two bridges on one configuration would each make the card the other is
// making: the second is refused while the first runs, and not after.
func TestASecondBridgeIsRefused(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	_, src := answers(t, twoCards)
	held, let := make(chan struct{}), make(chan struct{})
	var first sync.Once
	cfg := config(t, before(t, k, func(http.ResponseWriter, *http.Request, string) bool {
		first.Do(func() { close(held); <-let })
		return false
	}), "", src)
	ended := make(chan int, 1)
	cmd, errs := bridge(t, cfg, "--once")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { cmd.Wait(); ended <- cmd.ProcessState.ExitCode() }()
	select {
	case <-held:
	case code := <-ended:
		close(let)
		t.Fatalf("the first bridge ended early, %d:\n%s", code, errs)
	}
	code, out := once(t, cfg)
	close(let)
	if code != 1 || !strings.Contains(out, "another bridge") {
		t.Errorf("the second bridge exited %d and said %q", code, out)
	}
	if code := <-ended; code != 0 {
		t.Errorf("the first bridge exited %d:\n%s", code, errs)
	}
	pass(t, cfg)
}

// A signal ends the loop in the middle of a pass, and nobody is blamed for
// not answering; passes start an interval apart and never overlap.
func TestTheLoopsPassesAndItsEnd(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	var mu sync.Mutex
	var began []time.Time
	busy, held := false, make(chan struct{})
	at := before(t, k, func(w http.ResponseWriter, r *http.Request, _ string) bool {
		mu.Lock()
		if busy {
			t.Error("two passes ran at once")
		}
		n := len(began)
		if r.URL.Path == "/api/project" && r.Method == "GET" { // a pass's first request
			n++
			began = append(began, time.Now())
		}
		busy = true
		mu.Unlock()
		defer func() { mu.Lock(); busy = false; mu.Unlock() }()
		if n == 3 {
			close(held)
			<-r.Context().Done()
			return true
		}
		return false
	})
	_, src := answers(t, twoCards)
	cmd, errs := bridge(t, config(t, at, "interval: 1s\n", src))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { cmd.Wait(); close(ended) }()
	t.Cleanup(func() { cmd.Process.Kill(); <-ended })
	for _, c := range []struct {
		what string
		on   <-chan struct{}
		then func()
	}{{"the third pass", held, func() { cmd.Process.Signal(syscall.SIGTERM) }}, {"the end", ended, func() {}}} {
		select {
		case <-c.on:
			c.then()
		case <-time.After(30 * time.Second):
			t.Fatalf("30 seconds passed without %s:\n%s", c.what, errs)
		}
	}
	if code := cmd.ProcessState.ExitCode(); code != 0 || strings.Contains(errs.String(), "did not answer") {
		t.Errorf("SIGTERM ended the loop with %d:\n%s", code, errs)
	}
	mu.Lock()
	defer mu.Unlock()
	for i := 1; i < len(began); i++ {
		if d := began[i].Sub(began[i-1]); d < 800*time.Millisecond {
			t.Errorf("pass %d began %s after the one before, want about a second", i+1, d)
		}
	}
}

// A dashboard whose forge does not answer derives an item without its pull
// request: that card is left as it is, and no wait is hidden.
func TestAForgeThatDoesNotAnswer(t *testing.T) {
	t.Parallel()
	r, k := alpha(t), newKaneo(t)
	cfg := config(t, k.srv.URL, "", source{"alpha", "AA", newDoor(t, r.serve()).srv.URL})
	pass(t, cfg)
	want := k.board(t, "AA")
	if want.Cards["T-7"].Column != "In Review" {
		t.Fatalf("T-7 is in %q", want.Cards["T-7"].Column)
	}
	k.wrote()
	prs := filepath.Join(r.bin, "prs.json")
	if err := os.Rename(prs, prs+".away"); err != nil {
		t.Fatal(err)
	}
	r.accept("D-1", "a call to judge") // what git says still moves
	code, out := once(t, cfg)
	if code != 1 {
		t.Errorf("exited %d, want 1:\n%s", code, out)
	}
	says(t, "no forge", out, "alpha", "T-7", "left as")
	now := k.board(t, "AA")
	if now.Cards["T-7"] != want.Cards["T-7"] {
		t.Errorf("T-7's card is\n%+v\nwant\n%+v", now.Cards["T-7"], want.Cards["T-7"])
	}
	if len(now.Cards) != len(want.Cards) || now.Cards["D-1"].State != "decided" {
		t.Errorf("%d cards, want %d, and D-1 reads %q", len(now.Cards), len(want.Cards), now.Cards["D-1"].State)
	}
	if err := os.Rename(prs+".away", prs); err != nil {
		t.Fatal(err)
	}
	pass(t, cfg)
}

// After Kaneo went silent a pass that overran its interval is not followed
// at once: a card still being stored would not be on the board it reads.
func TestAPauseAfterNoAnswer(t *testing.T) {
	t.Parallel()
	k := newKaneo(t)
	var mu sync.Mutex
	var failed, again time.Time
	at := before(t, k, func(http.ResponseWriter, *http.Request, string) bool {
		mu.Lock()
		defer mu.Unlock()
		if failed.IsZero() {
			time.Sleep(1200 * time.Millisecond) // longer than the interval
			failed = time.Now()
			panic(http.ErrAbortHandler)
		}
		if again.IsZero() {
			again = time.Now()
		}
		return false
	})
	_, src := answers(t, twoCards)
	cmd, errs := bridge(t, config(t, at, "interval: 1s\n", src))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	eventually(t, "the next pass had not begun: "+errs.String(), func() bool { mu.Lock(); defer mu.Unlock(); return !again.IsZero() })
	mu.Lock()
	defer mu.Unlock()
	if d := again.Sub(failed); d < 900*time.Millisecond {
		t.Errorf("the next pass began %s after Kaneo went silent, want a second", d)
	}
}
