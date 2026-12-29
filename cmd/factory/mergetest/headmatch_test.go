package mergetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// headFakeGH is a forge that behaves as GitHub's merge does (BUG-037).
// pr list prints $GH_DIR/prlist; pr view reports the pull request open,
// mergeable, with no files or checks, at the clone's origin/<branch>, and
// remembers that head ($GH_DIR/viewhead in its place when the test wrote
// one: a push after the clone fetched); factory/gate is success on any sha. pr merge
// merges the head the forge holds, $GH_DIR/forgehead when the test wrote
// one (a push the clone never saw), else the head pr view reported: with
// --match-head-commit naming another sha it refuses, as GitHub does, and
// merges nothing; a merge writes the merged head to $GH_DIR/merged.
const headFakeGH = `#!/bin/sh
echo "$*" >> "$GH_DIR/log"
case "$1 $2" in
"pr list") cat "$GH_DIR/prlist" ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[]}}}}}' ;;
"pr view") h=$(git rev-parse "origin/$3") || exit 1; [ -f "$GH_DIR/viewhead" ] && h=$(cat "$GH_DIR/viewhead"); echo "$h" > "$GH_DIR/viewed"
	printf '{"number":7,"state":"OPEN","isDraft":false,"mergeable":"MERGEABLE","headRefOid":"%s","files":[],"statusCheckRollup":[]}\n' "$h" ;;
"pr merge") held=$(cat "$GH_DIR/viewed")
	[ -f "$GH_DIR/forgehead" ] && held=$(cat "$GH_DIR/forgehead")
	want=; prev=; for a in "$@"; do [ "$prev" = --match-head-commit ] && want="$a"; prev="$a"; done
	if [ -n "$want" ] && [ "$want" != "$held" ]; then echo "GraphQL: Head branch was modified. Review and try the merge again. (mergePullRequest)" >&2; exit 1; fi
	echo "$held" > "$GH_DIR/merged" ;;
"repo view") echo https://forge.test/o/r ;;
*) case "$1" in api) echo '{"statuses":[{"context":"factory/gate","state":"success"}]}' ;; *) exit 1 ;; esac ;;
esac
`

// headForge is headFakeGH's directory and the environment that puts it
// first on PATH, its pull request list holding #7 with body.
func headForge(t *testing.T, body string) (dir string, env []string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": headFakeGH})
	dir = t.TempDir()
	toolsWrite(t, dir, "prlist", `[{"number":7,"state":"OPEN","url":"https://forge.test/pr/7","body":`+jsonString(body)+`,"isDraft":false}]`+"\n", 0o644)
	return dir, []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_DIR=" + dir}
}

// jsonString quotes s for the fake's JSON.
func jsonString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + r.Replace(s) + `"`
}

// headShipped is T-1 shipped under merge self with no rubric (the merge
// judge fixture), on headFakeGH; the pull request's body names the head
// the tests verdict covers, as factory pr writes it.
func headShipped(t *testing.T) (m *factorytest.MergeJudge, dir string, env []string) {
	t.Helper()
	m = factorytest.NewMergeJudge(t, false, "")
	b, err := os.ReadFile(filepath.Join(filepath.Dir(m.Log), "prlist"))
	if err != nil {
		t.Fatal(err)
	}
	d := toolsPathDir(t, map[string]string{"gh": headFakeGH})
	dir = t.TempDir()
	toolsWrite(t, dir, "prlist", string(b), 0o644)
	return m, dir, []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_DIR=" + dir}
}

// headMerged is the head the fake forge merged, "" when it merged none.
func headMerged(dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "merged"))
	return strings.TrimSpace(string(b))
}

// headPushBase pushes one commit onto the origin's main from another
// clone, so the clone w's origin/main is one behind.
func headPushBase(t *testing.T, w string) {
	t.Helper()
	url := claimGit(w, "remote", "get-url", "origin")
	other := filepath.Join(t.TempDir(), "other")
	gitfixture.Clone(t, url, other)
	toolsGit(t, other, "-c", "user.name=Other", "-c", "user.email=other@example.com", "commit", "-q", "--allow-empty", "-m", "the base moves on")
	toolsGit(t, other, "push", "-q", "origin", "HEAD:main")
}

// headOriginTip is the main the repository at url holds, asked from w.
func headOriginTip(t *testing.T, w, url string) string {
	t.Helper()
	cmd := exec.Command("git", "ls-remote", url, "refs/heads/main")
	cmd.Dir = w
	out, err := cmd.Output()
	if err != nil || len(out) < 40 {
		t.Fatalf("ls-remote %s main: %v %q", url, err, out)
	}
	return string(out[:40])
}

