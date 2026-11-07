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
}

func TestTheAdapterCannotWidenPermissions(t *testing.T) {
	for _, s := range []adapter.Session{
		{PermissionMode: "bypassPermissions"},
		{PermissionMode: "auto", AllowedTools: []string{"Bash(make:*)", "Bash"}},
		{PermissionMode: "auto", AllowedTools: []string{"Bash(make:*) Bash"}},
		{PermissionMode: "auto", AllowedTools: []string{"Read,Bash"}},
		{PermissionMode: "auto", AllowedTools: []string{"Bash(sh:*)"}},
		{PermissionMode: "auto", AllowedTools: []string{"Bash(python3:*)"}},
		{PermissionMode: "auto", AllowedTools: []string{"Bash(/bin/sh:*)"}},
	} {
		if checkSession(s, nil) == nil {
			t.Errorf("%+v was accepted", s)
		}
	}
	if err := checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(make:*)", "Bash(git:*)"}}, nil); err != nil {
		t.Error(err)
	}
	for _, cmd := range []string{"SH", "Python3", "bash", "rake"} {
		if checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(" + cmd + ":*)"}}, nil) == nil {
			t.Errorf("%s is not on the list but was allowed", cmd)
		}
	}
	if err := checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(rake:*)"}}, []string{"rake"}); err != nil {
		t.Errorf("the operator allowed rake: %v", err)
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
