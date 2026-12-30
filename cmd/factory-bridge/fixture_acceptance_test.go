package main_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	gitfixture.Cleanup()
	testbin.Cleanup()
	if bridgeDir != "" {
		os.RemoveAll(bridgeDir)
	}
	os.Exit(code)
}

var (
	bridgeOnce sync.Once
	bridgeDir  string
	bridgeErr  error
)

// bridgeBin is the bridge's own binary, built once per process.
func bridgeBin(t *testing.T) string {
	t.Helper()
	bridgeOnce.Do(func() {
		if bridgeDir, bridgeErr = os.MkdirTemp("", "factory-bridge"); bridgeErr != nil {
			return
		}
		out, err := exec.Command("go", "build", "-o", filepath.Join(bridgeDir, "factory-bridge"), "github.com/GermanDZ/software-factory/cmd/factory-bridge").CombinedOutput()
		if err != nil {
			bridgeErr = fmt.Errorf("%w: %s", err, out)
		}
	})
	if bridgeErr != nil {
		t.Fatalf("there is no bridge to run: go build ./cmd/factory-bridge: %v", bridgeErr)
	}
	return filepath.Join(bridgeDir, "factory-bridge")
}

// syncBuf is a process's stderr, read while it runs.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// source is one repository of the bridge's configuration.
type source struct{ name, key, dashboard string }

// config writes a configuration of its own, with the key in a file beside it.
func config(t *testing.T, kaneo, extra string, repos ...source) string {
	t.Helper()
	dir := t.TempDir()
	var b strings.Builder
	fmt.Fprintf(&b, "kaneo:\n  url: %s\n  workspace: %s\n  key_file: %s\n  requests_per_minute: 60000\n%srepositories:\n", kaneo, fkWorkspace, filepath.Join(dir, "kaneo.key"), extra)
	for _, r := range repos {
		fmt.Fprintf(&b, "  - {name: %s, key: %s, dashboard: %q}\n", r.name, r.key, r.dashboard)
	}
	put(t, dir, "kaneo.key", fkKey+"\n")
	put(t, dir, "bridge.yml", b.String())
	return filepath.Join(dir, "bridge.yml")
}

// bridge is the command, its stderr kept and checked for the key at the end.
func bridge(t *testing.T, cfg string, args ...string) (*exec.Cmd, *syncBuf) {
	t.Helper()
	cmd := exec.Command(bridgeBin(t), append([]string{"--config", cfg}, args...)...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "FACTORY_BRIDGE_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	errs := &syncBuf{}
	cmd.Stdout, cmd.Stderr = errs, errs
	t.Cleanup(func() {
		if strings.Contains(errs.String(), fkKey) {
			t.Errorf("the bridge printed Kaneo's key:\n%s", errs)
		}
	})
	return cmd, errs
}

// once runs one pass and returns its exit status and what it printed; the
// started process is handed to with, when given.
func once(t *testing.T, cfg string, with ...func(*os.Process)) (int, string) {
	t.Helper()
	cmd, errs := bridge(t, cfg, "--once")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for _, fn := range with {
		fn(cmd.Process)
	}
	stop := time.AfterFunc(2*time.Minute, func() { cmd.Process.Kill() })
	err := cmd.Wait()
	if !stop.Stop() {
		t.Fatalf("one pass had not ended after two minutes:\n%s", errs)
	}
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), errs.String()
}

// pass runs one pass that must bring every repository up to date.
func pass(t *testing.T, cfg string) {
	t.Helper()
	if code, out := once(t, cfg); code != 0 {
		t.Fatalf("factory-bridge --once exited %d, want 0:\n%s", code, out)
	}
}

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return shAt(t, dir, "", args...)
}

