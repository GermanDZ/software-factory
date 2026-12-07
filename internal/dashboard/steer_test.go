package dashboard

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/GermanDZ/software-factory/internal/state"
)

// steerRepo is dashRepo with forge: github and a fake gh on PATH that
// logs its arguments and opens pull request 7.
func steerRepo(t *testing.T) (root, dir, ghLog string) {
	t.Helper()
	root, dir = dashRepo(t)
	write(t, dir, ".claude/factory.yml", strings.Replace(dashAdapter, "forge: none", "forge: github", 1))
	sh(t, dir, "git", "commit", "-qam", "chore: forge github")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	bin := filepath.Join(root, "bin")
	ghLog = filepath.Join(root, "gh.log")
	write(t, bin, "gh", "#!/bin/sh\necho \"$*\" >> "+ghLog+"\ncase \"$1 $2\" in\n\"pr list\") echo '[]' ;;\n\"pr create\") echo https://github.com/o/r/pull/7 ;;\nesac\n")
	os.Chmod(filepath.Join(bin, "gh"), 0o755)
	return root, dir, ghLog
}

func post(t *testing.T, h http.Handler, path string, form url.Values, mod func(*http.Request)) (int, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "http://127.0.0.1:7733"+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://127.0.0.1:7733")
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// steered is the one branch the dashboard pushed with the prefix.
func steered(t *testing.T, dir, prefix string) string {
	t.Helper()
	var got []string
	for _, l := range strings.Split(strings.TrimSpace(sh(t, dir, "git", "ls-remote", "--heads", "origin")), "\n") {
		if _, ref, ok := strings.Cut(l, "\trefs/heads/"); ok && strings.HasPrefix(ref, prefix) {
			got = append(got, ref)
		}
	}
	if len(got) != 1 {
		t.Fatalf("branches %v, want one starting %s", got, prefix)
	}
	return got[0]
}

// merge fast-forwards the origin's main to branch, as the owner's merge.
func merge(t *testing.T, dir, branch string) {
	t.Helper()
	sh(t, dir, "git", "fetch", "-q", "origin")
	sh(t, dir, "git", "push", "-q", "origin", "refs/remotes/origin/"+branch+":refs/heads/main")
	sh(t, dir, "git", "fetch", "-q", "origin")
}

func TestDashboardSteers(t *testing.T) {
	t.Parallel()
	t.Run("T-033 AC-4: parking an item pushes a branch with its status: parked, opens a pull request the page links, and once merged status reads it parked, also after a restart", func(t *testing.T) {
		_, dir, ghLog := steerRepo(t)
		s := dashServer(t, dir)
		code, body := post(t, s.Handler(), "/items/T-2/park", nil, nil)
		if code != 200 || !strings.Contains(body, `<a href="https://github.com/o/r/pull/7">`) {
			t.Fatalf("park: %d %s, want the pull request linked", code, body)
		}
		br := steered(t, dir, "chore/dashboard-park-T-2-")
		diff := sh(t, dir, "git", "diff", "origin/main", "origin/"+br)
		if !strings.Contains(diff, "-status: pending\n+status: parked\n") || strings.Count(diff, "\n+") != 2 {
			t.Errorf("the branch's diff, want the status line alone:\n%s", diff)
		}
		gh, _ := os.ReadFile(ghLog)
		if !strings.Contains(string(gh), "pr create --head "+br+" --base main --title chore(T-2): park from the dashboard") {
			t.Errorf("gh calls:\n%s", gh)
		}
		if st, _ := apiStateRow(t, s, "T-2"); st == state.Parked {
			t.Errorf("T-2 reads parked before the merge")
		}
		merge(t, dir, br)
		if st, _ := apiStateRow(t, s, "T-2"); st != state.Parked {
			t.Errorf("T-2 after the merge: %s, want parked", st)
		}
		if st, _ := apiStateRow(t, dashServer(t, dir), "T-2"); st != state.Parked {
			t.Errorf("T-2 after a restart: %s, want parked", st)
		}
		if code, body := post(t, s.Handler(), "/items/T-2/park", nil, nil); code != http.StatusConflict {
			t.Errorf("parking a parked item: %d %s, want 409", code, body)
		}
	})

	t.Run("T-033 AC-4: re-prioritizing sets priority: and moves the item in the queue once merged; a bad priority is 400, a claimed item 409 naming its branch", func(t *testing.T) {
		_, dir, _ := steerRepo(t)
		s := dashServer(t, dir)
		if code, _ := post(t, s.Handler(), "/items/T-2/priority", url.Values{"priority": {"urgent"}}, nil); code != http.StatusBadRequest {
			t.Errorf("priority urgent: %d, want 400", code)
		}
		code, body := post(t, s.Handler(), "/items/T-2/priority", url.Values{"priority": {"critical"}}, nil)
		if code != 200 || !strings.Contains(body, "pull/7") {
			t.Fatalf("priority: %d %s", code, body)
		}
		br := steered(t, dir, "chore/dashboard-priority-T-2-")
		merge(t, dir, br)
		v := apiState(t, s.Handler())
		order := ""
		for _, it := range v.Items {
			if strings.HasPrefix(it.ID, "T-") {
				order += it.ID + " "
			}
		}
		if t2 := itemOf(v, "T-2"); t2 == nil || t2.Priority != "critical" || order != "T-2 T-1 " {
			t.Errorf("after the merge: T-2 %+v, items %q, want T-2 critical and first", t2, order)
		}
		sh(t, dir, "git", "switch", "-qc", "chore/T-1-claimed")
		write(t, dir, "docs/work-items/T-1.md", dashItem("T-1", "in-progress", "high"))
		sh(t, dir, "git", "commit", "-qam", "docs(T-1): claim")
		sh(t, dir, "git", "push", "-q", "origin", "chore/T-1-claimed")
		sh(t, dir, "git", "switch", "-q", "main")
		if code, body := post(t, s.Handler(), "/items/T-1/park", nil, nil); code != http.StatusConflict || !strings.Contains(body, "claimed by chore/T-1-claimed") {
			t.Errorf("parking a claimed item: %d %s, want 409 naming the branch", code, body)
		}
	})

	t.Run("T-033 AC-4: overruling writes the next D id (D-3, from next-id) accepted by the owner via the dashboard, superseding the decision, which reads superseded once merged", func(t *testing.T) {
		_, dir, _ := steerRepo(t)
		s := dashServer(t, dir)
		if code, _ := post(t, s.Handler(), "/decisions/D-2/overrule", url.Values{"sentence": {"  "}}, nil); code != http.StatusBadRequest {
			t.Errorf("a blank sentence: %d, want 400", code)
		}
		code, body := post(t, s.Handler(), "/decisions/D-2/overrule", url.Values{"sentence": {"Keep the old scope instead."}}, nil)
		if code != 200 || !strings.Contains(body, "pull/7") {
			t.Fatalf("overrule: %d %s", code, body)
		}
		steered(t, dir, "docs/D-3-overrule-D-2")
		if subject := strings.TrimSpace(sh(t, dir, "git", "log", "-1", "--format=%s", "origin/docs/D-3-overrule-D-2")); subject != "docs(D-3): overrule D-2 from the dashboard" {
			t.Errorf("the commit's subject %q", subject)
		}
		merge(t, dir, "docs/D-3-overrule-D-2")
		d3 := sh(t, dir, "git", "show", "origin/main:docs/decisions/D-3.md")
		for _, want := range []string{"# D-3 — overrules D-2: Keep the old scope instead.", "**status**: accepted", "**Accepted by**: Pat Owner (owner), ", ", via factory dashboard", "**Context**: Overruled from the dashboard: D-2, \"", "**Decision**: Keep the old scope instead.", "**Consequences**: D-2 is superseded.", "**Supersedes**: D-2."} {
			if !strings.Contains(d3, want) {
				t.Errorf("D-3 lacks %q:\n%s", want, d3)
			}
		}
		e, err := s.Engine()
		if err != nil {
			t.Fatal(err)
		}
		if d := e.Decisions["D-2"]; d.Status != "superseded" {
			t.Errorf("D-2 after the merge: %+v, want superseded", d)
		}
		if st, err := e.Of("D-2"); err != nil || st.State != state.Decided {
			t.Errorf("D-2's state: %+v %v, want decided", st, err)
		}
		if code, _ := post(t, s.Handler(), "/decisions/D-2/overrule", url.Values{"sentence": {"again"}}, nil); code != http.StatusConflict {
			t.Errorf("overruling a superseded decision: %d, want 409", code)
		}
	})
}

func TestOverruleTitle(t *testing.T) {
	t.Parallel()
	t.Run("T-033 AC-4: an overrule's title cuts a long sentence at 80 characters, never inside one", func(t *testing.T) {
		_, dir, _ := steerRepo(t)
		s := dashServer(t, dir)
		sentence := strings.Repeat("é", 100)
		if code, body := post(t, s.Handler(), "/decisions/D-2/overrule", url.Values{"sentence": {sentence}}, nil); code != 200 {
			t.Fatalf("overrule: %d %s", code, body)
		}
		title, _, _ := strings.Cut(sh(t, dir, "git", "show", "origin/docs/D-3-overrule-D-2:docs/decisions/D-3.md"), "\n")
		if want := "# D-3 — overrules D-2: " + strings.Repeat("é", 80); title != want || !utf8.ValidString(title) {
			t.Errorf("title %q, want %q", title, want)
		}
	})
}

func apiStateRow(t *testing.T, s *Server, id string) (state.Name, *Item) {
	t.Helper()
	it := itemOf(apiState(t, s.Handler()), id)
	if it == nil {
		return "", nil
	}
	return it.State.State, it
}

// writeRoutes are every route that writes, with a form each accepts.
var writeRoutes = map[string]url.Values{
	"/items/T-2/park":         nil,
	"/items/T-2/priority":     {"priority": {"critical"}},
	"/decisions/D-2/overrule": {"sentence": {"no"}},
	"/pause":                  nil,
	"/resume":                 nil,
	"/request":                {"sentence": {"file this"}},
}

func TestDashboardGuard(t *testing.T) {
	t.Parallel()
	t.Run("T-033 AC-6: a write whose Host is not 127.0.0.1:<port>, or whose Origin is present and another, is 403 and pushes, commits and files nothing", func(t *testing.T) {
		root, dir, ghLog := steerRepo(t)
		s := dashServer(t, dir)
		h := s.Handler()
		refs := func() string {
			return sh(t, dir, "git", "ls-remote", "origin") + sh(t, dir, "git", "for-each-ref") + sh(t, root, "git", "-C", filepath.Join(root, "o.git"), "for-each-ref")
		}
		logPath, _ := s.Runner.LogPath()
		before := refs()
		for path, form := range writeRoutes {
			for name, mod := range map[string]func(*http.Request){
				"Host evil.example":   func(r *http.Request) { r.Host = "evil.example:7733" },
				"Host localhost":      func(r *http.Request) { r.Host = "localhost:7733" },
				"Origin evil.example": func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
				"Origin null":         func(r *http.Request) { r.Header.Set("Origin", "null") },
				"Origin localhost":    func(r *http.Request) { r.Header.Set("Origin", "http://localhost:7733") },
			} {
				if code, body := post(t, h, path, form, mod); code != http.StatusForbidden {
					t.Errorf("%s with %s: %d %s, want 403", path, name, code, body)
				}
			}
			req := httptest.NewRequest("GET", "http://127.0.0.1:7733"+path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("GET %s: %d, want 405", path, rec.Code)
			}
		}
		if after := refs(); after != before {
			t.Errorf("refs changed:\n%s\nwant\n%s", after, before)
		}
		if _, err := os.Stat(ghLog); err == nil {
			t.Error("gh ran")
		}
		if _, err := os.Stat(logPath); err == nil {
			t.Error("the run log was written")
		}
		req := httptest.NewRequest("GET", "http://127.0.0.1:7733/api/state", nil)
		req.Host = "evil.example:7733"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("a read with another Host: %d, want 403", rec.Code)
		}
		for _, path := range []string{"/", "/api/state"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:7733"+path, nil))
			if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("Content-Security-Policy") != "frame-ancestors 'none'" {
				t.Errorf("GET %s headers %v, want framing refused: a framed page would post with the dashboard's own Origin", path, rec.Header())
			}
		}
		if code, _ := post(t, h, "/items/T-2/park", nil, func(r *http.Request) { r.Header.Del("Origin") }); code != 200 {
			t.Errorf("a write with the right Host and no Origin: %d, want 200", code)
		}
	})
}
