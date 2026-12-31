package main_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The fake Kaneo of T-151's acceptance tests: the requests the plans'
// contracts list and no others, with the status codes, the paging, the
// slugs and the answers' shapes of Kaneo's own source. T-151 read it at
// commit 100a37d; what T-153 added (a PUT per field, the assignee, the
// labels) follows the release, the tag v2.53.0 (784f16f), whose PATCH
// /task/{id} takes startDate alone.

const (
	fkKey       = "kaneo-secret-key-1f2e3d"
	fkWorkspace = "ws1"
)

// fkMembers are the workspace's accounts, those a card can be assigned to.
var fkMembers = []string{"usr_owner", "usr_other", "usr_bridge"}

type fkProject struct {
	ID, Name, Slug string
	Archived       bool
	columns        []*fkColumn
	fields         []*fkField
	lastNumber     int
}

type fkColumn struct {
	ID, Name, Slug string
	Position       int
	Final          bool
}

type fkField struct{ ID, Name, Type string }

type fkTask struct {
	ID, Project, Title, Description, Status, Priority string
	Number, Position                                  int
	Values                                            map[string]string // by field id
	User                                              string            // the assignee's id, or empty
	Labels                                            []fkLabel         // the card's own copies
}

type fkLabel struct{ ID, Name, Color string }

// fkWrite is one request that changed the board.
type fkWrite struct {
	Method, Path, Body string
	Task               string // the card's id, when it wrote one
	Project            string
}

func (w fkWrite) String() string { return w.Method + " " + w.Path + " " + w.Body }

type fakeKaneo struct {
	t   *testing.T
	srv *httptest.Server

	mu       sync.Mutex
	seq      int
	projects []*fkProject
	tasks    []*fkTask
	writes   []fkWrite
	odd      []string // requests outside the contract
	// labels are the workspace's own, each name's colour.
	labels map[string]string
	// noLabels refuses to attach or detach one, as to a role that may not.
	noLabels bool
	// labelGone: a person detaches the label just before the bridge does.
	labelGone bool
	refused   []string // requests of the contract, refused as Kaneo may
	// down, when set, answers every request in Kaneo's place.
	down http.HandlerFunc
	// cutAt: the write of this number (from 1, counted from now) is stored
	// and its connection dropped with no answer; onCut runs before the drop.
	cutAt int
	onCut func()
}

