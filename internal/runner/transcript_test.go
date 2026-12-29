package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// transcriptStream is what claude -p --output-format stream-json --verbose
// prints for a session that makes two tool calls: an init event, each turn
// as its own line, and the result last.
const transcriptStream = `{"type":"system","subtype":"init","session_id":"s-stream","tools":["Bash","Write"]}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_one","name":"Write","input":{"file_path":"x_test.go"}}]},"session_id":"s-stream"}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_one","content":"ok"}]},"session_id":"s-stream"}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_two","name":"Bash","input":{"command":"git commit"}}]},"session_id":"s-stream"}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_two","content":"ok"}]},"session_id":"s-stream"}
{"type":"result","subtype":"success","is_error":false,"session_id":"s-stream","total_cost_usd":0.75,"num_turns":5,"duration_ms":1200,"result":"done","modelUsage":{"claude-opus":{"inputTokens":11,"outputTokens":22,"cacheReadInputTokens":33,"cacheCreationInputTokens":44}}}
`

// transcriptFake builds BUG-1 and prints the stream when it is asked for
// one, with --verbose as print mode needs; asked for json, it prints the
// result alone, as claude does.
const transcriptFake = `#!/bin/sh
cat > /dev/null
printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
git add -A && git commit -qm "fix(x): BUG-1"
case "$*" in
*"--output-format stream-json"*--verbose*|*--verbose*"--output-format stream-json"*) cat "$FAKE_STREAM" ;;
*) tail -n 1 "$FAKE_STREAM" ;;
esac
`

func transcriptRunner(t *testing.T) (*Runner, string) {
	t.Helper()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	stream := filepath.Join(root, "stream.jsonl")
	if err := testbin.WriteFile(fake, []byte(transcriptFake), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stream, []byte(transcriptStream), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	r := &Runner{Root: dir, Claude: fake, Env: []string{"FAKE_STREAM=" + stream}, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	return r, stream
}

// sessionLines are the run log's lines that ran a session.
func sessionLines(t *testing.T, r *Runner) []Entry {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := readEndedFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var out []Entry
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("%v: %s", err, sc.Bytes())
		}
		if e.Session != "" {
			out = append(out, e)
		}
	}
	return out
}

func TestTranscriptIsKept(t *testing.T) {
	t.Parallel()

	t.Run("T-124 AC-1: the kept file holds every event the session printed, its two tool calls among them, and the run log line names it", func(t *testing.T) {
		t.Parallel()
		r, stream := transcriptRunner(t)
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		lines := sessionLines(t, r)
		if len(lines) != 1 {
			t.Fatalf("%d session lines, want 1: %+v", len(lines), lines)
		}
		l := lines[0]
		if !strings.HasPrefix(l.Transcript, "sessions/") {
			t.Fatalf("the run log line names transcript %q, want a file under sessions/", l.Transcript)
		}
		dir, err := r.logDir()
		if err != nil {
			t.Fatal(err)
		}
		kept, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(l.Transcript)))
		if err != nil {
			t.Fatalf("the named transcript: %v", err)
		}
		if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(l.Transcript))); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("the transcript's mode: %v %v, want 0600", fi.Mode().Perm(), err)
		}
		want, err := os.ReadFile(stream)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(kept, want) {
			t.Errorf("kept transcript:\n%s\nwant every event the session printed:\n%s", kept, want)
		}
		for _, id := range []string{"toolu_one", "toolu_two"} {
			if !bytes.Contains(kept, []byte(`"id":"`+id+`"`)) {
				t.Errorf("the kept transcript has no tool call %s", id)
			}
		}
	})

	t.Run("T-124 AC-1: a session that ends before its result event still has its stream kept and named", func(t *testing.T) {
		t.Parallel()
		r, stream := transcriptRunner(t)
		cut := strings.Join(strings.Split(transcriptStream, "\n")[:4], "\n") + "\n" // init and the first tool call, no result
		if err := os.WriteFile(stream, []byte(cut), 0o644); err != nil {
			t.Fatal(err)
		}
		fake := filepath.Join(filepath.Dir(stream), "claude-cut")
		if err := testbin.WriteFile(fake, []byte("#!/bin/sh\ncat > /dev/null\ncat \"$FAKE_STREAM\"\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		r.Claude = fake
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		p, _ := r.LogPath()
		b, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var l Entry
		if err := json.Unmarshal(bytes.TrimSpace(b), &l); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		if l.Outcome != "stuck" || l.Transcript == "" {
			t.Fatalf("line %+v, want stuck with its transcript named", l)
		}
		dir, _ := r.logDir()
		kept, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(l.Transcript)))
		if err != nil || string(kept) != cut {
			t.Errorf("kept %q (%v), want the cut stream", kept, err)
		}
	})

	t.Run("T-124 AC-2: the run log line's cost, turns and tokens are the final result's", func(t *testing.T) {
		t.Parallel()
		r, _ := transcriptRunner(t)
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		lines := sessionLines(t, r)
		if len(lines) != 1 {
			t.Fatalf("%d session lines, want 1: %+v", len(lines), lines)
		}
		l := lines[0]
		if l.Session != "s-stream" || l.CostUSD != 0.75 || l.Turns != 5 {
			t.Errorf("line session %q, cost %v, turns %d; want s-stream, 0.75, 5", l.Session, l.CostUSD, l.Turns)
		}
		want := Tokens{Input: 11, Output: 22, CacheRead: 33, CacheCreation: 44}
		if l.Tokens == nil || *l.Tokens != want {
			t.Errorf("line tokens %+v, want %+v", l.Tokens, want)
		}
		if res.CostUSD != 0.75 {
			t.Errorf("result cost %v, want 0.75", res.CostUSD)
		}
	})
}

