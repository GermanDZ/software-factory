package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestFactoryRunReadsThePause(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) (r *Runner, out *bytes.Buffer, other string) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeClaude), 0o755); err != nil {
			t.Fatal(err)
		}
		other = filepath.Join(root, "other")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		sh(t, other, "git", "config", "user.email", "o@example.com")
		sh(t, other, "git", "config", "user.name", "o")
		if err := os.MkdirAll(filepath.Join(other, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(other, PausedPath), []byte("paused 2026-11-15T10:00:00Z from factory dashboard\n"), 0o644)
		sh(t, other, "git", "add", "-A")
		sh(t, other, "git", "commit", "-qm", "chore(factory): pause")
		sh(t, other, "git", "push", "-q", "origin", "main") // pushed after the clone the run reads fetched
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Judges = []string{"questions", "tests"}
		out = &bytes.Buffer{}
		r = &Runner{Root: dir, Claude: fake, Out: out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		return r, out, other
	}
	sessions := func(t *testing.T, r *Runner) int {
		p := mustLogPath(t, r)
		f, err := os.Open(p)
		if err != nil {
			return 0
		}
		defer f.Close()
		es, _, _ := ReadLog(f)
		n := 0
		for _, e := range es {
			if !IsWait(e) {
				n++
			}
		}
		return n
	}

	t.Run("T-033 AC-5: while the base holds the pause factory run starts no session, says it is paused and waits; once resume is on origin/main it writes one paused wait line and goes on with the next item", func(t *testing.T) {
		r, out, other := setup(t)
		calls := 0
		r.Sleep = func(ctx context.Context, d time.Duration) error {
			calls++
			if n := sessions(t, r); n != 0 {
				t.Errorf("sleep %d: %d session lines while paused, want none", calls, n)
			}
			if calls == 2 {
				sh(t, other, "git", "rm", "-q", PausedPath)
				sh(t, other, "git", "commit", "-qm", "chore(factory): resume")
				sh(t, other, "git", "push", "-q", "origin", "main")
			}
			return nil
		}
		res, err := r.Run(context.Background(), 1, 0)
		if err != nil {
			t.Fatalf("Run: %v\n%s", err, out)
		}
		if calls != 2 || !strings.Contains(out.String(), "run paused on origin/main (paused 2026-11-15T10:00:00Z from factory dashboard); waiting for resume") {
			t.Errorf("%d sleeps, output:\n%s\nwant two sleeps and the paused line", calls, out)
		}
		es := readEntries(t, r)
		if len(es) < 2 || es[0].Wait == nil || es[0].Wait.Reason != WaitPaused || es[0].Wait.Interrupted || es[1].Item != "BUG-1" {
			t.Fatalf("run log %+v, want one paused wait line then BUG-1's session", es)
		}
		waits := 0
		for _, e := range es {
			if IsWait(e) {
				waits++
			}
		}
		if waits != 1 || len(res) != 1 || res[0].Item != "BUG-1" {
			t.Errorf("%d wait lines, results %+v; want one wait and BUG-1 run", waits, res)
		}
	})

	t.Run("T-033 AC-5: a signal during the pause records the wait interrupted and ends the run before any session", func(t *testing.T) {
		r, _, _ := setup(t)
		r.Sleep = func(ctx context.Context, d time.Duration) error { return context.Canceled }
		if _, err := r.Run(context.Background(), 1, 0); err == nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("Run: %v, want interrupted", err)
		}
		es := readEntries(t, r)
		if len(es) != 1 || es[0].Wait == nil || es[0].Wait.Reason != WaitPaused || !es[0].Wait.Interrupted {
			t.Errorf("run log %+v, want one interrupted paused wait and no session", es)
		}
	})
}
