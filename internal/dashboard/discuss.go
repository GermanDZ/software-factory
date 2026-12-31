package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// The routes a board's bridge uses (T-152): the discussions there are, a
// card's comments put on one, a reply started, a request filed with nobody
// waiting on the page.

// closedFor is how long after it closed an issue is still listed, so that
// a reply posted just before is seen.
const closedFor = 14 * 24 * time.Hour

// Threads is what GET /api/discussions gives.
type Threads struct {
	// Off is why no session answers a discussion here, empty when one does.
	Off     string   `json:"off"`
	Threads []Thread `json:"threads"`
}

// Thread is one linked issue, with what trusted people and the factory
// wrote on it.
type Thread struct {
	ID    string     `json:"id"`
	Issue int        `json:"issue"`
	URL   string     `json:"url"`
	Open  bool       `json:"open"`
	State state.Name `json:"state"`
	// OwedAt is when the newest comment no reply has read was made.
	OwedAt   *time.Time    `json:"owed_at"`
	Comments []ThreadWords `json:"comments"`
}

// ThreadWords is one comment: Form is a reply's (answer, question,
// proposal, applied) or empty, and From the board's comment it was relayed
// from.
type ThreadWords struct {
	ID   int64     `json:"id"`
	At   time.Time `json:"at"`
	Form string    `json:"form"`
	From string    `json:"from"`
	URL  string    `json:"url"`
	Body string    `json:"body"`
}

// threads reads the linked issues, whatever the adapter's discussions:
// says: a comment is relayed even where no session answers it.
func (s *Server) threads(e *state.Engine) (*Threads, error) {
	out := &Threads{Off: e.Adapter.DiscussionsOff(), Threads: []Thread{}}
	issues, err := tools.BoardIssues(e, s.Runner.Environ, s.now().Add(-closedFor))
	if errors.Is(err, tools.ErrNoIssues) {
		return out, nil
	} else if err != nil {
		return nil, fail(http.StatusBadGateway, "the issues were not read: %v", err)
	}
	for _, d := range e.Linked(issues) {
		t := Thread{ID: d.ID, Issue: d.Issue.Number, URL: d.Issue.URL, Open: !d.Issue.Closed, State: d.State, Comments: []ThreadWords{}}
		for _, c := range d.Issue.Comments {
			w := ThreadWords{ID: c.ID, At: c.At, Form: state.ReplyForm(c.Body), URL: c.URL, Body: c.Body}
			if w.Form == "" {
				w.From = state.BoardKey(c.Body)
			}
			if at := c.At; d.Unread(c.ID) && (t.OwedAt == nil || at.After(*t.OwedAt)) {
				t.OwedAt = &at
			}
			t.Comments = append(t.Comments, w)
		}
		out.Threads = append(out.Threads, t)
	}
	return out, nil
}

// maxRelay bounds the body of a relay: Kaneo's comments are 10,000
// characters at most.
const maxRelay = 8 << 20

