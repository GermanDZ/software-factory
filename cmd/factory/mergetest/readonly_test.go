package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// roItem is T-1 with one criterion; roOther is T-9, on the base and never
// claimed.
const (
	roItem  = "---\nid: T-1\ntitle: \"Read it\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 one works\"\n---\n\n# T-1\n"
	roOther = "---\nid: T-9\ntitle: \"Nobody's\"\nstatus: pending\nkind: feature\npriority: low\nacceptance:\n  - \"AC-1 nine\"\n---\n\n# T-9\n"
)

// roRepo is a claimed T-1 whose branch holds a/one_test.go naming T-1 AC-1,
// exiting 0 when pass, committed and pushed; T-9 sits on the base. It
// returns the clone, the item's worktree (still there) and the branch.
func roRepo(t *testing.T, pass bool) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, "commands:\n  test: sh {paths}\n", map[string]string{"T-1": roItem, "T-9": roOther})
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	exit := "exit 0"
	if !pass {
		exit = "exit 1"
	}
	toolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: one works\n"+exit+"\n", 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "test(T-1): one")
	branch = claimGit(wt, "symbolic-ref", "--short", "HEAD")
	toolsGit(t, wt, "push", "-q", "origin", branch)
	return w, wt, branch
}

// roSnapshot is what must not move: every ref and its sha, and the
// worktree list.
func roSnapshot(w string) string {
	return claimGit(w, "for-each-ref", "--format=%(refname) %(objectname)") + "\n--\n" + claimGit(w, "worktree", "list", "--porcelain")
}

