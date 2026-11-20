package mergetest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The helpers here are prefixed ship*, as are factorytest's for pr and
// gatetest's for gate, so they sit beside the other test files' without
// clashing.

// shipEvidenceItem is T-1 with three criteria, one with a pipe in it.
const shipEvidenceItem = "---\nid: T-1\ntitle: \"Ship it\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 one works\"\n  - \"AC-2 two | pipes\"\n  - \"AC-3 three\"\n---\n\n# T-1\n"

// shipEvidenceRepo is a claimed T-1 (shipEvidenceItem) whose worktree wt
// holds the given test files, committed; the adapter's commands: are given.
func shipEvidenceRepo(t *testing.T, commands string, files map[string]string) (w, wt string) {
	t.Helper()
	return shipEvidenceRepoOn(t, commands, nil, files)
}

// shipEvidenceRepoOn is shipEvidenceRepo whose origin/main also holds the
// base files, committed and pushed before T-1 is claimed.
func shipEvidenceRepoOn(t *testing.T, commands string, base, files map[string]string) (w, wt string) {
	t.Helper()
	w, _ = claimRepo(t, commands, map[string]string{"T-1": shipEvidenceItem})
	if len(base) > 0 {
		for p, body := range base {
			toolsWrite(t, w, p, body, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "base files")
		toolsGit(t, w, "push", "-q", "origin", "main")
	}
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	for p, body := range files {
		toolsWrite(t, wt, p, body, 0o644)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "tests")
	return w, wt
}

var shipEvidenceFiles = map[string]string{
	"a/one_test.go": "#!/bin/sh\n# T-1 AC-1: one works\nexit 0\n",
	"b/two_test.go": "# T-1 AC-2: two\nexit 1\n",
	"c/ten_test.go": "# T-1 AC-30: not AC-3\nexit 0\n",
}

func TestEvidence(t *testing.T) {
	t.Parallel()
	t.Run("T-013 AC-2: factory evidence prints one row per AC-n with the test by file:line, or none, and the test command's result at the head", func(t *testing.T) {
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", shipEvidenceFiles)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("factory evidence exited %d with a failing and an unnamed row, want 1:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		for _, want := range []string{
			"Evidence for T-1 at " + head[:7] + " (`sh {paths}`):",
			"| Criterion | Test | Result |",
			"| AC-1 one works | `a/one_test.go:2` | pass |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | fail |",
			"| AC-3 three | none | none |",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "ten_test.go") {
			t.Errorf("AC-30 counted for AC-3:\n%s", out)
		}
		if n := strings.Count(out, "\n| AC-"); n != 3 {
			t.Errorf("evidence has %d rows, want 3:\n%s", n, out)
		}
	})

	t.Run("{packages} is the test's directory, and each distinct line runs once on each side", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "log")
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "a/two_test.go": "# T-1 AC-2\n", "b/x_test.go": "# T-1 AC-3\n"}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: echo {packages} >> \"$SHIP_LOG\"\n", files)
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("exit %d:\n%s%s", code, out, errs)
		}
		got, _ := os.ReadFile(log)
		// The head's two lines, then the same two on the base (T-017).
		if string(got) != "./a\n./b\n./a\n./b\n" {
			t.Errorf("the test command ran as %q, want ./a then ./b once each, on the head and on the base", got)
		}
	})

	t.Run("a command with no placeholder runs once for the whole table, on the head and on the base", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "log")
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "b/two_test.go": "# T-1 AC-2\n", "c/x_test.go": "# T-1 AC-3\n"}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: echo ran >> \"$SHIP_LOG\"\n", files)
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 0 || strings.Count(out, "| pass |") != 3 {
			t.Errorf("exit %d, want 0 and three passing rows:\n%s%s", code, out, errs)
		}
		// Once on the head and once on the base (T-017): still one run per
		// distinct line on each side, not one per row.
		if got, _ := os.ReadFile(log); string(got) != "ran\nran\n" {
			t.Errorf("the test command ran %q, want once on the head and once on the base", got)
		}
	})

	t.Run("a test path outside the safe set is not run", func(t *testing.T) {
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "c/$(touch x)_test.go": "# T-1 AC-3\n"}
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "| not run (unsafe path) |") {
			t.Errorf("the unsafe row is not marked:\n%s", out)
		}
		for _, d := range []string{wt, filepath.Join(wt, "c"), w} {
			if _, err := os.Stat(filepath.Join(d, "x")); err == nil {
				t.Errorf("the path was run as shell: %s/x exists", d)
			}
		}
	})

	t.Run("T-017 AC-1: factory evidence has an On base column per AC-n, red when the test fails or does not build on the base with the branch's tests laid over it, green when it passes", func(t *testing.T) {
		base := map[string]string{"c/three_test.go": "# T-1 AC-3\nexit 1\n"}
		files := map[string]string{
			"feature":         "the change\n",
			"helper.sh":       "true\n",
			"a/one_test.go":   "# T-1 AC-1\ntest -f feature\n",
			"b/two_test.go":   "# T-1 AC-2\n. ./helper.sh\n",
			"c/three_test.go": "# T-1 AC-3\nexit 0\n",
		}
		build := "  test_build: test -f helper.sh || ! grep -q helper.sh {paths}\n"
		w, _ := shipEvidenceRepoOn(t, "commands:\n  test: sh {paths}\n"+build, base, files)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("exit %d, want 0 with every head row passing:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			"| Criterion | Test | Result | On base |\n|---|---|---|---|\n",
			"| AC-1 one works | `a/one_test.go:1` | pass | red (fails) |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | red (does not build) |",
			"| AC-3 three | `c/three_test.go:1` | pass | green |",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}

		// With no commands.test_build the two reds are not told apart.
		w, _ = shipEvidenceRepoOn(t, "commands:\n  test: sh {paths}\n", base, files)
		out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		for _, want := range []string{
			"| AC-1 one works | `a/one_test.go:1` | pass | red (fails or does not build) |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | red (fails or does not build) |",
			"| AC-3 three | `c/three_test.go:1` | pass | green |",
			"commands.test_build",
		} {
			if code != 0 || !strings.Contains(out, want) {
				t.Errorf("exit %d; evidence with no test_build lacks %q:\n%s%s", code, want, out, errs)
			}
		}
	})

	t.Run("T-017 AC-2: a criterion green on the base is listed under the table as passing without the change, and evidence exits 0", func(t *testing.T) {
		files := map[string]string{
			"feature":       "the change\n",
			"a/one_test.go": "# T-1 AC-1\nexit 0\n",
			"b/two_test.go": "# T-1 AC-2\ntest -f feature\n",
		}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		mb := claimGit(w, "rev-parse", "origin/main")
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1 for the unnamed AC-3 alone:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "| AC-1 one works | `a/one_test.go:1` | pass | green |") ||
			!strings.Contains(out, "| AC-3 three | none | none | none |") {
			t.Errorf("rows are not as expected:\n%s", out)
		}
		var listed string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "Passing without the change") {
				listed = l
			}
		}
		if listed != "Passing without the change (green on "+mb[:7]+"): AC-1." {
			t.Errorf("the list under the table is %q, want AC-1 alone at %s:\n%s", listed, mb[:7], out)
		}

		// Green on the base never changes the exit: every head row passes.
		files["c/three_test.go"] = "# T-1 AC-3\nexit 0\n"
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 || !strings.Contains(out, "): AC-1, AC-3.") {
			t.Errorf("exit %d, want 0 with AC-1 and AC-3 listed:\n%s%s", code, out, errs)
		}

		// A row that fails on the head is not "passing without the change",
		// even when it reads green on the base.
		files["c/three_test.go"] = "# T-1 AC-3\ntest ! -f feature\n"
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, _, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(out, "): AC-1.") || strings.Contains(out, "AC-1, AC-3") {
			t.Errorf("exit %d, want 1 with AC-1 alone listed (AC-3 fails on the head):\n%s", code, out)
		}
	})

	t.Run("T-017 AC-3: the scratch worktree is removed and the item's worktree, branch and index are as they were", func(t *testing.T) {
		files := map[string]string{
			"feature":         "the change\n",
			"a/one_test.go":   "# T-1 AC-1\n[ -f feature ] || touch made-on-base\ntest -f feature\n",
			"b/two_test.go":   "# T-1 AC-2\nexit 0\n",
			"c/three_test.go": "# T-1 AC-3\nexit 1\n",
		}
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		tmp := t.TempDir()
		snapshot := func() string {
			var b strings.Builder
			for _, c := range []struct {
				dir  string
				args []string
			}{
				{w, []string{"worktree", "list", "--porcelain"}},
				{w, []string{"for-each-ref"}},
				{wt, []string{"rev-parse", "HEAD"}},
				{wt, []string{"symbolic-ref", "HEAD"}},
				{wt, []string{"ls-files", "-s"}},
				{wt, []string{"status", "--porcelain=v1", "--untracked-files=all"}},
			} {
				fmt.Fprintf(&b, "%v:\n%s\n", c.args, claimGit(c.dir, c.args...))
			}
			return b.String()
		}
		before := snapshot()
		out, errs, code := shipRun(t, w, []string{"TMPDIR=" + tmp}, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(out, "| AC-1 one works | `a/one_test.go:1` | pass | red (fails or does not build) |") ||
			!strings.Contains(out, "| fail | red (fails or does not build) |") {
			t.Errorf("exit %d, want 1 with AC-1 red on the base and AC-3 failing:\n%s%s", code, out, errs)
		}
		if after := snapshot(); after != before {
			t.Errorf("the repository changed:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("the temporary directory still holds %v", left)
		}
		if claimGit(w, "worktree", "list", "--porcelain") == "" || strings.Count(claimGit(w, "worktree", "list", "--porcelain"), "worktree ") != 2 {
			t.Errorf("worktrees are not the main one and T-1's:\n%s", claimGit(w, "worktree", "list", "--porcelain"))
		}
	})

	t.Run("refuses with no worktree", func(t *testing.T) {
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", shipEvidenceFiles)
		toolsGit(t, w, "worktree", "remove", wt)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(errs, "no worktree") || strings.Contains(out, "| AC-") {
			t.Errorf("exit %d, want a refusal before any table:\n%s%s", code, out, errs)
		}
	})
}
