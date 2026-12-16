package prtest

import (
	"strings"
	"testing"
)

func TestItemFileShip(t *testing.T) {
	t.Parallel()
	t.Run("T-141 AC-2: claim, gate, evidence, pr and done run on an item whose file is <ID>-<slug>.md, and done commits status: done to that file, adding no <ID>.md", func(t *testing.T) {
		t.Parallel()
		const slug = "docs/work-items/T-1-ship-it.md"
		// The fixture renames T-1.md on main before it runs factory claim
		// and factory gate through the real commands.
		w, wt, branch := shipPRRepoFiles(t, "true", "", map[string]string{
			"docs/work-items/T-1.md": "",
			slug:                     claimItem("T-1", "Ship it", "pending", "feature"),
		}, nil)
		claim := claimGit(wt, "log", "--format=%H", "--grep=docs(T-1): claim", "-1", branch)
		if claim == "" {
			t.Fatalf("no claim commit on %s:\n%s", branch, claimGit(wt, "log", "--oneline", branch))
		}
		if files := claimGit(wt, "show", "--format=", "--name-only", claim); files != slug {
			t.Errorf("the claim commit changes %q, want %s alone", files, slug)
		}
		env, logFile, _ := shipGH(t)
		for _, args := range [][]string{{"--offline", "evidence", "T-1"}, {"--offline", "done", "T-1"}, {"--offline", "gate", "T-1"}, {"--offline", "pr", "T-1"}} {
			if out, errs, code := shipRun(t, w, env, args...); code != 0 {
				t.Fatalf("factory %s exited %d:\n%s%s", strings.Join(args, " "), code, out, errs)
			}
		}
		done := claimGit(wt, "log", "--format=%H", "--grep=docs(T-1): done", "-1", branch)
		if done == "" {
			t.Fatalf("no done commit on %s", branch)
		}
		if files := claimGit(wt, "show", "--format=", "--name-only", done); files != slug {
			t.Errorf("the done commit changes %q, want %s alone", files, slug)
		}
		if s := claimGit(wt, "show", branch+":"+slug); !strings.Contains(s, "\nstatus: done\n") {
			t.Errorf("%s on %s does not read status: done:\n%s", slug, branch, s)
		}
		if tree := claimGit(wt, "ls-tree", "--name-only", branch, "docs/work-items/"); strings.Contains(tree, "docs/work-items/T-1.md") {
			t.Errorf("%s holds docs/work-items/T-1.md:\n%s", branch, tree)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") {
			t.Errorf("factory pr did not create the pull request:\n%s", calls)
		}
	})
}
