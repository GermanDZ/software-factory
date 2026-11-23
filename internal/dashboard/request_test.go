package dashboard

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// requestGH is a fake gh: it logs its arguments, opens issue 12 on
// `issue create` and then lists it as open (an OWNER's, labelled factory),
// and answers no comments.
const requestGH = `#!/bin/sh
echo "$*" >> "$REQ_DIR/gh.log"
case "$1 $2" in
"issue create")
  printf '[{"number":12,"title":"Show the queue on a phone.","body":"Show the queue on a phone.","user":{"login":"o"},"author_association":"OWNER","labels":[{"name":"factory"}]}]\n' > "$REQ_DIR/issues.json"
  echo https://github.com/o/r/issues/12 ;;
"api --paginate")
  case "$3" in
  */comments*) echo '[]' ;;
  *) if [ -f "$REQ_DIR/issues.json" ]; then cat "$REQ_DIR/issues.json"; else echo '[]'; fi ;;
  esac ;;
esac
`

// requestFiler files T-3 naming the issue its prompt names.
const requestFiler = `#!/bin/sh
p=$(cat)
printf '%s\n=====\n' "$p" >> ../request-prompts
n=$(printf '%s' "$p" | sed -n 's/.*GitHub issue #\([0-9][0-9]*\)\..*/\1/p' | head -1)
issue=""
[ -n "$n" ] && issue="issue: $n\n"
git fetch -q origin
git worktree add -q --no-track -b docs/T-3-file ../filing origin/main
cd ../filing
printf -- "---\nid: T-3\ntitle: a filed request\nstatus: pending\nkind: chore\npriority: low\nmilestone: M1\n${issue}acceptance: [\"AC-1 works\"]\n---\n" > docs/work-items/T-3.md
git add -A && git -c user.name=f -c user.email=f@example.com commit -qm "docs(T-3): file work item"
git push -q -u origin docs/T-3-file
cd - > /dev/null
git worktree remove ../filing
echo '{"session_id":"f1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"filed T-3"}'
`

func TestDashboardRequestOpensAnIssue(t *testing.T) {
	setup := func(t *testing.T, adapter string) (root, dir string, s *Server) {
		t.Helper()
		root, dir = dashRepo(t)
		write(t, dir, ".claude/factory.yml", adapter)
		sh(t, dir, "git", "commit", "-qam", "chore: adapter")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		bin := filepath.Join(root, "bin")
		write(t, bin, "gh", requestGH)
		write(t, bin, "claude", requestFiler)
		os.Chmod(filepath.Join(bin, "gh"), 0o755)
		os.Chmod(filepath.Join(bin, "claude"), 0o755)
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("REQ_DIR", root)
		t.Setenv("FACTORY_BLOCK_USD", "")
		t.Setenv("FACTORY_WEEKLY_USD", "")
		s = dashServer(t, dir)
		s.Runner.Claude = filepath.Join(bin, "claude")
		return root, dir, s
	}
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }

	t.Run("T-034 AC-5: with the inbox on, a new request opens a GitHub issue with the sentence, links it, files nothing, and the inbox then files that issue", func(t *testing.T) {
		on := strings.Replace(dashAdapter, "forge: none", "forge: github\ninbox: {label: factory}", 1)
		root, _, s := setup(t, on)
		code, body := post(t, s.Handler(), "/request", url.Values{"sentence": {"Show the queue on a phone."}}, nil)
		if code != 200 || !strings.Contains(body, `<a href="https://github.com/o/r/issues/12">`) {
			t.Fatalf("request: %d %s", code, body)
		}
		if log := read(filepath.Join(root, "gh.log")); !strings.Contains(log, "issue create --title Show the queue on a phone. --body-file ") || !strings.Contains(log, "--label factory") {
			t.Errorf("gh was not asked to open the issue with the sentence and the label:\n%s", log)
		}
		if p := read(filepath.Join(root, "request-prompts")); p != "" {
			t.Errorf("the request started a session:\n%s", p)
		}
		lines, err := s.Runner.Inbox(10)
		if err != nil || len(lines) != 1 || lines[0].String() != "#12 T-3 filed" {
			t.Errorf("the inbox after the request: %v %v", lines, err)
		}
		if p := read(filepath.Join(root, "request-prompts")); !strings.Contains(p, "Show the queue on a phone.") {
			t.Errorf("the filing session's prompt lacks the issue:\n%s", p)
		}
	})

	t.Run("T-034 AC-5: with forge none, a new request files the item through factory file and opens no issue", func(t *testing.T) {
		root, _, s := setup(t, strings.Replace(dashAdapter, "forge: none", "forge: none\ninbox: {}", 1))
		code, body := post(t, s.Handler(), "/request", url.Values{"sentence": {"Show the queue on a phone."}}, nil)
		if code != 200 || !strings.Contains(body, "filed T-3") {
			t.Fatalf("request: %d %s", code, body)
		}
		if log := read(filepath.Join(root, "gh.log")); strings.Contains(log, "issue create") {
			t.Errorf("forge none opened an issue:\n%s", log)
		}
	})
}
