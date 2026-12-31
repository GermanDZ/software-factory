// Package dashboard is factory dashboard (T-033, D-064): a local,
// stateless page over what the engine reads (git, the run log, the
// verdicts, the account's usage), and the steering routes that write to
// git or the forge, never to a store of its own.
//
// It is also factory board (T-132, D-191): ReadBoard and Board.Write render
// the same reading (readView) as one self-contained page, offline, with no
// server and no script.
package dashboard

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Server serves the page. Every request reads the engine and the run log
// again; nothing is cached across requests.
type Server struct {
	// Engine builds a fresh engine, as factory status does.
	Engine func() (*state.Engine, error)
	// Runner reads the run log, and files requests (stage 3).
	Runner *runner.Runner
	// Fetch, when set, fetches origin before each request.
	Fetch func() error
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// Addr is the listener's host:port, which a write request's Host and
	// Origin must name (D-065 §1).
	Addr string

	out   io.Writer  // where Serve prints
	alone sync.Mutex // held by a write that looks for what an earlier one left (route)
	jobs  jobs
}

func (s *Server) logf(format string, args ...any) {
	if s.out != nil {
		fmt.Fprintf(s.out, "factory: "+format+"\n", args...)
	}
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Handler is the page, /api/state and the write routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.viewFor(w, r)
		if v == nil && err == nil {
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(v)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.viewFor(w, r)
		if v == nil && err == nil {
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, v); err != nil {
			fmt.Fprintf(w, "<p>render: %s</p>", template.HTMLEscapeString(err.Error()))
		}
	})
	mux.HandleFunc("GET /api/discussions", s.route(func(e *state.Engine, r *http.Request) (int, any, error) {
		t, err := s.threads(e)
		return http.StatusOK, t, err
	}))
	s.steer(mux)
	return s.guard(mux)
}

// viewFor is the view for a GET: its ?since= checked first (D-171), a bad
// one answered 400 here, with a nil view and no error.
func (s *Server) viewFor(w http.ResponseWriter, r *http.Request) (*View, error) {
	since := r.URL.Query().Get("since")
	if since != "" && state.ParseSince(since) != nil {
		http.Error(w, "since takes a date YYYY-MM-DD", http.StatusBadRequest)
		return nil, nil
	}
	return s.view(r.Context(), since)
}

// Serve listens on 127.0.0.1:port (0 picks a free port), prints the URL
// to out and serves until ctx ends, then waits for the sessions it started
// with no request waiting on them.
func (s *Server) Serve(ctx context.Context, port int, out io.Writer) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	s.Addr, s.out = ln.Addr().String(), out
	fmt.Fprintf(out, "factory: dashboard on http://%s\n", s.Addr)
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.jobs.stop()
	return nil
}

func paused(e *state.Engine) *Paused {
	b, ok := e.Show(e.Adapter.Base, runner.PausedPath)
	if !ok {
		return nil
	}
	return &Paused{Since: strings.TrimSpace(string(b))}
}

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Funcs(template.FuncMap{
	"usd": func(f float64) string { return fmt.Sprintf("$%.2f", f) },
	"when": func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return t.Local().Format("2006-01-02 15:04")
	},
	"join":       strings.Join,
	"isDecision": func(id string) bool { return strings.HasPrefix(id, "D-") },
	"priorities": func() []string { return items.Priorities },
}).Parse(pageHTML))
