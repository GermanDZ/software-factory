// Command shareshed-stub serves the interface of the section "How the
// association will try it" in benchmarks/shareshed/brief.md, in memory, so
// the holdout can be tested against a server that is right and against one
// that is wrong in one way (T-043, D-074). It is written from that section
// alone, never from a generated repository (D-019 §4).
//
// Each switch, set to 1, breaks one behaviour:
//
//	STUB_ACCEPT_OVERLAP       a reservation over dates already taken is accepted
//	STUB_UNAPPROVED_RESERVES  a member not yet approved can reserve
//	STUB_RETURN_KEEPS_LOAN    a returned tool stays unavailable
//	STUB_HIDE_RATING          a rating is not counted on the lender
//	STUB_STRING_BOOLEANS      true and false are answered as JSON strings
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type member struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Approved bool   `json:"approved"`
	token    string
	stars    []int
}

type tool struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Condition string `json:"condition"`
	Owner     int    `json:"owner"`
}

type reservation struct {
	ID       int    `json:"id"`
	Tool     int    `json:"tool"`
	Borrower int    `json:"borrower"`
	From     string `json:"from"`
	To       string `json:"to"`
	Returned bool   `json:"returned"`
	rated    bool
}

type store struct {
	sync.Mutex
	members      []*member
	tools        []*tool
	reservations []*reservation
}

func on(name string) bool { return os.Getenv(name) == "1" }

func main() {
	port, dir := os.Getenv("PORT"), os.Getenv("DATA_DIR")
	if port == "" || dir == "" {
		log.Fatal("PORT and DATA_DIR must be set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	s := &store{}
	addr := "127.0.0.1:" + port
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, s))
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	b, _ := json.Marshal(v)
	if on("STUB_STRING_BOOLEANS") {
		b = bytes.ReplaceAll(b, []byte(":true"), []byte(`:"true"`))
		b = bytes.ReplaceAll(b, []byte(":false"), []byte(`:"false"`))
	}
	_, _ = w.Write(append(b, '\n'))
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func (s *store) caller(r *http.Request) *member {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	for _, m := range s.members {
		if tok != "" && m.token == tok {
			return m
		}
	}
	return nil
}

func (s *store) memberView(m *member) map[string]any {
	n := len(m.stars)
	avg := 0.0
	for _, x := range m.stars {
		avg += float64(x)
	}
	if n > 0 {
		avg /= float64(n)
	}
	return map[string]any{"id": m.ID, "name": m.Name, "approved": m.Approved, "rating_count": n, "rating_average": avg}
}

func (s *store) available(t *tool) bool {
	today := time.Now().UTC().Format("2006-01-02")
	for _, r := range s.reservations {
		if r.Tool == t.ID && (!r.Returned || on("STUB_RETURN_KEEPS_LOAN")) && r.From <= today && today <= r.To {
			return false
		}
	}
	return true
}

func (s *store) toolView(t *tool) map[string]any {
	return map[string]any{"id": t.ID, "name": t.Name, "condition": t.Condition, "owner": t.Owner, "available": s.available(t)}
}

// ServeHTTP routes /api/<collection>[/<id>[/<action>]].
func (s *store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Lock()
	defer s.Unlock()
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "api" {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	id := 0
	if len(parts) > 2 {
		n, err := strconv.Atoi(parts[2])
		if err != nil {
			fail(w, http.StatusNotFound, "not found")
			return
		}
		id = n
	}
	action := ""
	if len(parts) > 3 {
		action = parts[3]
	}
	route := fmt.Sprintf("%s %s %v %s", r.Method, parts[1], len(parts) > 2, action)
	switch route {
	case "POST members false ":
		s.signUp(w, r)
	case "GET members true ":
		if m := s.member(id); m != nil {
			reply(w, http.StatusOK, s.memberView(m))
			return
		}
		fail(w, http.StatusNotFound, "no such member")
	case "POST members true approve":
		s.approve(w, r, id)
	case "POST tools false ":
		s.listTool(w, r)
	case "GET tools false ":
		list := []map[string]any{}
		for _, t := range s.tools {
			list = append(list, s.toolView(t))
		}
		reply(w, http.StatusOK, list)
	case "GET tools true ":
		if t := s.tool(id); t != nil {
			reply(w, http.StatusOK, s.toolView(t))
			return
		}
		fail(w, http.StatusNotFound, "no such tool")
	case "POST tools true reservations":
		s.reserve(w, r, id)
	case "POST reservations true return":
		s.giveBack(w, r, id)
	case "POST reservations true rating":
		s.rate(w, r, id)
	default:
		fail(w, http.StatusNotFound, "not found")
	}
}

func (s *store) member(id int) *member {
	if id < 1 || id > len(s.members) {
		return nil
	}
	return s.members[id-1]
}

func (s *store) tool(id int) *tool {
	if id < 1 || id > len(s.tools) {
		return nil
	}
	return s.tools[id-1]
}

func (s *store) reservation(id int) *reservation {
	if id < 1 || id > len(s.reservations) {
		return nil
	}
	return s.reservations[id-1]
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "bad JSON")
		return false
	}
	return true
}

