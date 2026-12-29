package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// sweepPaced is newPaced with commands.sweep set to line, which reads the
// file SWEEP_LOG through the runner's Environ.
func sweepPaced(t *testing.T, line string) (*paced, string) {
	t.Helper()
	p := newPaced(t, adapter.Budget{})
	log := filepath.Join(p.root, "sweep.log")
	p.setEnv("SWEEP_LOG=" + log)
	engine := p.r.Engine
	p.r.Engine = func() (*state.Engine, error) {
		e, err := engine()
		if err == nil && line != "" {
			e.Adapter.Commands = map[string]string{"sweep": line}
		}
		return e, err
	}
	return p, log
}

func sweepLines(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

// park commits BUG-1 and BUG-2 parked on the base, so nothing is ready.
func park(t *testing.T, dir string) {
	t.Helper()
	for _, id := range []string{"BUG-1", "BUG-2"} {
		body := "---\nid: " + id + "\ntitle: parked\nstatus: parked\nkind: bug\npriority: low\nacceptance: [\"AC-1 fixed\"]\n---\n"
		if err := os.WriteFile(filepath.Join(dir, "docs/work-items", id+".md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "park")
	sh(t, dir, "git", "push", "-q", "origin", "main")
}

func TestRunSweeps(t *testing.T) {
	t.Parallel()

	t.Run("T-088 AC-3: a run with nothing ready sweeps once, after the fetch, and says no item needs a session", func(t *testing.T) {
		t.Parallel()
		p, log := sweepPaced(t, `git rev-parse origin/main >> "$SWEEP_LOG"`)
		park(t, p.dir)
		// A commit the clone has not fetched: the sweep must see it.
		other := filepath.Join(p.root, "other")
		gitfixture.Clone(t, filepath.Join(p.root, "o.git"), other)
		sh(t, other, "git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "later")
		sh(t, other, "git", "push", "-q", "origin", "HEAD:main")
		tip, err := exec.Command("git", "-C", other, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		lines := sweepLines(t, log)
		if len(lines) != 1 {
			t.Fatalf("sweep ran %d times, want 1: %q", len(lines), lines)
		}
		if lines[0] != strings.TrimSpace(string(tip)) {
			t.Errorf("the sweep saw origin/main at %s, not the fetched %s", lines[0], tip)
		}
		if !strings.Contains(p.out.String(), "no item needs a session") {
			t.Errorf("output: %s", p.out)
		}
	})

	t.Run("T-088 AC-3: started from a linked worktree, the run sweeps from the main worktree", func(t *testing.T) {
		t.Parallel()
		p, log := sweepPaced(t, `pwd -P >> "$SWEEP_LOG"`)
		park(t, p.dir)
		linked := filepath.Join(p.root, "linked")
		sh(t, p.dir, "git", "worktree", "add", "-q", "--detach", linked, "origin/main")
		p.r.Root = linked
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		want, err := filepath.EvalSymlinks(p.dir)
		if err != nil {
			t.Fatal(err)
		}
		if lines := sweepLines(t, log); len(lines) != 1 || lines[0] != want {
			t.Errorf("the sweep ran in %q, want %s once", lines, want)
		}
	})

	t.Run("T-088 AC-3: two steps then nothing to do sweep three times, the last round included", func(t *testing.T) {
		t.Parallel()
		p, log := sweepPaced(t, `echo x >> "$SWEEP_LOG"`)
		res, err := p.r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(res) != 2 {
			t.Fatalf("%d steps, want 2: %+v", len(res), res)
		}
		if n := len(sweepLines(t, log)); n != 3 {
			t.Errorf("sweep ran %d times, want 3", n)
		}
		if !strings.Contains(p.out.String(), "no item needs a session") {
			t.Errorf("output: %s", p.out)
		}
	})

	t.Run("T-088 AC-3: the sweep's lines print once per run", func(t *testing.T) {
		t.Parallel()
		p, _ := sweepPaced(t, `echo "kept T-9: uncommitted changes"`)
		if _, err := p.r.Run(context.Background(), 3, 0); err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(p.out.String(), "sweep: kept T-9: uncommitted changes"); n != 1 {
			t.Errorf("printed %d times, want 1:\n%s", n, p.out)
		}
	})

	t.Run("T-088 AC-4: a failing sweep is noted once, logged stuck once, and the run goes on as without it", func(t *testing.T) {
		t.Parallel()
		control, _ := sweepPaced(t, "")
		ctrl, err := control.r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatal(err)
		}
		p, _ := sweepPaced(t, `echo boom; echo more; exit 3`)
		res, err := p.r.Run(context.Background(), 3, 0)
		if err != nil {
			t.Fatal(err)
		}
		out := p.out.String()
		if n := strings.Count(out, "sweep: failed (exit 3): boom\n"); n != 1 {
			t.Errorf("the failure printed %d times, want 1:\n%s", n, out)
		}
		var stuck []Entry
		for _, e := range readEntries(t, p.r) {
			if e.Step == "sweep" {
				stuck = append(stuck, e)
			}
		}
		if len(stuck) != 1 || stuck[0].Outcome != "stuck" || stuck[0].Item != "-" || !strings.Contains(stuck[0].Error, "exit 3") {
			t.Errorf("sweep entries: %+v", stuck)
		}
		if len(res) != len(ctrl) || calls(t, p.root) != calls(t, control.root) {
			t.Errorf("%d steps and %d sessions, want %d and %d as without a sweep", len(res), calls(t, p.root), len(ctrl), calls(t, control.root))
		}
		for i := range res {
			if res[i].Item != ctrl[i].Item {
				t.Errorf("step %d ran %s, want %s", i, res[i].Item, ctrl[i].Item)
			}
		}
		if !strings.Contains(out, "no item needs a session") {
			t.Errorf("output: %s", out)
		}
		if strings.Contains(control.out.String(), "factory: sweep") {
			t.Errorf("no sweep named, yet: %s", control.out)
		}
		for _, e := range readEntries(t, control.r) {
			if e.Step == "sweep" {
				t.Errorf("no sweep named, yet logged: %+v", e)
			}
		}
	})
}
