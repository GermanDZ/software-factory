package statustest

import (
	"os"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// headFakeGH is a forge on which every branch's pull request is in the
// state $PR_STATE names, its head the commit $PR_HEAD names.
const headFakeGH = `#!/bin/sh
case "$1 $2" in
"pr list") echo '[{"number":7,"state":"'"$PR_STATE"'","url":"https://forge.test/pr/7","body":"","headRefOid":"'"$PR_HEAD"'"}]' ;;
"repo view") echo https://forge.test/o/r ;;
*) exit 1 ;;
esac
`

// relItem is T-1's file: a bug, or a feature when kind says so, titled
// title.
func relItem(kind, status, title string) string {
	return "---\nid: T-1\ntitle: \"" + title + "\"\nstatus: " + status + "\nkind: " + kind + "\npriority: high\ndepends_on: []\nacceptance: [\"AC-1 x\"]\n---\n\n# " + title + "\n"
}

// released is a clone whose base holds T-1 and whose branch fix/T-1-r
// held, when its pull request merged, the commit head: the branch's first
// commit, squash-merged into the base so the base does not hold it. The
// plan, when plan is set, is on the base (a stage merged).
type released struct {
	w, branch, head string
	ghDir           string
}

func newReleased(t *testing.T, kind string, plan bool) *released {
	t.Helper()
	its := map[string]string{"T-1": relItem(kind, "pending", "base title")}
	w, _ := factorytest.ClaimRepo(t, "forge: github\njudges: [questions, tests]\n", its)
	git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, w, args...) }
	if plan {
		toolsWrite(t, w, "docs/work-items/T-1/plan.md", "# T-1 plan\n\n## Stages\n\n1. one\n", 0o644)
		git("add", "-A")
		git("commit", "-qm", "docs(T-1): plan")
		git("push", "-q", "origin", "main")
	}
	r := &released{w: w, branch: "fix/T-1-r"}
	git("switch", "-q", "-c", r.branch)
	toolsWrite(t, w, "docs/work-items/T-1.md", relItem(kind, "in-progress", "branch title"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "docs(T-1): claim")
	git("push", "-q", "-u", "origin", r.branch)
	r.head = factorytest.ClaimGit(w, "rev-parse", "HEAD")
	git("switch", "-q", "main")
	// A squash merge of the item's other change: the base moves on and does
	// not hold the branch's head, so only the forge can say it merged.
	toolsWrite(t, w, "docs/work-items/T-1.md", relItem(kind, "pending", "base title"), 0o644)
	toolsWrite(t, w, "b/squashed.txt", "squashed\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "T-1 squashed (#7)")
	git("push", "-q", "origin", "main")
	r.ghDir = factorytest.ToolsPathDir(t, map[string]string{"gh": headFakeGH})
	return r
}

// work commits a source and its test on the branch and pushes it: a commit
// past the pull request's head.
func (r *released) work(t *testing.T) {
	t.Helper()
	git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, r.w, args...) }
	git("switch", "-q", r.branch)
	toolsWrite(t, r.w, "a/one.go", "package a\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "feat(T-1): stage two")
	git("push", "-q", "origin", r.branch)
	git("switch", "-q", "main")
}

func (r *released) env(prState, head string) []string {
	return []string{"PATH=" + r.ghDir + string(os.PathListSeparator) + os.Getenv("PATH"), "PR_STATE=" + prState, "PR_HEAD=" + head}
}

// fields are factory state T-1's row's id and state, and its whole output.
func (r *released) state(t *testing.T, env []string) (string, string) {
	t.Helper()
	out := forgeRun(t, r.w, env, "state", "T-1")
	f := strings.Fields(rowOf(out, "T-1"))
	if len(f) < 2 {
		t.Fatalf("factory state T-1 has no row:\n%s", out)
	}
	return f[1], out
}

func TestReleasedBranch(t *testing.T) {
	t.Parallel()

	for _, prState := range []string{"MERGED", "CLOSED"} {
		t.Run("BUG-036 AC-1: a branch with a commit pushed after its "+strings.ToLower(prState)+" pull request's head reads from the branch, building", func(t *testing.T) {
			t.Parallel()
			r := newReleased(t, "bug", false)
			r.work(t)
			st, out := r.state(t, r.env(prState, r.head))
			if st != "building" {
				t.Errorf("state T-1: want building, read from %s:\n%s", r.branch, out)
			}
			if !strings.Contains(out, r.branch) {
				t.Errorf("state T-1 does not name %s:\n%s", r.branch, out)
			}
			if !strings.Contains(out, "the branch has commits past it") {
				t.Errorf("state T-1 does not say the branch has commits past its pull request:\n%s", out)
			}
		})
	}

	t.Run("BUG-036 AC-1: a branch saying done with a commit past its closed pull request's head reads done, the owner's release; past a merged one's, not done", func(t *testing.T) {
		t.Parallel()
		r := newReleased(t, "bug", false)
		r.work(t)
		git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, r.w, args...) }
		git("switch", "-q", r.branch)
		toolsWrite(t, r.w, "docs/work-items/T-1.md", relItem("bug", "done", "branch title"), 0o644)
		git("commit", "-qam", "docs(T-1): done")
		git("push", "-q", "origin", r.branch)
		git("switch", "-q", "main")
		if st, out := r.state(t, r.env("CLOSED", r.head)); st != "done" {
			t.Errorf("closed: state T-1: want done:\n%s", out)
		}
		st, out := r.state(t, r.env("MERGED", r.head))
		if st == "done" || !strings.Contains(out, "no pull request") {
			t.Errorf("merged: state T-1: want not done, waiting on a pull request:\n%s", out)
		}
	})

	t.Run("BUG-036 AC-2: a branch whose tip is its merged pull request's head reads released: ready after a filing merge", func(t *testing.T) {
		t.Parallel()
		r := newReleased(t, "bug", false)
		st, out := r.state(t, r.env("MERGED", r.head))
		if st != "ready" {
			t.Errorf("state T-1: want ready:\n%s", out)
		}
		if !strings.Contains(out, "merged https://forge.test/pr/7") {
			t.Errorf("state T-1 lacks the merged note:\n%s", out)
		}
	})

	t.Run("BUG-036 AC-2: a branch whose tip is its merged pull request's head reads released: planned after a stage", func(t *testing.T) {
		t.Parallel()
		r := newReleased(t, "feature", true)
		if st, out := r.state(t, r.env("MERGED", r.head)); st != "planned" {
			t.Errorf("state T-1: want planned:\n%s", out)
		}
	})

	t.Run("BUG-036 AC-2: a branch behind its merged pull request's head reads released", func(t *testing.T) {
		t.Parallel()
		r := newReleased(t, "bug", false)
		r.work(t)
		later := factorytest.ClaimGit(r.w, "rev-parse", "origin/"+r.branch)
		factorytest.ToolsGit(t, r.w, "push", "-q", "-f", "origin", r.head+":refs/heads/"+r.branch)
		factorytest.ToolsGit(t, r.w, "branch", "-q", "-D", r.branch)
		if st, out := r.state(t, r.env("MERGED", later)); st != "ready" {
			t.Errorf("state T-1 at the head's parent: want ready:\n%s", out)
		}
	})

	for _, head := range []struct{ name, sha string }{{"no head", ""}, {"a head this clone lacks", strings.Repeat("e", 40)}, {"a head that is not a commit id", "--help"}} {
		t.Run("BUG-036 AC-2: a pull request lookup with "+head.name+" releases the branch, as before", func(t *testing.T) {
			t.Parallel()
			r := newReleased(t, "bug", false)
			r.work(t)
			if st, out := r.state(t, r.env("MERGED", head.sha)); st != "ready" {
				t.Errorf("state T-1: want ready:\n%s", out)
			}
		})
	}

	t.Run("BUG-036 AC-3: factory brief of a released item prints the item as the base holds it, the copy factory state judged", func(t *testing.T) {
		t.Parallel()
		r := newReleased(t, "bug", false)
		env := r.env("MERGED", r.head)
		out := forgeRun(t, r.w, env, "--json", "state", "T-1")
		if !strings.Contains(out, "base title") || strings.Contains(out, "branch title") {
			t.Errorf("state T-1 does not judge the base's copy:\n%s", out)
		}
		b := forgeRun(t, r.w, env, "brief", "T-1", "--step", "build")
		if line := itemHeading(b); !strings.HasSuffix(line, " at `refs/remotes/origin/main`)") {
			t.Errorf("brief T-1 does not read the item at the base:\n%s", b)
		}
		if !strings.Contains(b, "# base title") || strings.Contains(b, "branch title") {
			t.Errorf("brief T-1 prints the released branch's copy:\n%s", b)
		}
	})
}

// itemHeading is the brief's "## The item" line.
func itemHeading(brief string) string {
	for _, l := range strings.Split(brief, "\n") {
		if strings.HasPrefix(l, "## The item (") {
			return l
		}
	}
	return ""
}
