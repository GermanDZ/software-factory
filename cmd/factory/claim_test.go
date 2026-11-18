package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// The helpers here are prefixed claim*, so they sit beside the other test
// files' without clashing; they reuse toolsGit, toolsWrite, toolsRead and
// toolsRun, and main_test.go's factory and states.

// claimItem is a work item file.
func claimItem(id, title, status, kind string) string {
	return "---\nid: " + id + "\ntitle: \"" + title + "\"\nstatus: " + status + "\nkind: " + kind + "\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# " + id + "\n"
}

// claimRepo is a bare origin and two clones of it, w and v. origin/main
// holds the adapter (with the tools: map given) and the items given.
func claimRepo(t *testing.T, toolsYAML string, its map[string]string) (w, v string) {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "o.git")
	w, v = filepath.Join(root, "w"), filepath.Join(root, "v")
	toolsGit(t, root, "init", "-q", "--bare", "-b", "main", origin)
	toolsGit(t, root, "clone", "-q", origin, w)
	for _, d := range []string{w} {
		toolsGit(t, d, "config", "user.email", "t@example.com")
		toolsGit(t, d, "config", "user.name", "t")
	}
	toolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+toolsYAML, 0o644)
	for id, body := range its {
		toolsWrite(t, w, "docs/work-items/"+id+".md", body, 0o644)
	}
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "init")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, root, "clone", "-q", origin, v)
	toolsGit(t, v, "config", "user.email", "v@example.com")
	toolsGit(t, v, "config", "user.name", "v")
	return w, v
}

