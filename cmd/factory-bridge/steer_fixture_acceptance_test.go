package main_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// What T-152's acceptance tests stand on, beside T-151's fixture: a forge
// that keeps issues, comments and pull requests; a claude that answers a
// discussion or files an item; a Kaneo with comments, events and accounts;
// and a door before a dashboard that can lose its answer to a write.

// The fake gh and claude are this test binary, started by a script that
// names their directory in one of these. Under -race the script also takes
// away the second the race detector sleeps at each exit.
const (
	ghVar     = "T152_FAKE_GH"
	claudeVar = "T152_FAKE_CLAUDE"
)

func init() {
	if dir := os.Getenv(ghVar); dir != "" {
		os.Exit((&forge{dir: dir}).gh(os.Args[1:]))
	}
	if dir := os.Getenv(claudeVar); dir != "" {
		os.Exit(fakeSession(dir))
	}
}

// --- the forge ---

const forgeURL = "https://github.com/o/r"

type fgComment struct {
	ID          int64
	Assoc, Body string
	At          time.Time
}

type fgIssue struct {
	Number                    int
	Title, Body, Assoc, State string // State is OPEN or CLOSED
	Labels                    []string
	Updated                   time.Time
	Comments                  []fgComment
}

func (i *fgIssue) url() string { return fmt.Sprintf("%s/issues/%d", forgeURL, i.Number) }

type fgPR struct {
	Number                                  int
	Head, Base, Title, Body, State, HeadOid string
	Draft                                   bool
}

func (p *fgPR) url() string { return fmt.Sprintf("%s/pull/%d", forgeURL, p.Number) }

type fgData struct {
	Number int   // the last issue's or pull request's
	Seq    int64 // the last comment's
	Issues []*fgIssue
	PRs    []*fgPR
	Writes []string // each call that changed something
	Odd    []string // calls this gh does not know
	// Cut: the write of this number, from 1, is stored and gh then fails.
	Cut int
}

func (d *fgData) issue(n int) *fgIssue {
	for _, i := range d.Issues {
		if i.Number == n {
			return i
		}
	}
	return nil
}

// forge is GitHub in a file, shared by the tests and every gh they cause.
type forge struct {
	dir string
	t   *testing.T // nil in the fake gh itself
}

func (f *forge) must(err error) {
	if err == nil {
		return
	}
	if f.t != nil {
		f.t.Fatal(err)
	}
	fmt.Fprintln(os.Stderr, "fake forge:", err)
	os.Exit(70)
}

