package runner

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// slowWriter stands in for a progress output that is not safe for
// concurrent use (a bytes.Buffer, a terminal that can split lines): each
// Write reads what it holds, waits, then stores it with p added, so two
// writes at once lose one of them. It counts the writes that overlapped.
type slowWriter struct {
	in, overlaps atomic.Int32
	b            []byte
}

func (w *slowWriter) Write(p []byte) (int, error) {
	if w.in.Add(1) > 1 {
		w.overlaps.Add(1)
	}
	b := w.b
	time.Sleep(50 * time.Microsecond)
	w.b = append(b, p...)
	w.in.Add(-1)
	return len(p), nil
}

// chatty is an override line writing n numbered lines to stdout and to
// stderr, interleaved, each echo its own write.
func chatty(n int) string {
	return fmt.Sprintf(`i=1; while [ $i -le %d ]; do echo "out $i"; echo "err $i" >&2; i=$((i+1)); done`, n)
}

func TestToolOutputRace(t *testing.T) {
	t.Parallel()
	const n = 200

	t.Run("BUG-018 AC-1: a before and an after tool writing stdout and stderr at once never write the progress output from two goroutines at once", func(t *testing.T) {
		x := aroundRepo(t, map[string]string{"noop": chatty(n)}, []string{"noop"}, []string{"noop"})
		w := &slowWriter{}
		x.r.Out = w
		if _, err := x.r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		if o := w.overlaps.Load(); o != 0 {
			t.Errorf("%d writes to the progress output overlapped, want none", o)
		}
		if es := x.entries(t); len(es) != 1 || names(es[0].Tools) != "noop:ok noop:ok" {
			t.Errorf("run log %+v, want the before and the after noop, ok", es)
		}
	})

	t.Run("BUG-018 AC-2: every line a tool writes to stdout and stderr reaches the progress output, and a failing tool's error still ends with its last stderr line", func(t *testing.T) {
		x := aroundRepo(t, map[string]string{"claim": chatty(n) + `; echo "last words" >&2; exit 1`}, []string{"claim"}, nil)
		w := &slowWriter{}
		x.r.Out = w
		_, err := x.r.Step("BUG-1", "")
		if err == nil || !strings.HasSuffix(err.Error(), "tool claim: exit status 1: last words") {
			t.Fatalf("error %v, want it to end with the tool's exit and its last stderr line", err)
		}
		out := string(w.b)
		lines := map[string]int{}
		for _, l := range strings.Split(out, "\n") {
			lines[l]++
		}
		for i := 1; i <= n; i++ {
			for _, l := range []string{fmt.Sprintf("out %d", i), fmt.Sprintf("err %d", i)} {
				if lines[l] != 1 {
					t.Fatalf("line %q is in the progress output %d times, want once:\n%s", l, lines[l], out)
				}
			}
		}
		if !strings.Contains(out, "tool claim failed: tool claim: exit status 1: last words\n") {
			t.Errorf("progress output does not end the failing claim with its last stderr line:\n%s", out)
		}
	})
}
