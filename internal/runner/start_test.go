package runner

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// readEnded reads the run log without its start lines: the tests written
// before T-033 count the lines an attempt ends with.
func readEnded(r io.Reader) ([]Entry, int, error) {
	es, skipped, err := ReadLog(r)
	var out []Entry
	for _, e := range es {
		if !IsStart(e) {
			out = append(out, e)
		}
	}
	return out, skipped, err
}

// readEndedFile is the run log's text without its start lines.
func readEndedFile(p string) ([]byte, error) {
	b, err := os.ReadFile(p)
	var keep []string
	for _, l := range strings.SplitAfter(string(b), "\n") {
		if !strings.Contains(l, `"outcome":"started"`) {
			keep = append(keep, l)
		}
	}
	return []byte(strings.Join(keep, "")), err
}

// fakeSeesLog is fakeClaude that first copies the run log as it stands
// when the session starts, so the test reads what was written before it.
func fakeSeesLog(seen string) string {
	return strings.Replace(fakeClaude, "cat > /dev/null\n",
		"cat > /dev/null\ncat \"$(git rev-parse --git-common-dir)/factory/runs.jsonl\" >> "+seen+"\necho --- >> "+seen+"\n", 1)
}

func TestTheRunLogHasAStartLine(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) (*Runner, string) {
		root, dir := bugRepo(t)
		seen := filepath.Join(root, "seen")
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeSeesLog(seen)), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Judges = []string{"questions", "tests"}
		return &Runner{Root: dir, Claude: fake, Out: io.Discard, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}, seen
	}
	check := func(t *testing.T, r *Runner, seen string) {
		t.Helper()
		b, err := os.ReadFile(seen)
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := strings.Cut(string(b), "---\n")
		es, _, err := ReadLog(strings.NewReader(first))
		if err != nil || len(es) != 1 || !IsStart(es[0]) || es[0].Item != "BUG-1" || es[0].Step != "build" || es[0].Model == "" || es[0].Time.IsZero() || es[0].PID != os.Getpid() {
			t.Fatalf("the log the first session saw: %+v (%v), want BUG-1's build start line with model, time and pid", es, err)
		}
		f, err := os.Open(mustLogPath(t, r))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		all, _, _ := ReadLog(f)
		if run, orphans := Running(all); len(run) != 0 || len(orphans) != 0 {
			t.Errorf("after the step: running %+v, orphans %+v, want none: every start has its end", run, orphans)
		}
		if rows := Report(all); len(rows) != 1 || rows[0].Steps != 1 {
			t.Errorf("report %+v, want one step for BUG-1: a start line is no attempt", rows)
		}
	}
	t.Run("T-033 AC-1: factory step and factory run append a start line (item, step, model, time) to the run log before the session starts", func(t *testing.T) {
		r, seen := setup(t)
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		check(t, r, seen)
		r, seen = setup(t)
		if _, err := r.Run(context.Background(), 1, 0); err != nil {
			t.Fatal(err)
		}
		check(t, r, seen)
	})
	t.Run("T-033 AC-1: a start line with no ending line is running; one whose pid is gone is not", func(t *testing.T) {
		at := time.Now().Round(0) // after this process, the lines' pid, started (BUG-055)
		es := []Entry{
			{Time: at, Item: "T-1", Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: os.Getpid()},
			{Time: at.Add(time.Minute), Item: "T-2", Step: "plan", Attempt: 1, Outcome: OutcomeStarted, PID: os.Getpid()},
			{Time: at.Add(time.Minute), Item: "T-2", Step: "plan", Attempt: 1, Outcome: "advanced"},
			{Time: at.Add(2 * time.Minute), Item: "T-3", Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: 1 << 22},
			{Time: at.Add(3 * time.Minute), Item: "T-4", Step: "build", Attempt: 1, Outcome: OutcomeStarted},
		}
		run, orphans := Running(es)
		if len(run) != 2 || run[0].Item != "T-4" || run[1].Item != "T-1" {
			t.Errorf("running %+v, want T-4 then T-1", run)
		}
		if len(orphans) != 1 || orphans[0].Item != "T-3" {
			t.Errorf("orphans %+v, want T-3, whose process is gone", orphans)
		}
	})
}

func mustLogPath(t *testing.T, r *Runner) string {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	return p
}
