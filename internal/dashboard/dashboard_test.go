package dashboard

import (
	"context"
	"encoding/json"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testgit"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

func TestMain(m *testing.M) {
	// No global git config reaches the fixtures (author, signing, hooks),
	// and no automatic maintenance runs (T-068).
	code := testgit.Main(m)
	testbin.Cleanup() // tried_test.go's binary, when this process built it
	os.Exit(code)
}

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeProgram is write for a program a test runs (testbin.WriteFile).
func writeProgram(t *testing.T, dir, name, script string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := testbin.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

const dashAdapter = `items_dir: docs/work-items
base: origin/main
test_globs: ["*_test.go"]
decisions: docs/decisions
judges: [owner, questions, tests]
forge: none
merge: owner
budget:
  hourly_usd: 5
  daily_usd: 40
`

func dashItem(id, status, prio string) string {
	return "---\nid: " + id + "\ntitle: item " + id + "\nstatus: " + status + "\nkind: chore\npriority: " + prio + "\nmilestone: M1\nacceptance: [\"AC-1 works\"]\n---\n\n# " + id + "\n"
}

const dashDecision = "# D-1 — a call\n\n**Date**: 2026-11-14\n\n**status**: proposed\n\n**Accepted by**: nobody yet.\n\n**Context**: x\n\n**Decision**: y\n\n**Supersedes**: nothing.\n"

// dashRepo is a bare origin and a clone of it: two chores, a proposed
// decision whose owner verdict sends it to a person, an accepted one with
// its accept verdict, and a merged pull request on main.
func dashRepo(t *testing.T) (root, dir string) {
	t.Helper()
	root = t.TempDir()
	up := filepath.Join(root, "o.git")
	dir = filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	sh(t, dir, "git", "config", "user.email", "t@example.com")
	sh(t, dir, "git", "config", "user.name", "Pat Owner")
	write(t, dir, ".claude/factory.yml", dashAdapter)
	write(t, dir, "docs/work-items/T-1.md", dashItem("T-1", "pending", "high"))
	write(t, dir, "docs/work-items/T-2.md", dashItem("T-2", "pending", "low"))
	write(t, dir, "docs/decisions/D-1.md", dashDecision)
	write(t, dir, "docs/decisions/D-2.md", strings.Replace(strings.ReplaceAll(dashDecision, "D-1", "D-2"), "proposed", "accepted", 1))
	sha := strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/decisions/D-1.md"))
	write(t, dir, "docs/decisions/judgments/D-1.md", "---\njudge: owner\nverdict: person\nsha: "+sha+"\n---\n\n## Reasons\n\n- It sends mail outside the repository.\n\n## Read\n\n- docs/decisions/D-1.md\n- docs/vision.md\n")
	write(t, dir, "docs/decisions/judgments/D-2.md", "---\njudge: owner\nverdict: accept\nsha: 0123456789012345678901234567890123456789\n---\n\n## Reasons\n\n- It keeps the scope.\n\n## Read\n\n- docs/decisions/D-2.md\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "init")
	sh(t, dir, "git", "switch", "-qc", "feat/T-9-x")
	sh(t, dir, "git", "commit", "-q", "--allow-empty", "-m", "feat(T-9): x")
	sh(t, dir, "git", "switch", "-q", "main")
	sh(t, dir, "git", "merge", "-q", "--no-ff", "-m", "Merge pull request #7 from o/feat/T-9-x", "feat/T-9-x")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	sh(t, dir, "git", "branch", "-qD", "feat/T-9-x")
	return root, dir
}

// dashEnv is the environment a test's server hands its runner and tools:
// the process's without the account's limits and usage command, with the
// fixture's bin/ (a fake gh or claude a helper wrote there) first on PATH.
// The process's is never set, so the tests run side by side (T-085, D-153).
func dashEnv(dir string) []string {
	var env []string
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD", "FACTORY_USAGE_COMMAND", "PATH":
		default:
			env = append(env, kv)
		}
	}
	return append(env, "PATH="+filepath.Join(filepath.Dir(dir), "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// setEnv sets variables in the environment s hands its runner, the later
// entry winning.
func setEnv(s *Server, kv ...string) {
	s.Runner.Environ = append(s.Runner.Environ[:len(s.Runner.Environ):len(s.Runner.Environ)], kv...)
}

func dashServer(t *testing.T, dir string) *Server {
	t.Helper()
	r := &runner.Runner{Root: dir, Out: io.Discard, Environ: dashEnv(dir)}
	engine := func() (*state.Engine, error) {
		a, err := adapter.FromBase(dir)
		if err != nil {
			return nil, err
		}
		return state.New(dir, a, nil)
	}
	r.Engine = engine
	return &Server{Engine: engine, Runner: r, Addr: "127.0.0.1:7733", Fetch: func() error {
		return exec.Command("git", "-C", dir, "fetch", "-q", "--prune", "origin").Run()
	}}
}

func writeLog(t *testing.T, s *Server, es ...runner.Entry) {
	t.Helper()
	p, err := s.Runner.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, e := range es {
		b, _ := json.Marshal(e)
		f.Write(append(b, '\n'))
	}
}

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://127.0.0.1:7733"+path, nil)
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func apiState(t *testing.T, h http.Handler) View {
	t.Helper()
	code, body := get(t, h, "/api/state")
	if code != 200 {
		t.Fatalf("/api/state: %d %s", code, body)
	}
	var v View
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return v
}

func itemOf(v View, id string) *Item {
	for i := range v.Items {
		if v.Items[i].ID == id {
			return &v.Items[i]
		}
	}
	return nil
}

func TestDashboardShowsWhatRuns(t *testing.T) {
	t.Parallel()
	now := time.Now().Round(0)

	t.Run("T-033 AC-1: /api/state and the page name the session running now and every item with its state, next step, cost so far, estimate and due date", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		h := s.Handler()
		v := apiState(t, h)
		if len(v.Running) != 0 {
			t.Errorf("running %+v with no run log, want none", v.Running)
		}
		started := now // after this process, the line's pid, started (BUG-055)
		writeLog(t, s,
			runner.Entry{Time: now.Add(-3 * time.Hour), Item: "T-1", Step: "build", Attempt: 1, Model: "opus", Outcome: runner.OutcomeStarted},
			runner.Entry{Time: now.Add(-3 * time.Hour), Item: "T-1", Step: "build", Attempt: 1, Model: "opus", CostUSD: 1.25, Seconds: 60, Outcome: "advanced"},
			runner.Entry{Time: started, Item: "T-2", Step: "judge-spec", Attempt: 1, Model: "opus", Outcome: runner.OutcomeStarted, PID: os.Getpid()},
		)
		v = apiState(t, h)
		if len(v.Running) != 1 || v.Running[0].Item != "T-2" || v.Running[0].Step != "judge-spec" || !v.Running[0].Time.Equal(started) {
			t.Errorf("running %+v, want T-2's judge-spec started at %v", v.Running, started)
		}
		e, err := s.Engine()
		if err != nil {
			t.Fatal(err)
		}
		want, _ := e.All(true)
		if len(v.Items) != len(want) {
			t.Fatalf("items %+v, want the %d rows of status --all", v.Items, len(want))
		}
		for i, w := range want {
			if g := v.Items[i]; g.ID != w.ID || g.State.State != w.State || g.Next != w.Next {
				t.Errorf("row %d: %s %s %s, want %s %s %s", i, g.ID, g.State.State, g.Next, w.ID, w.State, w.Next)
			}
		}
		t1 := itemOf(v, "T-1")
		if t1 == nil || t1.CostUSD != 1.25 || t1.Estimate == nil || t1.Estimate.CostUSD <= 0 || t1.Estimate.Due.IsZero() {
			t.Errorf("T-1 %+v, want cost so far $1.25 and an estimate with a due date", t1)
		}
		_, page := get(t, h, "/")
		for _, w := range []string{"T-2</td><td>judge-spec", "$1.25", "item T-1", "ready"} {
			if !strings.Contains(page, w) {
				t.Errorf("the page lacks %q", w)
			}
		}
		writeLog(t, s, runner.Entry{Time: started, Item: "T-2", Step: "judge-spec", Attempt: 1, Model: "opus", CostUSD: 0.5, Outcome: "advanced"})
		if v = apiState(t, h); len(v.Running) != 0 {
			t.Errorf("running %+v once the start has its end, want none", v.Running)
		}
	})

	t.Run("BUG-055 AC-5: a start line whose pid is a process that started an hour after it is not running, and the timeline shows it as ended with no line", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		other := exec.Command("sleep", "300")
		if err := other.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = other.Process.Kill(); _ = other.Wait() })
		at := time.Now().Round(0).Add(-time.Hour)
		writeLog(t, s, runner.Entry{Time: at, Item: "T-2", Step: "judge-spec", Attempt: 1, Model: "opus", Outcome: runner.OutcomeStarted, PID: other.Process.Pid})
		v := apiState(t, s.Handler())
		if len(v.Running) != 0 {
			t.Errorf("running %+v, want none: the pid is another process's", v.Running)
		}
		var ended []Event
		for _, e := range v.Timeline {
			if e.Kind == "orphan" {
				ended = append(ended, e)
			}
		}
		if len(ended) != 1 || ended[0].Item != "T-2" || !ended[0].Time.Equal(at) || ended[0].Outcome != "ended with no line" {
			t.Errorf("timeline %+v, want T-2's session of %v ended with no line", v.Timeline, at)
		}
	})

	t.Run("T-033 AC-1: a change pushed to origin/main shows on the next request with no restart", func(t *testing.T) {
		root, dir := dashRepo(t)
		h := dashServer(t, dir).Handler()
		if it := itemOf(apiState(t, h), "T-3"); it != nil {
			t.Fatalf("T-3 before the push: %+v", it)
		}
		other := filepath.Join(root, "other")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		write(t, other, "docs/work-items/T-3.md", dashItem("T-3", "pending", "medium"))
		sh(t, other, "git", "add", "-A")
		sh(t, other, "git", "-c", "user.name=o", "-c", "user.email=o@example.com", "commit", "-qm", "docs(T-3): file")
		sh(t, other, "git", "push", "-q", "origin", "main")
		if it := itemOf(apiState(t, h), "T-3"); it == nil || it.State.State != state.Ready {
			t.Errorf("T-3 after the push: %+v, want it ready", it)
		}
	})

	t.Run("T-033 AC-1: factory dashboard listens on 127.0.0.1 and prints its port", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		ctx, cancel := context.WithCancel(context.Background())
		pr, pw := io.Pipe()
		done := make(chan error, 1)
		go func() { done <- s.Serve(ctx, 0, pw); pw.Close() }()
		buf := make([]byte, 200)
		n, _ := pr.Read(buf)
		line := string(buf[:n])
		url, ok := strings.CutPrefix(strings.TrimSpace(line), "factory: dashboard on ")
		if !ok || !strings.HasPrefix(url, "http://127.0.0.1:") || strings.HasSuffix(url, ":0") {
			t.Fatalf("printed %q, want the URL on 127.0.0.1 with the port it took", line)
		}
		resp, err := http.Get(url + "/api/state")
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("GET %s/api/state: %v %v", url, resp, err)
		}
		resp.Body.Close()
		cancel()
		go io.Copy(io.Discard, pr)
		if err := <-done; err != nil {
			t.Errorf("Serve after cancel: %v", err)
		}
	})
}