// with runs fn on the forge's data under its lock, and keeps the changes.
func (f *forge) with(fn func(*fgData)) {
	l, err := os.OpenFile(filepath.Join(f.dir, "forge.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	f.must(err)
	defer l.Close()
	f.must(syscall.Flock(int(l.Fd()), syscall.LOCK_EX))
	d, file := &fgData{Number: 100, Seq: 1000}, filepath.Join(f.dir, "forge.json")
	if b, err := os.ReadFile(file); err == nil {
		f.must(json.Unmarshal(b, d))
	}
	fn(d)
	b, err := json.Marshal(d)
	f.must(err)
	f.must(os.WriteFile(file, b, 0o644))
}

// look is a copy of the forge's data.
func (f *forge) look() (out fgData) { f.with(func(d *fgData) { out = *d }); return out }

// raise makes issue n as the owner wrote it, open or not.
func (f *forge) raise(n int, title, state string) {
	f.with(func(d *fgData) {
		d.Issues = append(d.Issues, &fgIssue{Number: n, Title: title, Body: "what issue " + strconv.Itoa(n) + " asks", Assoc: "OWNER", State: state, Updated: time.Now()})
	})
}

// say comments on issue n, on GitHub itself.
func (f *forge) say(n int, assoc, body string, at time.Time) (link string) {
	f.with(func(d *fgData) {
		d.Seq++
		i := d.issue(n)
		i.Comments, i.Updated = append(i.Comments, fgComment{d.Seq, assoc, body, at}), time.Now()
		link = fmt.Sprintf("%s#issuecomment-%d", i.url(), d.Seq)
	})
	return link
}

func (f *forge) close(n int) {
	f.with(func(d *fgData) { i := d.issue(n); i.State, i.Updated = "CLOSED", time.Now() })
}

// opened are the issues gh opened with id's covered marker in their body.
func (f *forge) opened(id string) (out []*fgIssue) {
	d := f.look()
	for _, i := range d.Issues {
		if i.Number > 100 && strings.Contains(i.Body, "<!-- factory:covered "+id+" -->") {
			out = append(out, i)
		}
	}
	return out
}

var fgSince = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T[0-9:.]+(?:Z|[+-]\d{2}:\d{2})`)

// gh is one run of the fake gh: its exit status.
func (f *forge) gh(args []string) (code int) {
	val := func(names ...string) (v string, ok bool) {
		for i := 0; i+1 < len(args); i++ {
			if slices.Contains(names, args[i]) {
				return args[i+1], true
			}
		}
		return "", false
	}
	field := func(name string) (string, bool) {
		for i := 0; i+1 < len(args); i++ {
			if v, ok := strings.CutPrefix(args[i+1], name+"="); ok && slices.Contains([]string{"-f", "-F", "--field", "--raw-field"}, args[i]) {
				return v, true
			}
		}
		return "", false
	}
	text := func() string {
		if v, ok := val("--body", "-b"); ok {
			return v
		}
		if p, ok := val("--body-file", "-F"); ok {
			b, err := os.ReadFile(p)
			f.must(err)
			return string(b)
		}
		return ""
	}
	path := ""
	for i, a := range args {
		if i > 0 && strings.HasPrefix(a, "repos/{owner}/{repo}/") {
			path = strings.TrimPrefix(a, "repos/{owner}/{repo}/")
		}
	}
	line := strings.Join(args, " ")
	js := func(v any) { b, _ := json.Marshal(v); fmt.Println(string(b)) }
	what := strings.Join(args[:min(2, len(args))], " ")
	headOid := func(branch string) string {
		out, _ := exec.Command("git", "rev-parse", "-q", "--verify", "refs/remotes/origin/"+branch).Output()
		return strings.TrimSpace(string(out))
	}
	f.with(func(d *fgData) {
		wrote := func(w string) {
			d.Writes = append(d.Writes, w)
			if d.Cut > 0 {
				if d.Cut--; d.Cut == 0 {
					fmt.Fprintln(os.Stderr, "HTTP 502: Bad Gateway")
					code = 1
				}
			}
		}
		say := func(n int, body string) {
			i := d.issue(n)
			if i == nil {
				fmt.Fprintln(os.Stderr, "HTTP 404: Not Found")
				code = 1
				return
			}
			d.Seq++
			i.Comments, i.Updated = append(i.Comments, fgComment{d.Seq, "OWNER", body, time.Now()}), time.Now()
			if wrote(fmt.Sprintf("comment #%d", n)); code == 0 {
				js(map[string]any{"id": d.Seq, "html_url": fmt.Sprintf("%s#issuecomment-%d", i.url(), d.Seq)})
			}
		}
		switch {
		case what == "pr list":
			out := []any{}
			head, one := val("--head")
			state, _ := val("--state")
			for _, p := range slices.Backward(d.PRs) {
				if one && p.Head != head || state != "all" && !strings.EqualFold(p.State, "open") {
					continue
				}
				oid := p.HeadOid
				if now := headOid(p.Head); now != "" && p.State == "OPEN" {
					oid = now
				}
				out = append(out, map[string]any{"number": p.Number, "state": p.State, "url": p.url(), "title": p.Title, "body": p.Body, "isDraft": p.Draft, "headRefName": p.Head, "baseRefName": p.Base, "headRefOid": oid})
			}
			js(out)
		case what == "pr create":
			head, _ := val("--head")
			for _, p := range d.PRs {
				if p.Head == head && p.State == "OPEN" {
					fmt.Fprintf(os.Stderr, "a pull request for branch %q already exists:\n%s\n", head, p.url())
					code = 1
					return
				}
			}
			d.Number++
			p := &fgPR{Number: d.Number, Head: head, Body: text(), State: "OPEN", HeadOid: headOid(head), Draft: slices.Contains(args, "--draft")}
			p.Base, _ = val("--base")
			p.Title, _ = val("--title")
			d.PRs = append(d.PRs, p)
			if wrote("pr create " + head); code == 0 {
				fmt.Println(p.url())
			}
		case what == "pr edit":
			for _, p := range d.PRs {
				if strconv.Itoa(p.Number) == args[2] {
					p.Body = text()
				}
			}
			wrote(line)
		case what == "issue create":
			d.Number++
			i := &fgIssue{Number: d.Number, Body: text(), Assoc: "OWNER", State: "OPEN", Updated: time.Now()}
			i.Title, _ = val("--title", "-t")
			if l, ok := val("--label", "-l"); ok {
				i.Labels = strings.Split(l, ",")
			}
			d.Issues = append(d.Issues, i)
			if wrote("issue create " + i.Title); code == 0 {
				fmt.Println(i.url())
			}
		case what == "api graphql" && strings.Contains(line, "reviewThreads"):
			fmt.Println(`{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[],"pageInfo":{"hasNextPage":false,"endCursor":null}}}}}}`)
		case what == "api graphql" && strings.Contains(line, "issues("):
			var since time.Time
			if m := fgSince.FindString(line); m != "" {
				since, _ = time.Parse(time.RFC3339Nano, m)
			}
			all := !strings.Contains(line, "OPEN") && !strings.Contains(line, "CLOSED")
			nodes := []any{}
			for _, i := range d.Issues {
				if !all && !strings.Contains(line, i.State) || i.Updated.Before(since) {
					continue
				}
				cs := []any{}
				for _, c := range i.Comments[max(0, len(i.Comments)-100):] {
					cs = append(cs, map[string]any{"databaseId": c.ID, "author": map[string]string{"login": "someone"}, "authorAssociation": c.Assoc, "body": c.Body,
						"createdAt": c.At.UTC().Format(time.RFC3339), "url": fmt.Sprintf("%s#issuecomment-%d", i.url(), c.ID)})
				}
				n := map[string]any{"number": i.Number, "title": i.Title, "body": i.Body, "url": i.url(), "state": i.State, "updatedAt": i.Updated.UTC().Format(time.RFC3339),
					"author": map[string]string{"login": "someone"}, "authorAssociation": i.Assoc, "comments": map[string]any{"totalCount": len(i.Comments), "nodes": cs}}
				if i.State == "CLOSED" {
					n["closedAt"] = n["updatedAt"]
				}
				nodes = append(nodes, n)
			}
			js(map[string]any{"data": map[string]any{"repository": map[string]any{"issues": map[string]any{"pageInfo": map[string]any{"hasNextPage": false, "endCursor": nil}, "nodes": nodes}}}})
		case what[:min(3, len(what))] == "api" && strings.HasPrefix(path, "issues/"):
			num, rest, _ := strings.Cut(strings.TrimPrefix(path, "issues/"), "/")
			n, _ := strconv.Atoi(num)
			body, posting := field("body")
			switch {
			case strings.HasPrefix(rest, "comments") && posting:
				say(n, body)
			case strings.HasPrefix(rest, "comments") && d.issue(n) != nil:
				cs := []any{}
				for _, c := range d.issue(n).Comments {
					cs = append(cs, map[string]any{"id": c.ID, "user": map[string]string{"login": "someone"}, "author_association": c.Assoc, "body": c.Body,
						"created_at": c.At.UTC().Format(time.RFC3339), "html_url": fmt.Sprintf("%s/issues/%d#issuecomment-%d", forgeURL, n, c.ID)})
				}
				js(cs)
			default:
				d.Odd, code = append(d.Odd, line), 1
			}
		case what[:min(3, len(what))] == "api" && strings.HasPrefix(path, "issues?"):
			out := []any{}
			for _, i := range d.Issues {
				if i.State == "OPEN" || !strings.Contains(path, "state=open") {
					ls := []any{}
					for _, l := range i.Labels {
						ls = append(ls, map[string]string{"name": l})
					}
					out = append(out, map[string]any{"number": i.Number, "title": i.Title, "body": i.Body, "user": map[string]string{"login": "someone"}, "author_association": i.Assoc,
						"labels": ls, "state": strings.ToLower(i.State), "html_url": i.url(), "updated_at": i.Updated.UTC().Format(time.RFC3339)})
				}
			}
			js(out)
		default:
			d.Odd, code = append(d.Odd, line), 1
			fmt.Fprintln(os.Stderr, "fake gh: unexpected", line)
		}
	})
	return code
}

// --- the session ---

var (
	seTitle = regexp.MustCompile(`(?m)\A# (sf-[a-z-]+)(?: ([A-Z]+-\d+))?`)
	seIssue = regexp.MustCompile(`The discussion on issue #(\d+)`)
	seFiles = regexp.MustCompile(`GitHub issue #(\d+)\.`)
)

