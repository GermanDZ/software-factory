package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

func sh(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

// A fake claude: the first session claims the bug's branch and stops short;
// the resumed one writes the test that names AC-1 and commits. The engine,
// not the fake's report, decides each time.
const fakeClaude = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*)
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1" ;;
*)
  git switch -q -c fix/BUG-1-thing
  sed -i.bak 's/status: pending/status: in-progress/' docs/work-items/BUG-1.md && rm docs/work-items/BUG-1.md.bak
  git commit -qam "docs(BUG-1): claim" && git push -q -u origin fix/BUG-1-thing ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done, all good"}'
`

func TestStepResumesUntilTheStateIsReached(t *testing.T) {
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	sh(t, root, "git", "init", "-q", "--bare", "-b", "main", up)
	sh(t, root, "git", "clone", "-q", up, dir)
	sh(t, dir, "git", "config", "user.email", "t@example.com")
	sh(t, dir, "git", "config", "user.name", "t")
	if err := os.MkdirAll(filepath.Join(dir, "docs/work-items"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-1.md"), []byte("---\nid: BUG-1\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "init")
	sh(t, dir, "git", "push", "-q", "origin", "main")

	fake := filepath.Join(root, "claude")
	if err := os.WriteFile(fake, []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}

	res, err := r.Step("BUG-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Advanced || res.To != state.Built || res.Attempts != 2 || res.CostUSD != 1.0 {
		t.Fatalf("result %+v, want built on the second attempt", res)
	}
	p, _ := r.LogPath()
	log, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"outcome":"retry"`) || !strings.Contains(lines[0], `"reached":"claimed"`) || !strings.Contains(lines[1], `"outcome":"advanced"`) {
		t.Fatalf("run log:\n%s", log)
	}
	if _, err := os.Stat(filepath.Join(root, "repo-worktrees", "BUG-1", "x_test.go")); err != nil {
		t.Errorf("the session did not run in the item's worktree: %v", err)
	}
	t.Run("the report folds the log the step wrote", func(t *testing.T) {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		entries, skipped, err := ReadLog(f)
		if err != nil || skipped != 0 {
			t.Fatalf("ReadLog: %d skipped, %v", skipped, err)
		}
		rows := Report(entries)
		if len(rows) != 1 {
			t.Fatalf("rows %+v, want one for BUG-1", rows)
		}
		got := rows[0]
		if got.Item != "BUG-1" || got.Steps != 1 || got.First != 0 || got.Retries != 1 || got.CostUSD != 1.0 || got.Shipped != nil || got.CycleSeconds != nil {
			t.Errorf("row %+v, want BUG-1: 1 step, 0 first, 1 retry, $1.00, not shipped", got)
		}
	})
}

func TestTheAdapterCannotWidenPermissions(t *testing.T) {
	if _, _, err := checkSession(adapter.Session{PermissionMode: "bypassPermissions"}, nil); err == nil {
		t.Error("bypassPermissions was accepted")
	}
	s := adapter.Session{PermissionMode: "auto", AllowedTools: []string{
		"Bash(make:*)", "Bash(git:*)", // kept
		"Bash", "*", "Bash(*)", "Bash(make:*) Bash", "Read,Bash", "Bash(sh:*)", "Bash(SH:*)",
		"Bash(Python3:*)", "Bash(/bin/sh:*)", "Bash(sqlite3:*)", "Bash(rake:*)",
	}}
	kept, dropped, err := checkSession(s, nil)
	if err != nil || strings.Join(kept, " ") != "Bash(make:*) Bash(git:*)" || len(dropped) != 11 {
		t.Errorf("kept %v, dropped %v, %v", kept, dropped, err)
	}
	kept, _, _ = checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(rake:*)"}}, []string{"rake"})
	if len(kept) != 1 {
		t.Error("the operator allowed rake, but it was dropped")
	}
}

func TestAWorktreeIsOnlyMadeForAnItemID(t *testing.T) {
	r := &Runner{Root: t.TempDir()}
	a := &adapter.Adapter{}
	a.Defaults()
	if _, err := r.worktree(&state.Engine{Adapter: a}, "../../etc"); err == nil {
		t.Error("a path was accepted as an id")
	}
}