// shAt is sh with git's dates at when, an RFC 3339 time.
func shAt(t *testing.T, dir, when string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if when != "" {
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+when, "GIT_COMMITTER_DATE="+when)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo is a repository on the factory: its bare origin, the clone beside
// the bridge, a second clone where the factory's work is done and pushed
// from, and the fake gh its dashboard asks.
type repo struct {
	t                      *testing.T
	origin, dir, work, bin string
	ghLog                  string
	prs                    []map[string]any
}

// fakeGH answers what a dashboard asks and logs every call; a call that
// could write is logged as a WRITE.
const fakeGH = `#!/bin/sh
kind=read
case "$1 $2" in "pr list"|"api graphql") ;; *) kind=WRITE ;; esac
case "$*" in *mutation*|*POST*|*PUT*|*PATCH*|*DELETE*) kind=WRITE ;; esac
echo "$kind $1 $2" >> "%[1]s/gh.log"
case "$1 $2" in
"pr list") cat "%[1]s/prs.json" ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[],"pageInfo":{"hasNextPage":false}}}}}}' ;;
esac
`

// newRepo is a repository whose adapter says who merges, with files on its
// base, committed at when.
func newRepo(t *testing.T, merge, when string, files map[string]string) *repo {
	t.Helper()
	root := t.TempDir()
	r := &repo{t: t, bin: filepath.Join(root, "bin"), work: filepath.Join(root, "work"), ghLog: filepath.Join(root, "bin", "gh.log")}
	r.origin, r.dir = gitfixture.Copy(t, root, "main", "origin.git", "repo")
	gitfixture.Clone(t, r.origin, r.work)
	put(t, r.bin, "prs.json", "[]")
	put(t, r.bin, "gh.log", "")
	if err := testbin.WriteFile(filepath.Join(r.bin, "gh"), []byte(fmt.Sprintf(fakeGH, r.bin)), 0o755); err != nil {
		t.Fatal(err)
	}
	all := map[string]string{".claude/factory.yml": "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [milestone, priority, id]\ndecisions: docs/decisions\njudges: [owner]\nskip_plan_kinds: [chore]\nforge: github\nmerge: " + merge + "\n"}
	for p, text := range files {
		all[p] = text
	}
	r.push("main", when, "the base", all)
	sh(t, r.dir, "git", "fetch", "-q", "origin") // the dashboard reads the adapter before its first fetch
	return r
}

// push commits files on branch, from main when it is new, and pushes it.
func (r *repo) push(branch, when, msg string, files map[string]string) {
	r.t.Helper()
	sh(r.t, r.work, "git", "fetch", "-q", "origin")
	from := "origin/" + branch
	if exec.Command("git", "-C", r.work, "rev-parse", "-q", "--verify", from).Run() != nil {
		from = "origin/main"
	}
	sh(r.t, r.work, "git", "switch", "-q", "--no-track", "-C", branch, from)
	for p, text := range files {
		put(r.t, r.work, p, text)
	}
	sh(r.t, r.work, "git", "add", "-A")
	shAt(r.t, r.work, when, "git", "commit", "-qm", msg)
	sh(r.t, r.work, "git", "push", "-q", "origin", branch)
}

// open gives a pushed branch an open pull request.
func (r *repo) open(n int, branch string) {
	r.t.Helper()
	r.prs = append(r.prs, map[string]any{"number": n, "state": "OPEN", "url": fmt.Sprintf("https://github.com/o/r/pull/%d", n), "body": "",
		"headRefName": branch, "headRefOid": sh(r.t, r.work, "git", "rev-parse", branch)})
	b, err := json.Marshal(r.prs)
	if err != nil {
		r.t.Fatal(err)
	}
	put(r.t, r.bin, "prs.json", string(b))
}

// runLog writes the clone's run log, a session line per id and cost.
func (r *repo) runLog(lines ...any) {
	r.t.Helper()
	var b strings.Builder
	for i := 0; i < len(lines); i += 2 {
		fmt.Fprintf(&b, `{"time":"2026-11-2%dT10:00:00Z","item":%q,"step":"build","attempt":1,"model":"opus","turns":3,"cost_usd":%v,"seconds":60,"from":"ready","reached":"built","outcome":"advanced"}`+"\n", i/2, lines[i], lines[i+1])
	}
	put(r.t, r.dir, ".git/factory/runs.jsonl", b.String())
}

// holds is everything a write to the repository would change: the origin's
// refs and commits, the clone's own branches and commit, its working tree,
// and what gh was asked to write.
func (r *repo) holds() string {
	r.t.Helper()
	gh, err := os.ReadFile(r.ghLog)
	if err != nil {
		r.t.Fatal(err)
	}
	var writes []string
	for _, l := range strings.Split(string(gh), "\n") {
		if strings.HasPrefix(l, "WRITE") {
			writes = append(writes, l)
		}
	}
	return strings.Join([]string{
		sh(r.t, r.origin, "git", "for-each-ref"), sh(r.t, r.origin, "git", "rev-list", "--all", "--count"),
		sh(r.t, r.dir, "git", "for-each-ref", "refs/heads", "refs/tags"), sh(r.t, r.dir, "git", "status", "--porcelain"),
		"gh writes: " + strings.Join(writes, "; ")}, "\n")
}

// serve starts factory dashboard on the clone and returns its address.
func (r *repo) serve() string {
	r.t.Helper()
	cmd := exec.Command(testbin.Factory(r.t), "--repo", r.dir, "dashboard", "--port", "0")
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "PATH", "FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD", "FACTORY_USAGE_COMMAND":
		default:
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PATH="+r.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	pr, pw, err := os.Pipe()
	if err != nil {
		r.t.Fatal(err)
	}
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		r.t.Fatal(err)
	}
	pw.Close()
	r.t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGTERM)
		kill := time.AfterFunc(10*time.Second, func() { cmd.Process.Kill() })
		cmd.Wait()
		kill.Stop()
		pr.Close()
	})
	sc, said := bufio.NewScanner(pr), ""
	for sc.Scan() {
		if m := dashURL.FindString(sc.Text()); m != "" {
			go io.Copy(io.Discard, pr)
			return m
		}
		said += sc.Text() + "\n"
	}
	r.t.Fatalf("factory dashboard printed no address:\n%s", said)
	return ""
}