// fakeSession is one run of the fake claude. It keeps its prompt and logs
// "<skill> <ID>". A discussion's reply says which session wrote it, and an
// sf-item session files T-<900+n> on its branch. While the file hold is
// there it does not end; with the file mute it writes nothing.
func fakeSession(dir string) int {
	prompt, _ := io.ReadAll(os.Stdin)
	m := seTitle.FindStringSubmatch(string(prompt))
	if m == nil {
		m = []string{"", "?", ""}
	}
	who := strings.TrimSpace(m[1] + " " + m[2])
	check := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, "fake claude:", err)
			os.Exit(1)
		}
	}
	l, err := os.OpenFile(filepath.Join(dir, "claude.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	check(err)
	check(syscall.Flock(int(l.Fd()), syscall.LOCK_EX))
	kept := filepath.Join(dir, "sessions")
	was, _ := os.ReadFile(kept)
	n := strings.Count(string(was), "\n") + 1
	check(os.WriteFile(filepath.Join(dir, fmt.Sprintf("prompt-%d.md", n)), prompt, 0o644))
	check(os.WriteFile(kept, append(was, who+"\n"...), 0o644))
	l.Close()
	there := func(name string) bool { _, err := os.Stat(filepath.Join(dir, name)); return err == nil }
	for end := time.Now().Add(2 * time.Minute); there("hold") && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
	id, session := m[2], ""
	switch {
	case there("mute"):
		// The runner calls a reply stuck only after a session it could name.
		session = fmt.Sprintf("s%d", n)
	case m[1] == "sf-discuss":
		im := seIssue.FindSubmatch(prompt)
		if im == nil {
			break
		}
		num, _ := strconv.Atoi(string(im[1]))
		d, read := (&forge{dir: dir}).look(), int64(0)
		for _, c := range d.issue(num).Comments {
			if c.Assoc == "OWNER" && !strings.HasPrefix(c.Body, "factory: ") && !strings.HasPrefix(c.Body, "<!-- factory:") {
				read = c.ID
			}
		}
		b, _ := json.Marshal(map[string]any{"issue": num, "read": read, "body": fmt.Sprintf("factory: answer\n\n%s, says session %d.", id, n)})
		check(os.MkdirAll(filepath.Join("docs/work-items", id), 0o755))
		check(os.WriteFile(filepath.Join("docs/work-items", id, "discuss.json"), b, 0o644))
	case m[1] == "sf-item":
		id, issue := fmt.Sprintf("T-%d", 900+n), ""
		if im := seFiles.FindSubmatch(prompt); im != nil {
			issue = "issue: " + string(im[1]) + "\n"
		}
		wt := filepath.Join(dir, "wt-"+id)
		sh := exec.Command("sh", "-ec", `git worktree add -q --no-track -b "docs/$1-file" "$2" origin/main
printf '%s' "$3" > "$2/docs/work-items/$1.md"
git -C "$2" add -A
git -C "$2" commit -qm "docs($1): file work item"
git worktree remove "$2"`, "sh", id, wt, item(id, "filed by session "+strconv.Itoa(n), "pending", "low", issue))
		sh.Stderr = os.Stderr
		check(sh.Run())
	}
	fmt.Printf(`{"session_id":%q,"total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}`+"\n", session)
	return 0
}

// --- the repository ---

// steered is a repository whose gh and claude are the two above.
type steered struct {
	*repo
	*forge
	t   *testing.T
	env []string
}

const steerAdapter = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [milestone, priority, id]\ndecisions: docs/decisions\njudges: [owner]\nskip_plan_kinds: [chore]\nforge: github\nmerge: owner\nsession: {retries: 1}\n"

// newSteered is a repository with adapter's lines added to steerAdapter.
func newSteered(t *testing.T, adapter string, files map[string]string) *steered {
	t.Helper()
	all := map[string]string{".claude/factory.yml": steerAdapter + adapter}
	for p, b := range files {
		all[p] = b
	}
	r := newRepo(t, "owner", "2026-11-01T10:00:00Z", all)
	s := &steered{repo: r, forge: &forge{dir: r.bin, t: t}, t: t}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{"gh": ghVar, "claude": claudeVar} {
		if err := os.Remove(filepath.Join(r.bin, name)); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := testbin.WriteFile(filepath.Join(r.bin, name), []byte(fmt.Sprintf("#!/bin/sh\nGORACE=atexit_sleep_ms=0 %s='%s' exec '%s' \"$@\"\n", v, r.bin, self)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	plugin, home := t.TempDir(), t.TempDir()
	put(t, plugin, ".claude-plugin/plugin.json", `{"name": "software-factory", "version": "0.1.0"}`)
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "PATH", "HOME", "FACTORY_PLUGIN_DIR", "FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD", "FACTORY_USAGE_COMMAND", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_DIRS":
		default:
			s.env = append(s.env, kv)
		}
	}
	s.env = append(s.env, "HOME="+home, "FACTORY_PLUGIN_DIR="+plugin, "PATH="+r.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() {
		for _, o := range s.look().Odd {
			t.Errorf("gh was asked what the plan's contract does not list: gh %s", o)
		}
	})
	return s
}

// factory runs one command on a clone and returns what it printed.
func (s *steered) factory(dir string, args ...string) (string, error) {
	cmd := exec.Command(testbin.Factory(s.t), append([]string{"--repo", dir}, args...)...)
	cmd.Env = s.env
	stop := time.AfterFunc(2*time.Minute, func() { cmd.Process.Kill() })
	defer stop.Stop()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// dashboard starts factory dashboard on the clone beside the bridge; stop
// ends it, a session it started included.
func (s *steered) dashboard() (address string, stop func()) {
	s.t.Helper()
	cmd := exec.Command(testbin.Factory(s.t), "--repo", s.repo.dir, "dashboard", "--port", "0")
	cmd.Env = s.env
	pr, pw, err := os.Pipe()
	if err != nil {
		s.t.Fatal(err)
	}
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		s.t.Fatal(err)
	}
	pw.Close()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			os.Remove(filepath.Join(s.bin, "hold"))
			cmd.Process.Signal(syscall.SIGTERM)
			kill := time.AfterFunc(30*time.Second, func() { cmd.Process.Kill() })
			cmd.Wait()
			kill.Stop()
			pr.Close()
		})
	}
	s.t.Cleanup(stop)
	sc, said := bufio.NewScanner(pr), ""
	for sc.Scan() {
		if m := dashURL.FindString(sc.Text()); m != "" {
			go io.Copy(io.Discard, pr)
			return m, stop
		}
		said += sc.Text() + "\n"
	}
	s.t.Fatalf("factory dashboard printed no address:\n%s", said)
	return "", nil
}

