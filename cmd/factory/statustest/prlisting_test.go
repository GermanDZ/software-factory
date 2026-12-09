package statustest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// listingFakeGH is a forge that logs each call to $GH_LOG. Asked for one
// branch (--head <branch>) it prints $GH_DIR/head-<branch with / as _>,
// or [] when there is none; asked for the listing (no --head) it prints
// $GH_DIR/list, or exits 1 when $GH_DIR/list-fails exists.
const listingFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
[ "$1 $2" = "pr list" ] || exit 1
head=""
prev=""
for a in "$@"; do
  [ "$prev" = "--head" ] && head="$a"
  prev="$a"
done
if [ -n "$head" ]; then
  f="$GH_DIR/head-$(echo "$head" | tr / _)"
  if [ -f "$f" ]; then cat "$f"; else echo '[]'; fi
  exit 0
fi
if [ -f "$GH_DIR/list-fails" ]; then echo "fake gh: rate limited" >&2; exit 1; fi
cat "$GH_DIR/list"
`

// listPR is a pull request as gh pr list --json prints it.
type listPR struct {
	Number      int    `json:"number"`
	State       string `json:"state"`
	URL         string `json:"url"`
	Body        string `json:"body"`
	HeadRefOid  string `json:"headRefOid"`
	HeadRefName string `json:"headRefName"`
}

// listed is a clone whose base holds T-1 … T-10 pending and T-11 done,
// each of T-1 … T-10 claimed on a pushed branch fix/T-n-x, and T-11's
// branch fix/T-11-old left behind, pushed before the base made it done.
// A proposed D-1 has its docs/D-1-judge branch pushed. heads are each
// branch's tip; dir is the fake gh's answers.
type listed struct {
	w     string
	heads map[string]string
	dir   string
	log   string
	env   []string
}

const judgeBranch = "docs/D-1-judge"

// judgePR is D-1's open pull request on its judge branch.
func (l *listed) judgePR() listPR {
	return listPR{Number: 99, State: "OPEN", URL: "https://forge.test/pr/99", HeadRefOid: l.heads[judgeBranch], HeadRefName: judgeBranch}
}

func listedBranch(n int) string { return fmt.Sprintf("fix/T-%d-x", n) }

func newListed(t *testing.T) *listed {
	t.Helper()
	its := map[string]string{}
	for n := 1; n <= 11; n++ {
		id := fmt.Sprintf("T-%d", n)
		its[id] = factorytest.ClaimItem(id, "item "+id, "pending", "bug")
	}
	w, _ := factorytest.ClaimRepo(t, "forge: github\njudges: [questions, tests, owner]\ndecisions: docs/decisions\n", its)
	git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, w, args...) }
	l := &listed{w: w, heads: map[string]string{}}
	toolsWrite(t, w, "docs/decisions/D-1.md", "# D-1 — Do the thing\n\n**status**: proposed\n\nText.\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "D-1")
	git("push", "-q", "origin", "main")
	git("switch", "-q", "-c", judgeBranch)
	toolsWrite(t, w, "docs/decisions/judgments/D-1.md", "---\nverdict: accept\n---\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "D-1 judged")
	git("push", "-q", "-u", "origin", judgeBranch)
	l.heads[judgeBranch] = factorytest.ClaimGit(w, "rev-parse", "HEAD")
	git("switch", "-q", "main")
	claim := func(id, branch string) {
		git("switch", "-q", "-c", branch, "main")
		toolsWrite(t, w, "docs/work-items/"+id+".md", factorytest.ClaimItem(id, "item "+id, "in-progress", "bug"), 0o644)
		git("commit", "-qam", "docs("+id+"): claim")
		git("push", "-q", "-u", "origin", branch)
		l.heads[branch] = factorytest.ClaimGit(w, "rev-parse", "HEAD")
		git("switch", "-q", "main")
	}
	for n := 1; n <= 10; n++ {
		claim(fmt.Sprintf("T-%d", n), listedBranch(n))
	}
	claim("T-11", "fix/T-11-old")
	toolsWrite(t, w, "docs/work-items/T-11.md", factorytest.ClaimItem("T-11", "item T-11", "done", "bug"), 0o644)
	git("commit", "-qam", "T-11 done")
	git("push", "-q", "origin", "main")
	l.dir = t.TempDir()
	l.log = filepath.Join(t.TempDir(), "gh.log")
	fake := factorytest.ToolsPathDir(t, map[string]string{"gh": listingFakeGH})
	l.env = []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + l.log, "GH_DIR=" + l.dir}
	return l
}

// open is T-n's open pull request on its branch.
func (l *listed) open(n int) listPR {
	b := listedBranch(n)
	return listPR{Number: n, State: "OPEN", URL: fmt.Sprintf("https://forge.test/pr/%d", n), HeadRefOid: l.heads[b], HeadRefName: b}
}

// others are n pull requests of branches no item claims, newest first.
func others(n int) []listPR {
	prs := make([]listPR, n)
	for i := range prs {
		prs[i] = listPR{Number: 5000 - i, State: "MERGED", URL: fmt.Sprintf("https://forge.test/pr/%d", 5000-i), HeadRefOid: "0000000000000000000000000000000000000000", HeadRefName: fmt.Sprintf("feat/other-%d", i)}
	}
	return prs
}

func (l *listed) write(t *testing.T, name string, prs []listPR) {
	t.Helper()
	if prs == nil {
		prs = []listPR{}
	}
	b, err := json.Marshal(prs)
	if err != nil {
		t.Fatal(err)
	}
	toolsWrite(t, l.dir, name, string(b)+"\n", 0o644)
}

// list makes the listing prs; head makes branch's own answer pr.
func (l *listed) list(t *testing.T, prs []listPR) { l.write(t, "list", prs) }
func (l *listed) head(t *testing.T, branch string, pr listPR) {
	l.write(t, "head-"+strings.ReplaceAll(branch, "/", "_"), []listPR{pr})
}

// calls are the fake gh's logged command lines, and empties the log.
func (l *listed) calls(t *testing.T) []string {
	t.Helper()
	log := strings.TrimSpace(ghCalls(t, l.log))
	if err := os.RemoveAll(l.log); err != nil {
		t.Fatal(err)
	}
	if log == "" {
		return nil
	}
	return strings.Split(log, "\n")
}

func headCalls(calls []string) []string {
	var hs []string
	for _, c := range calls {
		if strings.Contains(c, "--head") {
			hs = append(hs, c)
		}
	}
	return hs
}

func TestStatusListsPullRequestsOnce(t *testing.T) {
	t.Parallel()

	t.Run("T-122 AC-1: factory status on ten pushed item branches runs one forge command for their pull requests and prints the rows the per-branch lookups print", func(t *testing.T) {
		t.Parallel()
		l := newListed(t)
		var mine []listPR
		for n := 10; n >= 1; n-- {
			mine = append(mine, l.open(n))
			l.head(t, listedBranch(n), l.open(n))
		}
		mine = append(mine, l.judgePR())
		l.head(t, judgeBranch, l.judgePR())
		// Per branch: a full listing of other branches covers none of
		// these, so each is asked on its own, as status did before.
		l.list(t, others(1000))
		perBranch := forgeRun(t, l.w, l.env, "status", "--all")
		if hs := headCalls(l.calls(t)); len(hs) < 10 {
			t.Fatalf("the per-branch run asked %d branches on their own, want 10 or more:\n%s", len(hs), strings.Join(hs, "\n"))
		}
		// The listing covers every branch: one command.
		l.list(t, mine)
		once := forgeRun(t, l.w, l.env, "status", "--all")
		calls := l.calls(t)
		if len(calls) != 1 || strings.Contains(calls[0], "--head") || !strings.Contains(calls[0], "pr list") {
			t.Errorf("status ran %d forge commands, want the one listing:\n%s", len(calls), strings.Join(calls, "\n"))
		}
		if once != perBranch {
			t.Errorf("the rows differ from the per-branch lookups'.\nlisting:\n%s\nper branch:\n%s", once, perBranch)
		}
		for n := 1; n <= 10; n++ {
			row := rowOf(once, fmt.Sprintf("T-%d", n))
			if !strings.Contains(row, listedBranch(n)) || !strings.Contains(row, fmt.Sprintf("https://forge.test/pr/%d", n)) || strings.Contains(row, lookupFailed) {
				t.Errorf("T-%d's row does not read its branch and its open pull request:\n%s", n, once)
			}
		}
		if row := rowOf(once, "D-1"); !strings.Contains(row, "https://forge.test/pr/99") || strings.Contains(row, lookupFailed) {
			t.Errorf("D-1's row does not read its judge branch's open pull request:\n%s", once)
		}
		js := forgeRun(t, l.w, l.env, "--json", "status", "--all")
		if calls := l.calls(t); len(calls) != 1 {
			t.Errorf("status --json ran %d forge commands, want 1:\n%s", len(calls), strings.Join(calls, "\n"))
		}
		if !strings.Contains(js, "https://forge.test/pr/7") {
			t.Errorf("status --json lacks T-7's pull request:\n%s", js)
		}
	})

	t.Run("T-122 AC-2: a branch left behind by an item done on the base costs no forge call of its own", func(t *testing.T) {
		t.Parallel()
		l := newListed(t)
		var mine []listPR
		for n := 10; n >= 1; n-- {
			mine = append(mine, l.open(n))
		}
		// The listing is complete (under the bound) and does not hold
		// fix/T-11-old, whose own answer would be an open pull request.
		l.list(t, mine)
		l.head(t, "fix/T-11-old", listPR{Number: 11, State: "OPEN", URL: "https://forge.test/pr/11", HeadRefOid: l.heads["fix/T-11-old"], HeadRefName: "fix/T-11-old"})
		out := forgeRun(t, l.w, l.env, "status", "--all")
		calls := l.calls(t)
		if hs := headCalls(calls); len(hs) != 0 {
			t.Errorf("status asked branches on their own:\n%s", strings.Join(hs, "\n"))
		}
		if len(calls) != 1 {
			t.Errorf("status ran %d forge commands, want the one listing:\n%s", len(calls), strings.Join(calls, "\n"))
		}
		row := rowOf(out, "T-11")
		for _, want := range []string{"done", "stale branch fix/T-11-old"} {
			if !strings.Contains(row, want) {
				t.Errorf("T-11's row lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(row, "pull request was not checked") {
			t.Errorf("the listing answered for fix/T-11-old, yet the row says it was not checked:\n%s", row)
		}
	})

	t.Run("T-122 AC-3: a branch whose merged pull request is older than the newest thousand still reads released, asked on its own", func(t *testing.T) {
		t.Parallel()
		l := newListed(t)
		b := listedBranch(1)
		l.list(t, others(1000))
		l.head(t, b, listPR{Number: 1, State: "MERGED", URL: "https://forge.test/pr/1", HeadRefOid: l.heads[b], HeadRefName: b})
		out := forgeRun(t, l.w, l.env, "status", "--all")
		calls := l.calls(t)
		asked := false
		for _, c := range headCalls(calls) {
			asked = asked || strings.Contains(c, "--head "+b)
		}
		if !asked {
			t.Errorf("status did not ask for %s on its own:\n%s", b, strings.Join(calls, "\n"))
		}
		row := rowOf(out, "T-1")
		if f := strings.Fields(row); len(f) < 2 || f[1] != "ready" {
			t.Errorf("T-1 does not read ready, released by its merged pull request:\n%s", out)
		}
		if strings.Contains(row, b) {
			t.Errorf("T-1's row still names its released branch:\n%s", row)
		}
		if row := rowOf(out, "T-2"); !strings.Contains(row, listedBranch(2)) {
			t.Errorf("T-2, with no pull request, does not read from its branch:\n%s", out)
		}
	})

	t.Run("T-122 AC-4: when the one listing fails every asked branch reads pull request lookup failed and none reads as having no pull request", func(t *testing.T) {
		t.Parallel()
		l := newListed(t)
		for n := 1; n <= 10; n++ {
			l.head(t, listedBranch(n), l.open(n))
		}
		toolsWrite(t, l.dir, "list-fails", "", 0o644)
		out := forgeRun(t, l.w, l.env, "status", "--all")
		calls := l.calls(t)
		if len(calls) != 1 || strings.Contains(calls[0], "--head") {
			t.Errorf("status ran %d forge commands, want the one failed listing and no per-branch retry:\n%s", len(calls), strings.Join(calls, "\n"))
		}
		for n := 1; n <= 10; n++ {
			id := fmt.Sprintf("T-%d", n)
			row := rowOf(out, id)
			if !strings.Contains(row, lookupFailed) {
				t.Errorf("%s's row lacks %q with the forge's error:\n%s", id, lookupFailed, out)
			}
			if f := strings.Fields(row); len(f) < 3 || f[2] != "none" {
				t.Errorf("%s's next is not none, as a branch with no pull request would read:\n%s", id, row)
			}
		}
		if row := rowOf(out, "D-1"); !strings.Contains(row, lookupFailed) {
			t.Errorf("D-1's row lacks %q:\n%s", lookupFailed, out)
		}
		if row := rowOf(out, "T-11"); !strings.Contains(row, "pull request was not checked") {
			t.Errorf("T-11's stale branch does not say its pull request was not checked:\n%s", out)
		}
	})
}
