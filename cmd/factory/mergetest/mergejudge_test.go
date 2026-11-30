package mergetest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

func TestMergeJudgeRoutes(t *testing.T) {
	t.Parallel()
	t.Run("T-087 AC-3: under a merge rubric a shipped item reads next sf-judge-merge with no verdict, none with a hold (DETAIL with the reason, next skips it), sf-ship with a merge; the verdict's own commit keeps the tests verdict and the gate record current", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, true, "")
		r := mergeRow(t, m.W, m.Env, "T-1", "status")
		if r == nil || r["state"] != "shipped" || r["next"] != "sf-judge-merge" {
			t.Fatalf("no verdict: row %v, want shipped, next sf-judge-merge", r)
		}
		// Ship notes edited after the gate: items only, the gate stays current.
		m.Commit(t, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nmore notes\n")
		if r := mergeRow(t, m.W, m.Env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-judge-merge" {
			t.Errorf("after an items-only commit: row %v, want shipped, next sf-judge-merge", r)
		}

		m.Verdict(t, "hold", "High risk", "R-2 Migrations: it adds a migration")
		r = mergeRow(t, m.W, m.Env, "T-1", "status")
		// shipped, not built: the tests verdict still covers the head after
		// the merge verdict's commit; gate_behind unset: the record's sha holds.
		if r == nil || r["state"] != "shipped" || r["next"] != "none" || r["merge_held"] != true || r["gate_behind"] != nil {
			t.Fatalf("hold: row %v, want shipped, next none, merge_held, no gate_behind", r)
		}
		out, _, _ := shipRun(t, m.W, m.Env, "status")
		if !strings.Contains(out, "waits on the owner") || !strings.Contains(out, "R-2 Migrations: it adds a migration") {
			t.Errorf("status's DETAIL does not say the owner merges it and why:\n%s", out)
		}
		if out, _, _ := shipRun(t, m.W, m.Env, "next"); strings.Contains(out, "T-1") {
			t.Errorf("factory next names the held T-1: %q", out)
		}

		m.Verdict(t, "merge", "Low risk", "R-1 Additive: it only adds code")
		if r := mergeRow(t, m.W, m.Env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" || r["merge_held"] != nil {
			t.Errorf("merge: row %v, want shipped, next sf-ship, not held", r)
		}
	})

	t.Run("T-087 AC-3: a commit outside the items directory after the verdict makes it stale, and the judge is owed again once the gate passes there", func(t *testing.T) {
		t.Parallel()
		// No tests judge, so the code commit leaves the item shipped and
		// only the merge verdict and the gate record go stale.
		m := factorytest.NewMergeJudge(t, true, "")
		lines := strings.Replace(claimGit(m.W, "show", "origin/main:.claude/factory.yml"), "judges: [tests]", "judges: []", 1)
		m.Verdict(t, "hold", "High risk", "R-2 Migrations")
		m.Commit(t, "a/two.go", "package a\n")
		cfg := t.TempDir() + "/factory.yml"
		toolsWrite(t, "/", cfg[1:], lines+"\n", 0o644)
		r := mergeRow(t, m.W, m.Env, "T-1", "--config", cfg, "status")
		if r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" || r["merge_held"] != nil {
			t.Fatalf("after a code commit: row %v, want shipped, next sf-ship (the gate first), not held", r)
		}
		out, _, _ := shipRun(t, m.W, m.Env, "--config", cfg, "status")
		if !strings.Contains(out, "merge verdict at") || !strings.Contains(out, "is stale") {
			t.Errorf("status does not say the merge verdict is stale:\n%s", out)
		}
		if out, errs, code := shipRun(t, m.W, nil, "--offline", "--config", cfg, "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		toolsGit(t, m.WT, "push", "-q", "origin", m.Branch)
		if r := mergeRow(t, m.W, m.Env, "T-1", "--config", cfg, "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-judge-merge" {
			t.Errorf("after the gate ran again: row %v, want shipped, next sf-judge-merge", r)
		}
	})

	t.Run("T-087 AC-3: with no rubric named, merge self routes a shipped item to sf-ship and never to the merge judge", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, false, "")
		if r := mergeRow(t, m.W, m.Env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
			t.Errorf("no rubric: row %v, want shipped, next sf-ship", r)
		}
		m.Verdict(t, "hold", "High risk", "ignored")
		if r := mergeRow(t, m.W, m.Env, "T-1", "status"); r == nil || r["next"] != "sf-ship" || r["merge_held"] != nil {
			t.Errorf("no rubric, a hold verdict on the branch: row %v, want next sf-ship, not held", r)
		}
	})
}

func TestMergeJudgeMergeTool(t *testing.T) {
	t.Parallel()
	merged := func(t *testing.T, m *factorytest.MergeJudge) bool {
		return strings.Contains(m.Logged(t), "pr merge 7 --merge")
	}
	t.Run("T-087 AC-2: a current merge verdict is merged whatever box the body ticks; a hold or no verdict makes no pr merge call and says why", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, true, "")
		out, errs, code := shipRun(t, m.W, m.Env, "merge", "T-1")
		if code != 0 || merged(t, m) || !strings.Contains(out, "merge: no current merge verdict") {
			t.Errorf("no verdict: merge exited %d, merged %v:\n%s%s", code, merged(t, m), out, errs)
		}
		m.Verdict(t, "hold", "High risk", "R-2 Migrations: it adds a migration")
		out, errs, code = shipRun(t, m.W, m.Env, "merge", "T-1")
		if code != 0 || merged(t, m) || !strings.Contains(out, "merge: the merge judge holds it: R-2 Migrations: it adds a migration; not merged: the owner merges it") {
			t.Errorf("hold: merge exited %d, merged %v:\n%s%s", code, merged(t, m), out, errs)
		}
		// The body ticks High risk; the verdict is what counts.
		m.Verdict(t, "merge", "Low risk", "R-1 Additive")
		out, errs, code = shipRun(t, m.W, m.Env, "merge", "T-1")
		if code != 0 || strings.Count(m.Logged(t), "pr merge 7 --merge") != 1 {
			t.Errorf("merge: merge exited %d, log:\n%s\n%s%s", code, m.Logged(t), out, errs)
		}
	})

	t.Run("T-087 AC-2: a merge verdict a code commit made stale reads as none", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, true, "")
		m.Verdict(t, "merge", "Low risk", "R-1 Additive")
		m.Commit(t, "a/two.go", "package a\n")
		out, errs, code := shipRun(t, m.W, m.Env, "merge", "T-1")
		if code != 0 || merged(t, m) {
			t.Errorf("stale verdict: merge exited %d, merged %v:\n%s%s", code, merged(t, m), out, errs)
		}
	})

	t.Run("T-087 AC-2: with no rubric named, merge self merges as today", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, false, "")
		out, errs, code := shipRun(t, m.W, m.Env, "merge", "T-1")
		if code != 0 || !merged(t, m) {
			t.Errorf("no rubric: merge exited %d, log:\n%s\n%s%s", code, m.Logged(t), out, errs)
		}
	})
}
