package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The helpers here are prefixed ship*, so they sit beside the other test
// files' without clashing; they reuse claimRepo, claimItem, claimGit,
// claimSame, toolsWrite and toolsGit.

// shipGateScript is a gate that writes the directory it ran in to
// $SHIP_PWD, prints 40 numbered lines and exits $SHIP_EXIT (default 0).
const shipGateScript = "#!/bin/sh\npwd > \"$SHIP_PWD\"\ni=1\nwhile [ $i -le 40 ]; do echo \"line $i\"; i=$((i+1)); done\nexit ${SHIP_EXIT:-0}\n"

// shipRepo is a bare origin and a clone w whose origin/main holds an
// adapter with the given commands: lines (indented two spaces each), T-1
// and ci/gate.sh. T-1 is claimed with the real binary, so its branch is
// pushed and its worktree wt registered. A later commit on origin/main
// (later.txt) is not yet on the branch, and w's refs/remotes/origin/main
// (shared with wt) is put back to before it, so only a fetch brings it.
func shipRepo(t *testing.T, commands string) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, commands, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	toolsWrite(t, w, "ci/gate.sh", shipGateScript, 0o755)
	toolsWrite(t, w, "shared.txt", "one\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "gate script")
	toolsGit(t, w, "push", "-q", "origin", "main")
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, w, "later.txt", "later\n", 0o644)
	toolsGit(t, w, "add", "-A")
	old := claimGit(w, "rev-parse", "refs/remotes/origin/main")
	toolsGit(t, w, "commit", "-qm", "later on main")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "update-ref", "refs/remotes/origin/main", old)
	return w, wt, branch
}

// shipRun runs the binary in dir with the extra environment and returns
// stdout, stderr and the exit code.
func shipRun(t *testing.T, dir string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return out.String(), errb.String(), 0
	case errors.As(err, &ee):
		return out.String(), errb.String(), ee.ExitCode()
	}
	t.Fatalf("running factory %v: %v", args, err)
	return "", "", -1
}

// shipGate runs factory --offline gate T-1 from w, the gate writing its
// directory to a file it returns.
func shipGate(t *testing.T, w string, env ...string) (stdout, stderr string, code int, pwdFile string) {
	t.Helper()
	pwdFile = filepath.Join(t.TempDir(), "pwd")
	stdout, stderr, code = shipRun(t, w, append([]string{"SHIP_PWD=" + pwdFile}, env...), "--offline", "gate", "T-1")
	return stdout, stderr, code, pwdFile
}

const shipGateCmd = "commands:\n  gate: sh ci/gate.sh\n"

