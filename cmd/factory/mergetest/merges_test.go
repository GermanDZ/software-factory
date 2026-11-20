package mergetest

import (
	"strings"
	"testing"
)

// The helpers here are prefixed out*, as outcomes_test.go's are.

// outGateRecord is gate.md as factory gate writes it for command at sha.
func outGateRecord(command, sha, result, smoke string) string {
	return "---\ntool: gate\ncommand: " + command + "\nsha: " + sha + "\nresult: " + result + "\nexit: 0\nsmoke_command: make smoke\nsmoke_sha: " + sha +
		"\nsmoke_result: " + smoke + "\nsmoke_exit: 0\n---\n\n```\nok\n```\n"
}

// outMergeRepo is outRepo with commands.gate set, then on main:
//
//   - T-2's branch (code, a passing tests verdict, a gate record as factory
//     gate writes it with a passing smoke, ship notes whose second ## Verify
//     reads result: pass, then done) merged with --no-ff;
//   - T-3's branch (code, a failing tests verdict, a passing gate and smoke
//     record, then more code, so the record is stale, ship notes whose
//     ## Verify reads result: fail, then done) merged with --no-ff;
//   - a direct push naming no item (an outage fix);
//   - docs/D-1-judge merged with --no-ff, adding a decision;
//   - a direct fix naming T-2, a single-parent commit.
//
// It returns the clone and the commits by name, outRepo's and t2, t3,
// outage, judge and t2fix.
func outMergeRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	w, m := outRepo(t, "commands:\n  gate: make check\n")
	commit := func(msg string, files map[string]string) string {
		for p, b := range files {
			toolsWrite(t, w, p, b, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", msg)
		return claimGit(w, "rev-parse", "HEAD")
	}
	merge := func(branch string) string {
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge pull request #9 from x/"+branch, branch)
		return claimGit(w, "rev-parse", "HEAD")
	}
	item := func(id, status string) string { return claimItem(id, "x", status, "feature") }
	pass := "---\njudge: tests\nverdict: pass\nsha: 0000000\n---\n"

	toolsGit(t, w, "checkout", "-q", "-b", "feat/T-2-c")
	commit("feat(c): c (T-2)", map[string]string{"c2.go": "package c\n", "docs/work-items/T-2.md": item("T-2", "in-progress")})
	head := commit("docs(T-2): tests judged", map[string]string{"docs/work-items/T-2/judgments/tests.md": pass})
	commit("chore(T-2): gate pass at "+head[:7], map[string]string{"docs/work-items/T-2/gate.md": outGateRecord("make check", head, "pass", "pass")})
	commit("docs(T-2): ship notes", map[string]string{"docs/work-items/T-2/ship-notes.md": "# T-2\n\n## Verify\n\nresult: fail\n\nfirst run\n\n## Verify\n\nresult: pass\n\ndrove it\n\n## Not checked\n\n- nothing\n"})
	commit("docs(T-2): done", map[string]string{"docs/work-items/T-2.md": item("T-2", "done")})
	m["t2"] = merge("feat/T-2-c")

	toolsGit(t, w, "checkout", "-q", "-b", "feat/T-3-d")
	commit("feat(d): d (T-3)", map[string]string{"d.go": "package d\n", "docs/work-items/T-3.md": item("T-3", "in-progress")})
	head = commit("docs(T-3): tests judged", map[string]string{"docs/work-items/T-3/judgments/tests.md": "---\njudge: tests\nverdict: fail\nsha: 0000000\n---\n\n- a finding\n"})
	commit("chore(T-3): gate pass at "+head[:7], map[string]string{"docs/work-items/T-3/gate.md": outGateRecord("make check", head, "pass", "pass")})
	commit("feat(d): more (T-3)", map[string]string{"d.go": "package d // more\n"})
	commit("docs(T-3): ship notes", map[string]string{"docs/work-items/T-3/ship-notes.md": "# T-3\n\n## Verify\n\nresult: fail\n\nit broke\n"})
	commit("docs(T-3): done", map[string]string{"docs/work-items/T-3.md": item("T-3", "done")})
	m["t3"] = merge("feat/T-3-d")

	m["outage"] = commit("chore: restart the outage", map[string]string{"e.go": "package e\n"})

	toolsGit(t, w, "checkout", "-q", "-b", "docs/D-1-judge")
	commit("docs(D-1): judged", map[string]string{"docs/decisions/D-1.md": "# D-1\n\n**status**: accepted\n"})
	m["judge"] = merge("docs/D-1-judge")

	m["t2fix"] = commit("fix(c): repair (T-2)", map[string]string{"c2.go": "package c // fixed\n"})
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "fetch", "-q", "origin")
	return w, m
}

// outMerges are the merge table's rows below the item block, in order,
// each as its fields (sha7, item or -, verified), and the summary lines
// below them.
func outMerges(t *testing.T, out string) (rows [][]string, summary []string) {
	t.Helper()
	parts := strings.Split(strings.TrimRight(out, "\n"), "\n\n")
	if len(parts) < 2 {
		t.Fatalf("no merge table below the item block:\n%s", out)
	}
	lines := strings.Split(parts[1], "\n")
	if strings.Join(strings.Fields(lines[0]), " ") != "MERGE ITEM VERIFIED" {
		t.Fatalf("merge table header %q:\n%s", lines[0], out)
	}
	for _, l := range lines[1:] {
		rows = append(rows, strings.Fields(l))
	}
	if len(parts) > 2 {
		summary = strings.Split(parts[2], "\n")
	}
	return rows, summary
}

