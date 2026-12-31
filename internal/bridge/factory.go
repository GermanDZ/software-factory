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

// readState asks one dashboard for /api/state.
func readState(ctx context.Context, dashboard string, timeout time.Duration) (*answer, error) {
	// A dashboard is on this machine: no proxy is asked for it.
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	client := &http.Client{Timeout: timeout, CheckRedirect: noRedirect, Transport: tr}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dashboard+"/api/state", nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, why(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, why(err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("it answered %s", res.Status)
	}
	var a answer
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("its answer is not /api/state's JSON: %w", err)
	}
	if a.Items == nil {
		return nil, errors.New("its answer lists no items")
	}
	return &a, nil
}

// why is a request's error without the method and address Go puts before it.
func why(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
