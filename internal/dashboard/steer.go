package dashboard

import (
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
)

// steer adds the write routes, each POST only and behind the guard
// (D-065 §1): another site's page cannot post to them with the person's
// git and gh credentials.
func (s *Server) steer(mux *http.ServeMux) {
	for path, h := range map[string]func(*state.Engine, *http.Request) (string, error){
		"/items/{id}/park":         s.park,
		"/items/{id}/priority":     s.priority,
		"/decisions/{id}/overrule": s.overrule,
		"/pause":                   s.pause,
		"/resume":                  s.resume,
		"/request":                 s.request,
	} {
		mux.HandleFunc("POST "+path, s.write(h))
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

// httpError is an error with the status a route answers it with.
type httpError struct {
	code int
	msg  string
}

func (e *httpError) Error() string { return e.msg }

func fail(code int, format string, a ...any) error {
	return &httpError{code, fmt.Sprintf(format, a...)}
}

// write runs a steering route on a fresh engine after a fetch and answers
// with a page that links what it opened.
func (s *Server) write(h func(*state.Engine, *http.Request) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Fetch != nil {
			if err := s.Fetch(); err != nil {
				http.Error(w, "fetch: "+err.Error(), http.StatusBadGateway)
				return
			}
		}
		e, err := s.Engine()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		where, err := h(e, r)
		if err != nil {
			code := http.StatusInternalServerError
			if he, ok := err.(*httpError); ok {
				code = he.code
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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

var (
	idRe       = regexp.MustCompile(`^[A-Z]+-\d+$`)
	statusLine = regexp.MustCompile(`(?m)^status:.*$`)
	prioLine   = regexp.MustCompile(`(?m)^priority:.*$`)
	decStatus  = regexp.MustCompile(`(?m)^\*\*status\*\*:.*$`)
)

func stamp(t time.Time) string { return t.UTC().Format("20060102150405") }

// itemAtBase is the item's file as the base holds it, refused when a
// branch claims the item: an edit on the base is not read while it does
// (D-065 §3).
func itemAtBase(e *state.Engine, id string) (path string, body []byte, it items.Item, err error) {
	if !idRe.MatchString(id) || e.IsDecision(id) {
		return "", nil, it, fail(http.StatusNotFound, "no item %q", id)
	}
	path = e.Adapter.ItemsDir + "/" + id + ".md"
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

// publish commits edits on the base's tip, pushes them to branch and opens
// its pull request (D-065 §2).
func (s *Server) publish(e *state.Engine, branch, title, body string, edits []tools.FileEdit) (string, error) {
	remote, baseBranch, err := tools.BaseRemote(e.Adapter.Base)
	if err != nil {
		return "", err
	}
	sha, err := tools.CommitOnRef(e.Root, e.Adapter.Base, edits, title)
	if err != nil {
		return "", err
	}
	if err := tools.PushSHA(e.Root, remote, sha, branch); err != nil {
		return "", err
	}
	return tools.OpenPR(e.Root, e.Adapter.Forge, tools.Shipment{Branch: branch, Base: baseBranch, Title: title, Body: body + "\n\nOpened from `factory dashboard` (T-033, D-065).\n"})
}

func (s *Server) park(e *state.Engine, r *http.Request) (string, error) {
	id := r.PathValue("id")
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
	return s.publish(e, "chore/dashboard-park-"+id+"-"+stamp(s.now()), title, "Parks "+id+".", []tools.FileEdit{{Path: path, Body: out}})
}

func (s *Server) priority(e *state.Engine, r *http.Request) (string, error) {
	id, p := r.PathValue("id"), r.FormValue("priority")
	if !slices.Contains(items.Priorities, p) {
		return "", fail(http.StatusBadRequest, "priority %q is none of %s", p, strings.Join(items.Priorities, ", "))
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
	return s.publish(e, "chore/dashboard-priority-"+id+"-"+stamp(s.now()), title, "Sets "+id+"'s priority to "+p+".", []tools.FileEdit{{Path: path, Body: out}})
}

// overrule writes the next D id, accepted, superseding the decision, and
// marks the decision superseded, in one commit and pull request (D-065 §4).
func (s *Server) overrule(e *state.Engine, r *http.Request) (string, error) {
	id, sentence := r.PathValue("id"), strings.TrimSpace(r.FormValue("sentence"))
	if sentence == "" {
		return "", fail(http.StatusBadRequest, "overruling takes a sentence")
	}
	d, ok := e.Decisions[id]
	if !ok {
		return "", fail(http.StatusNotFound, "no decision %s on %s", id, e.Adapter.Base)
	}
	if d.Status == "superseded" {
		return "", fail(http.StatusConflict, "%s is already superseded", id)
	}
	old, ok := e.Show(e.Adapter.Base, d.Path)
	if !ok || !decStatus.Match(old) {
		return "", fail(http.StatusConflict, "%s has no **status** line", d.Path)
	}
	newID, err := tools.NextID(e, "D")
	if err != nil {
		return "", err
	}
	first := titleOf(sentence)
	now := s.now()
	date := now.Format("2006-01-02")
	who := "the owner"
	if out, err := exec.Command("git", "-C", e.Root, "config", "user.name").Output(); err == nil && strings.TrimSpace(string(out)) != "" {
		who = strings.TrimSpace(string(out))
	}
	text := "# " + newID + " — overrules " + id + ": " + first + "\n\n" +
		"**Date**: " + date + "\n\n" +
		"**status**: accepted\n\n" +
		"**Accepted by**: " + who + " (owner), " + date + ", via factory dashboard\n\n" +
		"**Context**: Overruled from the dashboard: " + id + ", \"" + d.Title + "\".\n\n" +
		"**Decision**: " + sentence + "\n\n" +
		"**Consequences**: " + id + " is superseded.\n\n" +
		"**Supersedes**: " + id + ".\n"
	dir := e.DecisionsDir()
	edits := []tools.FileEdit{
		{Path: dir + "/" + newID + ".md", Body: []byte(text)},
		{Path: d.Path, Body: decStatus.ReplaceAll(old, []byte("**status**: superseded"))},
	}
	title := "docs(" + newID + "): overrule " + id + " from the dashboard"
	return s.publish(e, "docs/"+newID+"-overrule-"+id, title, newID+" overrules "+id+": "+sentence, edits)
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

// titleOf is a sentence's first line cut to 80 characters, by character,
// never inside one.
func titleOf(sentence string) string {
	first, _, _ := strings.Cut(sentence, "\n")
	if r := []rune(first); len(r) > 80 {
		first = string(r[:80])
	}
	return first
}

// request opens a GitHub issue with the sentence when the inbox is on, for
// the inbox to file (D-070); otherwise it files the sentence as factory
// file does (D-035) and waits for the session (D-065 §7).
func (s *Server) request(e *state.Engine, r *http.Request) (string, error) {
	sentence := strings.TrimSpace(r.FormValue("sentence"))
	if sentence == "" {
		return "", fail(http.StatusBadRequest, "a request takes a sentence")
	}
	if e.Adapter.InboxOff() == "" {
		u, err := tools.OpenIssue(e.Root, titleOf(sentence), sentence, e.Adapter.Inbox.Label)
		if err != nil {
			return "", fail(http.StatusBadGateway, "gh issue create: %v", err)
		}
		return u + " opened; the inbox files it", nil
	}
	id, err := s.Runner.File(sentence)
	if err != nil {
		return "", fail(http.StatusBadGateway, "factory file: %v", err)
	}
	return "filed " + id + "; it reads filing until its pull request merges", nil
}
