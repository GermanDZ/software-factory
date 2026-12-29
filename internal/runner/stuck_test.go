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
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// stuckFake is a claude that leaves BUG-1 short of built: it commits a
// file no test names on the branch the claim made, so the item reads
// building there; on a worktree no branch claims (the claim overridden)
// its commit is on a detached head, and the item stays ready with no
// branch.
const stuckFake = `#!/bin/sh
cat > /dev/null
echo x >> "$FAKE_CALLS"
[ -n "$FAKE_NOJSON" ] && exit 0 # no session id: the machine, not the item
echo x >> notes.txt
git add -A && git commit -qm "wip(x): BUG-1"
echo '{"session_id":"s9","total_cost_usd":0.5,"num_turns":2,"is_error":false,"result":"done"}'
`

// stuckBug is soleBug with stuckFake as its claude, no retries, and claim,
// when not "", overriding the claim tool (an empty claim is the built-in).
// $CLAIMS in it is a file under root.
func stuckBug(t *testing.T, claim string) (r *Runner, root string, out *strings.Builder) {
	t.Helper()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(stuckFake), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	if claim != "" {
		a.Tools = map[string]string{"claim": strings.ReplaceAll(claim, "$CLAIMS", filepath.Join(root, "claims"))}
	}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	a.Session.Retries = 0
	out = &strings.Builder{}
	r = &Runner{Env: []string{"FAKE_CALLS=" + filepath.Join(root, "calls")}, Root: dir, Claude: fake, Out: out,
		Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	return r, root, out
}

// lines counts the lines of the file at root/name.
func lines(root, name string) int {
	b, _ := os.ReadFile(filepath.Join(root, name))
	return strings.Count(string(b), "\n")
}

// runOnce runs factory run with max 5 and fails the test on an error.
func runOnce(t *testing.T, r *Runner, out *strings.Builder) {
	t.Helper()
	if _, err := r.Run(context.Background(), 5, 0); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// lastEntry is the run log's last line for id.
func lastEntry(t *testing.T, r *Runner, id string) Entry {
	t.Helper()
	entries, err := r.readLog()
	if err != nil {
		t.Fatal(err)
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Item == id {
			return entries[i]
		}
	}
	t.Fatalf("no run log line for %s", id)
	return Entry{}
}

func TestARunSkipsAnItemStuckWhereItWas(t *testing.T) {
	t.Parallel()

	t.Run("BUG-040 AC-1: a second factory run starts no session on an item stuck with its branch where it was, and says so", func(t *testing.T) {
		t.Parallel()
		r, root, out := stuckBug(t, "")
		runOnce(t, r, out)
		if n := sessions(root); n != 1 {
			t.Fatalf("the first run started %d sessions, want 1\n%s", n, out)
		}
		last := lastEntry(t, r, "BUG-1")
		tip := revParse(t, r.Root, "fix/BUG-1-a-bug")
		if last.Outcome != "stuck" || last.Step != "build" || last.Tip != tip {
			t.Fatalf("last line %+v, want stuck at build with tip %s\n%s", last, tip, out)
		}
		out.Reset()
		runOnce(t, r, out)
		if n := sessions(root); n != 1 {
			t.Fatalf("the second run started a session on the stuck BUG-1 (%d sessions)\n%s", n, out)
		}
		for _, want := range []string{"BUG-1 is stuck at build", "`factory step BUG-1` tries it again"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("output does not say %q:\n%s", want, out)
			}
		}
		if n := strings.Count(out.String(), "is stuck at"); n != 1 {
			t.Errorf("the stuck line printed %d times, want once:\n%s", n, out)
		}
		// factory step still runs it: the skip is factory run's pacing.
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if n := sessions(root); n != 2 {
			t.Errorf("factory step started %d sessions in all, want 2", n)
		}
	})

	t.Run("BUG-040 AC-1: a stuck line written before the fix, with no tip, skips nothing", func(t *testing.T) {
		t.Parallel()
		r, root, out := stuckBug(t, "")
		r.record(Entry{Item: "BUG-1", Step: "build", Attempt: 1, Outcome: "stuck"})
		runOnce(t, r, out)
		if n := sessions(root); n != 1 || strings.Contains(out.String(), "is stuck at") {
			t.Fatalf("%d sessions, want BUG-1's one, not skipped:\n%s", n, out)
		}
	})

	t.Run("BUG-040 AC-1: an item stuck at another step than its next is picked", func(t *testing.T) {
		t.Parallel()
		r, root, out := stuckBug(t, "")
		runOnce(t, r, out)
		last := lastEntry(t, r, "BUG-1")
		last.Step, last.Attempt = "plan", 1
		r.record(last)
		out.Reset()
		runOnce(t, r, out)
		if n := sessions(root); n != 2 || strings.Contains(out.String(), "is stuck at") {
			t.Fatalf("%d sessions, want a second on BUG-1, not skipped:\n%s", n, out)
		}
	})

	t.Run("BUG-040 AC-1: a session the API refused, logged stuck, does not skip the item on the next run", func(t *testing.T) {
		t.Parallel()
		r, root, out := soleBug(t)
		r.Env = append(r.Env, "FAKE_REFUSALS=1", "FAKE_STATUS=403", "FAKE_RESULT=refused")
		if _, err := r.Run(context.Background(), 5, 0); err == nil {
			t.Fatalf("the refused run returned no error\n%s", out)
		}
		if last := lastEntry(t, r, "BUG-1"); last.Outcome != "stuck" || last.APIStatus != 403 || last.Tip != "" {
			t.Fatalf("last line %+v, want stuck, refused 403, with no tip", last)
		}
		out.Reset()
		runOnce(t, r, out)
		if n := sessions(root); n != 2 || strings.Contains(out.String(), "is stuck at") {
			t.Fatalf("%d sessions, want a second on BUG-1 once the account takes it:\n%s", n, out)
		}
	})

	t.Run("BUG-040 AC-1: a session that reported no session id, logged stuck, does not skip the item on the next run", func(t *testing.T) {
		t.Parallel()
		r, root, out := stuckBug(t, "")
		env := r.Env
		r.Env = append(append([]string{}, env...), "FAKE_NOJSON=1")
		runOnce(t, r, out)
		if last := lastEntry(t, r, "BUG-1"); last.Outcome != "stuck" || last.Session != "" || last.Tip != "" {
			t.Fatalf("last line %+v, want stuck with no session and no tip\n%s", last, out)
		}
		r.Env = env
		out.Reset()
		runOnce(t, r, out)
		if n := sessions(root); n != 2 || strings.Contains(out.String(), "is stuck at") {
			t.Fatalf("%d sessions, want a second on BUG-1 once claude works:\n%s", n, out)
		}
	})

	t.Run("BUG-040 AC-1: a stuck merge step records no tip, since the forge, not the branch, moves it", func(t *testing.T) {
		t.Parallel()
		r, _, _ := stuckBug(t, "")
		r.recordStuck(Entry{Item: "BUG-1", Step: "merge", Attempt: 1, Outcome: "stuck"})
		if last := lastEntry(t, r, "BUG-1"); last.Tip != "" {
			t.Errorf("a stuck merge line carries tip %q, want none", last.Tip)
		}
		r.recordStuck(Entry{Item: "BUG-1", Step: "build", Attempt: 1, Outcome: "stuck"})
		if last := lastEntry(t, r, "BUG-1"); last.Tip != "blob:"+revParse(t, r.Root, "origin/main:docs/work-items/BUG-1.md") {
			t.Errorf("a stuck build line carries tip %q, want the item file's blob", last.Tip)
		}
	})

	t.Run("BUG-040 AC-2: after a new commit on the branch, factory run picks the item again", func(t *testing.T) {
		t.Parallel()
		r, root, out := stuckBug(t, "")
		runOnce(t, r, out)
		wt := filepath.Join(root, "repo-worktrees", "BUG-1")
		sh(t, wt, "git", "commit", "-q", "--allow-empty", "-m", "more(x): BUG-1")
		out.Reset()
		runOnce(t, r, out)
		if n := sessions(root); n != 2 {
			t.Fatalf("%d sessions, want a second on BUG-1 after its branch moved\n%s", n, out)
		}
		if strings.Contains(out.String(), "is stuck at") {
			t.Errorf("BUG-1 named stuck after its branch moved:\n%s", out)
		}
	})

	// noBranch runs BUG-1 with claim overriding the claim tool, so no
	// branch claims it, and counts its tries with tries.
	noBranch := func(t *testing.T, claim string, tries func(root string) int) {
		t.Helper()
		r, root, out := stuckBug(t, claim)
		runOnce(t, r, out)
		last := lastEntry(t, r, "BUG-1")
		blob := revParse(t, r.Root, "origin/main:docs/work-items/BUG-1.md")
		if last.Outcome != "stuck" || last.Tip != "blob:"+blob || tries(root) != 1 {
			t.Fatalf("last line %+v and %d tries, want one, stuck with tip blob:%s\n%s", last, tries(root), blob, out)
		}
		out.Reset()
		runOnce(t, r, out)
		if n := tries(root); n != 1 || !strings.Contains(out.String(), "BUG-1 is stuck at build") {
			t.Fatalf("%d tries, want BUG-1 skipped and named stuck:\n%s", n, out)
		}

		// A merge that leaves the item file alone brings nothing back.
		if err := os.WriteFile(filepath.Join(r.Root, "other.txt"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, r.Root, "git", "add", "-A")
		sh(t, r.Root, "git", "commit", "-qm", "other")
		sh(t, r.Root, "git", "push", "-q", "origin", "main")
		out.Reset()
		runOnce(t, r, out)
		if n := tries(root); n != 1 {
			t.Fatalf("a base change outside BUG-1's file tried it again (%d tries)\n%s", n, out)
		}

		// An edit to the item on the base does.
		p := filepath.Join(r.Root, "docs/work-items/BUG-1.md")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.Replace(string(b), "title: a bug", "title: a bug, revised", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, r.Root, "git", "commit", "-qam", "docs(BUG-1): revised")
		sh(t, r.Root, "git", "push", "-q", "origin", "main")
		out.Reset()
		runOnce(t, r, out)
		if n := tries(root); n != 2 || strings.Contains(out.String(), "is stuck at") {
			t.Fatalf("%d tries, want a second on BUG-1 after its file changed:\n%s", n, out)
		}
	}

	t.Run("BUG-040 AC-3: a ready item stuck with no branch starts no session until its item file on the base changes", func(t *testing.T) {
		t.Parallel()
		noBranch(t, "true", sessions)
	})

	t.Run("BUG-040 AC-3: a ready item whose claim failed is not claimed again until its item file on the base changes", func(t *testing.T) {
		t.Parallel()
		noBranch(t, "echo x >> $CLAIMS; echo nope >&2; exit 3", func(root string) int { return lines(root, "claims") })
	})
}

// revParse is git rev-parse rev in dir.
func revParse(t *testing.T, dir, rev string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", rev)
	cmd.Dir = dir
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("git rev-parse %s: %v", rev, err)
	}
	return strings.TrimSpace(string(b))
}
