package dashboard

import (
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// tryItem is T-5, done, with AC-2 marked as tried by a person (T-037).
const tryItem = "---\nid: T-5\ntitle: item T-5\nstatus: done\nkind: chore\npriority: high\nmilestone: M1\nacceptance:\n  - \"AC-1 works\"\n  - \"AC-2 [tried] drive it and say it feels right\"\n---\n\n# T-5\n"

// tryRepo is steerRepo whose base also holds T-5 done with a marked AC-2.
func tryRepo(t *testing.T) (root, dir, ghLog string) {
	t.Helper()
	root, dir, ghLog = steerRepo(t)
	write(t, dir, "docs/work-items/T-5.md", tryItem)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "T-5 done")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return root, dir, ghLog
}

var (
	factoryOnce sync.Once
	factoryBin  string
	factoryErr  error
)

// factoryBinary builds the real binary once for the package's tests.
func factoryBinary(t *testing.T) string {
	t.Helper()
	factoryOnce.Do(func() {
		d, err := os.MkdirTemp("", "factory-dash-bin-")
		if err != nil {
			factoryErr = err
			return
		}
		factoryBin = filepath.Join(d, "factory")
		if out, err := exec.Command("go", "build", "-o", factoryBin, "../../cmd/factory").CombinedOutput(); err != nil {
			factoryErr = err
			factoryBin = string(out)
		}
	})
	if factoryErr != nil {
		t.Fatalf("go build: %v\n%s", factoryErr, factoryBin)
	}
	return factoryBin
}

// tryState is the try rows of factory status --offline on dir, and the
// evidence the real binary prints for T-5.
func tryState(t *testing.T, dir string) (status, evidence string) {
	t.Helper()
	bin := factoryBinary(t)
	out, err := exec.Command(bin, "--repo", dir, "--offline", "status").CombinedOutput()
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	ev, _ := exec.Command(bin, "--repo", dir, "--offline", "evidence", "T-5").CombinedOutput()
	return string(out), string(ev)
}

// fakeBugFiler files BUG-1 on a pushed docs/BUG-1-file branch whose Why is
// the prompt it was given, as sf-item writes the Why from its input.
const fakeBugFiler = `#!/bin/sh
prompt=$(cat | tr '\n' ' ' | tr -d '"')
git fetch -q origin
git worktree add -q --no-track -b docs/BUG-1-file ../filing origin/main
cd ../filing
printf -- '---\nid: BUG-1\ntitle: a rejected try\nstatus: pending\nkind: bug\npriority: high\nmilestone: M1\nacceptance: ["AC-1 works"]\n---\n\n## Why\n\n%s\n' "$prompt" > docs/work-items/BUG-1.md
git add -A && git -c user.name=f -c user.email=f@example.com commit -qm "docs(BUG-1): file work item"
git push -q -u origin docs/BUG-1-file
cd - > /dev/null
git worktree remove ../filing
echo '{"session_id":"f1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"filed BUG-1"}'
`