func TestDashboardTimelineAndVerdicts(t *testing.T) {
	t.Parallel()
	t.Run("T-033 AC-2: the timeline lists sessions, refusals, waits and merged pull requests newest first, and the verdicts list the owner judge's calls with reasons and files read", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		at := time.Now().Add(time.Second).Round(0).UTC() // after the fixture's merge
		reset := at.Add(2 * time.Hour)
		writeLog(t, s,
			runner.Entry{Time: at, Item: "T-1", Step: "judge-spec", Attempt: 1, Model: "opus", CostUSD: 0.75, Seconds: 30, Outcome: "advanced"},
			runner.Entry{Time: at.Add(time.Minute), Item: "T-2", Step: "judge-spec", Attempt: 1, Model: "opus", Outcome: "stuck", APIStatus: 429, Reset: &reset, Error: "API error 429"},
			runner.Entry{Time: at.Add(2 * time.Minute), Item: "-", Step: "wait", Attempt: 1, Outcome: "waited", Seconds: 90,
				Wait: &runner.Wait{Reason: runner.WaitRefused, Detail: "429 reset", Started: at.Add(2 * time.Minute), Until: reset, Ended: at.Add(2*time.Minute + 90*time.Second)}},
		)
		v := apiState(t, s.Handler())
		kinds := ""
		for _, e := range v.Timeline {
			kinds += e.Kind + " "
		}
		if kinds != "wait refused session merge " {
			t.Fatalf("timeline kinds %q, want wait refused session merge (newest first)", kinds)
		}
		w, rf, se, m := v.Timeline[0], v.Timeline[1], v.Timeline[2], v.Timeline[3]
		if w.Reason != "refused" || w.Until == nil || !w.Until.Equal(reset) || w.Seconds != 90 {
			t.Errorf("wait %+v", w)
		}
		if rf.Item != "T-2" || rf.Status != 429 || rf.Reset == nil || !rf.Reset.Equal(reset) {
			t.Errorf("refusal %+v, want T-2's 429 with its reset", rf)
		}
		if se.Item != "T-1" || se.Step != "judge-spec" || se.Model != "opus" || se.CostUSD != 0.75 || se.Seconds != 30 || se.Outcome != "advanced" {
			t.Errorf("session %+v", se)
		}
		if m.PR != 7 || m.Branch != "o/feat/T-9-x" {
			t.Errorf("merge %+v, want pull request #7 from o/feat/T-9-x", m)
		}
		got := map[string]Verdict{}
		for _, vd := range v.Verdicts {
			got[vd.ID] = vd
		}
		d1, d2 := got["D-1"], got["D-2"]
		if len(v.Verdicts) != 2 || d1.Verdict != "person" || !strings.Contains(d1.Reasons, "sends mail") || strings.Join(d1.Read, ",") != "docs/decisions/D-1.md,docs/vision.md" {
			t.Errorf("verdicts %+v, want D-1's person verdict with its reasons and read files", v.Verdicts)
		}
		if d2.Verdict != "accept" || !strings.Contains(d2.Reasons, "keeps the scope") {
			t.Errorf("D-2 verdict %+v", d2)
		}
		_, page := get(t, s.Handler(), "/")
		for _, want := range []string{"pull request #7 from o/feat/T-9-x", "refused: API error 429", "It sends mail outside the repository.", "docs/vision.md"} {
			if !strings.Contains(page, want) {
				t.Errorf("the page lacks %q", want)
			}
		}
	})
}

