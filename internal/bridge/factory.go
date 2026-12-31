package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// answer is what the bridge reads of a dashboard's /api/state.
type answer struct {
	Items []row    `json:"items"`
	Queue []queued `json:"queue"`
	// RunLog: the clone's run log holds a line, so a cost of 0 is one.
	RunLog bool `json:"run_log"`
	// Merge is who merges a green pull request: self, or else the owner.
	Merge string   `json:"merge"`
	Notes []string `json:"notes"`
}

// row is an item, or a decision waiting on someone.
type row struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	State      string   `json:"state"`
	Next       string   `json:"next"`
	Branch     string   `json:"branch"`
	PR         string   `json:"pr"`
	Priority   string   `json:"priority"`
	OwnerReads bool     `json:"owner_reads"`
	MergeHeld  bool     `json:"merge_held"`
	CostUSD    float64  `json:"cost_usd"`
	Notes      []string `json:"notes"`
}

// unread says the dashboard could not ask the forge about the row, whose
// state was then derived as if it had no pull request.
func (r row) unread() bool {
	return slices.ContainsFunc(r.Notes, func(n string) bool { return strings.Contains(n, "lookup failed") })
}

// queued is an entry of the person's queue: a row that waits on a person,
// one criterion of a done item to try, or a discussion whose last reply
// asks something.
type queued struct {
	ID           string     `json:"id"`
	Kind         string     `json:"kind"` // person, try or discussion
	URL          string     `json:"url"`  // a discussion's issue
	Reasons      string     `json:"reasons"`
	AC           string     `json:"ac"`
	Criterion    string     `json:"criterion"`
	WaitingSince *time.Time `json:"waiting_since"`
}

// noRedirect: a redirect is an answer the bridge does not expect, and Go
// would carry Kaneo's key along to wherever it points.
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// dashboard is the client of one, for one pass.
type dashboard struct {
	url    string
	client *http.Client
}

func newDashboard(url string, timeout time.Duration) *dashboard {
	// A dashboard is on this machine: no proxy is asked for it.
	return &dashboard{url, &http.Client{Timeout: timeout, CheckRedirect: noRedirect, Transport: &http.Transport{}}}
}

func (d *dashboard) close() { d.client.CloseIdleConnections() }

// refused is a dashboard's answer that it did not do what was asked: its
// status, and what the route itself says, empty when it was not the route
// that answered.
type refused struct {
	code        int
	status      string
	why, reason string
}

func (e *refused) Error() string {
	if e.why == "" {
		return "it answered " + e.status
	}
	return "it answered " + e.status + ": " + e.why
}

// final says the route would not, rather than could not now.
func (e *refused) final() bool { return e.why != "" && e.code < 500 }

// ask sends one request, with a body of the type kind, and reads the JSON
// answered into out. The error is a *refused, or the dashboard did not
// answer: a write may then have been done.
func (d *dashboard) ask(ctx context.Context, method, path, kind, body string, out any) (code int, err error) {
	req, err := http.NewRequestWithContext(ctx, method, d.url+path, strings.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	res, err := d.client.Do(req)
	if err != nil {
		return 0, why(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, why(err)
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusAccepted {
		var said struct{ Error, Reason string }
		json.Unmarshal(b, &said) // a reason is a help, not a need
		return 0, &refused{res.StatusCode, res.Status, said.Error, said.Reason}
	}
	if err := json.Unmarshal(b, out); err != nil {
		return 0, fmt.Errorf("its answer is not %s's JSON: %w", path, err)
	}
	return res.StatusCode, nil
}

// state asks for /api/state.
func (d *dashboard) state(ctx context.Context) (*answer, error) {
	var a answer
	if _, err := d.ask(ctx, http.MethodGet, "/api/state", "", "", &a); err != nil {
		return nil, err
	}
	if a.Items == nil {
		return nil, errors.New("its answer lists no items")
	}
	return &a, nil
}

// threads is what the bridge reads of /api/discussions.
type threads struct {
	Off     string   `json:"off"` // why no session answers here
	Threads []thread `json:"threads"`
}

// thread is one issue linked to an item or a decision.
type thread struct {
	ID       string     `json:"id"`
	Issue    int        `json:"issue"`
	State    string     `json:"state"`
	OwedAt   *time.Time `json:"owed_at"` // the newest comment no reply has read
	Comments []struct {
		ID   int64     `json:"id"`
		At   time.Time `json:"at"`
		Form string    `json:"form"` // a reply's, or empty
		URL  string    `json:"url"`
		Body string    `json:"body"`
	} `json:"comments"`
}

// newest names the newest comment that is no reply: its id, or for the
// issue's own text, whose id is 0 on every issue (T-154), the issue.
func (t thread) newest() string {
	var id int64
	for _, c := range t.Comments {
		if c.Form == "" {
			id = max(id, c.ID)
		}
	}
	if id == 0 {
		return "issue-" + strconv.Itoa(t.Issue)
	}
	return strconv.FormatInt(id, 10)
}

func (d *dashboard) threads(ctx context.Context) (*threads, error) {
	var t threads
	if _, err := d.ask(ctx, http.MethodGet, "/api/discussions", "", "", &t); err != nil {
		return nil, err
	}
	if t.Threads == nil {
		return nil, errors.New("its answer lists no discussions")
	}
	return &t, nil
}

// did is what a write route says it did.
type did struct {
	Done string `json:"done"`
	URL  string `json:"url"`
}

// post asks one of the dashboard's write routes, as its page's forms do.
func (d *dashboard) post(ctx context.Context, path string, form url.Values) (code int, what did, err error) {
	code, err = d.ask(ctx, http.MethodPost, path, "application/x-www-form-urlencoded", form.Encode(), &what)
	return code, what, err
}

// why is a request's error without the method and address Go puts before it.
func why(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