func TestDashboardTries(t *testing.T) {
	t.Parallel()
	const line = "AC-2 [tried] drive it and say it feels right"

	t.Run("T-037 AC-6: accepting a marked criterion pushes a branch with tried/AC-n.md accepted and opens its pull request; the queue keeps it until the merge, and evidence then reads accepted by a person", func(t *testing.T) {
		_, dir, ghLog := tryRepo(t)
		s := dashServer(t, dir)
		v := apiState(t, s.Handler())
		var q *Queued
		for i := range v.Queue {
			if v.Queue[i].ID == "T-5" {
				q = &v.Queue[i]
			}
		}
		if q == nil || q.Kind != "try" || q.AC != "AC-2" || q.Criterion != line {
			t.Fatalf("the queue lacks T-5's try: %+v", v.Queue)
		}
		if _, page := get(t, s.Handler(), "/"); !strings.Contains(page, `action="/items/T-5/tried/AC-2/accept"`) || !strings.Contains(page, `action="/items/T-5/tried/AC-2/reject"`) {
			t.Errorf("the page has no accept and reject controls for T-5 AC-2")
		}
		for path, want := range map[string]int{"/items/T-5/tried/AC-1/accept": http.StatusConflict, "/items/T-1/tried/AC-1/accept": http.StatusConflict, "/items/T-5/tried/nope/accept": http.StatusNotFound} {
			if code, body := post(t, s.Handler(), path, nil, nil); code != want {
				t.Errorf("%s: %d %s, want %d", path, code, body, want)
			}
		}
		code, body := post(t, s.Handler(), "/items/T-5/tried/AC-2/accept", url.Values{"sentence": {"it feels right"}}, nil)
		if code != 200 || !strings.Contains(body, `<a href="https://github.com/o/r/pull/7">`) {
			t.Fatalf("accept: %d %s", code, body)
		}
		br := steered(t, dir, "chore/dashboard-try-T-5-AC-2-")
		rec := sh(t, dir, "git", "show", "origin/"+br+":docs/work-items/T-5/tried/AC-2.md")
		for _, want := range []string{"verdict: accepted\n", "by: Pat Owner\n", "date: ", "it feels right"} {
			if !strings.Contains(rec, want) {
				t.Errorf("the record lacks %q:\n%s", want, rec)
			}
		}
		if gh, _ := os.ReadFile(ghLog); !strings.Contains(string(gh), "pr create --head "+br+" --base main") {
			t.Errorf("no pull request opened:\n%s", gh)
		}
		if st, ev := tryState(t, dir); !strings.Contains(st, "try: "+line) || !strings.Contains(ev, "| waiting for a try |") {
			t.Errorf("before the merge, want the try listed and waiting:\n%s\n%s", st, ev)
		}
		merge(t, dir, br)
		st, ev := tryState(t, dir)
		if strings.Contains(st, "try:") {
			t.Errorf("after the merge the try is still listed:\n%s", st)
		}
		if !strings.Contains(ev, "| "+line+" | none | accepted by a person | accepted by a person |") || !strings.Contains(ev, "not run (merged)") {
			t.Errorf("evidence after the merge:\n%s", ev)
		}
		if code, _ := post(t, s.Handler(), "/items/T-5/tried/AC-2/accept", nil, nil); code != http.StatusConflict {
			t.Errorf("a second accept after the record merged: %d, want 409", code)
		}
	})

	t.Run("T-037 AC-6: a record on the base that closes nothing (bad verdict) leaves the try open, shows why on the page, and a new accept replaces it", func(t *testing.T) {
		_, dir, _ := tryRepo(t)
		write(t, dir, "docs/work-items/T-5/tried/AC-2.md", "---\nverdict: acepted\n---\n")
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "a typo")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		s := dashServer(t, dir)
		if _, page := get(t, s.Handler(), "/"); !strings.Contains(page, "closes nothing") {
			t.Errorf("the page does not say why the record closes nothing")
		}
		if code, body := post(t, s.Handler(), "/items/T-5/tried/AC-2/accept", nil, nil); code != 200 {
			t.Fatalf("accept over a record that closes nothing: %d %s, want 200", code, body)
		}
		br := steered(t, dir, "chore/dashboard-try-T-5-AC-2-")
		merge(t, dir, br)
		if st, ev := tryState(t, dir); strings.Contains(st, "try:") || !strings.Contains(ev, "accepted by a person") {
			t.Errorf("after the merge:\n%s\n%s", st, ev)
		}
	})

	t.Run("T-037 AC-7: rejecting a marked criterion with a sentence files a bug through factory file naming the item, the criterion and the sentence, and opens a pull request for tried/AC-n.md rejected naming the bug", func(t *testing.T) {
		root, dir, ghLog := tryRepo(t)
		s := dashServer(t, dir)
		fake := filepath.Join(root, "claude")
		if err := os.WriteFile(fake, []byte(fakeBugFiler), 0o755); err != nil {
			t.Fatal(err)
		}
		s.Runner.Claude = fake
		if code, _ := post(t, s.Handler(), "/items/T-5/tried/AC-2/reject", url.Values{"sentence": {" "}}, nil); code != http.StatusBadRequest {
			t.Errorf("a rejection with no sentence: %d, want 400", code)
		}
		code, body := post(t, s.Handler(), "/items/T-5/tried/AC-2/reject", url.Values{"sentence": {"the wheel drags left"}}, nil)
		if code != 200 || !strings.Contains(body, "filed BUG-1") {
			t.Fatalf("reject: %d %s", code, body)
		}
		bug := sh(t, dir, "git", "show", "origin/docs/BUG-1-file:docs/work-items/BUG-1.md")
		_, why, _ := strings.Cut(bug, "## Why")
		for _, want := range []string{"T-5", "AC-2", "drive it and say it feels right", "the wheel drags left"} {
			if !strings.Contains(why, want) {
				t.Errorf("BUG-1's Why lacks %q:\n%s", want, bug)
			}
		}
		br := steered(t, dir, "chore/dashboard-try-T-5-AC-2-")
		rec := sh(t, dir, "git", "show", "origin/"+br+":docs/work-items/T-5/tried/AC-2.md")
		for _, want := range []string{"verdict: rejected\n", "bug: BUG-1\n", "the wheel drags left"} {
			if !strings.Contains(rec, want) {
				t.Errorf("the record lacks %q:\n%s", want, rec)
			}
		}
		if diff := sh(t, dir, "git", "diff", "--name-only", "origin/main", "origin/"+br); strings.TrimSpace(diff) != "docs/work-items/T-5/tried/AC-2.md" {
			t.Errorf("the record's pull request changes %q, want the record alone", diff)
		}
		if gh, _ := os.ReadFile(ghLog); !strings.Contains(string(gh), "pr create --head "+br+" --base main") {
			t.Errorf("no pull request for the record:\n%s", gh)
		}
		if st, _ := tryState(t, dir); !strings.Contains(st, "try: "+line) {
			t.Errorf("before the merge, want the try listed:\n%s", st)
		}
		merge(t, dir, br)
		st, ev := tryState(t, dir)
		if strings.Contains(st, "try:") || !strings.Contains(ev, "| rejected (BUG-1) |") {
			t.Errorf("after the merge:\n%s\n%s", st, ev)
		}
	})
}