// flag puts or takes one of the fake session's files.
func (s *steered) flag(name string, on bool) {
	s.t.Helper()
	if on {
		put(s.t, s.bin, name, "")
	} else if err := os.Remove(filepath.Join(s.bin, name)); err != nil {
		s.t.Fatal(err)
	}
}

// sessions are those started so far, "<skill> <ID>" in order.
func (s *steered) sessions() []string {
	b, _ := os.ReadFile(filepath.Join(s.bin, "sessions"))
	return strings.FieldsFunc(string(b), func(r rune) bool { return r == '\n' })
}

func (s *steered) prompt(n int) string {
	s.t.Helper()
	b, err := os.ReadFile(filepath.Join(s.bin, fmt.Sprintf("prompt-%d.md", n)))
	if err != nil {
		s.t.Fatal(err)
	}
	return string(b)
}

const runLogPath = ".git/factory/runs.jsonl"

// logLine appends a line to the run log of the clone beside the bridge.
func (s *steered) logLine(item, outcome string, at time.Time, pid int, cost float64) {
	s.t.Helper()
	old, _ := os.ReadFile(filepath.Join(s.repo.dir, runLogPath))
	put(s.t, s.repo.dir, runLogPath, string(old)+fmt.Sprintf(`{"time":%q,"item":%q,"step":"build","attempt":1,"model":"opus","pid":%d,"cost_usd":%v,"outcome":%q}`+"\n", at.UTC().Format(time.RFC3339Nano), item, pid, cost, outcome))
}