func newKaneo(t *testing.T) *fakeKaneo {
	t.Helper()
	f := &fakeKaneo{t: t, labels: map[string]string{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(func() {
		f.srv.CloseClientConnections()
		f.srv.Close()
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, o := range f.odd {
			t.Errorf("the bridge sent Kaneo a request the plan's contract does not list, or a bad one: %s", o)
		}
	})
	return f
}

func (f *fakeKaneo) id(kind string) string { f.seq++; return fmt.Sprintf("%s_%d", kind, f.seq) }

func (f *fakeKaneo) setDown(h http.HandlerFunc) { f.mu.Lock(); f.down = h; f.mu.Unlock() }

func (f *fakeKaneo) setCut(n int, on func()) { f.mu.Lock(); f.cutAt, f.onCut = n, on; f.mu.Unlock() }

// fkStatus is an answer that is not 200.
type fkStatus struct {
	code int
	msg  string
}

func (f *fakeKaneo) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	down := f.down
	f.mu.Unlock()
	if down != nil {
		down(w, r) // may hang or panic: never under the lock
		return
	}
	key := r.Header.Get("x-api-key")
	if b, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		key = b
	}
	if key != fkKey {
		http.Error(w, `{"message":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	ans, wr, bad := f.route(r, body)
	cut := false
	var on func()
	if bad == nil && wr != nil {
		wr.Method, wr.Path, wr.Body = r.Method, r.URL.Path, string(body)
		f.writes = append(f.writes, *wr)
		if f.cutAt > 0 {
			f.cutAt--
			cut, on = f.cutAt == 0, f.onCut
		}
	}
	if bad != nil {
		list := &f.odd
		if slices.Contains(fkMayRefuse, bad.msg) {
			list = &f.refused
		}
		*list = append(*list, fmt.Sprintf("%s %s %s: %d %s", r.Method, r.URL, body, bad.code, bad.msg))
	}
	var out []byte
	if bad == nil {
		out, _ = json.Marshal(ans) // under the lock: ans may point at the board
	}
	f.mu.Unlock()
	switch {
	case cut:
		if on != nil {
			on()
		}
		panic(http.ErrAbortHandler)
	case bad != nil:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(bad.code)
		json.NewEncoder(w).Encode(map[string]string{"message": bad.msg})
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	}
}

// fkMayRefuse are the refusals the contract has the bridge live with.
var fkMayRefuse = []string{fkNoMember, fkNoLabels, fkLabelGone}

const (
	fkNoMember  = "Assignee is not a member of this workspace"
	fkNoLabels  = "Missing label:create, task:update or label:update permission"
	fkLabelGone = "Label not found"
)

var fkNotSlug = regexp.MustCompile(`[^\p{L}\p{M}\p{N}]+`)

func fkSlug(name string) string {
	return strings.Trim(fkNotSlug.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-"), "-")
}

var fkDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}(\.\d{3})?(Z|[+-]\d{2}:\d{2})?)?$`)

func (f *fakeKaneo) project(id string) *fkProject {
	for _, p := range f.projects {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (f *fakeKaneo) task(id string) *fkTask {
	for _, k := range f.tasks {
		if k.ID == id {
			return k
		}
	}
	return nil
}

func (p *fkProject) column(slug string) *fkColumn {
	for _, c := range p.columns {
		if c.Slug == slug {
			return c
		}
	}
	return nil
}

func (p *fkProject) field(id string) *fkField {
	for _, d := range p.fields {
		if d.ID == id {
			return d
		}
	}
	return nil
}

func (p *fkProject) sorted() []*fkColumn {
	cs := slices.Clone(p.columns)
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Position < cs[j].Position })
	return cs
}

func (p *fkProject) json() map[string]any {
	var at any
	if p.Archived {
		at = "2026-01-01T00:00:00.000Z"
	}
	return map[string]any{"id": p.ID, "workspaceId": fkWorkspace, "backgroundVersion": nil, "slug": p.Slug, "icon": "Layout", "name": p.Name, "description": nil,
		"createdAt": "2026-01-01T00:00:00.000Z", "isPublic": false, "archivedAt": at, "position": 0, "lastTaskNumber": p.lastNumber}
}

func (p *fkProject) columnJSON(c *fkColumn) map[string]any {
	return map[string]any{"id": c.ID, "projectId": p.ID, "name": c.Name, "slug": c.Slug, "position": c.Position, "icon": nil, "color": nil, "isFinal": c.Final,
		"createdAt": "2026-01-01T00:00:00.000Z", "updatedAt": "2026-01-01T00:00:00.000Z"}
}

func (p *fkProject) columnsJSON() []any {
	out := []any{}
	for _, c := range p.sorted() {
		out = append(out, p.columnJSON(c))
	}
	return out
}

func (p *fkProject) fieldJSON(i int) map[string]any {
	d := p.fields[i]
	return map[string]any{"id": d.ID, "projectId": p.ID, "name": d.Name, "type": d.Type, "required": false, "defaultValue": nil, "options": nil, "position": i + 1}
}

func (k *fkTask) json() map[string]any { return k.jsonWith(k.Labels) }

// jsonWith is the card with those of its labels a page of them holds.
func (k *fkTask) jsonWith(labels []fkLabel) map[string]any {
	var user any
	if k.User != "" {
		user = k.User
	}
	ls := []any{}
	for _, l := range labels {
		ls = append(ls, map[string]any{"id": l.ID, "name": l.Name, "color": l.Color})
	}
	return map[string]any{"id": k.ID, "projectId": k.Project, "position": k.Position, "number": k.Number, "userId": user, "title": k.Title, "description": k.Description,
		"status": k.Status, "priority": k.Priority, "startDate": nil, "dueDate": nil, "dueDateTimeZone": nil, "recurrence": nil, "createdAt": "2026-01-01T00:00:00.000Z",
		"assigneeName": nil, "assigneeId": user, "assigneeImage": nil, "labels": ls, "externalLinks": []any{}}
}

func (p *fkProject) checkValue(field, value string) *fkStatus {
	d := p.field(field)
	if d == nil {
		return &fkStatus{404, "Custom field not found"}
	}
	if d.Type == "date" && value != "" && !fkDate.MatchString(value) {
		return &fkStatus{400, "expects a date in YYYY-MM-DD or ISO 8601 format"}
	}
	return nil
}

func (p *fkProject) validStatus(s string) bool {
	return p.column(s) != nil || s == "planned" || s == "archived"
}

var fkPriorities = []string{"no-priority", "low", "medium", "high", "urgent"}

// route answers one request, under the lock. A second result says it wrote.
func (f *fakeKaneo) route(r *http.Request, body []byte) (any, *fkWrite, *fkStatus) {
	path, ok := strings.CutPrefix(r.URL.Path, "/api/")
	if !ok {
		return nil, nil, &fkStatus{404, "Not Found"}
	}
	s := strings.Split(path, "/")
	q := r.URL.Query()
	var in map[string]any
	if r.Method != http.MethodGet && r.Method != http.MethodDelete {
		if json.Unmarshal(body, &in) != nil {
			return nil, nil, &fkStatus{400, "Malformed JSON in request body"}
		}
	}
	str := func(k string) string { v, _ := in[k].(string); return v }
	need := func(ks ...string) *fkStatus {
		for _, k := range ks {
			if _, ok := in[k].(string); !ok {
				return &fkStatus{400, k + " must be a string"}
			}
		}
		return nil
	}
	is := func(method string, parts ...string) bool {
		if r.Method != method || len(s) != len(parts) {
			return false
		}
		for i, p := range parts {
			if p != "*" && p != s[i] {
				return false
			}
		}
		return true
	}
	noProject := &fkStatus{404, "Project not found"}
	switch {
	case is("GET", "project"):
		if q.Get("workspaceId") != fkWorkspace {
			return nil, nil, &fkStatus{403, "You don't have access to this workspace"}
		}
		out := []any{}
		for _, p := range f.projects {
			if !p.Archived || q.Get("includeArchived") == "true" {
				j := p.json()
				j["statistics"] = map[string]any{"completionPercentage": 0, "totalTasks": 0, "dueDate": nil}
				j["columns"], j["archivedTasks"], j["plannedTasks"] = []any{}, []any{}, []any{}
				out = append(out, j)
			}
		}
		return out, nil, nil
	case is("POST", "project"):
		if e := need("name", "workspaceId", "icon", "slug"); e != nil {
			return nil, nil, e
		}
		if str("workspaceId") != fkWorkspace {
			return nil, nil, &fkStatus{403, "You don't have access to this workspace"}
		}
		for _, p := range f.projects {
			if strings.EqualFold(p.Slug, str("slug")) {
				return nil, nil, &fkStatus{409, "This workspace already has a project using the key"}
			}
		}
		p := &fkProject{ID: f.id("prj"), Name: str("name"), Slug: str("slug")}
		for i, n := range []string{"To Do", "In Progress", "In Review", "Done"} {
			p.columns = append(p.columns, &fkColumn{f.id("col"), n, fkSlug(n), i, n == "Done"})
		}
		f.projects = append(f.projects, p)
		return p.json(), &fkWrite{Project: p.ID}, nil
	case is("GET", "column", "*"):
		p := f.project(s[1])
		if p == nil {
			return nil, nil, noProject
		}
		return p.columnsJSON(), nil, nil
	case is("POST", "column", "*"):
		p := f.project(s[1])
		if p == nil {
			return nil, nil, noProject
		}
		if e := need("name"); e != nil {
			return nil, nil, e
		}
		base := fkSlug(str("name"))
		slug, pos := base, -1
		for i := 2; p.column(slug) != nil; i++ {
			slug = fmt.Sprintf("%s-%d", base, i)
		}
		for _, c := range p.columns {
			pos = max(pos, c.Position)
		}
		final, _ := in["isFinal"].(bool)
		c := &fkColumn{f.id("col"), str("name"), slug, pos + 1, final}
		p.columns = append(p.columns, c)
		return p.columnJSON(c), &fkWrite{Project: p.ID}, nil
	case is("PUT", "column", "reorder", "*"):
		p := f.project(s[2])
		if p == nil {
			return nil, nil, noProject
		}
		var b struct {
			Columns []struct {
				ID       string `json:"id"`
				Position *int   `json:"position"`
			} `json:"columns"`
		}
		if json.Unmarshal(body, &b) != nil || b.Columns == nil {
			return nil, nil, &fkStatus{400, "columns must be a list"}
		}
		for _, in := range b.Columns {
			i := slices.IndexFunc(p.columns, func(c *fkColumn) bool { return c.ID == in.ID })
			if i < 0 || in.Position == nil {
				return nil, nil, &fkStatus{400, "Column " + in.ID + " does not belong to this project, or has no position"}
			}
			p.columns[i].Position = *in.Position
		}
		return p.columnsJSON(), &fkWrite{Project: p.ID}, nil
	case is("PUT", "column", "*"):
		for _, p := range f.projects {
			for _, c := range p.columns {
				if c.ID == s[1] {
					if e := need("name"); e != nil {
						return nil, nil, e
					}
					c.Name = str("name") // the slug stays
					return p.columnJSON(c), &fkWrite{Project: p.ID}, nil
				}
			}
		}
		return nil, nil, &fkStatus{404, "Column not found"}
	case is("GET", "custom-field", "project", "*"):
		p := f.project(s[2])
		if p == nil {
			return nil, nil, noProject
		}
		out := []any{}
		for i := range p.fields {
			out = append(out, p.fieldJSON(i))
		}
		return out, nil, nil
	case is("GET", "custom-field", "project", "*", "values"):
		p := f.project(s[2])
		if p == nil {
			return nil, nil, noProject
		}
		out := []any{}
		for _, k := range f.tasks {
			for i, d := range p.fields {
				if v, ok := k.Values[d.ID]; ok && k.Project == p.ID {
					out = append(out, map[string]any{"id": "val_" + k.ID + "_" + d.ID, "taskId": k.ID, "fieldId": d.ID, "value": v, "fieldName": d.Name, "fieldPosition": i + 1, "fieldType": d.Type, "fieldOptions": nil})
				}
			}
		}
		return out, nil, nil
	case is("POST", "custom-field"):
		if e := need("projectId", "name", "type"); e != nil {
			return nil, nil, e
		}
		p := f.project(str("projectId"))
		if p == nil {
			return nil, nil, noProject
		}
		if !slices.Contains([]string{"text", "number", "date", "boolean"}, str("type")) {
			return nil, nil, &fkStatus{400, "bad type"}
		}
		p.fields = append(p.fields, &fkField{f.id("fld"), strings.TrimSpace(str("name")), str("type")})
		return p.fieldJSON(len(p.fields) - 1), &fkWrite{Project: p.ID}, nil
	case is("PUT", "custom-field", "value"):
		if e := need("taskId", "fieldId", "value"); e != nil {
			return nil, nil, e
		}
		k := f.task(str("taskId"))
		if k == nil {
			return nil, nil, &fkStatus{404, "Task not found"}
		}
		v := strings.TrimSpace(str("value"))
		if e := f.project(k.Project).checkValue(str("fieldId"), v); e != nil {
			return nil, nil, e
		}
		k.Values[str("fieldId")] = v
		return map[string]any{"id": "val_" + k.ID + "_" + str("fieldId"), "taskId": k.ID, "fieldId": str("fieldId"), "value": v}, &fkWrite{Task: k.ID, Project: k.Project}, nil
	case is("GET", "task", "tasks", "*"):
		return f.taskList(s[2], q.Get)
	case is("POST", "task", "*"):
		p := f.project(s[1])
		if p == nil {
			return nil, nil, noProject
		}
		if e := need("title", "description", "priority", "status"); e != nil {
			return nil, nil, e
		}
		if !slices.Contains(fkPriorities, str("priority")) || !p.validStatus(str("status")) {
			return nil, nil, &fkStatus{400, "Invalid status or priority"}
		}
		k := &fkTask{Project: p.ID, Title: str("title"), Description: str("description"), Status: str("status"), Priority: str("priority"), Values: map[string]string{}}
		fields, _ := in["customFields"].([]any)
		for _, x := range fields {
			m, _ := x.(map[string]any)
			id, _ := m["fieldId"].(string)
			v, isStr := m["value"].(string)
			if !isStr {
				return nil, nil, &fkStatus{400, "a custom field's value must be a string"}
			}
			if e := p.checkValue(id, strings.TrimSpace(v)); e != nil {
				return nil, nil, &fkStatus{400, e.msg}
			}
			k.Values[id] = strings.TrimSpace(v)
		}
		p.lastNumber++
		k.ID, k.Number, k.Position = f.id("tsk"), p.lastNumber, p.lastNumber
		f.tasks = append(f.tasks, k)
		return k.json(), &fkWrite{Task: k.ID, Project: p.ID}, nil
	case is("PATCH", "task", "*"):
		return nil, nil, &fkStatus{400, "PATCH /task/{id} takes startDate alone in 2.53.0"}
	case is("PUT", "task", "*", "*"):
		k := f.task(s[2])
		if k == nil {
			return nil, nil, &fkStatus{404, "Task not found"}
		}
		if s[1] == "assignee" {
			v, there := in["userId"]
			id, isStr := v.(string)
			if len(in) != 1 || !there || v != nil && (!isStr || id == "") {
				return nil, nil, &fkStatus{400, "userId must be a user id or null, and alone"}
			}
			if id != "" && !slices.Contains(fkMembers, id) {
				return nil, nil, &fkStatus{403, fkNoMember}
			}
			k.User = id
			return k.json(), &fkWrite{Task: k.ID, Project: k.Project}, nil
		}
		to := map[string]*string{"title": &k.Title, "description": &k.Description, "priority": &k.Priority, "status": &k.Status}[s[1]]
		if to == nil {
			return nil, nil, &fkStatus{404, "Not Found"}
		}
		if e := need(s[1]); e != nil {
			return nil, nil, e
		}
		if v := str(s[1]); len(in) != 1 || s[1] == "priority" && !slices.Contains(fkPriorities, v) || s[1] == "status" && !f.project(k.Project).validStatus(v) || s[1] == "title" && v == "" {
			return nil, nil, &fkStatus{400, "Invalid " + s[1] + ", or fields beside it"}
		}
		*to = str(s[1])
		return k.json(), &fkWrite{Task: k.ID, Project: k.Project}, nil
	case is("POST", "label"):
		if e := need("name", "color", "workspaceId", "taskId"); e != nil {
			return nil, nil, e
		}
		k := f.task(str("taskId"))
		switch {
		case str("workspaceId") != fkWorkspace || str("name") == "" || str("color") == "":
			return nil, nil, &fkStatus{400, "a label needs a name, a color and this workspace"}
		case k == nil:
			return nil, nil, &fkStatus{404, "Task not found"}
		case f.noLabels:
			return nil, nil, &fkStatus{403, fkNoLabels}
		}
		if _, there := f.labels[str("name")]; !there {
			f.labels[str("name")] = str("color")
		}
		i := slices.IndexFunc(k.Labels, func(l fkLabel) bool { return l.Name == str("name") })
		if i < 0 {
			i, k.Labels = len(k.Labels), append(k.Labels, fkLabel{f.id("lbl"), str("name"), f.labels[str("name")]})
		}
		l := k.Labels[i]
		return map[string]any{"id": l.ID, "name": l.Name, "color": l.Color, "taskId": k.ID, "workspaceId": fkWorkspace}, &fkWrite{Task: k.ID, Project: k.Project}, nil
	case is("DELETE", "label", "*", "task"):
		if len(body) != 0 {
			return nil, nil, &fkStatus{400, "detaching a label takes no body"}
		}
		if f.noLabels {
			return nil, nil, &fkStatus{403, fkNoLabels}
		}
		for _, k := range f.tasks {
			i := slices.IndexFunc(k.Labels, func(l fkLabel) bool { return l.ID == s[1] })
			if i < 0 {
				continue
			}
			l := k.Labels[i]
			k.Labels = slices.Delete(slices.Clone(k.Labels), i, i+1)
			if f.labelGone {
				break
			}
			return map[string]any{"id": l.ID, "name": l.Name, "color": l.Color, "taskId": k.ID, "workspaceId": fkWorkspace}, &fkWrite{Task: k.ID, Project: k.Project}, nil
		}
		return nil, nil, &fkStatus{404, fkLabelGone}
	}
	return nil, nil, &fkStatus{404, "Not Found"}
}

// taskList is GET /task/tasks/{projectId}: 50 cards a page by default and
// 100 at most, archived and planned ones in lists of their own. The labels
// of a page's cards are paged apart, 100 at a time, by relatedPage.
func (f *fakeKaneo) taskList(id string, q func(string) string) (any, *fkWrite, *fkStatus) {
	p := f.project(id)
	if p == nil {
		return nil, nil, &fkStatus{404, "Project not found"}
	}
	var all []*fkTask
	for _, k := range f.tasks {
		if k.Project == id {
			all = append(all, k)
		}
	}
	by := func(k *fkTask) int { return k.Position }
	if q("sortBy") == "number" {
		by = func(k *fkTask) int { return k.Number }
	}
	sort.SliceStable(all, func(i, j int) bool {
		if q("sortOrder") == "desc" {
			i, j = j, i
		}
		return by(all[i]) < by(all[j])
	})
	size, page := 50, 1
	if n, _ := strconv.Atoi(q("limit")); n > 0 {
		size = min(n, 100)
	}
	if n, _ := strconv.Atoi(q("page")); n > 0 {
		page = n
	}
	total := len(all)
	from := min((page-1)*size, total)
	related := 1
	if n, _ := strconv.Atoi(q("relatedPage")); n > 0 {
		related = n
	}
	in, labels := map[string][]any{}, 0
	for _, k := range all[from:min(from+size, total)] {
		var ls []fkLabel
		for _, l := range k.Labels {
			if labels/100 == related-1 {
				ls = append(ls, l)
			}
			labels++
		}
		in[k.Status] = append(in[k.Status], k.jsonWith(ls))
	}
	list := func(s string) []any { return append([]any{}, in[s]...) }
	cols := []any{}
	for _, c := range p.sorted() {
		if related > 1 && len(in[c.Slug]) == 0 {
			continue // the columns are paged too, but for those of the cards
		}
		cols = append(cols, map[string]any{"id": c.Slug, "columnId": c.ID, "slug": c.Slug, "name": c.Name, "position": c.Position, "icon": nil, "isFinal": c.Final, "tasks": list(c.Slug)})
	}
	return map[string]any{
		"data": map[string]any{"id": p.ID, "name": p.Name, "slug": p.Slug, "icon": "Layout", "description": nil, "isPublic": false, "workspaceId": fkWorkspace,
			"backgroundVersion": nil, "columns": cols, "archivedTasks": list("archived"), "plannedTasks": list("planned")},
		"pagination": map[string]any{"total": total, "page": page, "pageSize": size, "totalPages": max(1, (total+size-1)/size), "relatedPage": related, "relatedPageSize": 100, "relatedTotalPages": max(1, (labels+99)/100)},
	}, nil, nil
}

// card is what a person reads on a card.
type card struct {
	Title, Description, Column, Priority    string
	FactoryID, State, Next, Cost, WaitSince string
}

// board is one project as a person sees it: its columns' names in order,
// and its cards by the id in their Factory id field. A second card with an
// id fails the test; cards with none are in loose.
type board struct {
	Name    string
	Columns []string
	Cards   map[string]card
	loose   []card
}

func (f *fakeKaneo) cardOf(p *fkProject, k *fkTask) card {
	c := card{Title: k.Title, Description: k.Description, Priority: k.Priority, Column: k.Status}
	if col := p.column(k.Status); col != nil {
		c.Column = col.Name
	}
	for _, d := range p.fields {
		v, ok := k.Values[d.ID]
		if !ok {
			continue
		}
		switch d.Name {
		case "Factory id":
			c.FactoryID = v
		case "State":
			c.State = v
		case "Next step":
			c.Next = v
		case "Cost":
			c.Cost = v
		case "Waiting since":
			c.WaitSince = v
		}
	}
	return c
}

func (f *fakeKaneo) board(t *testing.T, key string) board {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	b := board{Cards: map[string]card{}}
	found := 0
	for _, p := range f.projects {
		if p.Slug != key {
			continue
		}
		found++
		b.Name = p.Name
		for _, c := range p.sorted() {
			b.Columns = append(b.Columns, c.Name)
		}
		for _, k := range f.tasks {
			if k.Project != p.ID {
				continue
			}
			c := f.cardOf(p, k)
			if c.FactoryID == "" {
				b.loose = append(b.loose, c)
				continue
			}
			if _, twice := b.Cards[c.FactoryID]; twice {
				t.Errorf("%s has two cards for %s", key, c.FactoryID)
			}
			b.Cards[c.FactoryID] = c
		}
	}
	if found != 1 {
		t.Fatalf("Kaneo has %d projects with the key %s, want one", found, key)
	}
	return b
}

// find is the stored card with the title prefix "<id> " in the project.
func (f *fakeKaneo) find(t *testing.T, key, id string) *fkTask {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range f.tasks {
		if f.project(k.Project).Slug == key && strings.HasPrefix(k.Title, id+" ") {
			return k
		}
	}
	t.Fatalf("%s has no card for %s", key, id)
	return nil
}

// edit changes the board as a person would, in Kaneo itself: no write of
// the bridge's.
func (f *fakeKaneo) edit(fn func()) { f.mu.Lock(); defer f.mu.Unlock(); fn() }

// wrote is what the bridge has written since the last call.
func (f *fakeKaneo) wrote() []fkWrite {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := f.writes
	f.writes = nil
	return w
}

// wroteOnly fails unless the writes are to exactly the cards named.
func wroteOnly(t *testing.T, when string, ws []fkWrite, want ...*fkTask) {
	t.Helper()
	left := map[string]string{}
	for _, k := range want {
		left[k.ID] = k.Title
	}
	names := map[string]bool{}
	for _, w := range ws {
		if _, ok := left[w.Task]; !ok || w.Task == "" {
			t.Errorf("%s: the bridge also wrote %s", when, w)
		}
		names[w.Task] = true
	}
	for id, title := range left {
		if !names[id] {
			t.Errorf("%s: the bridge did not write the card %q", when, title)
		}
	}
}

// eventually waits for ok, up to a minute.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("a minute passed and %s", what)
}