func TestEvidenceReadOnly(t *testing.T) {
	t.Parallel()
	t.Run("T-104 AC-1: evidence --read-only prints the pushed branch's table with no worktree and commits nothing", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := roRepo(t, true)
		toolsGit(t, w, "worktree", "remove", wt)
		tip := claimGit(w, "rev-parse", "origin/"+branch)
		before := roSnapshot(w)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1", "--read-only")
		if code != 0 {
			t.Fatalf("exit %d, want 0:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			"Evidence for T-1 at " + tip[:7] + " (`sh {paths}`):",
			"| AC-1 one works | `a/one_test.go:1` | pass | green |",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		if after := roSnapshot(w); after != before {
			t.Errorf("refs or worktrees moved:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		if _, err := os.Stat(wt); err == nil {
			t.Errorf("the item's worktree %s came back", wt)
		}
		// The flag may come before the id too.
		out2, errs2, code2 := shipRun(t, w, nil, "--offline", "evidence", "--read-only", "T-1")
		if code2 != 0 || out2 != out {
			t.Errorf("--read-only T-1 exited %d with another table:\n%s%s", code2, out2, errs2)
		}
	})

	t.Run("T-104 AC-2: evidence --read-only prints the whole table with On base and exits 1 on a failing test, as from the worktree", func(t *testing.T) {
		t.Parallel()
		w, _, _ := roRepo(t, false)
		want, wantErrs, wantCode := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1", "--read-only")
		if code != 1 || wantCode != 1 {
			t.Errorf("exits %d (read-only) and %d (worktree), want 1 and 1:\n%s%s\n%s", code, wantCode, out, errs, wantErrs)
		}
		if !strings.Contains(errs, "1 of 1 criteria are not pass") {
			t.Errorf("the error does not count the failing row:\n%s", errs)
		}
		if !strings.Contains(out, "| AC-1 one works | `a/one_test.go:1` | fail | red (fails or does not build) |") {
			t.Errorf("the row does not read fail with the On base column filled:\n%s", out)
		}
		if out != want {
			t.Errorf("read-only's table differs from the worktree's:\n%s\n--- worktree ---\n%s", out, want)
		}
	})

	t.Run("T-104 AC-3: evidence --read-only reads the pushed tip, not the worktree's unpushed commit or dirty file, and leaves both", func(t *testing.T) {
		t.Parallel()
		w, wt, branch := roRepo(t, true)
		tip := claimGit(w, "rev-parse", "origin/"+branch)
		toolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: one works\nexit 1\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "test(T-1): unpushed")
		head := claimGit(wt, "rev-parse", "HEAD")
		dirty := "# T-1 AC-1: one works\nexit 2\n"
		toolsWrite(t, wt, "a/one_test.go", dirty, 0o644)
		before := roSnapshot(w)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1", "--read-only")
		if code != 0 {
			t.Fatalf("exit %d, want 0:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "Evidence for T-1 at "+tip[:7]+" ") || strings.Contains(out, head[:7]) {
			t.Errorf("evidence does not name the pushed tip %s (worktree HEAD %s):\n%s", tip[:7], head[:7], out)
		}
		if !strings.Contains(out, "| pass |") {
			t.Errorf("AC-1 does not pass at the pushed tip:\n%s", out)
		}
		if got := claimGit(wt, "rev-parse", "HEAD"); got != head {
			t.Errorf("the worktree's HEAD moved from %s to %s", head, got)
		}
		if got, _ := os.ReadFile(filepath.Join(wt, "a", "one_test.go")); string(got) != dirty {
			t.Errorf("the changed file now reads %q, want %q", got, dirty)
		}
		if after := roSnapshot(w); after != before {
			t.Errorf("refs or worktrees moved:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})

	t.Run("T-104 AC-4: evidence without the flag and no worktree names --read-only; --read-only on an unclaimed item says no branch claims it", func(t *testing.T) {
		t.Parallel()
		w, wt, _ := roRepo(t, true)
		toolsGit(t, w, "worktree", "remove", wt)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code == 0 || !strings.Contains(errs, "has no worktree") || !strings.Contains(errs, "--read-only") {
			t.Errorf("exit %d, want a refusal naming --read-only:\n%s%s", code, out, errs)
		}
		out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-9", "--read-only")
		if code == 0 || !strings.Contains(errs, "no branch claims T-9") {
			t.Errorf("exit %d, want an error naming T-9 and that no branch claims it:\n%s%s", code, out, errs)
		}
		for _, args := range [][]string{{"T-1", "--read-onl"}, {"T-1", "T-9"}, {"--read-only"}, {"T-1", "--read-only", "x"}} {
			if out, errs, code := shipRun(t, w, nil, append([]string{"--offline", "evidence"}, args...)...); code == 0 {
				t.Errorf("evidence %v exited 0:\n%s%s", args, out, errs)
			}
		}
	})
}

func TestEvidenceReadOnlyRemote(t *testing.T) {
	t.Parallel()
	// The engine reads a claim on origin/<branch> whatever the base's
	// remote is; --read-only reads that same ref, so a base on another
	// remote still finds the pushed branch.
	w, wt, branch := roRepo(t, true)
	toolsGit(t, w, "worktree", "remove", wt)
	toolsGit(t, w, "remote", "add", "upstream", claimGit(w, "remote", "get-url", "origin"))
	toolsGit(t, w, "fetch", "-q", "upstream", "main")
	cfg := filepath.Join(t.TempDir(), "factory.yml")
	if err := os.WriteFile(cfg, []byte("items_dir: docs/work-items\nbase: upstream/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  test: sh {paths}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tip := claimGit(w, "rev-parse", "origin/"+branch)
	out, errs, code := shipRun(t, w, nil, "--offline", "--config", cfg, "evidence", "T-1", "--read-only")
	if code != 0 || !strings.Contains(out, "Evidence for T-1 at "+tip[:7]+" ") {
		t.Errorf("exit %d, want 0 and the table at origin/%s's tip %s:\n%s%s", code, branch, tip[:7], out, errs)
	}
}

func TestEvidenceReadOnlyNotPushed(t *testing.T) {
	t.Parallel()
	// A branch only this clone holds: no hint toward --read-only, which
	// would fail, and --read-only says the branch is not pushed.
	w, wt, branch := roRepo(t, true)
	toolsGit(t, w, "worktree", "remove", wt)
	toolsGit(t, w, "update-ref", "-d", "refs/remotes/origin/"+branch)
	out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
	if code == 0 || !strings.Contains(errs, "has no worktree") || strings.Contains(errs, "--read-only") {
		t.Errorf("exit %d, want a refusal with no --read-only hint:\n%s%s", code, out, errs)
	}
	out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-1", "--read-only")
	if code == 0 || !strings.Contains(errs, "is not pushed (no origin/"+branch+")") {
		t.Errorf("exit %d, want an error saying the branch is not pushed:\n%s%s", code, out, errs)
	}
}