// ended counts the run log's discussion lines with the outcome.
func (s *steered) ended(outcome string) int {
	b, _ := os.ReadFile(filepath.Join(s.repo.dir, runLogPath))
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, `"step":"discuss"`) && strings.Contains(l, `"outcome":"`+outcome+`"`) {
			n++
		}
	}
	return n
}

// branches are the origin's branches with the prefix.
func (s *steered) branches(prefix string) []string {
	s.t.Helper()
	return strings.Fields(sh(s.t, s.origin, "git", "for-each-ref", "--format=%(refname:short)", "refs/heads/"+prefix+"*"))
}

// merge puts a pull request's branch on the base, as its owner would.
func (s *steered) merge(p *fgPR) {
	s.t.Helper()
	sh(s.t, s.work, "git", "fetch", "-q", "origin")
	sh(s.t, s.work, "git", "switch", "-q", "--no-track", "-C", "main", "origin/main")
	sh(s.t, s.work, "git", "merge", "-q", "--no-ff", "-m", fmt.Sprintf("Merge pull request #%d from o/%s", p.Number, p.Head), "origin/"+p.Head)
	sh(s.t, s.work, "git", "push", "-q", "origin", "main")
	s.with(func(d *fgData) {
		for _, q := range d.PRs {
			if q.Number == p.Number {
				q.State = "MERGED"
			}
		}
	})
}

// --- the door ---

// gate stands before a dashboard and passes everything on. It notes each
// write asked for, and can lose the dashboard's answer to one.
type gate struct {
	srv    *httptest.Server
	mu     sync.Mutex
	to     *url.URL
	writes []string // "<path> <body>"
	cutAt  int
	onCut  func()
}

var gateKnows = regexp.MustCompile(`^(GET /api/(state|discussions)|POST /(discussions/[A-Z]+-\d+/(comments|reply)|items/[A-Z]+-\d+/(park|priority)|request))$`)

func newGate(t *testing.T, dashboard string) *gate {
	t.Helper()
	g := &gate{}
	g.lead(t, dashboard)
	proxy := &httputil.ReverseProxy{ErrorLog: log.New(io.Discard, "", 0), Rewrite: func(p *httputil.ProxyRequest) { g.mu.Lock(); defer g.mu.Unlock(); p.SetURL(g.to) }}
	g.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ask := r.Method + " " + r.URL.Path; !gateKnows.MatchString(ask) {
			t.Errorf("the bridge asked a dashboard for %s, which the plan's contract does not list", ask)
		}
		if r.Host != strings.TrimPrefix(g.srv.URL, "http://") {
			http.Error(w, "refused: Host is not the dashboard's", http.StatusForbidden)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		rec := httptest.NewRecorder()
		proxy.ServeHTTP(rec, r)
		if r.Method != http.MethodGet {
			g.mu.Lock()
			g.writes = append(g.writes, r.URL.Path+" "+string(body))
			cut, on := false, g.onCut
			if g.cutAt > 0 {
				g.cutAt--
				cut = g.cutAt == 0
			}
			g.mu.Unlock()
			if cut {
				if on != nil {
					on()
				}
				panic(http.ErrAbortHandler)
			}
		}
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	}))
	t.Cleanup(func() { g.srv.CloseClientConnections(); g.srv.Close() })
	return g
}

