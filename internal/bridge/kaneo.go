package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	kaneoTimeout = 30 * time.Second
	maxWait      = time.Minute // the longest Retry-After waited for
	maxRefusals  = 5           // 429s in a row for one request
	pageSize     = 100         // the most Kaneo gives
	labelColor   = "#6b7280"   // of a label the workspace lacks
)

// kaneo is the client of Kaneo's API, one request at a time.
type kaneo struct {
	api, key string
	client   *http.Client
	pace     pacer
}

func newKaneo(c *config) *kaneo {
	return &kaneo{
		api: c.Kaneo.URL + "/api", key: c.key,
		client: &http.Client{Timeout: kaneoTimeout, CheckRedirect: noRedirect},
		pace:   pacer{gap: time.Minute / time.Duration(c.Kaneo.PerMinute), now: time.Now, sleep: sleep},
	}
}

// pacer spaces requests evenly, so that no minute holds more than its share.
type pacer struct {
	gap   time.Duration
	next  time.Time
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
}

func (p *pacer) wait(ctx context.Context) error {
	if d := p.next.Sub(p.now()); d > 0 {
		if err := p.sleep(ctx, d); err != nil {
			return err
		}
	}
	p.next = p.now().Add(p.gap)
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// noAnswer is Kaneo not answering, or answering that it cannot now: the
// pass ends, and a later one reads the board again.
type noAnswer struct{ why error }

func (e *noAnswer) Error() string { return e.why.Error() }

// refusal is Kaneo refusing one request.
type refusal struct {
	code    int
	status  string
	message string
}

func (e *refusal) Error() string {
	if e.message == "" {
		return "Kaneo answered " + e.status
	}
	return "Kaneo answered " + e.status + ": " + e.message
}

// do sends one request and reads its answer into out. It is sent again only
// after a 429, which says Kaneo did nothing: a write whose answer never came
// may have been stored, and only the next pass's reading can tell.
func (k *kaneo) do(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	for try := 1; ; try++ {
		if err := k.pace.wait(ctx); err != nil {
			return &noAnswer{err}
		}
		res, b, err := k.send(ctx, method, path, body)
		if err != nil {
			return &noAnswer{why(err)}
		}
		var said struct {
			Message string `json:"message"`
		}
		switch code := res.StatusCode; {
		case code == http.StatusTooManyRequests:
			d, ok := retryAfter(res.Header.Get("Retry-After"), k.pace.now())
			if !ok || d > maxWait || try == maxRefusals {
				return &noAnswer{fmt.Errorf("it answered %s, Retry-After %q", res.Status, res.Header.Get("Retry-After"))}
			}
			if err := k.pace.sleep(ctx, d); err != nil {
				return &noAnswer{err}
			}
		case code >= 200 && code < 300:
			if out == nil {
				return nil
			}
			if err := json.Unmarshal(b, out); err != nil {
				return &noAnswer{fmt.Errorf("its answer to %s %s is not the JSON expected: %w", method, path, err)}
			}
			return nil
		case code >= 400 && code < 500 && code != http.StatusUnauthorized:
			json.Unmarshal(b, &said) // a message is a help, not a need
			return &refusal{code, res.Status, said.Message}
		default:
			return &noAnswer{fmt.Errorf("it answered %s", res.Status)}
		}
	}
}

func (k *kaneo) send(ctx context.Context, method, path string, body []byte) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, k.api+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("x-api-key", k.key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := k.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	return res, b, err
}

// retryAfter reads the header, in seconds or as a date.
func retryAfter(h string, now time.Time) (time.Duration, bool) {
	if n, err := strconv.Atoi(strings.TrimSpace(h)); err == nil {
		// Bounded before it is multiplied, or a huge one turns negative.
		return time.Duration(min(max(n, 0), 3600)) * time.Second, true
	}
	if t, err := http.ParseTime(h); err == nil {
		return max(t.Sub(now), 0), true
	}
	return 0, false
}

// list is GET for a JSON list. A null is no list: read as an empty one, it
// would have everything made a second time.
func list[T any](ctx context.Context, k *kaneo, path string) ([]T, error) {
	var out []T
	if err := k.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, &noAnswer{fmt.Errorf("its answer to GET %s holds no list", path)}
	}
	return out, nil
}

type (
	kProject struct {
		ID       string  `json:"id"`
		Slug     string  `json:"slug"`
		Archived *string `json:"archivedAt"`
	}
	kColumn struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	kField struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		Position int    `json:"position"`
	}
	kValue struct {
		TaskID  string `json:"taskId"`
		FieldID string `json:"fieldId"`
		Value   any    `json:"value"`
	}
	// kLabel is a card's own copy of one of the workspace's labels.
	kLabel struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	kSetValue struct {
		TaskID  string `json:"taskId,omitempty"`
		FieldID string `json:"fieldId"`
		Value   string `json:"value"`
	}
)