var dashURL = regexp.MustCompile(`http://127\.0\.0\.1:\d+`)

// door stands before a dashboard: it passes requests on, notes any that is
// not GET /api/state, and can stop answering. As the dashboard does, it
// refuses a Host that is not its own address.
type door struct {
	srv *httptest.Server
	mu  sync.Mutex
	no  http.HandlerFunc
	odd []string
}

func newDoor(t *testing.T, dashboard string) *door {
	t.Helper()
	u, err := url.Parse(dashboard)
	if err != nil {
		t.Fatal(err)
	}
	proxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) { p.SetURL(u) }}
	return newAnswer(t, proxy)
}

// newAnswer is a door before any handler.
func newAnswer(t *testing.T, h http.Handler) *door {
	t.Helper()
	d := &door{}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		no := d.no
		if r.Method != http.MethodGet || r.URL.Path != "/api/state" {
			d.odd = append(d.odd, r.Method+" "+r.URL.String())
		}
		d.mu.Unlock()
		switch {
		case r.Host != strings.TrimPrefix(d.srv.URL, "http://"):
			http.Error(w, "refused: Host is not the dashboard's", http.StatusForbidden)
		case no != nil:
			no(w, r)
		default:
			h.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(func() {
		d.srv.CloseClientConnections()
		d.srv.Close()
		d.mu.Lock()
		defer d.mu.Unlock()
		for _, o := range d.odd {
			t.Errorf("the bridge asked a dashboard for %s; it reads GET /api/state and nothing else", o)
		}
	})
	return d
}

func (d *door) shut(no http.HandlerFunc) { d.mu.Lock(); d.no = no; d.mu.Unlock() }

// hangUp drops the connection with no answer.
func hangUp(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

// canned answers GET /api/state with one real answer, until it is changed.
type canned struct {
	mu   sync.Mutex
	body []byte
}

func (c *canned) set(b []byte) { c.mu.Lock(); c.body = b; c.mu.Unlock() }

func (c *canned) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Write(c.body)
}

// apiRow is a row of /api/state, as the test reads it.
type apiRow struct {
	ID    string   `json:"id"`
	State string   `json:"state"`
	Next  string   `json:"next"`
	Cost  *float64 `json:"cost_usd"`
}

// apiState is a dashboard's answer, and its rows by id.
func apiState(t *testing.T, dashboard string) ([]byte, map[string]apiRow) {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	req, _ := http.NewRequestWithContext(ctx, "GET", dashboard+"/api/state", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("/api/state: %d %v %s", res.StatusCode, err, b)
	}
	var v struct {
		Items []apiRow `json:"items"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	rows := map[string]apiRow{}
	for _, r := range v.Items {
		rows[r.ID] = r
	}
	return b, rows
}

// inStates holds the fixture itself: its rows must read these states today,
// or the test would judge the bridge on another case than the one it names.
func inStates(t *testing.T, rows map[string]apiRow, want map[string]string) {
	t.Helper()
	for id, s := range want {
		if rows[id].State != s {
			t.Fatalf("the fixture's %s reads %q, want %q: %+v", id, rows[id].State, s, rows)
		}
	}
	if len(rows) != len(want) {
		t.Fatalf("the fixture has %d rows, want %d: %+v", len(rows), len(want), rows)
	}
}

// item is a work item's file; more adds frontmatter lines.
func item(id, title, status, priority string, more ...string) string {
	acs := "acceptance: [\"AC-1 works\"]\n"
	for _, m := range more {
		if strings.HasPrefix(m, "acceptance:") {
			acs = ""
		}
	}
	return "---\nid: " + id + "\ntitle: " + title + "\nstatus: " + status + "\nkind: chore\npriority: " + priority + "\nmilestone: M1\n" + acs + strings.Join(more, "") + "---\n\n# " + id + "\n"
}

func decision(id, title, status string) string {
	return "# " + id + " — " + title + "\n\n**Date**: 2026-11-14\n\n**status**: " + status + "\n\n**Accepted by**: nobody yet.\n\n**Context**: x\n\n**Decision**: y\n\n**Supersedes**: nothing.\n"
}

// ownerVerdict is the owner judge's verdict on a decision's text.
func ownerVerdict(t *testing.T, verdict, text, reason string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader(text)
	sha, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return "---\njudge: owner\nverdict: " + verdict + "\nsha: " + strings.TrimSpace(string(sha)) + "\n---\n\n## Reasons\n\n- " + reason + "\n\n## Read\n\n- docs/vision.md\n"
}