func TestOutcomesMerges(t *testing.T) {
	t.Parallel()
	w, m := outMergeRepo(t)
	chain := strings.Fields(claimGit(w, "rev-list", "--first-parent", "--reverse", "origin/main"))
	if len(chain) != 12 {
		t.Fatalf("fixture's first-parent chain has %d commits, want 12", len(chain))
	}
	// Each first-parent commit, oldest first, with its item and VERIFIED.
	want := []struct{ sha, item, verified string }{
		{chain[0], "-", "none"},                     // init
		{m["file"], "T-1", "none"},                  // a filing merge: no T-1/ directory
		{m["T-1"], "T-1", "tests"},                  // " Pass " reads pass (D-025 §5)
		{m["T-15"], "T-15", "none"},                 // a failing verdict
		{m["fix"], "T-15", "none"},                  // a direct fix naming T-15
		{chain[5], "T-1", "tests"},                  // a direct feat naming T-1 carries its verdict
		{chain[6], "-", "none"},                     // ST-1 names no item
		{m["t2"], "T-2", "gate+tests+smoke+verify"}, // current gate, last ## Verify passes
		{m["t3"], "T-3", "smoke"},                   // stale gate, failing verdict and verify
		{m["outage"], "-", "none"},                  // a direct push naming no item
		{m["judge"], "-", "none"},                   // a decision's judge branch
		{m["t2fix"], "T-2", "tests+smoke+verify"},   // single parent: its own head, so the gate is stale
	}

	t.Run("T-049 AC-1: factory log --outcomes prints, under the item rows, one row per first-parent commit of the base naming gate, tests, smoke and verify joined by + in that order, or none", func(t *testing.T) {
		out, errs, code := shipRun(t, w, nil, "--offline", "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		if got := strings.Join(outRows(t, out)["(order)"], " "); got != "T-1 T-15 T-2 T-3" {
			t.Errorf("item rows %q, want T-1 T-15 T-2 T-3 unchanged above the merge table", got)
		}
		rows, _ := outMerges(t, out)
		if len(rows) != len(want) {
			t.Fatalf("%d merge rows, want %d:\n%s", len(rows), len(want), out)
		}
		for i, wt := range want {
			if got, exp := strings.Join(rows[i], " "), wt.sha[:7]+" "+wt.item+" "+wt.verified; got != exp {
				t.Errorf("merge row %d %q, want %q", i, got, exp)
			}
		}
	})

	t.Run("T-049 AC-1: a gate record of another command is not gate, and a ## Verify whose first line is not result: pass is not verify", func(t *testing.T) {
		w2, _ := outRepo(t, "commands:\n  gate: make other\n")
		toolsGit(t, w2, "checkout", "-q", "-b", "feat/T-4-e")
		toolsWrite(t, w2, "f.go", "package f\n", 0o644)
		toolsWrite(t, w2, "docs/work-items/T-4.md", claimItem("T-4", "x", "done", "feature"), 0o644)
		toolsGit(t, w2, "add", "-A")
		toolsGit(t, w2, "commit", "-qm", "feat(f): f (T-4)")
		head := claimGit(w2, "rev-parse", "HEAD")
		toolsWrite(t, w2, "docs/work-items/T-4/gate.md", outGateRecord("make check", head, "pass", "fail"), 0o644)
		toolsWrite(t, w2, "docs/work-items/T-4/ship-notes.md", "## Verify\n\nit passed\nresult: pass\n", 0o644)
		toolsGit(t, w2, "add", "-A")
		toolsGit(t, w2, "commit", "-qm", "chore(T-4): gate pass")
		toolsGit(t, w2, "checkout", "-q", "main")
		toolsGit(t, w2, "merge", "-q", "--no-ff", "-m", "Merge pull request #4 from x/feat/T-4-e", "feat/T-4-e")
		toolsGit(t, w2, "push", "-q", "origin", "main")
		toolsGit(t, w2, "fetch", "-q", "origin")
		out, errs, code := shipRun(t, w2, nil, "--offline", "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		rows, _ := outMerges(t, out)
		if got := strings.Join(rows[len(rows)-1][1:], " "); got != "T-4 none" {
			t.Errorf("T-4's merge reads %q, want T-4 none: the record is of make check, not make other; smoke failed; verify's first line is not its result", got)
		}
	})

	t.Run("T-049 AC-2: a commit naming no item, pushed directly or merged from a decision's judge branch, reads none; a merge's head is its second parent, a single-parent commit is its own head", func(t *testing.T) {
		out, errs, code := shipRun(t, w, nil, "--offline", "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		rows, _ := outMerges(t, out)
		if len(rows) != len(want) {
			t.Fatalf("%d merge rows, want %d:\n%s", len(rows), len(want), out)
		}
		for _, i := range []int{0, 6, 9, 10} {
			if got := strings.Join(rows[i][1:], " "); got != "- none" {
				t.Errorf("merge row %d (%s) reads %q, want - none", i, want[i].sha[:7], got)
			}
		}
		// T-2's merge is gated (its second parent is the gated head);
		// the direct fix naming T-2 is its own head, which changed code
		// since the record, so it carries tests, smoke and verify but not
		// gate.
		if got := rows[7][2]; got != "gate+tests+smoke+verify" {
			t.Errorf("T-2's merge reads %q, want gate+tests+smoke+verify", got)
		}
		if got := rows[11][2]; got != "tests+smoke+verify" {
			t.Errorf("the direct fix naming T-2 reads %q, want tests+smoke+verify", got)
		}
	})

}
