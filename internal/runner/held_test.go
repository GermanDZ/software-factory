package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// liveProcess starts a process that stays alive until the test ends or
// stop is called, standing for another factory run in the same clone.
func liveProcess(t *testing.T) (pid int, stop func()) {
	t.Helper()
	cmd := exec.Command("sleep", "300")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := false
	stop = func() {
		if done {
			return
		}
		done = true
		_ = cmd.Process.Kill()
		_ = cmd.Wait() // reaped: kill(pid, 0) no longer finds it
	}
	t.Cleanup(stop)
	return cmd.Process.Pid, stop
}

// holdIn writes the start line another run writes before its session: the
// run log's last line for id, with pid.
func holdIn(t *testing.T, r *Runner, id string, pid int) {
	t.Helper()
	r.record(Entry{Time: time.Now().Round(0), Item: id, Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: pid})
	entries, err := r.readLog()
	if err != nil || len(entries) == 0 || entries[len(entries)-1].PID != pid {
		t.Fatalf("the start line was not written: %+v (%v)", entries, err)
	}
}

// soleBug is a runner over bugRepo, BUG-1 the only item, paceFake its claude.
func soleBug(t *testing.T) (r *Runner, root string, out *strings.Builder) {
	t.Helper()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := os.WriteFile(fake, []byte(paceFake), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	a.Session.Retries = 0
	out = &strings.Builder{}
	r = &Runner{Env: []string{"FAKE_CALLS=" + filepath.Join(root, "calls"), "FAKE_WORK="}, Root: dir, Claude: fake, Out: out,
		Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	return r, root, out
}

// sessions counts the fake's sessions.
func sessions(root string) int {
	b, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil {
		return 0
	}
	return strings.Count(string(b), "x\n")
}

func TestARunLeavesAnItemALiveRunHolds(t *testing.T) {
	t.Parallel()

	t.Run("BUG-039 AC-1: with X's last line a start line of a live pid, factory run picks another item", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		pid, _ := liveProcess(t)
		holdIn(t, p.r, "BUG-1", pid)
		res, err := p.r.Run(context.Background(), 1, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, p.out)
		}
		if len(res) != 1 || res[0].Item != "BUG-2" {
			t.Fatalf("results %+v, want one step of BUG-2, BUG-1 being held\n%s", res, p.out)
		}
		if want := fmt.Sprintf("BUG-1 is held by pid %d", pid); !strings.Contains(p.out.String(), want) {
			t.Errorf("output does not say %q:\n%s", want, p.out)
		}
		entries, err := p.r.readLog()
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Item == "BUG-1" && e.PID != pid {
				t.Errorf("the run wrote a line for the held BUG-1: %+v", e)
			}
		}
	})

	t.Run("BUG-039 AC-1: with no other item, factory run says X is held by that pid and starts no session", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		holdIn(t, r, "BUG-1", pid)
		res, err := r.Run(context.Background(), 5, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if len(res) != 0 || sessions(root) != 0 {
			t.Fatalf("results %+v and %d sessions, want none\n%s", res, sessions(root), out)
		}
		if want := fmt.Sprintf("BUG-1 is held by pid %d", pid); !strings.Contains(out.String(), want) {
			t.Errorf("output does not say %q:\n%s", want, out)
		}
		if n := strings.Count(out.String(), "is held by"); n != 1 {
			t.Errorf("the hold printed %d times, want once:\n%s", n, out)
		}
	})

	t.Run("BUG-039 AC-1: a start line its own ending line follows holds nothing", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		holdIn(t, r, "BUG-1", pid)
		r.record(Entry{Time: time.Now().Round(0), Item: "BUG-1", Step: "build", Attempt: 1, Outcome: "stuck"})
		if _, err := r.Run(context.Background(), 1, 0); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if sessions(root) != 1 || strings.Contains(out.String(), "is held by") {
			t.Fatalf("%d sessions, want BUG-1's one, not held:\n%s", sessions(root), out)
		}
	})

	t.Run("BUG-039 AC-2: when that pid is no longer running, factory run picks X", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, stop := liveProcess(t)
		holdIn(t, r, "BUG-1", pid)
		stop()
		res, err := r.Run(context.Background(), 1, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if len(res) != 1 || res[0].Item != "BUG-1" || sessions(root) != 1 {
			t.Fatalf("results %+v and %d sessions, want BUG-1's one\n%s", res, sessions(root), out)
		}
		if strings.Contains(out.String(), "is held by") {
			t.Errorf("a dead pid still holds BUG-1:\n%s", out)
		}
	})

	t.Run("BUG-039 AC-3: factory step X says X is held by that pid and starts no session", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		holdIn(t, r, "BUG-1", pid)
		before, err := r.readLog()
		if err != nil {
			t.Fatal(err)
		}
		_, err = r.Step("BUG-1", "")
		var held *HeldError
		if !errors.As(err, &held) || held.Item != "BUG-1" || held.PID != pid {
			t.Fatalf("step returned %v, want BUG-1 held by pid %d\n%s", err, pid, out)
		}
		if want := fmt.Sprintf("BUG-1 is held by pid %d", pid); !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
		if sessions(root) != 0 {
			t.Errorf("%d sessions started, want none", sessions(root))
		}
		after, err := r.readLog()
		if err != nil {
			t.Fatal(err)
		}
		if len(after) != len(before) {
			t.Errorf("the refused step wrote %d run log lines, want none: the hold must stay the last line", len(after)-len(before))
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(r.Root), "repo-worktrees", "BUG-1")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("a worktree was made for the held item (%v)", err)
		}
	})
}
