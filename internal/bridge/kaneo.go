package bridge

import (
	"bytes"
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

const (
	kaneoTimeout = 30 * time.Second
	maxWait      = time.Minute // the longest Retry-After waited for
	maxRefusals  = 5           // 429s in a row for one request
	pageSize     = 100         // the most Kaneo gives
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
			return &refusal{res.Status, said.Message}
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
		ID       string `json:"id"`
		Name     string `json:"name"`
		Slug     string `json:"slug"`
		Position int    `json:"position"`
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
	kSetValue struct {
		TaskID  string `json:"taskId,omitempty"`
		FieldID string `json:"fieldId"`
		Value   string `json:"value"`
	}
)

// project is one of Kaneo's, with what it holds.
type project struct {
	k        *kaneo
	id       string
	archived bool
	columns  []kColumn
	slugs    map[string]string // a column's name here to its slug there
	fields   map[string]string // a field's name to its id
	tasks    []task
}

// open finds the repository's project, makes what it lacks and reads its
// cards. Each part is looked for before it is made, so a setup cut short
// goes on from where it was.
func (k *kaneo) open(ctx context.Context, workspace string, r repository) (*project, error) {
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
	p := &project{k: k, id: at.ID, archived: at.Archived != nil, slugs: map[string]string{}, fields: map[string]string{}}
	for _, step := range []func(context.Context) error{p.makeColumns, p.makeFields, p.readTasks} {
		if err := step(ctx); err != nil {
			return nil, err
		}
	}
	if len(p.tasks) == 0 {
		// Only while it is empty: after that a person's order stands.
		if err := p.order(ctx); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *project) makeColumns(ctx context.Context) error {
	var err error
	if p.columns, err = list[kColumn](ctx, p.k, "/column/"+url.PathEscape(p.id)); err != nil {
		return err
	}
	for _, want := range columns {
		i := slices.IndexFunc(p.columns, func(c kColumn) bool { return c.Slug == want.slug })
		if i < 0 {
			// A deleted one made again: "Ready" is then no longer to-do.
			i = slices.IndexFunc(p.columns, func(c kColumn) bool { return strings.EqualFold(c.Name, want.name) })
		}
		if i < 0 {
			var made kColumn
			if err := p.k.do(ctx, http.MethodPost, "/column/"+url.PathEscape(p.id), map[string]string{"name": want.name}, &made); err != nil {
				return err
			}
			p.columns = append(p.columns, made)
			i = len(p.columns) - 1
		}
		c := &p.columns[i]
		if c.ID == "" || c.Slug == "" {
			return &noAnswer{fmt.Errorf("it gave the column %s no id or no slug", want.name)}
		}
		if want.was != "" && c.Name == want.was {
			if err := p.k.do(ctx, http.MethodPut, "/column/"+url.PathEscape(c.ID), map[string]string{"name": want.name}, nil); err != nil {
				return err
			}
			c.Name = want.name
		}
		p.slugs[want.name] = c.Slug
	}
	return nil
}

// order puts the bridge's columns first, in their order.
func (p *project) order(ctx context.Context) error {
	place := func(c kColumn) int {
		for i, want := range columns {
			if p.slugs[want.name] == c.Slug {
				return i
			}
		}
		return len(columns)
	}
	is := slices.Clone(p.columns)
	slices.SortStableFunc(is, func(a, b kColumn) int { return a.Position - b.Position })
	want := slices.Clone(is)
	slices.SortStableFunc(want, func(a, b kColumn) int { return place(a) - place(b) })
	if slices.Equal(is, want) {
		return nil
	}
	type at struct {
		ID       string `json:"id"`
		Position int    `json:"position"`
	}
	var to []at
	for i, c := range want {
		to = append(to, at{c.ID, i})
	}
	return p.k.do(ctx, http.MethodPut, "/column/reorder/"+url.PathEscape(p.id), map[string]any{"columns": to}, nil)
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

// readTasks reads every card and its values. A card missed here would be
// made twice, so a list that does not add up is an error.
func (p *project) readTasks(ctx context.Context) error {
	byID := map[string]*task{}
	var order []string
	total, pages := 0, 1
	for page := 1; page <= pages; page++ {
		var res struct {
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
			} `json:"pagination"`
		}
		path := fmt.Sprintf("/task/tasks/%s?limit=%d&page=%d&sortBy=number&sortOrder=asc", url.PathEscape(p.id), pageSize, page)
		if err := p.k.do(ctx, http.MethodGet, path, nil, &res); err != nil {
			return err
		}
		if res.Pagination == nil || res.Pagination.Total == nil {
			return &noAnswer{errors.New("its list of cards does not say how many there are")}
		}
		if page == 1 {
			total, pages = *res.Pagination.Total, res.Pagination.TotalPages
		} else if n := *res.Pagination.Total; n != total {
			return fmt.Errorf("the cards in Kaneo changed while they were read: %d, then %d", total, n)
		}
		lists := [][]task{res.Data.Archived, res.Data.Planned}
		for _, c := range res.Data.Columns {
			lists = append(lists, c.Tasks)
		}
		for _, l := range lists {
			for _, t := range l {
				if byID[t.ID] == nil {
					order = append(order, t.ID)
				}
				t.values = map[string]string{}
				byID[t.ID] = &t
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
// ever without its id.
func (p *project) create(ctx context.Context, c card) error {
	values := []kSetValue{}
	for _, f := range fields {
		if v := c.values[f.name]; v != "" {
			values = append(values, kSetValue{FieldID: p.fields[f.name], Value: v})
		}
	}
	return p.k.do(ctx, http.MethodPost, "/task/"+url.PathEscape(p.id), map[string]any{
		"title": c.title, "description": c.description, "priority": c.priority, "status": p.slugs[c.column], "customFields": values,
	}, nil)
}

// update writes what differs between the card there and the one wanted.
func (p *project) update(ctx context.Context, t task, c card) error {
	patch := map[string]string{}
	for _, d := range []struct{ name, is, want string }{
		{"title", t.Title, c.title}, {"description", t.Description, c.description}, {"priority", t.Priority, c.priority}, {"status", t.Status, p.slugs[c.column]},
	} {
		if strings.TrimSpace(d.is) != strings.TrimSpace(d.want) {
			patch[d.name] = d.want
		}
	}
	if len(patch) > 0 {
		if err := p.k.do(ctx, http.MethodPatch, "/task/"+url.PathEscape(t.ID), patch, nil); err != nil {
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
	return nil
}