// modelStream is transcriptStream with a hook's event ahead of an init
// event that names the model.
var modelStream = `{"type":"system","subtype":"hook_started"}` + "\n" +
	strings.Replace(transcriptStream, `"subtype":"init",`, `"subtype":"init","model":"claude-opus-5-6",`, 1)

func TestModelIDOutsideAResultOrAStep(t *testing.T) {
	t.Parallel()
	last := func(t *testing.T, r *Runner) Entry {
		t.Helper()
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		b, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
		var l Entry
		if err := json.Unmarshal(lines[len(lines)-1], &l); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		return l
	}
	setup := func(t *testing.T, out, script string) *Runner {
		t.Helper()
		r, stream := transcriptRunner(t)
		if err := os.WriteFile(stream, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := testbin.WriteFile(r.Claude, []byte("#!/bin/sh\ncat > /dev/null\ncat \"$FAKE_STREAM\"\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
		return r
	}

	t.Run("a session that ends before its result event still names its model", func(t *testing.T) {
		t.Parallel()
		cut := strings.Join(strings.Split(modelStream, "\n")[:4], "\n") + "\n"
		r := setup(t, cut, "exit 1\n")
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		if l := last(t, r); l.Outcome != "stuck" || l.Session != "" || l.ModelID != "claude-opus-5-6" {
			t.Errorf("line %+v, want stuck with no session and model_id claude-opus-5-6", l)
		}
	})

	t.Run("a session outside Step, a filing's, names its model", func(t *testing.T) {
		t.Parallel()
		r := setup(t, modelStream, "")
		_, _ = r.File("an idea") // the fake files nothing: stuck, and logged
		if l := last(t, r); l.Step != "item" || l.Session != "s-stream" || l.ModelID != "claude-opus-5-6" {
			t.Errorf("line %+v, want step item, session s-stream and model_id claude-opus-5-6", l)
		}
	})
}

func TestStartedOn(t *testing.T) {
	t.Parallel()
	const first = `{"type":"system","subtype":"init","model":"claude-opus-5-6"}`
	for name, c := range map[string]struct{ in, want string }{
		"nothing printed":            {"", ""},
		"the first of two inits":     {first + "\n" + `{"type":"system","subtype":"init","model":"claude-opus-5-5"}` + "\n", "claude-opus-5-6"},
		"after a line not JSON":      {"warning: x\n\n" + first, "claude-opus-5-6"},
		"a truncated init":           {first[:len(first)-5], ""},
		"another event with a model": {`{"type":"system","subtype":"status","model":"claude-opus-5-5"}` + "\n" + `{"type":"assistant","subtype":"init","model":"claude-opus-5-5"}`, ""},
	} {
		if got := startedOn([]byte(c.in)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestResultJSONReadsTheLastResultEvent(t *testing.T) {
	t.Parallel()
	for name, in := range map[string]string{
		"no result event":   `{"type":"system","subtype":"init"}` + "\n",
		"empty":             "",
		"a truncated event": transcriptStream[:len(transcriptStream)-40],
	} {
		var s Session
		if err := resultJSON([]byte(in), &s); err == nil {
			t.Errorf("%s: no error, read %+v", name, s)
		}
	}
	// A --output-format json result, one object, still reads.
	var one Session
	if err := resultJSON([]byte(`{"session_id":"s1","total_cost_usd":0.5,"num_turns":3}`), &one); err != nil || one.ID != "s1" || one.Cost != 0.5 {
		t.Errorf("one object: %v %+v", err, one)
	}
	// Blank lines after the result still read it.
	var s Session
	if err := resultJSON([]byte(transcriptStream+"\n\n"), &s); err != nil || s.Cost != 0.75 {
		t.Errorf("trailing blank lines: %v %+v", err, s)
	}
}

func TestRunPrunesKeptSessions(t *testing.T) {
	t.Parallel()

	prune := func(t *testing.T, keepDays int) (*paced, string, map[string]bool) {
		t.Helper()
		p := newPaced(t, adapter.Budget{})
		park(t, p.dir)
		engine := p.r.Engine
		p.r.Engine = func() (*state.Engine, error) {
			e, err := engine()
			if err == nil {
				e.Adapter.Session.KeepDays = keepDays
			}
			return e, err
		}
		dir, err := p.r.logDir()
		if err != nil {
			t.Fatal(err)
		}
		sessions := filepath.Join(dir, "sessions")
		if err := os.MkdirAll(sessions, 0o755); err != nil {
			t.Fatal(err)
		}
		days := keepDays
		if days == 0 {
			days = 30
		}
		now := time.Now()
		ages := map[string]time.Duration{
			"old-a.json":           time.Duration(days)*24*time.Hour + time.Hour,
			"old-a.json.prompt.md": time.Duration(days)*24*time.Hour + time.Hour,
			"old-b.jsonl":          time.Duration(days+40) * 24 * time.Hour,
			"young.jsonl":          time.Duration(days)*24*time.Hour - time.Hour,
			"new.jsonl":            0,
		}
		kept := map[string]bool{}
		for name, age := range ages {
			f := filepath.Join(sessions, name)
			if err := os.WriteFile(f, []byte("{}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(f, now.Add(-age), now.Add(-age)); err != nil {
				t.Fatal(err)
			}
			kept[name] = !strings.HasPrefix(name, "old-")
		}
		return p, sessions, kept
	}
	check := func(t *testing.T, p *paced, sessions string, kept map[string]bool) {
		t.Helper()
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		for name, want := range kept {
			_, err := os.Stat(filepath.Join(sessions, name))
			if got := err == nil; got != want {
				t.Errorf("%s kept %v, want %v", name, got, want)
			}
		}
		if !strings.Contains(p.out.String(), "factory: pruned 3 kept session files older than") {
			t.Errorf("the run does not say how many it pruned:\n%s", p.out)
		}
		if n := strings.Count(p.out.String(), "pruned"); n != 1 {
			t.Errorf("pruned said %d times, want once at the start:\n%s", n, p.out)
		}
	}

	t.Run("T-124 AC-3: factory run removes kept session files older than the default 30 days when it starts, and says how many", func(t *testing.T) {
		t.Parallel()
		p, sessions, kept := prune(t, 0)
		check(t, p, sessions, kept)
		if !strings.Contains(p.out.String(), "older than 30 days") {
			t.Errorf("output: %s", p.out)
		}
	})

	t.Run("T-124 AC-3: session.keep_days sets the age", func(t *testing.T) {
		t.Parallel()
		p, sessions, kept := prune(t, 3)
		check(t, p, sessions, kept)
		if !strings.Contains(p.out.String(), "older than 3 days") {
			t.Errorf("output: %s", p.out)
		}
	})

	t.Run("T-124 AC-3: a run with nothing to prune says nothing of it", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		park(t, p.dir)
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.out.String(), "pruned") {
			t.Errorf("output: %s", p.out)
		}
	})
}

func TestKeepDaysParses(t *testing.T) {
	t.Parallel()
	a, err := adapter.Parse([]byte("session:\n  keep_days: 7\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	if a.Session.KeepDays != 7 {
		t.Errorf("keep_days %d, want 7", a.Session.KeepDays)
	}
	a, err = adapter.Parse([]byte("session: {}\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	if a.Session.KeepDays != 30 {
		t.Errorf("keep_days unset reads %d, want 30", a.Session.KeepDays)
	}
}