func usageScript(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "usage")
	if err := testbin.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDashboardBurnAndQueue(t *testing.T) {
	t.Parallel()
	now := time.Now().Round(0).UTC()
	log := func(t *testing.T, s *Server) {
		writeLog(t, s,
			runner.Entry{Time: now.Add(-30 * time.Minute), Item: "T-1", Step: "plan", Attempt: 1, CostUSD: 2, Outcome: "advanced"},
			runner.Entry{Time: now.Add(-3 * time.Hour), Item: "T-1", Step: "judge-spec", Attempt: 1, CostUSD: 1, Outcome: "advanced"},
			runner.Entry{Time: now.Add(-30 * time.Hour), Item: "T-2", Step: "judge-spec", Attempt: 1, CostUSD: 4, Outcome: "advanced"},
		)
	}
	t.Run("T-033 AC-3: the factory's burn over the hour and the day against its budgets, the account's from the usage command with the interactive share, and the person's queue", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		log(t, s)
		blocks := `{"blocks":[` +
			`{"startTime":"` + now.Add(-2*time.Hour).Format(time.RFC3339) + `","endTime":"` + now.Add(3*time.Hour).Format(time.RFC3339) + `","isActive":true,"isGap":false,"costUSD":10,"models":["x"]},` +
			`{"startTime":"` + now.Add(-48*time.Hour).Format(time.RFC3339) + `","endTime":"` + now.Add(-43*time.Hour).Format(time.RFC3339) + `","isActive":false,"isGap":false,"costUSD":6}]}`
		setEnv(s, "FACTORY_USAGE_COMMAND="+usageScript(t, "cat <<'J'\n"+blocks+"\nJ"))
		setEnv(s, "FACTORY_BLOCK_USD=20")
		setEnv(s, "FACTORY_WEEKLY_USD=100")
		v := apiState(t, s.Handler())
		b := v.Burn
		if b.Hour != 2 || b.Day != 3 || b.HourlyUSD != 5 || b.DailyUSD != 40 {
			t.Errorf("factory burn %+v, want $2 in the hour and $3 in the day against $5 and $40", b)
		}
		if b.Block == nil || b.Block.Cost != 10 || b.Block.Limit != 20 || b.Block.Factory != 2 || b.Block.Interactive != 8 {
			t.Errorf("block %+v, want $10 of $20, $2 the factory's, $8 interactive", b.Block)
		}
		if b.Week == nil || b.Week.Cost != 16 || b.Week.Limit != 100 || b.Week.Factory != 7 || b.Week.Interactive != 9 {
			t.Errorf("week %+v, want $16 of $100, $7 the factory's, $9 interactive", b.Week)
		}
		if b.Note != "" {
			t.Errorf("note %q", b.Note)
		}
		if len(v.Queue) != 1 || v.Queue[0].ID != "D-1" || !strings.Contains(v.Queue[0].Reasons, "sends mail") {
			t.Errorf("queue %+v, want D-1 with its verdict's reasons", v.Queue)
		}
		_, page := get(t, s.Handler(), "/")
		for _, want := range []string{"active block", "$8.00", "The person's queue", "It sends mail"} {
			if !strings.Contains(page, want) {
				t.Errorf("the page lacks %q", want)
			}
		}
	})
	t.Run("T-033 AC-3: a usage command that is missing or prints junk leaves the run log's burn alone, and says so", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		log(t, s)
		setEnv(s, "FACTORY_BLOCK_USD=20")
		for name, cmd := range map[string]string{
			"missing":   filepath.Join(t.TempDir(), "no-such-ccusage"),
			"junk":      usageScript(t, "echo not json"),
			"no blocks": usageScript(t, `echo '{"other":[]}'`),
		} {
			setEnv(s, "FACTORY_USAGE_COMMAND="+cmd)
			v := apiState(t, s.Handler())
			if v.Burn.Hour != 2 || v.Burn.Day != 3 || v.Burn.Block != nil || v.Burn.Week != nil || !strings.HasPrefix(v.Burn.Note, "account usage not read: ") {
				t.Errorf("%s: burn %+v, want the run log's alone and a note", name, v.Burn)
			}
			if _, page := get(t, s.Handler(), "/"); !strings.Contains(page, "account usage not read") {
				t.Errorf("%s: the page does not say the usage was not read", name)
			}
		}
		setEnv(s, "FACTORY_BLOCK_USD=")
		if v := apiState(t, s.Handler()); !strings.Contains(v.Burn.Note, "unset (D-061)") || v.Burn.Block != nil {
			t.Errorf("no limit set: burn %+v, want no usage read and the D-061 note", v.Burn)
		}
	})
}