// claimGit is git's trimmed stdout in dir, or "" when git fails.
func claimGit(dir string, args ...string) string {
	out, _, err := toolsRun("git", dir, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// claimCheckout is what a claim must leave alone in the main checkout:
// HEAD, its branch and git status.
func claimCheckout(dir string) string {
	return claimGit(dir, "rev-parse", "HEAD") + "|" + claimGit(dir, "symbolic-ref", "-q", "HEAD") + "|" + claimGit(dir, "status", "--porcelain", "--untracked-files=all")
}

// claimWorktrees is the number of worktrees git lists for dir's repository.
func claimWorktrees(dir string) int {
	return strings.Count(claimGit(dir, "worktree", "list", "--porcelain"), "worktree ")
}

// claimSame reports whether two paths are the same directory.
func claimSame(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ra == rb
}

// claimRegistered reports whether wt is a worktree git lists for dir.
func claimRegistered(dir, wt string) bool {
	for _, l := range strings.Split(claimGit(dir, "worktree", "list", "--porcelain"), "\n") {
		if p, ok := strings.CutPrefix(l, "worktree "); ok && claimSame(p, wt) {
			return true
		}
	}
	return false
}

func TestClaim(t *testing.T) {
	t.Parallel()
	t.Run("T-012 AC-1: claim makes the branch from the base with the kind's type, sets in-progress, commits, pushes and adds the worktree; run again it changes nothing", func(t *testing.T) {
		w, v := claimRepo(t, "", map[string]string{
			"T-1":   claimItem("T-1", "Add a Thing, now!", "pending", "feature"),
			"BUG-2": claimItem("BUG-2", "It -- breaks; badly", "pending", "bug"),
			"T-3":   claimItem("T-3", "Finished", "done", "feature"),
			"T-4":   claimItem("T-4", "Look around", "pending", "spike"),
			"T-5":   claimItem("T-5", "From the runner's worktree", "pending", "feature"),
			"T-6":   claimItem("T-6", "Elsewhere", "pending", "feature"),
			"T-7":   claimItem("T-7", "Interrupted", "pending", "feature"),
		})
		worktrees := filepath.Join(filepath.Dir(w), "w-worktrees")
		before := claimCheckout(w)
		main := claimGit(w, "rev-parse", "origin/main")

		// A feature: feat/, the slug from the title.
		out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1")
		if err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		const b1 = "feat/T-1-add-a-thing-now"
		wt := filepath.Join(worktrees, "T-1")
		sha := claimGit(w, "ls-remote", "origin", "refs/heads/"+b1)
		if sha == "" {
			t.Fatalf("origin has no %s after claim:\n%s%s\nremote: %s", b1, out, errs, claimGit(w, "ls-remote", "origin"))
		}
		sha = strings.Fields(sha)[0]
		if n := claimGit(w, "rev-list", "--count", main+".."+sha); n != "1" {
			t.Errorf("the claim is %s commits beyond main, want 1", n)
		}
		if files := claimGit(w, "diff", "--name-only", main, sha); files != "docs/work-items/T-1.md" {
			t.Errorf("the claim commit touches %q, want only the item", files)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", sha); msg != "docs(T-1): claim" {
			t.Errorf("the claim commit reads %q", msg)
		}
		if body := claimGit(w, "show", sha+":docs/work-items/T-1.md"); !strings.Contains(body, "\nstatus: in-progress\n") || strings.Count(body, "status:") != 1 {
			t.Errorf("the pushed item reads:\n%s", body)
		}
		if !claimRegistered(w, wt) {
			t.Errorf("%s is not a registered worktree:\n%s", wt, claimGit(w, "worktree", "list"))
		}
		if br := claimGit(wt, "symbolic-ref", "--short", "HEAD"); br != b1 {
			t.Errorf("the worktree is on %q, want %s", br, b1)
		}
		if up := claimGit(wt, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/"+b1 {
			t.Errorf("the branch tracks %q, want origin/%s", up, b1)
		}
		if !strings.Contains(out, b1) || !strings.Contains(out, wt) || !strings.Contains(out, "claimed") {
			t.Errorf("claim does not say what it did:\n%s", out)
		}
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "claimed" {
			t.Errorf("factory state T-1 reads %+v, want claimed", got)
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("claim touched the main checkout: %q, was %q", after, before)
		}

		// Again, from this clone and from another: it reports, changes nothing.
		count := claimWorktrees(w)
		for _, d := range []string{w, v} {
			out, errs, err := toolsRun(bin, d, "--offline", "claim", "T-1")
			if err != nil {
				t.Fatalf("factory claim T-1 again in %s: %v\n%s%s", d, err, out, errs)
			}
			if !strings.Contains(out, "claimed: "+b1) {
				t.Errorf("claim run again in %s does not name the branch:\n%s", d, out)
			}
		}
		if again := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+b1))[0]; again != sha {
			t.Errorf("claim run again moved %s from %s to %s", b1, sha, again)
		}
		if n := claimGit(w, "rev-list", "--count", main+".."+b1); n != "1" {
			t.Errorf("after claim run again the branch is %s commits beyond main", n)
		}
		if claimWorktrees(w) != count || claimWorktrees(v) != 1 {
			t.Errorf("claim run again added a worktree: %d, %d", claimWorktrees(w), claimWorktrees(v))
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(v), "v-worktrees")); err == nil {
			t.Error("claim in the second clone made a worktree for a claimed item")
		}

		// A bug: fix/.
		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "BUG-2"); err != nil {
			t.Fatalf("factory claim BUG-2: %v\n%s%s", err, out, errs)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/fix/BUG-2-it-breaks-badly") == "" {
			t.Errorf("a bug is not claimed as fix/BUG-2-it-breaks-badly: %s", claimGit(w, "ls-remote", "origin"))
		}

		// From the runner's detached worktree, as the working directory:
		// the branch lands in it, with no -worktrees/ nesting.
		wt5 := filepath.Join(worktrees, "T-5")
		toolsGit(t, w, "worktree", "add", "-q", "--detach", wt5, "origin/main")
		if out, errs, err := toolsRun(bin, wt5, "--offline", "claim", "T-5"); err != nil {
			t.Fatalf("factory claim T-5 in its detached worktree: %v\n%s%s", err, out, errs)
		}
		const b5 = "feat/T-5-from-the-runner-s-worktree"
		if br := claimGit(wt5, "symbolic-ref", "--short", "HEAD"); br != b5 {
			t.Errorf("the detached worktree is on %q, want %s", br, b5)
		}
		if up := claimGit(wt5, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/"+b5 {
			t.Errorf("%s tracks %q", b5, up)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+b5) == "" {
			t.Errorf("%s was not pushed", b5)
		}
		if _, err := os.Stat(wt5 + "-worktrees"); err == nil {
			t.Errorf("claim run from a worktree nested one: %s-worktrees", wt5)
		}

		// A worktree on another branch is not claim's to switch.
		wt6 := filepath.Join(worktrees, "T-6")
		toolsGit(t, w, "worktree", "add", "-q", "-b", "elsewhere", wt6, "origin/main")
		if _, errs, err := toolsRun(bin, w, "--offline", "claim", "T-6"); err == nil || !strings.Contains(errs, "elsewhere") {
			t.Errorf("claim switched a worktree on another branch: %v %q", err, errs)
		}
		if br := claimGit(wt6, "symbolic-ref", "--short", "HEAD"); br != "elsewhere" {
			t.Errorf("the worktree on elsewhere is now on %q", br)
		}

		// An interrupted claim, a local branch never pushed, is pushed.
		const b7 = "feat/T-7-interrupted"
		toolsGit(t, w, "branch", "--no-track", b7, "origin/main")
		out, errs, err = toolsRun(bin, w, "--offline", "claim", "T-7")
		if err != nil || !strings.Contains(out, "claimed: "+b7) {
			t.Errorf("claim of an unpushed branch: %v\n%s%s", err, out, errs)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+b7) == "" {
			t.Errorf("the local-only %s was not pushed", b7)
		}

		// A done item and a kind with no branch type: exit 1, no ref, no worktree.
		for id, want := range map[string]string{"T-3": "done", "T-4": "spike"} {
			_, errs, err := toolsRun(bin, w, "--offline", "claim", id)
			if err == nil || !strings.Contains(errs, want) {
				t.Errorf("claim %s: %v %q", id, err, errs)
			}
			if refs := claimGit(w, "for-each-ref", "--format=%(refname)"); strings.Contains(refs, id+"-") {
				t.Errorf("claim %s left a ref: %s", id, refs)
			}
			if remote := claimGit(w, "ls-remote", "origin"); strings.Contains(remote, id+"-") {
				t.Errorf("claim %s pushed: %s", id, remote)
			}
			if _, err := os.Stat(filepath.Join(worktrees, id)); err == nil {
				t.Errorf("claim %s made a worktree", id)
			}
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("claim touched the main checkout: %q, was %q", after, before)
		}
	})

	t.Run("T-012 AC-4: done sets status done on the item's branch and commits, and refuses outside the item's worktree", func(t *testing.T) {
		w, _ := claimRepo(t, "", map[string]string{
			"T-1": claimItem("T-1", "Finish me", "pending", "feature"),
			"T-2": claimItem("T-2", "Dirty", "pending", "feature"),
			"T-3": claimItem("T-3", "Gone", "pending", "feature"),
			"T-4": claimItem("T-4", "Unclaimed", "pending", "feature"),
		})
		worktrees := filepath.Join(filepath.Dir(w), "w-worktrees")
		for _, id := range []string{"T-1", "T-2", "T-3"} {
			if out, errs, err := toolsRun(bin, w, "--offline", "claim", id); err != nil {
				t.Fatalf("factory claim %s: %v\n%s%s", id, err, out, errs)
			}
		}
		before := claimCheckout(w)
		const b1 = "feat/T-1-finish-me"
		claimed := claimGit(w, "rev-parse", b1)
		pushed := claimGit(w, "rev-parse", "origin/"+b1)

		out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1")
		if err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		tip := claimGit(w, "rev-parse", b1)
		if n := claimGit(w, "rev-list", "--count", claimed+".."+tip); n != "1" {
			t.Errorf("done added %s commits to %s, want 1", n, b1)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", tip); msg != "docs(T-1): done" {
			t.Errorf("the done commit reads %q", msg)
		}
		if files := claimGit(w, "diff", "--name-only", claimed, tip); files != "docs/work-items/T-1.md" {
			t.Errorf("the done commit touches %q, want only the item", files)
		}
		if body := claimGit(w, "show", b1+":docs/work-items/T-1.md"); !strings.Contains(body, "\nstatus: done\n") || strings.Count(body, "status:") != 1 {
			t.Errorf("the item on %s reads:\n%s", b1, body)
		}
		if st := claimGit(filepath.Join(worktrees, "T-1"), "status", "--porcelain"); st != "" {
			t.Errorf("done left the worktree dirty: %q", st)
		}
		if now := claimGit(w, "ls-remote", "origin", "refs/heads/"+b1); !strings.HasPrefix(now, pushed) {
			t.Errorf("done pushed: origin's %s is %q, was %s", b1, now, pushed)
		}
		if !strings.Contains(out, "done") || !strings.Contains(out, b1) {
			t.Errorf("done does not say what it did:\n%s", out)
		}

		// Again: it says so and commits nothing.
		out, errs, err = toolsRun(bin, w, "--offline", "done", "T-1")
		if err != nil || !strings.Contains(out, "already") {
			t.Errorf("done run again: %v\n%s%s", err, out, errs)
		}
		if again := claimGit(w, "rev-parse", b1); again != tip {
			t.Errorf("done run again moved %s to %s", b1, again)
		}

		refuse := func(id, why, want string, branches ...string) {
			t.Helper()
			tips := map[string]string{}
			for _, b := range branches {
				tips[b] = claimGit(w, "rev-parse", b)
			}
			_, errs, err := toolsRun(bin, w, "--offline", "done", id)
			if err == nil || !strings.Contains(errs, want) {
				t.Errorf("done %s %s: %v %q, want exit 1 naming %q", id, why, err, errs, want)
			}
			for b, sha := range tips {
				if now := claimGit(w, "rev-parse", b); now != sha {
					t.Errorf("done %s %s moved %s from %s to %s", id, why, b, sha, now)
				}
			}
		}

		// The item file has changes not committed.
		const b2 = "feat/T-2-dirty"
		wt2 := filepath.Join(worktrees, "T-2")
		toolsWrite(t, wt2, "docs/work-items/T-2.md", claimItem("T-2", "Dirty", "in-progress", "feature")+"edited\n", 0o644)
		refuse("T-2", "with the item edited", "uncommitted", b2)
		toolsGit(t, wt2, "checkout", "--", "docs/work-items/T-2.md")

		// The worktree is on another branch.
		toolsGit(t, wt2, "switch", "-q", "-c", "other")
		refuse("T-2", "with the worktree on another branch", "other", b2, "other")
		if body := claimGit(w, "show", b2+":docs/work-items/T-2.md"); !strings.Contains(body, "status: in-progress") {
			t.Errorf("%s's item changed:\n%s", b2, body)
		}

		// The worktree was removed, then stands in as a plain directory.
		const b3 = "feat/T-3-gone"
		wt3 := filepath.Join(worktrees, "T-3")
		toolsGit(t, w, "worktree", "remove", wt3)
		refuse("T-3", "with no worktree", "no worktree", b3)
		toolsWrite(t, wt3, "docs/work-items/T-3.md", claimItem("T-3", "Gone", "in-progress", "feature"), 0o644)
		refuse("T-3", "in a directory git has not registered", "not a worktree", b3)
		if body := toolsRead(t, filepath.Join(wt3, "docs/work-items/T-3.md")); strings.Contains(body, "status: done") {
			t.Errorf("done wrote into an unregistered directory:\n%s", body)
		}

		// No branch claims the item.
		refuse("T-4", "unclaimed", "no branch claims")

		if after := claimCheckout(w); after != before {
			t.Errorf("done touched the main checkout: %q, was %q", after, before)
		}
	})

	t.Run("a clone that loses the claim race keeps no branch or worktree, and is told who holds the claim", func(t *testing.T) {
		w, v := claimRepo(t, "", map[string]string{"T-2": claimItem("T-2", "Raced", "pending", "feature")})
		const b = "feat/T-2-raced"
		// v's push runs w's claim first, as if w had pushed a moment earlier.
		hook := "#!/bin/sh\nunset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_PREFIX\ncd '" + w + "' && '" + bin + "' --offline claim T-2 >/dev/null 2>&1\nexit 0\n"
		toolsWrite(t, v, ".git/hooks/pre-push", hook, 0o755)
		_, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err == nil || !strings.Contains(errs, "refused") {
			t.Fatalf("v's claim after w's: %v %q, want the push refused", err, errs)
		}
		if os.Remove(filepath.Join(v, ".git/hooks/pre-push")) != nil {
			t.Fatal("removing the hook")
		}
		if claimGit(v, "rev-parse", "--verify", "-q", "refs/heads/"+b) != "" {
			t.Errorf("v kept its own %s after the refused push", b)
		}
		vwt := filepath.Join(filepath.Dir(v), "v-worktrees", "T-2")
		if _, err := os.Stat(vwt); err == nil || claimWorktrees(v) != 1 {
			t.Errorf("v kept a worktree after the refused push: %d", claimWorktrees(v))
		}
		if got, want := claimGit(v, "ls-remote", "origin", "refs/heads/"+b), claimGit(w, "rev-parse", b); !strings.HasPrefix(got, want) {
			t.Errorf("origin's %s is %q, want w's %s", b, got, want)
		}
		out, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2")
		if err != nil || !strings.Contains(out, "claimed: "+b) || !strings.Contains(out, "worktree none") {
			t.Errorf("v's claim run again: %v\n%s%s", err, out, errs)
		}

		// A local branch of that name that diverged from origin's is no claim.
		toolsGit(t, v, "branch", "-q", "-f", "--no-track", b, "origin/main")
		toolsGit(t, v, "commit", "-q", "--allow-empty", "-m", "elsewhere")
		toolsGit(t, v, "branch", "-q", "-f", b, "HEAD")
		if _, errs, err := toolsRun(bin, v, "--offline", "claim", "T-2"); err == nil || !strings.Contains(errs, "diverged") {
			t.Errorf("claim with a diverged local branch: %v %q", err, errs)
		}
	})

	t.Run("claim and done never take the main checkout for the item's worktree, even through a symlink", func(t *testing.T) {
		w, _ := claimRepo(t, "", map[string]string{
			"T-3": claimItem("T-3", "Linked", "pending", "feature"),
			"T-4": claimItem("T-4", "Linked too", "pending", "feature"),
		})
		worktrees := filepath.Join(filepath.Dir(w), "w-worktrees")
		if err := os.MkdirAll(worktrees, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(w, filepath.Join(worktrees, "T-3")); err != nil {
			t.Fatal(err)
		}
		toolsGit(t, w, "switch", "-q", "--detach")
		before := claimCheckout(w)
		if _, errs, err := toolsRun(bin, w, "--offline", "claim", "T-3"); err == nil || !strings.Contains(errs, "not a worktree") {
			t.Errorf("claim through a symlink to the main checkout: %v %q", err, errs)
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("claim touched the main checkout: %q, was %q", after, before)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/feat/T-3-linked") != "" {
			t.Error("claim pushed a branch made in the main checkout")
		}
		toolsGit(t, w, "switch", "-q", "main")

		// done, with the main checkout on the item's branch.
		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-4"); err != nil {
			t.Fatalf("factory claim T-4: %v\n%s%s", err, out, errs)
		}
		const b4 = "feat/T-4-linked-too"
		wt4 := filepath.Join(worktrees, "T-4")
		toolsGit(t, w, "worktree", "remove", wt4)
		if err := os.Symlink(w, wt4); err != nil {
			t.Fatal(err)
		}
		toolsGit(t, w, "switch", "-q", b4)
		before = claimCheckout(w)
		if _, errs, err := toolsRun(bin, w, "--offline", "done", "T-4"); err == nil || !strings.Contains(errs, "not a worktree") {
			t.Errorf("done through a symlink to the main checkout: %v %q", err, errs)
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("done touched the main checkout: %q, was %q", after, before)
		}
	})

	t.Run("claim refuses a path it did not make at the item's worktree and leaves it, the branch and origin as they were", func(t *testing.T) {
		w, _ := claimRepo(t, "", map[string]string{"T-5": claimItem("T-5", "Occupied", "pending", "feature")})
		worktrees := filepath.Join(filepath.Dir(w), "w-worktrees")
		if err := os.MkdirAll(worktrees, 0o755); err != nil {
			t.Fatal(err)
		}
		occupant := filepath.Join(worktrees, "T-5")
		if err := os.WriteFile(occupant, []byte("someone's notes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		before := claimCheckout(w)
		if _, errs, err := toolsRun(bin, w, "--offline", "claim", "T-5"); err == nil || !strings.Contains(errs, "move it aside") {
			t.Errorf("claim over a file at the worktree path: %v %q", err, errs)
		}
		if b, err := os.ReadFile(occupant); err != nil || string(b) != "someone's notes\n" {
			t.Errorf("claim changed the file at the worktree path: %q %v", b, err)
		}
		if claimGit(w, "rev-parse", "--verify", "-q", "refs/heads/feat/T-5-occupied") != "" {
			t.Error("claim left a branch behind")
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/feat/T-5-occupied") != "" {
			t.Error("claim pushed a branch")
		}
		if after := claimCheckout(w); after != before {
			t.Errorf("claim touched the main checkout: %q, was %q", after, before)
		}
	})

	t.Run("an item the base already says is in-progress is claimed with a commit of its own, so the base moving on does not release it (D-020)", func(t *testing.T) {
		w, _ := claimRepo(t, "", map[string]string{
			"T-1": claimItem("T-1", "Already going", "in-progress", "feature"),
			"T-2": claimItem("T-2", "Runner's too", "in-progress", "feature"),
		})
		main := claimGit(w, "rev-parse", "origin/main")

		// In the runner's detached worktree, the empty claim commit takes
		// nothing else that is staged there.
		wt2 := filepath.Join(filepath.Dir(w), "w-worktrees", "T-2")
		toolsGit(t, w, "worktree", "add", "-q", "--detach", wt2, "origin/main")
		toolsWrite(t, wt2, "notes.txt", "someone's staged notes\n", 0o644)
		toolsGit(t, wt2, "add", "notes.txt")
		if out, errs, err := toolsRun(bin, wt2, "--offline", "claim", "T-2"); err != nil {
			t.Fatalf("factory claim T-2 in its detached worktree: %v\n%s%s", err, out, errs)
		}
		if files := claimGit(wt2, "show", "--format=", "--name-only", "HEAD"); files != "" {
			t.Errorf("the empty claim commit took %q", files)
		}
		if st := claimGit(wt2, "status", "--porcelain"); st != "A  notes.txt" {
			t.Errorf("the staged file is now %q, want still staged", st)
		}
		if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		const b1 = "feat/T-1-already-going"
		sha := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+b1) + " none")[0]
		if n := claimGit(w, "rev-list", "--count", main+".."+sha); n != "1" {
			t.Fatalf("the claim is %q commits beyond main, want 1", n)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", sha); msg != "docs(T-1): claim" {
			t.Errorf("the claim commit reads %q", msg)
		}
		// Another change merges; the claim still holds.
		toolsGit(t, w, "push", "-q", "origin", claimGit(w, "commit-tree", "-p", "origin/main", "-m", "other", "origin/main^{tree}")+":refs/heads/main")
		toolsGit(t, w, "fetch", "-q", "origin")
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "claimed" {
			t.Errorf("after the base moved on T-1 is %+v, want claimed", got)
		}
	})

	t.Run("a tool's environment names the branch claim would make, or the one that claims the item", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "cb.txt")
		w, _ := claimRepo(t, "tools:\n  envy: 'printf \"%s\\n\" \"$FACTORY_CLAIM_BRANCH\" >> "+out+"'\n", map[string]string{
			"T-1": claimItem("T-1", "Add a Thing, now!", "pending", "feature"),
			"T-2": claimItem("T-2", "Look around", "pending", "spike"),
		})
		for _, id := range []string{"T-1", "T-2"} {
			if o, errs, err := toolsRun(bin, w, "--offline", "envy", id); err != nil {
				t.Fatalf("factory envy %s: %v\n%s%s", id, err, o, errs)
			}
		}
		toolsGit(t, w, "push", "-q", "origin", "origin/main:refs/heads/feat/T-1-other")
		toolsGit(t, w, "fetch", "-q", "origin")
		if o, errs, err := toolsRun(bin, w, "--offline", "envy", "T-1"); err != nil {
			t.Fatalf("factory envy T-1: %v\n%s%s", err, o, errs)
		}
		if got := toolsRead(t, out); got != "feat/T-1-add-a-thing-now\n\nfeat/T-1-other\n" {
			t.Errorf("FACTORY_CLAIM_BRANCH was %q", got)
		}
	})
}