// lead points the door at a dashboard, a restarted one say.
func (g *gate) lead(t *testing.T, dashboard string) {
	t.Helper()
	u, err := url.Parse(dashboard)
	if err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	g.to = u
	g.mu.Unlock()
}

func (g *gate) cut(n int, on func()) { g.mu.Lock(); g.cutAt, g.onCut = n, on; g.mu.Unlock() }

// asked are the writes whose path has the prefix.
func (g *gate) asked(prefix string) (out []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, w := range g.writes {
		if strings.HasPrefix(w, prefix) {
			out = append(out, w)
		}
	}
	return out
}

// --- Kaneo, with its people ---

const (
	owner    = "usr_owner"  // listed in the configurations
	stranger = "usr_other"  // in the workspace, never listed
	robot    = "usr_bridge" // whose key the bridge holds
)

type tkComment struct {
	ID, Task, User, Text string
	At                   time.Time
}

type tkEvent struct {
	ID, Task, Type, User string
	Data                 map[string]string
	At                   time.Time
}

// talk is the fake Kaneo of T-151 behind the routes this item adds, with
// the answers' shapes of Kaneo's source at 100a37d: comments are events of
// the type comment, and a card's changes name who made them. A label leaves
// no line in the history (v2.53.0).
type talk struct {
	*fakeKaneo
	front *httptest.Server

	tk       sync.Mutex
	comments []tkComment
	events   []tkEvent
	created  map[string]time.Time
	stored   int // the bridge's writes
	stopAt   int
	onStop   func()
}

// tkSeq keeps ids apart between the Kaneos of one test.
var tkSeq atomic.Int64

func tkID(kind string) string { return fmt.Sprintf("%s%06d", kind, tkSeq.Add(1)) }