func TestGate(t *testing.T) {
	t.Run("T-013 AC-1: factory gate merges the base, runs the gate in the worktree and commits gate.md with the command, the sha and the last lines", func(t *testing.T) {
		w, wt, branch := shipRepo(t, shipGateCmd)
		later := claimGit(w, "rev-parse", "main")
		if shipAncestor(w, later, "origin/main") {
			t.Fatalf("origin/main in the clone already holds the later commit; the test would not prove gate fetches")
		}
		out, errs, code, pwdFile := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if !shipAncestor(w, later, branch) {
			t.Errorf("%s does not hold origin/main's later commit after the gate: gate did not fetch and merge it", branch)
		}
		if !shipAncestor(w, "origin/main", branch) {
			t.Errorf("%s does not hold origin/main after the gate", branch)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		if parents := strings.Fields(claimGit(w, "rev-list", "--parents", "-n1", merge)); len(parents) != 3 {
			t.Errorf("%s^ is not the base's merge: parents %v", branch, parents)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate pass at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.md" {
			t.Errorf("the record's commit touches %q, want only gate.md", files)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"tool: gate\n", "command: sh ci/gate.sh\n", "sha: " + merge + "\n", "result: pass\n", "exit: 0\n"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		lines := strings.Split(rec, "\n")
		has := func(l string) bool {
			for _, x := range lines {
				if x == l {
					return true
				}
			}
			return false
		}
		for i := 11; i <= 40; i++ {
			if l := "line " + strconv.Itoa(i); !has(l) {
				t.Errorf("gate.md lacks %q", l)
			}
		}
		if has("line 10") {
			t.Errorf("gate.md holds line 10; it keeps the last 30 lines:\n%s", rec)
		}
		ran, err := os.ReadFile(pwdFile)
		if err != nil || !claimSame(strings.TrimSpace(string(ran)), wt) {
			t.Errorf("the gate ran in %q (%v), want the worktree %s", ran, err, wt)
		}
		for _, want := range []string{"docs/work-items/T-1/gate.md", merge[:7], "pass"} {
			if !strings.Contains(out, want) {
				t.Errorf("gate's output lacks %q:\n%s", want, out)
			}
		}
		if s := claimGit(wt, "status", "--porcelain", "--untracked-files=no"); s != "" {
			t.Errorf("the worktree is left dirty:\n%s", s)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+branch) == claimGit(w, "rev-parse", branch) {
			t.Errorf("gate pushed %s; pushing is pr's", branch)
		}
	})

	t.Run("a failing gate is recorded as fail with its exit, committed, and exits 1", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		out, errs, code, _ := shipGate(t, w, "SHIP_EXIT=3")
		if code != 1 {
			t.Fatalf("factory gate exited %d with a red gate, want 1:\n%s%s", code, out, errs)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"result: fail\n", "exit: 3\n", "sha: " + merge + "\n", "line 40"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate fail at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
	})

	refused := []struct {
		name, commands, want string
		setup                func(t *testing.T, w, wt, branch string)
	}{
		{"no worktree", shipGateCmd, "no worktree", func(t *testing.T, w, wt, _ string) {
			toolsGit(t, w, "worktree", "remove", wt)
		}},
		{"a worktree on another branch", shipGateCmd, "is on other", func(t *testing.T, _, wt, _ string) {
			toolsGit(t, wt, "switch", "-q", "-c", "other")
		}},
		{"a dirty tracked tree", shipGateCmd, "uncommitted", func(t *testing.T, _, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "dirty\n", 0o644)
		}},
		{"no gate command", "", "no gate command", nil},
		{"a merge conflict", shipGateCmd, "shared.txt", func(t *testing.T, w, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "branch\n", 0o644)
			toolsGit(t, wt, "commit", "-qam", "branch side")
			toolsWrite(t, w, "shared.txt", "main\n", 0o644)
			toolsGit(t, w, "commit", "-qam", "main side")
			toolsGit(t, w, "push", "-q", "origin", "main")
		}},
	}
	for _, c := range refused {
		t.Run("refuses "+c.name+" and commits nothing", func(t *testing.T) {
			w, wt, branch := shipRepo(t, c.commands)
			if c.setup != nil {
				c.setup(t, w, wt, branch)
			}
			before := claimGit(w, "rev-parse", branch)
			out, errs, code, pwdFile := shipGate(t, w)
			if code != 1 {
				t.Fatalf("factory gate exited %d, want 1:\n%s%s", code, out, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("the error does not say %q:\n%s", c.want, errs)
			}
			if after := claimGit(w, "rev-parse", branch); after != before {
				t.Errorf("%s moved from %s to %s", branch, before, after)
			}
			if _, err := os.Stat(pwdFile); err == nil {
				t.Errorf("the gate command ran")
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/gate.md")); err == nil {
				t.Errorf("gate.md was written")
			}
			if shipIsDir(wt) {
				if claimGit(wt, "rev-parse", "-q", "--verify", "MERGE_HEAD") != "" {
					t.Errorf("the merge was left in progress")
				}
			}
		})
	}
}

// shipAncestor reports whether a is an ancestor of b in dir.
func shipAncestor(dir, a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = dir
	return cmd.Run() == nil
}

func shipIsDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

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

// shipFakeGH is a gh that logs each call's arguments to $GH_LOG, copies
// the --body-file it is given to $GH_BODY, answers pr list with [] until
// pr create has run ($GH_STATE) and with one open pull request after.
const shipFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
sub="$1 $2"
for a in "$@"; do
  if [ "$prev" = --body-file ]; then cp "$a" "$GH_BODY"; fi
  prev="$a"
done
case "$sub" in
"pr list") if [ -f "$GH_STATE" ]; then echo '[{"number":7,"url":"https://forge.test/pr/7","isDraft":false}]'; else echo '[]'; fi ;;
"pr create") touch "$GH_STATE"; echo https://forge.test/pr/7 ;;
esac
`

// shipPRRepo is a claimed T-1 whose worktree holds a pull request
// template, a passing test naming AC-1 and a passing gate.md from the real
// factory gate; the base's adapter has the given extra lines.
func shipPRRepo(t *testing.T, extra string) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, "commands:\n  gate: \"true\"\n  test: sh {paths}\n"+extra, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, wt, ".github/pull_request_template.md", "TEMPLATE-MARKER\n", 0o644)
	toolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: x\nexit 0\n", 0o644)
	toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n\n## Not checked\n\n- the colour of the button\n", 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "work")
	if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
		t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
	}
	return w, wt, branch
}

// shipGH is the environment that puts the fake gh first on PATH, and its
// log, body and state files.
func shipGH(t *testing.T) (env []string, logFile, bodyFile string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": shipFakeGH})
	s := t.TempDir()
	logFile, bodyFile = filepath.Join(s, "log"), filepath.Join(s, "body")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_BODY=" + bodyFile, "GH_STATE=" + filepath.Join(s, "state")}, logFile, bodyFile
}

func shipRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPR(t *testing.T) {
	t.Run("T-013 AC-3: factory pr pushes and opens the pull request from the template with the evidence, the gate record and Not checked, or writes shipped.md with forge none; run again it updates", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		gateSHA := claimGit(w, "rev-parse", branch+"^")
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != claimGit(wt, "rev-parse", "HEAD") {
			t.Errorf("origin's %s is %v, want the worktree's head", branch, remote)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "pr create --head "+branch+" --base main --title feat: Ship it (T-1)") {
			t.Errorf("gh was not asked to create the pull request:\n%s", calls)
		}
		if strings.Contains(calls, "--draft") {
			t.Errorf("a green branch opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		for _, want := range []string{"TEMPLATE-MARKER", "NOTES-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", gateSHA, "pass", "## Not checked", "CI on the forge: not read by the factory", "the colour of the button"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
		if n := strings.Count(body, "## Not checked"); n != 1 {
			t.Errorf("the body has %d Not checked sections, want 1:\n%s", n, body)
		}
		if !strings.Contains(out, "https://forge.test/pr/7") {
			t.Errorf("pr does not print the URL:\n%s", out)
		}

		out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls = shipRead(t, logFile)
		if n := strings.Count(calls, "pr create"); n != 1 {
			t.Errorf("gh pr create ran %d times, want once:\n%s", n, calls)
		}
		if !strings.Contains(calls, "pr edit 7 --body-file") {
			t.Errorf("the second run did not edit the pull request:\n%s", calls)
		}
	})

	t.Run("T-013 AC-3: with forge none, factory pr commits shipped.md with the same sections and pushes; run again it adds no commit", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: none\n")
		env := []string{"PATH=/usr/bin:/bin"} // no gh
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if msg := claimGit(wt, "log", "-1", "--format=%s"); msg != "chore(T-1): shipped record" {
			t.Errorf("the last commit reads %q", msg)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
		for _, want := range []string{"TEMPLATE-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", "## Not checked"} {
			if !strings.Contains(rec, want) {
				t.Errorf("shipped.md lacks %q:\n%s", want, rec)
			}
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != head {
			t.Errorf("origin's %s is %v, want %s", branch, remote, head)
		}
		if out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed again: %s, was %s", again, head)
		}
	})

	t.Run("a stale gate record opens a draft and says so", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		toolsWrite(t, wt, "code.txt", "after the gate\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "code after the gate")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || !strings.Contains(calls, "--draft") {
			t.Errorf("a stale gate did not open a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "stale") {
			t.Errorf("the body does not say the gate is stale:\n%s", body)
		}
	})

	t.Run("an unknown forge is an error before anything is pushed", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: elsewhere\n")
		before := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)
		out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1")
		if code != 1 || !strings.Contains(errs, "elsewhere") {
			t.Errorf("exit %d, want 1 naming the forge:\n%s%s", code, out, errs)
		}
		if after := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch); after != before || strings.Contains(after, claimGit(wt, "rev-parse", "HEAD")) {
			t.Errorf("pr pushed with an unknown forge")
		}
	})
}

func TestShipRecordsRefuseSymlinks(t *testing.T) {
	w, wt, _ := shipRepo(t, shipGateCmd)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Symlink(outside, filepath.Join(wt, "docs/work-items/T-1")); err != nil {
		t.Fatal(err)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "a symlinked record directory")
	out, errs, code, _ := shipGate(t, w)
	if code != 1 || !strings.Contains(errs, "symlink") {
		t.Errorf("exit %d, want a refusal naming the symlink:\n%s%s", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(outside, "gate.md")); err == nil {
		t.Errorf("gate wrote through the symlink")
	}
}