// headJudgedRepo is ownerRepo under merge self with forge github, and D-3
// judged accept on a pushed docs/D-3-judge that changes only files under
// docs/decisions/, so the merge tool's own checks let it merge.
func headJudgedRepo(t *testing.T) string {
	t.Helper()
	repo := ownerRepo(t)
	plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), strings.Replace(ownerBase, "forge: none", "forge: github\nmerge: self", 1))
	plugGit(t, repo, "commit", "-qam", "merge self")
	plugGit(t, repo, "push", "-q", "origin", "main")
	blob := claimGit(repo, "rev-parse", "main:docs/decisions/D-3.md")
	plugGit(t, repo, "switch", "-q", "-c", "docs/D-3-judge")
	plugWrite(t, filepath.Join(repo, "docs/decisions/D-3.md"), strings.Replace(ownerDecision, "**status**: proposed", "**status**: accepted", 1))
	plugWrite(t, filepath.Join(repo, "docs/decisions/judgments/D-3.md"), "---\njudge: owner\nverdict: accept\nsha: "+blob+"\n---\n\nIt stands.\n")
	plugGit(t, repo, "add", "-A")
	plugGit(t, repo, "commit", "-qm", "docs(D-3): owner judged")
	plugGit(t, repo, "push", "-q", "-u", "origin", "docs/D-3-judge")
	plugGit(t, repo, "switch", "-q", "main")
	return repo
}

func TestMergeMatchesHead(t *testing.T) {
	t.Parallel()
	t.Run("BUG-037 AC-1: a forge holding a newer head than the one whose factory/gate merge read refuses --match-head-commit, merge says so, exits 0 and nothing is merged", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		head := claimGit(m.W, "rev-parse", "origin/"+m.Branch)
		newer := strings.Repeat("1", 40)
		toolsWrite(t, dir, "forgehead", newer+"\n", 0o644)
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		log := shipRead(t, filepath.Join(dir, "log"))
		if !strings.Contains(log, "pr merge 7 --merge --match-head-commit "+head) {
			t.Errorf("gh pr merge was not given --match-head-commit %s:\n%s", head, log)
		}
		if want := "merge: the forge refused pull request #7 at " + head + "; not merged\n"; code != 0 || out != want {
			t.Errorf("merge exited %d, printed %q, want 0 and %q (stderr %s)", code, out, want, errs)
		}
		if got := headMerged(dir); got != "" {
			t.Errorf("the forge merged %s", got)
		}
	})

	t.Run("BUG-037 AC-1: a pull request whose head is not the branch merge fetched and read the item at is not merged, and no gate status is read for it", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		toolsWrite(t, dir, "viewhead", strings.Repeat("3", 40)+"\n", 0o644)
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if want := "merge: the pull request's head 333333333333 is not refs/remotes/origin/" + m.Branch + "'s; not merged\n"; code != 0 || out != want {
			t.Errorf("merge exited %d, printed %q, want 0 and %q (stderr %s)", code, out, want, errs)
		}
		log := shipRead(t, filepath.Join(dir, "log"))
		if strings.Contains(log, "pr merge") || strings.Contains(log, "/status") || headMerged(dir) != "" {
			t.Errorf("merge read the gate or merged:\n%s", log)
		}
	})

	t.Run("BUG-037 AC-1: a local branch ahead of the pushed one, where the state is read, is not merged at the pushed head", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		pushed := claimGit(m.W, "rev-parse", "origin/"+m.Branch)
		toolsWrite(t, m.WT, "docs/work-items/T-1/later.md", "unpushed\n", 0o644)
		toolsGit(t, m.WT, "add", "-A")
		toolsGit(t, m.WT, "commit", "-qm", "docs(T-1): an unpushed note")
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if code != 0 || !strings.Contains(out, "merge: the pull request's head "+pushed[:12]+" is not ") || !strings.HasSuffix(out, "; not merged\n") {
			t.Errorf("merge exited %d, printed %q, want the head refused (stderr %s)", code, out, errs)
		}
		if got := headMerged(dir); got != "" {
			t.Errorf("the forge merged %s", got)
		}
	})

	t.Run("BUG-037 AC-1: a forge holding the head merge read merges it, as before", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		head := claimGit(m.W, "rev-parse", "origin/"+m.Branch)
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if code != 0 || out != "merge: merged pull request #7 of "+m.Branch+"\n" {
			t.Errorf("merge exited %d:\n%s%s", code, out, errs)
		}
		if got := headMerged(dir); got != head {
			t.Errorf("the forge merged %q, want %s", got, head)
		}
		if log := shipRead(t, filepath.Join(dir, "log")); !strings.Contains(log, "--match-head-commit "+head) || !strings.Contains(log, "/commits/"+head+"/status") {
			t.Errorf("gh pr merge was not given the head whose factory/gate was read:\n%s", log)
		}
	})
}

