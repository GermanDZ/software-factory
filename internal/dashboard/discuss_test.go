package dashboard

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// asJSON is the header a program sends.
func asJSON(r *http.Request) { r.Header.Set("Accept", "application/json") }

func TestBoardRoutesAreGuarded(t *testing.T) {
	t.Parallel()
	_, dir, ghLog := steerRepo(t)
	h := dashServer(t, dir).Handler()
	for _, path := range []string{"/discussions/T-1/comments", "/discussions/T-1/reply", "/request", "/items/T-2/park"} {
		for what, mod := range map[string]func(*http.Request){
			"another Host":   func(r *http.Request) { asJSON(r); r.Host = "example.com" },
			"another Origin": func(r *http.Request) { asJSON(r); r.Header.Set("Origin", "http://example.com") },
		} {
			if code, body := post(t, h, path, url.Values{"key": {"k1"}, "issue": {"1"}}, mod); code != http.StatusForbidden {
				t.Errorf("%s with %s: %d %s, want 403", path, what, code, body)
			}
		}
	}
	for path, form := range map[string]url.Values{
		"/items/T-2/park":           {"key": {"a/b"}},
		"/request":                  {"sentence": {"x"}, "key": {"a b"}},
		"/discussions/T-1/reply":    {"issue": {"eleven"}},
		"/discussions/T-1/comments": {},
	} {
		code, body := post(t, h, path, form, asJSON)
		var said struct{ Error string }
		if err := json.Unmarshal([]byte(body), &said); code != http.StatusBadRequest || err != nil || said.Error == "" {
			t.Errorf("%s with %v: %d %s, want 400 and why, as JSON", path, form, code, body)
		}
	}
	if b, err := os.ReadFile(ghLog); err == nil {
		t.Errorf("gh was run: %s", b)
	}
}

// With no forge a key finds its branch, and there is nothing to relay to.
func TestBoardRoutesWithNoForge(t *testing.T) {
	t.Parallel()
	_, dir := dashRepo(t)
	h := dashServer(t, dir).Handler()
	for n := range 2 {
		code, body := post(t, h, "/items/T-2/park", url.Values{"key": {"evt1"}}, asJSON)
		if want := `{"done":"chore/dashboard-park-T-2-evt1","url":""}`; code != 200 || strings.TrimSpace(body) != want {
			t.Errorf("parking %d: %d %s, want %s", n+1, code, body, want)
		}
	}
	steered(t, dir, "chore/dashboard-park-T-2-")
	if code, body := get(t, h, "/api/discussions"); code != 200 || !strings.Contains(body, `"off":"forge none"`) || !strings.Contains(body, `"threads":[]`) {
		t.Errorf("/api/discussions: %d %s", code, body)
	}
	comment := func(r *http.Request) {
		asJSON(r)
		r.Header.Set("Content-Type", "application/json")
		r.Body = http.NoBody
		b := strings.NewReader(`{"comments":[{"key":"c1","at":"2026-12-31T10:00:00Z","text":"why?"}]}`)
		r.Body = readCloser{b}
	}
	if code, body := post(t, h, "/discussions/T-1/comments", nil, comment); code != http.StatusConflict || !strings.Contains(body, "no issues") {
		t.Errorf("a relay with no forge: %d %s, want 409", code, body)
	}
	if code, body := post(t, h, "/discussions/T-77/comments", nil, comment); code != http.StatusNotFound {
		t.Errorf("a relay for an id nobody knows: %d %s, want 404", code, body)
	}
}

type readCloser struct{ *strings.Reader }

func (readCloser) Close() error { return nil }

// A keyed branch pushed by a request that got no further gets its pull
// request from the next one, and a merged one is answered again.
func TestKeyedParkGoesOnFromItsBranch(t *testing.T) {
	t.Parallel()
	root, dir, ghLog := steerRepo(t)
	fail := filepath.Join(root, "fail")
	writeProgram(t, filepath.Join(root, "bin"), "gh", "#!/bin/sh\necho \"$*\" >> "+ghLog+"\ncase \"$1 $2\" in\n\"pr list\") case \"$*\" in *'--state all'*) [ -f "+root+"/made ] && echo '[{\"number\":7,\"url\":\"https://github.com/o/r/pull/7\"}]' || echo '[]' ;; *) echo '[]' ;; esac ;;\n\"pr create\") [ -f "+fail+" ] && exit 1; touch "+root+"/made; echo https://github.com/o/r/pull/7 ;;\nesac\n")
	write(t, root, "fail", "")
	s := dashServer(t, dir)
	s.Now = func() time.Time { return time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC) }
	h, form := s.Handler(), url.Values{"key": {"evt1"}, "priority": {"high"}}
	if code, body := post(t, h, "/items/T-2/priority", form, asJSON); code != 500 {
		t.Fatalf("with gh failing: %d %s, want 500", code, body)
	}
	br := steered(t, dir, "chore/dashboard-priority-T-2-evt1")
	if err := os.Remove(fail); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "commit", "-q", "--allow-empty", "-m", "the base moves")
	sh(t, dir, "git", "push", "-q", "origin", "HEAD:main")
	for _, when := range []string{"once gh answers", "asked again", "merged"} {
		if when == "merged" {
			sh(t, dir, "git", "fetch", "-q", "origin")
			sh(t, dir, "git", "merge", "-q", "--no-edit", "origin/"+br)
			sh(t, dir, "git", "push", "-q", "origin", "HEAD:main")
			sh(t, dir, "git", "push", "-q", "origin", ":"+br)
		}
		if code, body := post(t, h, "/items/T-2/priority", form, asJSON); code != 200 || !strings.Contains(body, `"url":"https://github.com/o/r/pull/7"`) {
			t.Errorf("%s: %d %s, want the pull request", when, code, body)
		}
	}
	b, err := os.ReadFile(ghLog)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "pr create"); n != 2 {
		t.Errorf("%d pull requests were asked for, want the failed one and one more:\n%s", n, b)
	}
}
