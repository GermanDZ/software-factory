package dashboard

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// fakeFiler is a filing session that keeps its prompt and files T-3 on a
// docs/T-3-file branch from a worktree it removes, as sf-item does.
const fakeFiler = `#!/bin/sh
cat > ../request-prompt.md
git fetch -q origin
git worktree add -q --no-track -b docs/T-3-file ../filing origin/main
cd ../filing
printf -- '---\nid: T-3\ntitle: a filed request\nstatus: pending\nkind: chore\npriority: low\nmilestone: M1\nacceptance: ["AC-1 works"]\n---\n' > docs/work-items/T-3.md
git add -A && git -c user.name=f -c user.email=f@example.com commit -qm "docs(T-3): file work item"
git push -q -u origin docs/T-3-file
cd - > /dev/null
git worktree remove ../filing
echo '{"session_id":"f1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"filed T-3"}'
`

func TestDashboardPausesAndFiles(t *testing.T) {
	t.Parallel()
	t.Run("T-033 AC-5: pause commits the paused state to the base and resume removes it; each twice in a row is 409", func(t *testing.T) {
		root, dir := dashRepo(t)
		s := dashServer(t, dir)
		h := s.Handler()
		if code, body := post(t, h, "/resume", nil, nil); code != 409 {
			t.Errorf("resume when not paused: %d %s, want 409", code, body)
		}
		if code, body := post(t, h, "/pause", nil, nil); code != 200 {
			t.Fatalf("pause: %d %s", code, body)
		}
		other := filepath.Join(root, "other")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		if got := sh(t, other, "git", "show", "origin/main:"+runner.PausedPath); !strings.HasPrefix(got, "paused ") || !strings.Contains(got, "from factory dashboard") {
			t.Errorf("the base's pause file: %q", got)
		}
		if subj := sh(t, other, "git", "log", "-1", "--format=%s", "origin/main"); strings.TrimSpace(subj) != "chore(factory): pause the run from the dashboard" {
			t.Errorf("the base's last commit: %q", subj)
		}
		if v := apiState(t, h); v.Paused == nil || !strings.Contains(v.Paused.Since, "from factory dashboard") {
			t.Errorf("paused %+v, want the pause", v.Paused)
		}
		if code, _ := post(t, h, "/pause", nil, nil); code != 409 {
			t.Errorf("pause when paused: %d, want 409", code)
		}
		if code, body := post(t, h, "/resume", nil, nil); code != 200 {
			t.Fatalf("resume: %d %s", code, body)
		}
		sh(t, other, "git", "fetch", "-q", "origin")
		if out := sh(t, other, "git", "ls-tree", "origin/main", "--", runner.PausedPath); out != "" {
			t.Errorf("the base still holds the pause file: %s", out)
		}
		if v := apiState(t, h); v.Paused != nil {
			t.Errorf("paused %+v after resume, want none", v.Paused)
		}
		if st := sh(t, dir, "git", "status", "--porcelain"); st != "" {
			t.Errorf("the person's checkout changed:\n%s", st)
		}
	})

	t.Run("T-033 AC-5: a new request with a sentence files an item as factory file does, and it reads filing", func(t *testing.T) {
		root, dir := dashRepo(t)
		s := dashServer(t, dir)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeFiler), 0o755); err != nil {
			t.Fatal(err)
		}
		s.Runner.Claude = fake
		if code, _ := post(t, s.Handler(), "/request", url.Values{"sentence": {" "}}, nil); code != 400 {
			t.Errorf("a blank request: %d, want 400", code)
		}
		code, body := post(t, s.Handler(), "/request", url.Values{"sentence": {"Show the queue on a phone."}}, nil)
		if code != 200 || !strings.Contains(body, "filed T-3") {
			t.Fatalf("request: %d %s", code, body)
		}
		if p, _ := os.ReadFile(filepath.Join(root, "request-prompt.md")); !strings.Contains(string(p), "Show the queue on a phone.") {
			t.Errorf("the filing session's prompt lacks the sentence:\n%s", p)
		}
		if st, _ := apiStateRow(t, s, "T-3"); st != state.Claimed && st != state.Filing {
			t.Errorf("T-3 reads %q, want it filed on its branch", st)
		}
	})
}
