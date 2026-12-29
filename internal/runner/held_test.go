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
	"github.com/GermanDZ/software-factory/internal/testbin"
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
func holdIn(t *testing.T, r *Runner, id string, pid int) time.Time {
	t.Helper()
	return holdAt(t, r, id, pid, time.Now().Round(0))
}

// holdAt is holdIn with the start line written at a time of the test's.
func holdAt(t *testing.T, r *Runner, id string, pid int, at time.Time) time.Time {
	t.Helper()
	r.record(Entry{Time: at, Item: id, Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: pid})
	entries, err := r.readLog()
	if err != nil || len(entries) == 0 || entries[len(entries)-1].PID != pid {
		t.Fatalf("the start line was not written: %+v (%v)", entries, err)
	}
	return at
}

// soleBug is a runner over bugRepo, BUG-1 the only item, paceFake its claude.
func soleBug(t *testing.T) (r *Runner, root string, out *strings.Builder) {
	t.Helper()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(paceFake), 0o755); err != nil {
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
		at := holdIn(t, r, "BUG-1", pid)
		r.record(Entry{Time: at, Item: "BUG-1", Step: "build", Attempt: 1, Outcome: "stuck"})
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

	// noHold runs with BUG-1's start line at pid and expects its session.
	noHold := func(t *testing.T, pid int) {
		r, root, out := soleBug(t)
		holdIn(t, r, "BUG-1", pid)
		if _, err := r.Run(context.Background(), 1, 0); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if sessions(root) != 1 || strings.Contains(out.String(), "is held by") {
			t.Fatalf("%d sessions, want BUG-1's one, not held:\n%s", sessions(root), out)
		}
	}
	t.Run("BUG-039 AC-1: a start line with no pid holds nothing", func(t *testing.T) {
		t.Parallel()
		noHold(t, 0)
	})
	t.Run("BUG-039 AC-1: a start line of the run's own pid holds nothing", func(t *testing.T) {
		t.Parallel()
		noHold(t, os.Getpid())
	})

	// holdAfterRead writes the hold when the engine is first read, after
	// Step's first look at the run log and before its session: another
	// run whose start line lands while this one claims and makes the
	// worktree.
	holdAfterRead := func(t *testing.T, r *Runner, pid int) {
		engine, once := r.Engine, false
		r.Engine = func() (*state.Engine, error) {
			if !once {
				once = true
				r.record(Entry{Time: time.Now().Round(0), Item: "BUG-1", Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: pid})
			}
			return engine()
		}
	}

	t.Run("BUG-039 AC-3: a hold written while factory step claims and makes the worktree starts no session", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		holdAfterRead(t, r, pid)
		res, err := r.Step("BUG-1", "")
		var held *HeldError
		if !errors.As(err, &held) || held.PID != pid || res != nil {
			t.Fatalf("step returned %+v, %v; want no result and BUG-1 held by pid %d\n%s", res, err, pid, out)
		}
		if sessions(root) != 0 {
			t.Errorf("%d sessions started, want none", sessions(root))
		}
		entries, err := r.readLog()
		if err != nil {
			t.Fatal(err)
		}
		if last := entries[len(entries)-1]; last.PID != pid {
			t.Errorf("the hold is not the last line: %+v", last)
		}
	})

	t.Run("BUG-039 AC-1: an item held between the pick and its session is left, counted toward no --max, and said once", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		pid, _ := liveProcess(t)
		// The run reads the engine before its pick: the hold lands on
		// the read after it, inside BUG-1's step.
		engine, n := p.r.Engine, 0
		p.r.Engine = func() (*state.Engine, error) {
			if n++; n == 2 {
				p.r.record(Entry{Time: time.Now().Round(0), Item: "BUG-1", Step: "build", Attempt: 1, Outcome: OutcomeStarted, PID: pid})
			}
			return engine()
		}
		res, err := p.r.Run(context.Background(), 1, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, p.out)
		}
		if len(res) != 1 || res[0].Item != "BUG-2" {
			t.Fatalf("results %+v, want one step, BUG-2's: the held BUG-1 counts toward no --max\n%s", res, p.out)
		}
		if n := strings.Count(p.out.String(), fmt.Sprintf("BUG-1 is held by pid %d", pid)); n != 1 {
			t.Errorf("the hold printed %d times, want once:\n%s", n, p.out)
		}
	})
}

// TestAReusedPidHoldsNothing stands an unrelated process in for the one
// that took a dead run's pid: it is started now, and the run's start line
// is written with a time an hour before.
func TestAReusedPidHoldsNothing(t *testing.T) {
	t.Parallel()

	t.Run("BUG-055 AC-1: factory run starts X's session when the start line's pid is a process that started an hour after it, and leaves X when it started before", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name string
			ago  time.Duration
			held bool
		}{
			{"started an hour after the line", time.Hour, false},
			{"started before the line", 0, true},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				r, root, out := soleBug(t)
				pid, _ := liveProcess(t)
				holdAt(t, r, "BUG-1", pid, time.Now().Round(0).Add(-c.ago))
				if _, err := r.Run(context.Background(), 1, 0); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				want := 1
				if c.held {
					want = 0
				}
				if n := sessions(root); n != want {
					t.Errorf("%d sessions, want %d\n%s", n, want, out)
				}
				if got := strings.Contains(out.String(), fmt.Sprintf("BUG-1 is held by pid %d", pid)); got != c.held {
					t.Errorf("the held line printed: %t, want %t\n%s", got, c.held, out)
				}
			})
		}
	})

	t.Run("BUG-055 AC-2: factory step X starts X's session when the start line's pid is a process that started an hour after it", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		holdAt(t, r, "BUG-1", pid, time.Now().Round(0).Add(-time.Hour))
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if n := sessions(root); n != 1 {
			t.Errorf("%d sessions, want BUG-1's one\n%s", n, out)
		}
	})

	t.Run("BUG-055 AC-3: factory run prints no held line for a done item whose start line's pid is a process that started before it", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		item := filepath.Join(p.dir, "docs/work-items/BUG-1.md")
		b, err := os.ReadFile(item)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(item, []byte(strings.Replace(string(b), "status: pending", "status: done", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, p.dir, "git", "commit", "-qam", "BUG-1 done")
		sh(t, p.dir, "git", "push", "-q", "origin", "main")
		pid, _ := liveProcess(t)
		holdIn(t, p.r, "BUG-1", pid)
		res, err := p.r.Run(context.Background(), 1, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, p.out)
		}
		if len(res) != 1 || res[0].Item != "BUG-2" {
			t.Errorf("results %+v, want one step of BUG-2\n%s", res, p.out)
		}
		if strings.Contains(p.out.String(), "is held by pid") {
			t.Errorf("the done BUG-1 is said to be held:\n%s", p.out)
		}
	})
}