// project is one of Kaneo's, with what it holds.
type project struct {
	k         *kaneo
	id        string
	workspace string
	assignee  string   // whom to assign, empty for nobody or once Kaneo refused them
	left      []string // what Kaneo refused of cards otherwise written, to be said
	archived  bool
	slugs     map[string]string // a place's name to the status of a card in it
	fields    map[string]string // a field's name to its id
	tasks     []task
}

// open finds the repository's project, makes what it lacks and reads its
// cards. Each part is looked for before it is made, so a setup cut short
// goes on from where it was.
func (k *kaneo) open(ctx context.Context, workspace, assignee string, r repository) (*project, error) {
	all, err := list[kProject](ctx, k, "/project?includeArchived=true&workspaceId="+url.QueryEscape(workspace))
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all, func(p kProject) bool { return strings.EqualFold(p.Slug, r.Key) })
	var at kProject
	if i >= 0 {
		at = all[i]
	} else if err := k.do(ctx, http.MethodPost, "/project", map[string]string{"name": r.Name, "workspaceId": workspace, "icon": "Layout", "slug": r.Key}, &at); err != nil {
		return nil, err
	}
	if at.ID == "" {
		return nil, &noAnswer{errors.New("it gave a project with no id")}
	}
	p := &project{k: k, id: at.ID, workspace: workspace, assignee: assignee, archived: at.Archived != nil, slugs: map[string]string{backlog: planned}, fields: map[string]string{}}
	for _, step := range []func(context.Context) error{p.makeColumns, p.makeFields, p.readTasks} {
		if err := step(ctx); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// makeColumns finds the board's columns, makes those a person deleted and
// gives a column this bridge once renamed Kaneo's name back. It touches no
// other: a board made before T-153 keeps its old ones (D-288 §8).
func (p *project) makeColumns(ctx context.Context) error {
	have, err := list[kColumn](ctx, p.k, "/column/"+url.PathEscape(p.id))
	if err != nil {
		return err
	}
	for _, want := range columns {
		i := -1
		// A deleted one made again no longer has the slug Kaneo gave it.
		for _, is := range []func(kColumn) bool{
			func(c kColumn) bool { return c.Slug == want.slug },
			func(c kColumn) bool { return strings.EqualFold(c.Name, want.name) },
			func(c kColumn) bool { return want.was != "" && c.Name == want.was },
		} {
			if i = slices.IndexFunc(have, is); i >= 0 {
				break
			}
		}
		var c kColumn
		if i >= 0 {
			c = have[i]
		} else {
			in := map[string]any{"name": want.name}
			if want.name == done {
				in["isFinal"] = true
			}
			if err := p.k.do(ctx, http.MethodPost, "/column/"+url.PathEscape(p.id), in, &c); err != nil {
				return err
			}
		}
		if c.ID == "" || c.Slug == "" {
			return &noAnswer{fmt.Errorf("it gave the column %s no id or no slug", want.name)}
		}
		if want.was != "" && c.Name == want.was {
			if err := p.k.do(ctx, http.MethodPut, "/column/"+url.PathEscape(c.ID), map[string]string{"name": want.name}, nil); err != nil {
				return err
			}
		}
		p.slugs[want.name] = c.Slug
	}
	return nil
}

func (p *project) makeFields(ctx context.Context) error {
	have, err := list[kField](ctx, p.k, "/custom-field/project/"+url.PathEscape(p.id))
	if err != nil {
		return err
	}
	slices.SortStableFunc(have, func(a, b kField) int { return a.Position - b.Position })
	for _, want := range fields {
		// Names are not unique, so another type's is another field.
		i := slices.IndexFunc(have, func(f kField) bool { return f.Name == want.name && f.Type == want.kind })
		var f kField
		if i >= 0 {
			f = have[i]
		} else if err := p.k.do(ctx, http.MethodPost, "/custom-field", map[string]string{"projectId": p.id, "name": want.name, "type": want.kind}, &f); err != nil {
			return err
		}
		if f.ID == "" {
			return &noAnswer{fmt.Errorf("it gave the field %s no id", want.name)}
		}
		p.fields[want.name] = f.ID
	}
	return nil
}

// kTasks is one page of a project's cards.
type kTasks struct {
	Data struct {
		Columns []struct {
			Tasks []task `json:"tasks"`
		} `json:"columns"`
		Archived []task `json:"archivedTasks"`
		Planned  []task `json:"plannedTasks"`
	} `json:"data"`
	Pagination *struct {
		Total      *int `json:"total"`
		TotalPages int  `json:"totalPages"`
		LabelPages int  `json:"relatedTotalPages"` // of this page's cards
	} `json:"pagination"`
}

func (r *kTasks) all() []task {
	out := slices.Concat(r.Data.Archived, r.Data.Planned)
	for _, c := range r.Data.Columns {
		out = append(out, c.Tasks...)
	}
	return out
}

func (k *kaneo) tasks(ctx context.Context, path string) (*kTasks, error) {
	var res kTasks
	if err := k.do(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	if res.Pagination == nil || res.Pagination.Total == nil {
		return nil, &noAnswer{errors.New("its list of cards does not say how many there are")}
	}
	return &res, nil
}

// readTasks reads every card and its values. A card missed here would be
// made twice, so a list that does not add up is an error.
func (p *project) readTasks(ctx context.Context) error {
	byID := map[string]*task{}
	var order []string
	total, pages := 0, 1
	for page := 1; page <= pages; page++ {
		path := fmt.Sprintf("/task/tasks/%s?limit=%d&page=%d&sortBy=number&sortOrder=asc", url.PathEscape(p.id), pageSize, page)
		res, err := p.k.tasks(ctx, path)
		if err != nil {
			return err
		}
		if page == 1 {
			total, pages = *res.Pagination.Total, res.Pagination.TotalPages
		} else if n := *res.Pagination.Total; n != total {
			return fmt.Errorf("the cards in Kaneo changed while they were read: %d, then %d", total, n)
		}
		for _, t := range res.all() {
			if byID[t.ID] == nil {
				order = append(order, t.ID)
			}
			t.values = map[string]string{}
			byID[t.ID] = &t
		}
		// The labels of a page's cards have pages of their own.
		for related := 2; related <= res.Pagination.LabelPages; related++ {
			more, err := p.k.tasks(ctx, fmt.Sprintf("%s&relatedPage=%d", path, related))
			if err != nil {
				return err
			}
			for _, t := range more.all() {
				if of := byID[t.ID]; of != nil {
					of.Labels = append(of.Labels, t.Labels...)
				}
			}
		}
	}
	if len(order) != total {
		return fmt.Errorf("the project in Kaneo has %d cards and %d were listed", total, len(order))
	}
	if total == 0 {
		return nil
	}
	values, err := list[kValue](ctx, p.k, "/custom-field/project/"+url.PathEscape(p.id)+"/values")
	if err != nil {
		return err
	}
	for _, v := range values {
		text, _ := v.Value.(string)
		for name, id := range p.fields {
			if t := byID[v.TaskID]; t != nil && id == v.FieldID {
				t.values[name] = strings.TrimSpace(text)
			}
		}
	}
	for _, id := range order {
		p.tasks = append(p.tasks, *byID[id])
	}
	return nil
}

// created is when the card was made, zero when Kaneo does not say.
func (t task) created() time.Time {
	at, _ := time.Parse(time.RFC3339, t.Created)
	return at
}

// kEvent is one line of a card's history, or of the workspace's.
type kEvent struct {
	ID     string `json:"id"`
	TaskID string `json:"taskId"`
	Type   string `json:"type"`
	UserID string `json:"userId"` // empty for an automation's
	At     string `json:"createdAt"`
	// Data is what a change was from and to.
	Data struct {
		OldStatus   string `json:"oldStatus"`
		NewStatus   string `json:"newStatus"`
		OldPriority string `json:"oldPriority"`
		NewPriority string `json:"newPriority"`
	} `json:"eventData"`
}

// change is the values an event says it went from and to, empty when it is
// neither a priority's nor a column's.
func (e kEvent) change() (from, to string) {
	if e.Type == "priority_changed" {
		return e.Data.OldPriority, e.Data.NewPriority
	}
	return e.Data.OldStatus, e.Data.NewStatus
}

// kComment is one comment on a card.
type kComment struct {
	ID      string `json:"id"`
	UserID  string `json:"userId"` // empty when the account is gone
	Content string `json:"content"`
	At      string `json:"createdAt"`
}

// me is the account the key belongs to.
func (k *kaneo) me(ctx context.Context) (string, error) {
	var u struct {
		ID string `json:"id"`
	}
	if err := k.do(ctx, http.MethodGet, "/user/me", nil, &u); err != nil {
		return "", err
	}
	if u.ID == "" {
		return "", &noAnswer{errors.New("it does not say whose key this is")}
	}
	return u.ID, nil
}

// events are a card's last 100, newest first.
func (k *kaneo) events(ctx context.Context, taskID string) ([]kEvent, error) {
	return list[kEvent](ctx, k, "/activity/"+url.PathEscape(taskID)+"?limit=100")
}

// set writes one field of a card.
func (p *project) set(ctx context.Context, taskID, field, value string) error {
	return p.k.do(ctx, http.MethodPut, "/custom-field/value", kSetValue{TaskID: taskID, FieldID: p.fields[field], Value: value}, nil)
}

// create makes a card with its values in one request, so that no card is
// ever without its id. It is assigned and labelled after, so that an account
// or a label Kaneo refuses costs no card.
func (p *project) create(ctx context.Context, c card) error {
	values := []kSetValue{}
	for _, f := range fields {
		if v := c.values[f.name]; v != "" {
			values = append(values, kSetValue{FieldID: p.fields[f.name], Value: v})
		}
	}
	var t task
	if err := p.k.do(ctx, http.MethodPost, "/task/"+url.PathEscape(p.id), map[string]any{
		"title": c.title, "description": c.description, "priority": c.priority, "status": p.slugs[c.column], "customFields": values,
	}, &t); err != nil {
		return err
	}
	if t.ID == "" {
		return &noAnswer{fmt.Errorf("it gave the card of %s no id", c.id)}
	}
	return p.mark(ctx, t, c)
}

// mark assigns a card that waits on a person and nobody has, and attaches
// its label.
func (p *project) mark(ctx context.Context, t task, c card) error {
	if c.waits && t.UserID == "" {
		if err := p.assign(ctx, t.ID, p.assignee); err != nil {
			return err
		}
	}
	if c.label == "" || slices.ContainsFunc(t.Labels, func(l kLabel) bool { return l.Name == c.label }) {
		return nil
	}
	return p.labelled(c, p.k.do(ctx, http.MethodPost, "/label", map[string]string{"name": c.label, "color": labelColor, "workspaceId": p.workspace, "taskId": t.ID}, nil))
}

// unmark takes back an assignment to the named account where nothing waits,
// whoever made it, and the bridge's labels that are not the card's now.
func (p *project) unmark(ctx context.Context, t task, c card) error {
	if !c.waits && t.UserID != "" && t.UserID == p.assignee {
		if err := p.assign(ctx, t.ID, nil); err != nil {
			return err
		}
	}
	for _, l := range t.Labels {
		if l.Name == c.label || !slices.Contains(slices.Collect(maps.Values(labels)), l.Name) {
			continue
		}
		err := p.k.do(ctx, http.MethodDelete, "/label/"+url.PathEscape(l.ID)+"/task", nil, nil)
		var no *refusal
		if errors.As(err, &no) && no.code == http.StatusNotFound {
			continue // gone already
		}
		if err := p.labelled(c, err); err != nil {
			return err
		}
	}
	return nil
}

// assign sets a card's assignee to a user id, or to nil for nobody. The
// first refusal is said, and nothing more is asked for this project in this
// pass: the next would be refused as well. A 404 is the card's own, deleted
// since it was listed.
func (p *project) assign(ctx context.Context, taskID string, to any) error {
	if p.assignee == "" {
		return nil
	}
	err := p.k.do(ctx, http.MethodPut, "/task/assignee/"+url.PathEscape(taskID), map[string]any{"userId": to}, nil)
	var no *refusal
	if errors.As(err, &no) && no.code != http.StatusNotFound {
		p.left = append(p.left, fmt.Sprintf("nobody is assigned: Kaneo refused kaneo.assignee %s: %v", p.assignee, no))
		p.assignee = ""
		return nil
	}
	return err
}

// labelled takes a label's refusal, which costs nothing else of the card.
func (p *project) labelled(c card, err error) error {
	var no *refusal
	if errors.As(err, &no) {
		p.left = append(p.left, fmt.Sprintf("%s's label was not written: %v", c.id, no))
		return nil
	}
	return err
}

// update writes what differs between the card there and the one wanted, each
// field by its own route: the released Kaneo has none that takes several and
// leaves the rest alone (D-290). An assignment is taken back first and made
// last, since Kaneo tells the assignee of each move of their card.
func (p *project) update(ctx context.Context, t task, c card) error {
	if err := p.unmark(ctx, t, c); err != nil {
		return err
	}
	for _, d := range []struct{ name, is, want string }{
		{"status", t.Status, p.slugs[c.column]}, {"title", t.Title, c.title}, {"description", t.Description, c.description}, {"priority", t.Priority, c.priority},
	} {
		if strings.TrimSpace(d.is) == strings.TrimSpace(d.want) {
			continue
		}
		if err := p.k.do(ctx, http.MethodPut, "/task/"+d.name+"/"+url.PathEscape(t.ID), map[string]string{d.name: d.want}, nil); err != nil {
			return err
		}
	}
	for _, f := range fields {
		is, want := t.values[f.name], c.values[f.name]
		if f.kind == "date" && len(is) > len(time.DateOnly) {
			is = is[:len(time.DateOnly)] // Kaneo may give the time too
		}
		if is == want {
			continue
		}
		if err := p.set(ctx, t.ID, f.name, want); err != nil {
			return err
		}
	}
	return p.mark(ctx, t, c)
}
