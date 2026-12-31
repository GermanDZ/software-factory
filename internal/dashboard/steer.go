package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
	"gopkg.in/yaml.v3"
)

// steer adds the write routes, each POST only and behind the guard
// (D-065 §1): another site's page cannot post to them with the person's
// git and gh credentials.
func (s *Server) steer(mux *http.ServeMux) {
	mux.HandleFunc("POST /request", s.route(s.request))
	mux.HandleFunc("POST /discussions/{id}/comments", s.route(func(e *state.Engine, r *http.Request) (int, any, error) {
		v, err := s.relay(e, r)
		return http.StatusOK, v, err
	}))
	mux.HandleFunc("POST /discussions/{id}/reply", s.route(func(e *state.Engine, r *http.Request) (int, any, error) {
		v, err := s.reply(e, r)
		return http.StatusAccepted, v, err
	}))
	for path, h := range map[string]func(*state.Engine, *http.Request) (string, error){
		"/items/{id}/park":              s.park,
		"/items/{id}/priority":          s.priority,
		"/decisions/{id}/overrule":      s.overrule,
		"/pause":                        s.pause,
		"/resume":                       s.resume,
		"/items/{id}/tried/{ac}/accept": s.accept,
		"/items/{id}/tried/{ac}/reject": s.reject,
	} {
		mux.HandleFunc("POST "+path, s.route(func(e *state.Engine, r *http.Request) (int, any, error) {
			where, err := h(e, r)
			return http.StatusOK, where, err
		}))
	}
}