func isoMilli(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func newTalk(t *testing.T) *talk {
	t.Helper()
	k := &talk{fakeKaneo: newKaneo(t), created: map[string]time.Time{}}
	k.front = httptest.NewServer(http.HandlerFunc(k.answer))
	t.Cleanup(func() { k.front.CloseClientConnections(); k.front.Close() })
	return k
}

func (k *talk) cut(n int, on func()) { k.tk.Lock(); k.stopAt, k.onStop = n, on; k.tk.Unlock() }

func (k *talk) count() int { k.tk.Lock(); defer k.tk.Unlock(); return k.stored }

func (k *talk) event(task, kind, user string, at time.Time, data map[string]string) {
	k.events = append(k.events, tkEvent{tkID("evt"), task, kind, user, data, at})
}

// holds is the card's status and priority, false when there is none.
func (k *talk) holds(id string) (status, priority string, ok bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if c := k.task(id); c != nil {
		return c.Status, c.Priority, true
	}
	return "", "", false
}

// assignee is whom the card is assigned to, empty for nobody.
func (k *talk) assignee(id string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	if c := k.task(id); c != nil {
		return c.User
	}
	return ""
}

func (k *talk) answer(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	rec := httptest.NewRecorder()
	if !k.people(rec, r, body) {
		id, isTask := strings.CutPrefix(r.URL.Path, "/api/task/")
		id = id[strings.LastIndex(id, "/")+1:] // after the field's name, in a PUT
		status, priority, had := k.holds(id)
		user := k.assignee(id)
		k.serve(rec, r)
		k.tk.Lock()
		if rec.Code == 200 && isTask {
			now := time.Now()
			switch r.Method {
			case http.MethodPost:
				var made struct{ ID string }
				json.Unmarshal(rec.Body.Bytes(), &made)
				k.created[made.ID] = now
				k.event(made.ID, "created", robot, now, map[string]string{})
			case http.MethodPut:
				if s, p, _ := k.holds(id); had {
					k.changed(id, robot, now, status, s, priority, p)
				}
				if to := k.assignee(id); to != user {
					kind := "assignee_changed"
					if to == "" {
						kind = "unassigned"
					}
					k.event(id, kind, robot, now, map[string]string{})
				}
			case http.MethodGet:
				k.dates(rec)
			}
		}
		k.tk.Unlock()
	}
	if r.Method != http.MethodGet && rec.Code == 200 {
		k.tk.Lock()
		k.stored++
		stop, on := false, k.onStop
		if k.stopAt > 0 {
			k.stopAt--
			stop = k.stopAt == 0
		}
		k.tk.Unlock()
		if stop {
			if on != nil {
				on()
			}
			panic(http.ErrAbortHandler)
		}
	}
	for h, v := range rec.Header() {
		w.Header()[h] = v
	}
	w.WriteHeader(rec.Code)
	w.Write(rec.Body.Bytes())
}

func (k *talk) changed(id, user string, at time.Time, status, newStatus, priority, newPriority string) {
	if status != newStatus {
		k.event(id, "status_changed", user, at, map[string]string{"oldStatus": status, "newStatus": newStatus})
	}
	if priority != newPriority {
		k.event(id, "priority_changed", user, at, map[string]string{"oldPriority": priority, "newPriority": newPriority})
	}
}

// dates gives the listed cards the day they were made.
func (k *talk) dates(rec *httptest.ResponseRecorder) {
	var v any
	if json.Unmarshal(rec.Body.Bytes(), &v) != nil {
		return
	}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, x := range v {
				walk(x)
			}
		case map[string]any:
			if id, _ := v["id"].(string); !k.created[id].IsZero() {
				v["createdAt"] = isoMilli(k.created[id])
			}
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(v)
	b, _ := json.Marshal(v)
	rec.Body = bytes.NewBuffer(b)
}

// people answers the routes T-151's fake does not have.
func (k *talk) people(w http.ResponseWriter, r *http.Request, body []byte) bool {
	s := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
	is := func(method string, n int, first string) bool {
		return r.Method == method && len(s) == n && s[0] == first
	}
	me, feed := is("GET", 2, "user") && s[1] == "me", is("GET", 3, "activity") && s[1] == "workspace"
	events, read, write := is("GET", 2, "activity"), is("GET", 2, "comment"), is("POST", 2, "comment")
	if !me && !feed && !events && !read && !write {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	say := func(code int, v any) { w.WriteHeader(code); json.NewEncoder(w).Encode(v) }
	no := func(code int, msg string) { say(code, map[string]string{"message": msg}) }
	if key := r.Header.Get("x-api-key"); key != fkKey && r.Header.Get("Authorization") != "Bearer "+fkKey {
		no(401, "Unauthorized")
		return true
	}
	if _, _, ok := k.holds(s[1]); !ok && !me && !feed {
		no(404, "Task not found")
		return true
	}
	k.tk.Lock()
	defer k.tk.Unlock()
	// all is every event, the comments among them, newest first.
	all := func(task string, most int) []any {
		es := slices.Clone(k.events)
		for _, c := range k.comments {
			es = append(es, tkEvent{ID: c.ID, Task: c.Task, Type: "comment", User: c.User, At: c.At})
		}
		slices.SortFunc(es, func(a, b tkEvent) int {
			if c := b.At.Compare(a.At); c != 0 {
				return c
			}
			return strings.Compare(b.ID, a.ID)
		})
		out := []any{}
		for _, e := range es {
			if (task == "" || e.Task == task) && len(out) < most {
				var user any
				if e.User != "" {
					user = e.User
				}
				out = append(out, map[string]any{"id": e.ID, "taskId": e.Task, "type": e.Type, "userId": user, "content": nil, "eventData": e.Data,
					"externalUserName": nil, "createdAt": isoMilli(e.At), "updatedAt": isoMilli(e.At)})
			}
		}
		return out
	}
	one := func(c tkComment) map[string]any {
		return map[string]any{"id": c.ID, "taskId": c.Task, "userId": c.User, "content": c.Text, "createdAt": isoMilli(c.At), "updatedAt": isoMilli(c.At)}
	}
	switch {
	case me:
		say(200, map[string]any{"id": robot, "name": "The factory", "email": "factory@example.com", "image": nil})
	case feed:
		say(200, all("", 20))
	case events:
		most, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil || most < 1 || most > 100 {
			no(400, "limit is 1 to 100")
			return true
		}
		say(200, all(s[1], most))
	case read:
		cs := []tkComment{}
		for _, c := range k.comments {
			if c.Task == s[1] {
				cs = append(cs, c)
			}
		}
		slices.SortStableFunc(cs, func(a, b tkComment) int { return a.At.Compare(b.At) })
		out := []any{}
		for _, c := range cs {
			j := one(c)
			j["user"] = map[string]any{"name": "A name " + c.User, "image": nil}
			out = append(out, j)
		}
		say(200, out)
	case write:
		var in struct{ Content *string }
		if json.Unmarshal(body, &in) != nil || in.Content == nil || *in.Content == "" || len([]rune(*in.Content)) > 10_000 {
			no(400, "content is 1 to 10000 characters")
			return true
		}
		c := tkComment{tkID("cmt"), s[1], robot, *in.Content, time.Now()}
		k.comments = append(k.comments, c)
		say(200, one(c))
	}
	return true
}

// say is a person's comment on a card.
func (k *talk) say(task *fkTask, user, text string, at time.Time) {
	k.tk.Lock()
	defer k.tk.Unlock()
	k.comments = append(k.comments, tkComment{tkID("cmt"), task.ID, user, text, at})
}

// move is a person's drag of a card, or change of its priority; an empty
// value leaves it.
func (k *talk) move(task *fkTask, user, status, priority string, at time.Time) {
	k.tk.Lock()
	defer k.tk.Unlock()
	k.edit(func() {
		s, p := task.Status, task.Priority
		if status != "" {
			task.Status = status
		}
		if priority != "" {
			task.Priority = priority
		}
		k.changed(task.ID, user, at, s, task.Status, p, task.Priority)
	})
}

// add is a card a person makes in the project's column.
func (k *talk) add(key, user, status, title, text string, at time.Time) *fkTask {
	k.tk.Lock()
	defer k.tk.Unlock()
	c := &fkTask{ID: tkID("tsk_p"), Title: title, Description: text, Status: status, Priority: "no-priority", Values: map[string]string{}}
	k.edit(func() {
		for _, p := range k.projects {
			if p.Slug == key {
				p.lastNumber++
				c.Project, c.Number, c.Position = p.ID, p.lastNumber, p.lastNumber
			}
		}
		k.tasks = append(k.tasks, c)
	})
	k.created[c.ID] = at
	k.event(c.ID, "created", user, at, map[string]string{})
	return c
}

// told is what the bridge's account wrote on a card, oldest first.
func (k *talk) told(task *fkTask) (out []string) {
	k.tk.Lock()
	defer k.tk.Unlock()
	for _, c := range k.comments {
		if c.Task == task.ID && c.User == robot {
			out = append(out, c.Text)
		}
	}
	return out
}

// shown is the card as a person sees it.
func (k *talk) shown(task *fkTask) card {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.cardOf(k.project(task.Project), task)
}

// tkMarker is what the bridge keeps for itself in a comment, which no
// person sees on the card.
var tkMarker = regexp.MustCompile(`<!-- factory-bridge:[^>]*-->`)

// tells counts the comments that hold every part, whatever their case and
// leaving out backticks and the bridge's own marker.
func tells(comments []string, parts ...string) int {
	n := 0
	for _, c := range comments {
		c = strings.ToLower(strings.ReplaceAll(tkMarker.ReplaceAllString(c, ""), "`", ""))
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(c, strings.ToLower(p)) }) {
			n++
		}
	}
	return n
}

