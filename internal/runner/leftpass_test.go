package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// leftPassRepo is a clone whose origin holds two bugs: BUG-1, high,
// claimed on its pushed branch, and, when withB, BUG-2, low and pending.
// BUG-1 is picked first.
func leftPassRepo(t *testing.T, withB bool) (root, dir string) {
	t.Helper()
	root = t.TempDir()
	_, dir = gitfixture.Copy(t, root, "main", "o.git", "repo")
	sh(t, dir, "git", "config", "user.name", "t")
	sh(t, dir, "git", "config", "user.email", "t@example.com")
	write := func(name, body string) {
		p := filepath.Join(dir, "docs/work-items", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	item := func(id, status, prio string) string {
		return "---\nid: " + id + "\ntitle: a bug\nstatus: " + status + "\nkind: bug\npriority: " + prio + "\nacceptance: [\"AC-1 fixed\"]\n---\n"
	}
	write("BUG-1.md", item("BUG-1", "pending", "high"))
	if withB {
		write("BUG-2.md", item("BUG-2", "pending", "low"))
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "init")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	sh(t, dir, "git", "switch", "-qc", "fix/BUG-1-a-bug")
	write("BUG-1.md", item("BUG-1", "in-progress", "high"))
	sh(t, dir, "git", "commit", "-qam", "docs(BUG-1): claim")
	sh(t, dir, "git", "push", "-q", "origin", "fix/BUG-1-a-bug")
	sh(t, dir, "git", "switch", "-q", "main")
	return root, dir
}

// flakyLookup answers BUG-1's branch with no pull request, except on the
// lookups fail says, which fail as a forge that could not be read. Every
// other branch is answered with none.
type flakyLookup struct {
	mu    sync.Mutex
	calls int
	fail  func(call int) bool
}

func (f *flakyLookup) lookup(branch string) (*state.PR, error) {
	if branch != "fix/BUG-1-a-bug" {
		return nil, nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail(f.calls) {
		return nil, errors.New("gh: HTTP 502")
	}
	return nil, nil
}

func leftPassRunner(t *testing.T, root, dir string, f *flakyLookup) (*Runner, *bytes.Buffer) {
	t.Helper()
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeSession), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions", "tests"} // not about the spec judge: a bug goes to sf-build
	var out bytes.Buffer
	r := &Runner{Env: []string{"FAKE_IS_ERROR="}, Root: dir, Claude: fake, Out: &lockedWriter{w: &out}, Engine: func() (*state.Engine, error) {
		return state.New(dir, a, f.lookup)
	}}
	return r, &out
}

func stepsLogged(t *testing.T, r *Runner) []Entry {
	t.Helper()
	p, _ := r.LogPath()
	fh, err := os.Open(p)
	if err != nil {
		t.Fatalf("no run log: %v", err)
	}
	defer fh.Close()
	entries, _, err := readEnded(fh)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestRunLeavesAnItemWhoseStepReadOwesNoSession(t *testing.T) {
	t.Parallel()

	t.Run("BUG-048 AC-1: an item whose step's own read owes no session is left this pass with its reason, and the run goes on to the next ready item and exits 0", func(t *testing.T) {
		t.Parallel()
		root, dir := leftPassRepo(t, true)
		// The pick's read answers; the step's own read, and every one after, fails.
		f := &flakyLookup{fail: func(call int) bool { return call >= 2 }}
		r, out := leftPassRunner(t, root, dir, f)
		res, err := r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatalf("Run returned %v, want nil:\n%s", err, out)
		}
		log := out.String()
		if strings.Contains(log, "not on a session") && !strings.Contains(log, "BUG-1 left this pass") {
			t.Errorf("the run printed the brief's refusal as its end:\n%s", log)
		}
		if !strings.Contains(log, "BUG-1 left this pass: BUG-1 is claimed: it waits on none, not on a session") {
			t.Errorf("the run does not say BUG-1 is left this pass, with the reason:\n%s", log)
		}
		ran := map[string]bool{}
		for _, x := range res {
			ran[x.Item] = true
		}
		if !ran["BUG-2"] || ran["BUG-1"] {
			t.Errorf("results %+v, want BUG-2's step and none of BUG-1's\n%s", res, log)
		}
		for _, e := range stepsLogged(t, r) {
			if e.Item == "BUG-1" {
				t.Errorf("BUG-1 has a logged step %+v though no session started on it", e)
			}
		}
	})

	t.Run("BUG-048 AC-2: an item left on a lookup that failed once is read again on a later pass, after its fetch, and its next step runs in the same run", func(t *testing.T) {
		t.Parallel()
		root, dir := leftPassRepo(t, false)
		// Only the step's own read (the second lookup) fails.
		f := &flakyLookup{fail: func(call int) bool { return call == 2 }}
		r, out := leftPassRunner(t, root, dir, f)
		res, err := r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatalf("Run returned %v, want nil:\n%s", err, out)
		}
		log := out.String()
		if !strings.Contains(log, "BUG-1 left this pass") {
			t.Errorf("the run does not say BUG-1 was left this pass:\n%s", log)
		}
		if len(res) != 1 || res[0].Item != "BUG-1" || res[0].Step != "build" {
			t.Errorf("results %+v, want BUG-1's build, run on a later pass\n%s", res, log)
		}
		var logged bool
		for _, e := range stepsLogged(t, r) {
			logged = logged || (e.Item == "BUG-1" && e.Step == "build" && e.Session == "s9")
		}
		if !logged {
			t.Errorf("the run log holds no session of BUG-1's build\n%s", log)
		}
		if f.calls < 3 {
			t.Errorf("BUG-1's branch was looked up %d times, want a read after the one that failed", f.calls)
		}
	})

	t.Run("an item whose step's read keeps owing no session is left for the run, not picked forever", func(t *testing.T) {
		t.Parallel()
		root, dir := leftPassRepo(t, false)
		// Every pick's read answers and every step's read fails: the pick
		// (1), its step (2), the pick that leaves it (3), the pick after
		// (4) and its step (5).
		f := &flakyLookup{fail: func(call int) bool { return call == 2 || call == 5 }}
		r, out := leftPassRunner(t, root, dir, f)
		res, err := r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatalf("Run returned %v, want nil:\n%s", err, out)
		}
		if len(res) != 0 {
			t.Errorf("results %+v, want none", res)
		}
		if n := strings.Count(out.String(), "BUG-1 left this pass"); n != 2 {
			t.Errorf("BUG-1 was left %d times, want 2 (this pass, then the run):\n%s", n, out)
		}
		if !strings.Contains(out.String(), "BUG-1 left for the rest of the run") {
			t.Errorf("the run does not say BUG-1 is left for the rest of the run:\n%s", out)
		}
	})
}
