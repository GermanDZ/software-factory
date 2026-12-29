package runner

import (
	"os"
	"testing"
	"time"
)

func TestProcessStart(t *testing.T) {
	t.Parallel()

	t.Run("BUG-055: a process's start time is read as when it was started", func(t *testing.T) {
		t.Parallel()
		before := time.Now()
		pid, stop := liveProcess(t)
		after := time.Now()
		at, ok := processStart(pid)
		// Linux gives the boot time in whole seconds.
		if !ok || at.Before(before.Add(-2*time.Second)) || at.After(after.Add(2*time.Second)) {
			t.Errorf("start %v (%t), want between %v and %v", at, ok, before, after)
		}
		stop()
		if at, ok := processStart(pid); ok {
			t.Errorf("the start of a process that is gone: %v, want none", at)
		}
	})

	t.Run("BUG-055: a live pid wrote what is older than its process by less than the slack, and nothing older", func(t *testing.T) {
		t.Parallel()
		pid, stop := liveProcess(t)
		start, ok := processStart(pid)
		if !ok {
			t.Fatal("no start time")
		}
		for _, c := range []struct {
			at   time.Time
			want bool
		}{
			{start.Add(time.Hour), true},
			{start, true},
			{start.Add(-startSlack), true},
			{start.Add(-startSlack - time.Second), false},
		} {
			if got := aliveSince(pid, c.at); got != c.want {
				t.Errorf("written %v after the process started: %t, want %t", c.at.Sub(start), got, c.want)
			}
		}
		stop()
		if aliveSince(pid, start) {
			t.Error("a process that is gone still counts as the run")
		}
	})

	t.Run("BUG-055: another user's process has a start time too", func(t *testing.T) {
		t.Parallel()
		if os.Getuid() == 0 {
			t.Skip("root owns pid 1")
		}
		if at, ok := processStart(1); !ok || at.After(time.Now()) {
			t.Errorf("pid 1's start: %v (%t)", at, ok)
		}
	})
}