// A cost of 0 with no run log is not a cost, and a next step of merge does
// not say whose it is: the answer says both (T-151).
func TestDashboardSaysWhatItRead(t *testing.T) {
	t.Parallel()
	_, dir := dashRepo(t)
	s := dashServer(t, dir)
	h := s.Handler()
	if v := apiState(t, h); v.RunLog || v.Merge != "owner" {
		t.Errorf("no run log, merge: owner: run_log %v, merge %q", v.RunLog, v.Merge)
	}
	writeLog(t, s)
	if v := apiState(t, h); v.RunLog {
		t.Error("an empty run log reads as one")
	}
	writeLog(t, s, runner.Entry{Time: time.Now(), Item: "T-1", Step: "build", Attempt: 1, CostUSD: 1})
	write(t, dir, ".claude/factory.yml", strings.NewReplacer("forge: none", "forge: github", "merge: owner", "merge: self").Replace(dashAdapter))
	sh(t, dir, "git", "commit", "-qam", "the factory merges")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	if v := apiState(t, h); !v.RunLog || v.Merge != "self" {
		t.Errorf("a run log, merge: self: run_log %v, merge %q", v.RunLog, v.Merge)
	}
	// One that cannot be read is no run log.
	p, err := s.Runner.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if v := apiState(t, h); v.RunLog || len(v.Notes) == 0 {
		t.Errorf("a run log that is a directory: run_log %v, notes %q", v.RunLog, v.Notes)
	}
}
