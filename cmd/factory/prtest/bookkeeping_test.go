package prtest

import (
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// bkAdapter is the adapter line T-042's fixtures add.
const bkAdapter = "bookkeeping: [docs/progress.md]\n"

// bkRepo is shipPRRepo, a claimed T-1 judged pass with a passing gate,
// whose base holds docs/progress.md, under the given adapter lines.
func bkRepo(t *testing.T, extra string) (w, wt string) {
	t.Helper()
	w, wt, _ = shipPRRepoFiles(t, "true", extra, map[string]string{"docs/progress.md": "# Progress\n\nT-1 in-progress\n"}, nil)
	return w, wt
}

// bkCommit writes the files given in the worktree and commits them.
func bkCommit(t *testing.T, wt, msg string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		toolsWrite(t, wt, p, c, 0o644)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", msg)
}

// bkDone is T-1's file with status: done, as studiolo's done tool commits it.
func bkDone(t *testing.T, wt string) string {
	t.Helper()
	return strings.Replace(shipRead(t, wt+"/docs/work-items/T-1.md"), "status: in-progress", "status: done", 1)
}

// bkState is T-1's state from factory state and from factory status, both
// --json, read online against the fake gh (no pull request yet), so a
// branch's status: done does not end derivation as it would offline.
func bkState(t *testing.T, w string) (state, status factorytest.St) {
	t.Helper()
	env, _, _ := shipGH(t)
	out, errs, code := shipRun(t, w, env, "--json", "state", "T-1")
	if code != 0 {
		t.Fatalf("factory state T-1 exited %d:\n%s%s", code, out, errs)
	}
	state = states(t, out)["T-1"]
	out, errs, code = shipRun(t, w, env, "--json", "status")
	if code != 0 {
		t.Fatalf("factory status exited %d:\n%s%s", code, out, errs)
	}
	return state, states(t, out)["T-1"]
}

func stale(s factorytest.St) bool {
	return slices.ContainsFunc(s.Notes, func(n string) bool { return strings.Contains(n, "the tests verdict is stale") })
}

func TestBookkeepingVerdict(t *testing.T) {
	t.Parallel()

	t.Run("T-042 AC-1: with bookkeeping docs/progress.md, a done commit changing it and the item's file keeps the tests verdict current, reads verified, and pr after the gate opens ready naming no unjudged commit", func(t *testing.T) {
		w, wt := bkRepo(t, bkAdapter)
		bkCommit(t, wt, "docs(T-1): done", map[string]string{
			"docs/progress.md":       "# Progress\n\nT-1 done\n",
			"docs/work-items/T-1.md": bkDone(t, wt),
		})
		done := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		for i, got := range func() []factorytest.St { a, b := bkState(t, w); return []factorytest.St{a, b} }() {
			if got.State != "verified" || got.Next != "sf-ship" || stale(got) {
				t.Fatalf("command %d: after a bookkeeping done commit T-1 reads %+v, want verified, next sf-ship", i, got)
			}
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || strings.Contains(calls, "--draft") || strings.Contains(calls, "pr ready --undo") {
			t.Errorf("a bookkeeping done commit did not open the pull request ready:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		_, sec, _ := strings.Cut(body, "## Tests judge\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if !strings.Contains(sec, "It covers the pushed head") || !strings.Contains(sec, "outside docs/work-items and the bookkeeping paths, the branch's own change is the one judged") {
			t.Errorf("the Tests judge section does not say the verdict covers the pushed head outside items_dir and the bookkeeping paths:\n%s", sec)
		}
		if l := shipNotCheckedJudge(body); l != "" {
			t.Errorf("Not checked names the tests verdict after a bookkeeping commit: %s", l)
		}
		// The head is labelled by the done commit, its last outside items_dir
		// (D-024 §2); no Not checked line names it.
		_, nc, _ := strings.Cut(body, "## Not checked\n")
		if strings.Contains(nc, done) {
			t.Errorf("Not checked names the done commit %s:\n%s", done, nc)
		}
	})

	t.Run("T-042 AC-3: with bookkeeping, a commit changing docs/progress.md and another file outside items_dir makes the tests verdict stale, built, next sf-judge-tests", func(t *testing.T) {
		w, wt := bkRepo(t, bkAdapter)
		bkCommit(t, wt, "progress and code", map[string]string{
			"docs/progress.md": "# Progress\n\nT-1 done\n",
			"a/code.txt":       "code\n",
		})
		a, b := bkState(t, w)
		for i, got := range []factorytest.St{a, b} {
			if got.State != "built" || got.Next != "sf-judge-tests" || !stale(got) {
				t.Errorf("command %d: T-1 reads %+v, want built with a stale verdict", i, got)
			}
		}
		// pr names that commit as unjudged and drafts.
		own := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(shipRead(t, logFile), "--draft") {
			t.Errorf("a stale verdict did not open a draft")
		}
		if l := shipNotCheckedJudge(shipRead(t, bodyFile)); !strings.Contains(l, own+" progress and code") || !strings.Contains(l, "outside docs/work-items and the bookkeeping paths") {
			t.Errorf("Not checked does not name %s as outside items_dir and the bookkeeping paths: %s", own, l)
		}
	})

	t.Run("T-042 AC-4: with no bookkeeping in the adapter, a commit changing only docs/progress.md makes a passing verdict stale, built, next sf-judge-tests", func(t *testing.T) {
		w, wt := bkRepo(t, "")
		bkCommit(t, wt, "progress", map[string]string{"docs/progress.md": "# Progress\n\nT-1 done\n"})
		a, b := bkState(t, w)
		for i, got := range []factorytest.St{a, b} {
			if got.State != "built" || got.Next != "sf-judge-tests" || !stale(got) {
				t.Errorf("command %d: T-1 reads %+v, want built with a stale verdict", i, got)
			}
		}
		own := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		l := shipNotCheckedJudge(shipRead(t, bodyFile))
		if !strings.Contains(l, "the branch's own commits outside docs/work-items the judge never saw: "+own+" progress") {
			t.Errorf("with no bookkeeping, Not checked does not read as before: %s", l)
		}
	})
}

func TestBookkeepingWork(t *testing.T) {
	t.Parallel()

	t.Run("T-042 AC-2: with bookkeeping, a claimed item whose branch changes only docs/progress.md reads claimed, and building once it changes another file outside items_dir", func(t *testing.T) {
		w, _ := factorytest.ClaimRepo(t, bkAdapter, map[string]string{
			"T-1": claimItem("T-1", "Ship it", "pending", "feature"),
		})
		toolsWrite(t, w, "docs/progress.md", "# Progress\n", 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "progress")
		toolsGit(t, w, "push", "-q", "origin", "main")
		if out, errs, err := factorytest.ToolsRun(factorytest.Bin, w, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		wt := w + "/../w-worktrees/T-1"
		read := func() factorytest.St {
			t.Helper()
			return states(t, factory(t, w, "--json", "status"))["T-1"]
		}
		if got := read(); got.State != "claimed" {
			t.Fatalf("right after the claim T-1 reads %+v, want claimed", got)
		}
		bkCommit(t, wt, "progress 1", map[string]string{"docs/progress.md": "# Progress\n\nT-1 in-progress\n"})
		bkCommit(t, wt, "progress 2", map[string]string{"docs/progress.md": "# Progress\n\nT-1 still in-progress\n"})
		if got := read(); got.State != "claimed" {
			t.Errorf("with only bookkeeping commits T-1 reads %+v, want claimed", got)
		}
		bkCommit(t, wt, "code", map[string]string{"a/code.txt": "code\n"})
		if got := read(); got.State != "building" {
			t.Errorf("with a file outside items_dir and the list T-1 reads %+v, want building", got)
		}
	})
}