// --- the configuration ---

// steerable is one repository of a configuration.
type steerable struct {
	name, key, dashboard, relayFrom string
	start                           bool
}

// steerConfig is a configuration that lists accounts; extra adds top-level
// lines.
func steerConfig(t *testing.T, k *talk, accounts []string, extra string, repos ...steerable) string {
	t.Helper()
	dir := t.TempDir()
	var b strings.Builder
	fmt.Fprintf(&b, "kaneo:\n  url: %s\n  workspace: %s\n  key_file: %s\n  requests_per_minute: 60000\n  accounts: [%s]\n%srepositories:\n", k.front.URL, fkWorkspace, filepath.Join(dir, "kaneo.key"), strings.Join(accounts, ", "), extra)
	for _, r := range repos {
		fmt.Fprintf(&b, "  - name: %s\n    key: %s\n    dashboard: %q\n", r.name, r.key, r.dashboard)
		if r.relayFrom != "" {
			fmt.Fprintf(&b, "    relay_from: %s\n", r.relayFrom)
		}
		if r.start {
			b.WriteString("    start: true\n")
		}
	}
	put(t, dir, "kaneo.key", fkKey+"\n")
	put(t, dir, "bridge.yml", b.String())
	return filepath.Join(dir, "bridge.yml")
}

// tryPass is a pass that need not bring everything up to date, but runs.
func tryPass(t *testing.T, cfg string) {
	t.Helper()
	if code, out := once(t, cfg); code != 0 && code != 1 {
		t.Fatalf("factory-bridge --once exited %d, want a pass:\n%s", code, out)
	}
}

// passUntil runs passes until ok holds, for a minute at most.
func passUntil(t *testing.T, cfg, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(time.Minute); !ok(); time.Sleep(300 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("a minute of passes and %s", what)
		}
		tryPass(t, cfg)
	}
}

// cutPass is a pass that loses an answer: where says whose, and n which of
// its writes, counted from this pass's start. With kill the bridge is
// killed at that moment.
func cutPass(t *testing.T, cfg, where string, n int, kill bool, k *talk, g *gate, f *forge) {
	t.Helper()
	proc := make(chan *os.Process, 1)
	on := func() {
		if kill {
			(<-proc).Kill()
		}
	}
	switch where {
	case "Kaneo":
		k.cut(n, on)
	case "the dashboard":
		g.cut(n, on)
	case "GitHub":
		f.with(func(d *fgData) { d.Cut = n })
	}
	once(t, cfg, func(p *os.Process) { proc <- p })
	k.cut(0, nil)
	g.cut(0, nil)
	f.with(func(d *fgData) { d.Cut = 0 })
}