func TestMergeFetchesBase(t *testing.T) {
	t.Parallel()
	t.Run("BUG-037 AC-2: with the origin's base one commit past the clone's and the gate run on the older tip, merge fetches first, says the gate ran 1 commits behind, exits 0 and merges nothing", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		before := claimGit(m.W, "rev-parse", "origin/main")
		headPushBase(t, m.W)
		if claimGit(m.W, "rev-parse", "origin/main") != before {
			t.Fatal("the clone's origin/main moved before merge ran")
		}
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if want := "merge: the gate ran 1 commits behind the base; not merged\n"; code != 0 || out != want {
			t.Errorf("merge exited %d, printed %q, want 0 and %q (stderr %s)", code, out, want, errs)
		}
		if got := headMerged(dir); got != "" {
			t.Errorf("the forge merged %s", got)
		}
		if log := shipRead(t, filepath.Join(dir, "log")); strings.Contains(log, "pr merge") {
			t.Errorf("gh pr merge was called:\n%s", log)
		}
	})

	t.Run("BUG-037 AC-3: under a forge, a failed fetch of the base stops merge with the fetch's error before it reads the state, and nothing is merged", func(t *testing.T) {
		t.Parallel()
		m, dir, env := headShipped(t)
		gone := filepath.Join(t.TempDir(), "gone")
		toolsGit(t, m.W, "remote", "set-url", "origin", gone)
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if code == 0 || !strings.Contains(errs, "git fetch") || !strings.Contains(errs, gone) {
			t.Errorf("merge exited %d, want non-zero with the fetch's error:\n%s%s", code, out, errs)
		}
		if got := headMerged(dir); got != "" {
			t.Errorf("the forge merged %s", got)
		}
		// The command's own lookup of the item (pr list) runs before the
		// tool; the tool asks the forge nothing once its fetch fails.
		if log, _ := os.ReadFile(filepath.Join(dir, "log")); strings.Contains(string(log), "pr view") || strings.Contains(string(log), "/status") || strings.Contains(string(log), "pr merge") {
			t.Errorf("merge read the pull request after its fetch failed:\n%s", log)
		}
	})

	t.Run("BUG-037 AC-3: under forge none, a failed fetch of the base stops merge with the fetch's error before it fast-forwards", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := shipPRRepoFiles(t, "true", "forge: none\nmerge: self\njudges: []\n", nil, nil)
		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		toolsGit(t, wt, "push", "-q", "origin", branch)
		origin := claimGit(w, "remote", "get-url", "origin")
		before := headOriginTip(t, w, origin)
		// Fetches fail, pushes still reach the origin: only a fetch first
		// keeps the fast-forward from happening.
		gone := filepath.Join(t.TempDir(), "gone")
		toolsGit(t, w, "remote", "set-url", "origin", gone)
		toolsGit(t, w, "remote", "set-url", "--push", "origin", origin)
		out, errs, code := shipRun(t, w, nil, "merge", "T-1")
		if code == 0 || !strings.Contains(errs, "git fetch") || !strings.Contains(errs, gone) {
			t.Errorf("merge exited %d, want non-zero with the fetch's error:\n%s%s", code, out, errs)
		}
		if after := headOriginTip(t, w, origin); after != before {
			t.Errorf("the origin's main moved from %s to %s: merge fast-forwarded", before, after)
		}
	})
}

func TestMergeDecisionMatchesHead(t *testing.T) {
	t.Parallel()
	t.Run("BUG-037 AC-4: a decision's pull request is merged with --match-head-commit the head merge compared to the clone's ref; a forge holding a newer head refuses and nothing is merged", func(t *testing.T) {
		t.Parallel()
		repo := headJudgedRepo(t)
		dir, env := headForge(t, "")
		head := claimGit(repo, "rev-parse", "origin/docs/D-3-judge")
		toolsWrite(t, dir, "forgehead", strings.Repeat("2", 40)+"\n", 0o644)
		out, errs, code := shipRun(t, repo, env, "merge", "D-3")
		if log := shipRead(t, filepath.Join(dir, "log")); !strings.Contains(log, "pr merge 7 --merge --match-head-commit "+head) {
			t.Errorf("gh pr merge was not given --match-head-commit %s:\n%s", head, log)
		}
		if want := "merge: the forge refused pull request #7 at " + head + "; not merged\n"; code != 0 || out != want {
			t.Errorf("merge exited %d, printed %q, want 0 and %q (stderr %s)", code, out, want, errs)
		}
		if got := headMerged(dir); got != "" {
			t.Errorf("the forge merged %s", got)
		}
	})

	t.Run("BUG-037 AC-4: a forge holding the head merge compared merges the decision's pull request", func(t *testing.T) {
		t.Parallel()
		repo := headJudgedRepo(t)
		dir, env := headForge(t, "")
		head := claimGit(repo, "rev-parse", "origin/docs/D-3-judge")
		out, errs, code := shipRun(t, repo, env, "merge", "D-3")
		if code != 0 || !strings.Contains(out, "merge: merged pull request #7") || headMerged(dir) != head {
			t.Errorf("merge exited %d, merged %q (want %s):\n%s%s", code, headMerged(dir), head, out, errs)
		}
	})
}