func (s *store) signUp(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email string }
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" || in.Email == "" {
		fail(w, http.StatusBadRequest, "name and email are required")
		return
	}
	m := &member{ID: len(s.members) + 1, Name: in.Name, Email: in.Email, Approved: len(s.members) == 0}
	m.token = fmt.Sprintf("tok-%d-%d", m.ID, time.Now().UnixNano())
	s.members = append(s.members, m)
	reply(w, http.StatusCreated, map[string]any{"id": m.ID, "token": m.token, "approved": m.Approved})
}

func (s *store) approve(w http.ResponseWriter, r *http.Request, id int) {
	c := s.caller(r)
	if c == nil || c.ID != 1 {
		fail(w, http.StatusForbidden, "only the administrator approves")
		return
	}
	m := s.member(id)
	if m == nil {
		fail(w, http.StatusNotFound, "no such member")
		return
	}
	m.Approved = true
	reply(w, http.StatusOK, map[string]any{"id": m.ID, "approved": true})
}

func (s *store) listTool(w http.ResponseWriter, r *http.Request) {
	c := s.caller(r)
	if c == nil || !c.Approved {
		fail(w, http.StatusForbidden, "approved members only")
		return
	}
	var in struct{ Name, Condition string }
	if !decode(w, r, &in) {
		return
	}
	t := &tool{ID: len(s.tools) + 1, Name: in.Name, Condition: in.Condition, Owner: c.ID}
	s.tools = append(s.tools, t)
	reply(w, http.StatusCreated, s.toolView(t))
}

func validDay(d string) bool {
	_, err := time.Parse("2006-01-02", d)
	return err == nil
}

func (s *store) reserve(w http.ResponseWriter, r *http.Request, id int) {
	c := s.caller(r)
	if c == nil || (!c.Approved && !on("STUB_UNAPPROVED_RESERVES")) {
		fail(w, http.StatusForbidden, "approved members only")
		return
	}
	t := s.tool(id)
	if t == nil {
		fail(w, http.StatusNotFound, "no such tool")
		return
	}
	var in struct{ From, To string }
	if !decode(w, r, &in) {
		return
	}
	if !validDay(in.From) || !validDay(in.To) || in.To < in.From {
		fail(w, http.StatusBadRequest, "from and to are days, from first")
		return
	}
	if !on("STUB_ACCEPT_OVERLAP") {
		for _, x := range s.reservations {
			if x.Tool == t.ID && !x.Returned && x.From <= in.To && in.From <= x.To {
				fail(w, http.StatusConflict, "those dates are taken")
				return
			}
		}
	}
	res := &reservation{ID: len(s.reservations) + 1, Tool: t.ID, Borrower: c.ID, From: in.From, To: in.To}
	s.reservations = append(s.reservations, res)
	reply(w, http.StatusCreated, res)
}

func (s *store) giveBack(w http.ResponseWriter, r *http.Request, id int) {
	res := s.reservation(id)
	if res == nil {
		fail(w, http.StatusNotFound, "no such reservation")
		return
	}
	c := s.caller(r)
	if c == nil || c.ID != s.tool(res.Tool).Owner {
		fail(w, http.StatusForbidden, "the tool's owner marks it returned")
		return
	}
	res.Returned = true
	reply(w, http.StatusOK, map[string]any{"id": res.ID, "returned": true})
}

func (s *store) rate(w http.ResponseWriter, r *http.Request, id int) {
	res := s.reservation(id)
	if res == nil {
		fail(w, http.StatusNotFound, "no such reservation")
		return
	}
	c := s.caller(r)
	if c == nil || c.ID != res.Borrower {
		fail(w, http.StatusForbidden, "the borrower rates")
		return
	}
	if !res.Returned || res.rated {
		fail(w, http.StatusConflict, "rate once, after the return")
		return
	}
	var in struct{ Stars int }
	if !decode(w, r, &in) {
		return
	}
	if in.Stars < 1 || in.Stars > 5 {
		fail(w, http.StatusBadRequest, "stars are 1 to 5")
		return
	}
	res.rated = true
	if !on("STUB_HIDE_RATING") {
		lender := s.member(s.tool(res.Tool).Owner)
		lender.stars = append(lender.stars, in.Stars)
	}
	reply(w, http.StatusCreated, map[string]any{"stars": in.Stars})
}