// relay puts a card's comments on id's issue (tools.Relay).
func (s *Server) relay(e *state.Engine, r *http.Request) (any, error) {
	id := r.PathValue("id")
	if !idRe.MatchString(id) || e.Known(id) != nil {
		return nil, fail(http.StatusNotFound, "no item or decision %q", id)
	}
	var in struct {
		Comments []tools.BoardComment `json:"comments"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxRelay)).Decode(&in); err != nil {
		return nil, fail(http.StatusBadRequest, "the comments are not the JSON expected: %v", err)
	}
	if len(in.Comments) == 0 {
		return nil, fail(http.StatusBadRequest, "a relay takes comments")
	}
	for _, c := range in.Comments {
		if !tools.BoardKeyRe.MatchString(c.Key) || c.At.IsZero() || strings.TrimSpace(c.Text) == "" {
			return nil, fail(http.StatusBadRequest, "a comment takes a key, a time and a text")
		}
	}
	done, err := tools.Relay(e, s.Runner.Environ, id, in.Comments)
	if errors.Is(err, tools.ErrNoIssues) {
		return nil, fail(http.StatusConflict, "%v", err)
	} else if err != nil {
		return nil, fail(http.StatusBadGateway, "%v", err)
	}
	return struct {
		*tools.Relayed
		Off string `json:"off"`
	}{done, e.Adapter.DiscussionsOff()}, nil
}

// jobs are the sessions this server runs with no request waiting on them,
// one at a time.
type jobs struct {
	session sync.Mutex // held while one runs

	mu       sync.Mutex
	stopping bool
	running  sync.WaitGroup
	filings  map[string]*filing // by the request's key, until a restart
}

// filing is a request being filed: what came of it once done.
type filing struct {
	done bool
	id   string
	err  error
}

// start runs f beside the requests, unless the server is stopping.
func (j *jobs) start(f func()) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.stopping {
		return false
	}
	j.running.Add(1)
	go func() { defer j.running.Done(); f() }()
	return true
}

func (j *jobs) stopped() bool { j.mu.Lock(); defer j.mu.Unlock(); return j.stopping }

// stop lets nothing more start and waits for what runs: a session ends at
// the signal that ends the server (runner.runSession), and its line must
// still be written.
func (j *jobs) stop() {
	j.mu.Lock()
	j.stopping = true
	j.mu.Unlock()
	j.running.Wait()
}

// reply starts the session that answers id's issue, when nothing that
// holds factory run holds it (runner.ReplyWait), and answers before it ends.
func (s *Server) reply(e *state.Engine, r *http.Request) (string, error) {
	id := r.PathValue("id")
	n, err := strconv.Atoi(r.FormValue("issue"))
	if err != nil || n <= 0 || !idRe.MatchString(id) {
		return "", fail(http.StatusBadRequest, "a reply takes an id and its issue's number")
	}
	// Taken before the run log is read and held to the session's end, so a
	// second request never falls between the two.
	if !s.jobs.session.TryLock() {
		return "", refuse(runner.ReplyBusy, "the dashboard is running a session already")
	}
	word, why, err := s.Runner.ReplyWait(context.Background(), e, id, n)
	if err != nil {
		err = fail(http.StatusBadGateway, "%v", err)
	} else if word != "" {
		err = refuse(word, why)
	}
	if err == nil && !s.jobs.start(func() {
		defer s.jobs.session.Unlock()
		if s.jobs.stopped() {
			return
		}
		if _, err := s.Runner.Reply(id, n); err != nil {
			s.logf("%s: the reply on issue #%d: %v", id, n, err)
		}
	}) {
		err = fail(http.StatusServiceUnavailable, "the dashboard is stopping")
	}
	if err != nil {
		s.jobs.session.Unlock()
		return "", err
	}
	return fmt.Sprintf("a session is answering %s's issue #%d", id, n), nil
}

// file files the request of key in a session nobody waits for, once: asked
// again it says how that stands. The status is 202 until the session ends.
func (s *Server) file(key, sentence string, askedBefore bool) (int, string, error) {
	j := &s.jobs
	j.mu.Lock()
	f := j.filings[key]
	if f != nil {
		now := *f
		j.mu.Unlock()
		switch {
		case !now.done:
			return http.StatusAccepted, "being filed", nil
		case now.err != nil:
			return 0, "", refuse("failed", "factory file: "+now.err.Error())
		}
		return http.StatusOK, filedAs(now.id), nil
	}
	if askedBefore {
		j.mu.Unlock()
		return 0, "", &httpError{http.StatusGone, "the dashboard was restarted meanwhile, so it is not known whether the request was filed; look for it before you ask again", "gone"}
	}
	f = &filing{}
	if j.filings == nil {
		j.filings = map[string]*filing{}
	}
	j.filings[key] = f
	j.mu.Unlock()
	ended := func(id string, err error) {
		j.mu.Lock()
		f.done, f.id, f.err = true, id, err
		j.mu.Unlock()
	}
	if !j.start(func() {
		j.session.Lock()
		defer j.session.Unlock()
		if j.stopped() {
			ended("", errors.New("the dashboard stopped before it started"))
			return
		}
		ended(s.Runner.File(sentence))
	}) {
		return 0, "", fail(http.StatusServiceUnavailable, "the dashboard is stopping")
	}
	return http.StatusAccepted, "being filed", nil
}

func filedAs(id string) string {
	return "filed " + id + "; it reads filing until its pull request merges"
}