// guard answers 403 when Host is not the listener's 127.0.0.1:<port>, on
// every route (a DNS-rebound page reads nothing), or when a write's Origin
// is present and is not http://127.0.0.1:<port>.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No other site may frame the page: a click in the frame would post
		// with the dashboard's own Origin.
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		if r.Host != s.Addr {
			http.Error(w, "refused: Host is not "+s.Addr, http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); r.Method != http.MethodGet && r.Method != http.MethodHead && o != "" && o != "http://"+s.Addr {
			http.Error(w, "refused: Origin is not http://"+s.Addr, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// httpError is an error with the status a route answers it with, and a
// word for a program that asked for JSON.
type httpError struct {
	code   int
	msg    string
	reason string
}

func (e *httpError) Error() string { return e.msg }

func fail(code int, format string, a ...any) error {
	return &httpError{code: code, msg: fmt.Sprintf(format, a...)}
}

// refuse is a 409 with its reason in a word.
func refuse(reason, why string) error { return &httpError{http.StatusConflict, why, reason} }

// route runs a write route, or the listing of discussions, on a fresh
// engine after a fetch, and answers its status and its text: a page that
// links what it opened, or JSON when the request accepts it, where a value
// that is no text is given as it is (T-152). One that carries a key, or is
// a discussion's, runs alone: it looks for what an earlier one left.
func (s *Server) route(h func(*state.Engine, *http.Request) (int, any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/discussions/") || r.FormValue("key") != "" {
			s.alone.Lock()
			defer s.alone.Unlock()
		}
		code, v, err := s.run(h, r)
		where, isText := v.(string)
		asked := r.Header.Get("Accept") == "application/json"
		if err != nil {
			code, reason := http.StatusInternalServerError, ""
			if he, ok := err.(*httpError); ok {
				code, reason = he.code, he.reason
			}
			if asked {
				writeJSON(w, code, map[string]string{"error": err.Error(), "reason": reason})
				return
			}
			http.Error(w, err.Error(), code)
			return
		}
		if !isText {
			writeJSON(w, code, v)
			return
		}
		if asked {
			u, _, _ := strings.Cut(where, " ")
			if !strings.HasPrefix(u, "https://") {
				u = ""
			}
			writeJSON(w, code, map[string]string{"done": where, "url": u})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
		link := template.HTMLEscapeString(where)
		if u, rest, _ := strings.Cut(where, " "); strings.HasPrefix(u, "https://") {
			u = template.HTMLEscapeString(u)
			link = `<a href="` + u + `">` + u + `</a>`
			if rest != "" {
				link += " " + template.HTMLEscapeString(rest)
			}
		}
		fmt.Fprintf(w, "<!doctype html><p>Done: %s</p><p><a href=\"/\">back to the dashboard</a></p>\n", link)
	}
}

func (s *Server) run(h func(*state.Engine, *http.Request) (int, any, error), r *http.Request) (int, any, error) {
	if s.Fetch != nil {
		if err := s.Fetch(); err != nil {
			return 0, nil, fail(http.StatusBadGateway, "fetch: %v", err)
		}
	}
	e, err := s.Engine()
	if err != nil {
		return 0, nil, err
	}
	return h(e, r)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

var (
	idRe       = regexp.MustCompile(`^[A-Z]+-\d+$`)
	statusLine = regexp.MustCompile(`(?m)^status:.*$`)
	prioLine   = regexp.MustCompile(`(?m)^priority:.*$`)
)

func stamp(t time.Time) string { return t.UTC().Format("20060102150405") }

// itemAtBase is the item's file as the base holds it, refused when a
// branch claims the item: an edit on the base is not read while it does
// (D-065 §3).
func itemAtBase(e *state.Engine, id string) (path string, body []byte, it items.Item, err error) {
	if !idRe.MatchString(id) || e.IsDecision(id) {
		return "", nil, it, fail(http.StatusNotFound, "no item %q", id)
	}
	path = e.ItemPath(e.Adapter.Base, id)
	body, ok := e.Show(e.Adapter.Base, path)
	if !ok {
		return "", nil, it, fail(http.StatusNotFound, "no item %s on %s", id, e.Adapter.Base)
	}
	if st, err := e.Of(id); err == nil && st.Branch != "" {
		return "", nil, it, fail(http.StatusConflict, "claimed by %s: an edit on the base is not read while it claims the item", st.Branch)
	}
	if it, err = items.Parse(body); err != nil {
		return "", nil, it, fail(http.StatusConflict, "%s does not parse: %v", path, err)
	}
	return path, body, it, nil
}

// setFrontmatter replaces one frontmatter line, leaving every other byte.
func setFrontmatter(body []byte, re *regexp.Regexp, line string) ([]byte, error) {
	s := string(body)
	if !strings.HasPrefix(s, "---\n") {
		return nil, fmt.Errorf("no frontmatter")
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return nil, fmt.Errorf("no frontmatter end")
	}
	fm := s[:4+end]
	loc := re.FindStringIndex(fm)
	if loc == nil {
		return nil, fmt.Errorf("no line %s", re)
	}
	out := []byte(fm[:loc[0]] + line + fm[loc[1]:] + s[4+end:])
	if _, err := items.Parse(out); err != nil {
		return nil, fmt.Errorf("the edit does not parse: %v", err)
	}
	return out, nil
}

// steered is the branch a park or a priority goes to, <what>-<id> and the
// time or the request's key, and what a request with that key already
// opened, merged and closed ones included, empty when nothing (T-152).
func (s *Server) steered(e *state.Engine, r *http.Request, what, id string) (branch, already string, err error) {
	branch, key := "chore/dashboard-"+what+"-"+id+"-", r.FormValue("key")
	if key == "" {
		return branch + stamp(s.now()), "", nil
	}
	if !tools.BoardKeyRe.MatchString(key) || !idRe.MatchString(id) {
		return "", "", fail(http.StatusBadRequest, "a key is 1 to 64 letters, digits, _ and -")
	}
	branch += key
	if already, err = tools.SteeredTo(e, s.Runner.Environ, branch); err != nil {
		return "", "", fail(http.StatusBadGateway, "%v", err)
	}
	return branch, already, nil
}

// publish commits edits on the base's tip, pushes them to branch and opens
// its pull request (D-065 §2). A branch named with a key may have been
// pushed by a request that got no further: then only the rest is done.
func (s *Server) publish(e *state.Engine, branch string, keyed bool, title, body string, edits []tools.FileEdit) (string, error) {
	remote, baseBranch, err := tools.BaseRemote(e.Adapter.Base)
	if err != nil {
		return "", err
	}
	if !keyed || !tools.Pushed(e, branch) {
		sha, err := tools.CommitOnRef(e.Root, e.Adapter.Base, edits, title)
		if err != nil {
			return "", err
		}
		if err := tools.PushSHA(e.Root, remote, sha, branch); err != nil {
			return "", err
		}
	}
	return tools.OpenPR(e.Root, s.Runner.Environ, e.Adapter.Forge, tools.Shipment{Branch: branch, Base: baseBranch, Title: title, Body: body + "\n\nOpened from `factory dashboard` (T-033, D-065).\n"})
}

func (s *Server) park(e *state.Engine, r *http.Request) (string, error) {
	id := r.PathValue("id")
	branch, already, err := s.steered(e, r, "park", id)
	if err != nil || already != "" {
		return already, err
	}
	path, body, it, err := itemAtBase(e, id)
	if err != nil {
		return "", err
	}
	if it.Status == "parked" || it.Status == "done" {
		return "", fail(http.StatusConflict, "%s is already %s", id, it.Status)
	}
	out, err := setFrontmatter(body, statusLine, "status: parked")
	if err != nil {
		return "", fail(http.StatusInternalServerError, "%s: %v", path, err)
	}
	title := "chore(" + id + "): park from the dashboard"
	return s.publish(e, branch, r.FormValue("key") != "", title, "Parks "+id+".", []tools.FileEdit{{Path: path, Body: out}})
}

func (s *Server) priority(e *state.Engine, r *http.Request) (string, error) {
	id, p := r.PathValue("id"), r.FormValue("priority")
	if !slices.Contains(items.Priorities, p) {
		return "", fail(http.StatusBadRequest, "priority %q is none of %s", p, strings.Join(items.Priorities, ", "))
	}
	branch, already, err := s.steered(e, r, "priority", id)
	if err != nil || already != "" {
		return already, err
	}
	path, body, it, err := itemAtBase(e, id)
	if err != nil {
		return "", err
	}
	if it.Priority == p {
		return "", fail(http.StatusConflict, "%s is already %s", id, p)
	}
	out, err := setFrontmatter(body, prioLine, "priority: "+p)
	if err != nil {
		return "", fail(http.StatusInternalServerError, "%s: %v", path, err)
	}
	title := "chore(" + id + "): priority " + p + " from the dashboard"
	return s.publish(e, branch, r.FormValue("key") != "", title, "Sets "+id+"'s priority to "+p+".", []tools.FileEdit{{Path: path, Body: out}})
}

// overrule writes the next D id, accepted, superseding the decision, and
// marks the decision superseded, in one commit and pull request (D-065 §4),
// through the overrule factory overrule also calls (T-097, D-178).
func (s *Server) overrule(e *state.Engine, r *http.Request) (string, error) {
	_, where, err := tools.Overrule(e, tools.OverruleReq{
		ID: r.PathValue("id"), Sentence: r.FormValue("sentence"), Now: s.now(),
		Via: "factory dashboard", From: "from the dashboard",
		Footer: "Opened from `factory dashboard` (T-033, D-065).",
		PR:     true, Environ: s.Runner.Environ,
	})
	switch {
	case errors.Is(err, tools.ErrNoSentence):
		return "", fail(http.StatusBadRequest, "overruling takes a sentence")
	case errors.Is(err, tools.ErrNoDecision):
		return "", fail(http.StatusNotFound, "%v", err)
	case errors.Is(err, tools.ErrSuperseded), errors.Is(err, tools.ErrNoStatusLine):
		return "", fail(http.StatusConflict, "%v", err)
	}
	return where, err
}

func (s *Server) pause(e *state.Engine, r *http.Request) (string, error) {
	if paused(e) != nil {
		return "", fail(http.StatusConflict, "the run is already paused")
	}
	line := "paused " + s.now().UTC().Format(time.RFC3339) + " from factory dashboard\n"
	return s.toBase(e, "chore(factory): pause the run from the dashboard", tools.FileEdit{Path: runner.PausedPath, Body: []byte(line)})
}

func (s *Server) resume(e *state.Engine, r *http.Request) (string, error) {
	if paused(e) == nil {
		return "", fail(http.StatusConflict, "the run is not paused")
	}
	return s.toBase(e, "chore(factory): resume the run from the dashboard", tools.FileEdit{Path: runner.PausedPath, Remove: true})
}

// toBase commits edit on the base's tip and pushes it to the base itself:
// a pause that waited on a merge would not pause (D-065 §5). A push the
// base moved under is tried once more on the new tip, then refused.
func (s *Server) toBase(e *state.Engine, msg string, edit tools.FileEdit) (string, error) {
	remote, branch, err := tools.BaseRemote(e.Adapter.Base)
	if err != nil {
		return "", err
	}
	for try := 0; ; try++ {
		sha, err := tools.CommitOnRef(e.Root, e.Adapter.Base, []tools.FileEdit{edit}, msg)
		if err != nil {
			return "", err
		}
		err = tools.PushSHA(e.Root, remote, sha, branch)
		if err == nil {
			return "committed " + sha[:7] + " to " + adapter.Short(e.Adapter.Base) + ": " + msg, nil
		}
		if try == 1 {
			return "", fail(http.StatusConflict, "push to %s: %v", branch, err)
		}
		if s.Fetch != nil {
			if err := s.Fetch(); err != nil {
				return "", err
			}
		}
	}
}

// request opens a GitHub issue with the sentence when the inbox is on, for
// the inbox to file (D-070); otherwise it files the sentence as factory
// file does (D-035) and waits for the session (D-065 §7). A board's request
// (T-152) carries a key, so that asked twice it is made once; with
// sessions=no it starts no session, and with asked=yes, sent once it may
// have started one, it only says what became of that.
func (s *Server) request(e *state.Engine, r *http.Request) (int, any, error) {
	sentence, key := strings.TrimSpace(r.FormValue("sentence")), r.FormValue("key")
	switch off := e.Adapter.InboxOff(); {
	case sentence == "":
		return 0, "", fail(http.StatusBadRequest, "a request takes a sentence")
	case key != "" && !tools.BoardKeyRe.MatchString(key):
		return 0, "", fail(http.StatusBadRequest, "a key is 1 to 64 letters, digits, _ and -")
	case key != "" && off == "":
		u, err := tools.BoardRequest(e, s.Runner.Environ, key, sentence, s.now().Add(-closedFor))
		if err != nil {
			return 0, "", fail(http.StatusBadGateway, "%v", err)
		}
		return http.StatusOK, u + " opened; the inbox files it", nil
	case off != "" && r.FormValue("sessions") == "no":
		return 0, "", refuse("sessions", "a session would file it ("+off+"), and none may be started from the board here")
	case key != "":
		return s.file(key, sentence, r.FormValue("asked") == "yes")
	}
	where, err := s.requested(e, sentence)
	return http.StatusOK, where, err
}

func (s *Server) requested(e *state.Engine, sentence string) (string, error) {
	if e.Adapter.InboxOff() == "" {
		u, err := tools.OpenIssue(e.Root, s.Runner.Environ, tools.TitleOf(sentence), sentence, e.Adapter.Inbox.Label)
		if err != nil {
			return "", fail(http.StatusBadGateway, "gh issue create: %v", err)
		}
		return u + " opened; the inbox files it", nil
	}
	id, err := s.Runner.File(sentence)
	if err != nil {
		return "", fail(http.StatusBadGateway, "factory file: %v", err)
	}
	return filedAs(id), nil
}

var acID = regexp.MustCompile(`^AC-\d+$`)

// tryAtBase is the marked criterion ac of an item done on the base with no
// record there yet, and its acceptance line; anything else is refused
// (T-037, D-087).
func tryAtBase(e *state.Engine, id, ac string) (line string, err error) {
	it, ok := e.BaseItems[id]
	if !idRe.MatchString(id) || !acID.MatchString(ac) || !ok {
		return "", fail(http.StatusNotFound, "no item %q with a criterion %q on %s", id, ac, e.Adapter.Base)
	}
	if it.Status != "done" {
		return "", fail(http.StatusConflict, "%s is %s on %s: a try waits for the merge", id, it.Status, e.Adapter.Base)
	}
	for _, a := range it.Acceptance {
		if m := items.TriedRe.FindStringSubmatch(a); m != nil && m[1] == ac {
			line = strings.TrimSpace(a)
		}
	}
	if line == "" {
		return "", fail(http.StatusConflict, "%s %s is not marked [tried]", id, ac)
	}
	// A record that closes nothing (it does not parse, or names another
	// verdict) is replaced: the row is still open. One closed by another
	// item's record through also is closed too (T-091, D-167).
	if by, closed := e.TriedFor(id, ac); closed {
		return "", fail(http.StatusConflict, "%s already holds a record of %s %s: %s", e.Adapter.Base, id, ac, by.Path)
	}
	return line, nil
}

// tryRecord is the record's file: its frontmatter and the sentence.
func (s *Server) tryRecord(e *state.Engine, verdict, bug, sentence string) []byte {
	by := "a person"
	if out, err := exec.Command("git", "-C", e.Root, "config", "user.name").Output(); err == nil && strings.TrimSpace(string(out)) != "" {
		by = strings.TrimSpace(string(out))
	}
	fm, err := yaml.Marshal(struct {
		Verdict string `yaml:"verdict"`
		By      string `yaml:"by"`
		Date    string `yaml:"date"`
		Bug     string `yaml:"bug,omitempty"`
	}{verdict, by, s.now().UTC().Format("2006-01-02"), bug})
	if err != nil {
		fm = []byte("verdict: " + verdict + "\n")
	}
	b := "---\n" + string(fm) + "---\n"
	if sentence != "" {
		b += "\n" + sentence + "\n"
	}
	return []byte(b)
}

// publishTry opens the pull request that adds the record.
func (s *Server) publishTry(e *state.Engine, id, ac, verdict, bug, sentence string) (string, error) {
	title := "chore(" + id + "): " + ac + " " + verdict + " by a person's try"
	body := id + " " + ac + " " + verdict + " from the dashboard"
	if bug != "" {
		body += "; " + bug + " filed for it"
	}
	return s.publish(e, "chore/dashboard-try-"+id+"-"+ac+"-"+stamp(s.now()), false, title, body+".",
		[]tools.FileEdit{{Path: e.TriedPath(id, ac), Body: s.tryRecord(e, verdict, bug, sentence)}})
}

// accept records that a person tried the criterion and accepts it.
func (s *Server) accept(e *state.Engine, r *http.Request) (string, error) {
	id, ac := r.PathValue("id"), r.PathValue("ac")
	if _, err := tryAtBase(e, id, ac); err != nil {
		return "", err
	}
	return s.publishTry(e, id, ac, "accepted", "", strings.TrimSpace(r.FormValue("sentence")))
}

// reject files a bug through factory file (D-035), inbox or not, then
// records the rejection naming it; a failed filing records nothing.
func (s *Server) reject(e *state.Engine, r *http.Request) (string, error) {
	id, ac := r.PathValue("id"), r.PathValue("ac")
	sentence := strings.TrimSpace(r.FormValue("sentence"))
	if sentence == "" {
		return "", fail(http.StatusBadRequest, "a rejection takes a sentence")
	}
	line, err := tryAtBase(e, id, ac)
	if err != nil {
		return "", err
	}
	bug, err := s.Runner.File("A bug: a person tried " + id + "'s criterion " + ac + " and rejected it. The criterion: \"" + line + "\". What the person said: \"" + sentence + "\". File it as a bug whose Why names " + id + ", " + ac + " and the person's sentence.")
	if err != nil {
		return "", fail(http.StatusBadGateway, "factory file: %v", err)
	}
	where, err := s.publishTry(e, id, ac, "rejected", bug, sentence)
	if err != nil {
		return "", err
	}
	return where + " (filed " + bug + ")", nil
}
