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
