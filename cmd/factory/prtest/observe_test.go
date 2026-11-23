package prtest

import (
	"strings"
	"testing"
)

// observedSec is the body's "## Observed judge: <judge>" section.
func observedSec(body, judge string) string {
	_, sec, ok := strings.Cut(body, "## Observed judge: "+judge+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(sec, "\n## "); i >= 0 {
		sec = sec[:i]
	}
	return sec
}

func TestObservedJudgeInPullRequest(t *testing.T) {
	t.Parallel()
	const (
		important = "Important: a/one_test.go:1: asserts nothing; observed"
		specLine  = "AC-1 is vague: an observed spec finding"
	)

	t.Run("T-050 AC-3: factory pr prints each observed judge's verdict and findings under Observed judge, carries none under Not checked, and does not draft for an observed fail", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "observe: [tests, spec]\n")
		// The spec judge's fail at the item's blob after the claim, then
		// the ship's done commit, which edits only the status line.
		blob := claimGit(wt, "hash-object", "docs/work-items/T-1.md")
		toolsWrite(t, wt, "docs/work-items/T-1/judgments/spec.md", "---\njudge: spec\nverdict: fail\nsha: "+blob+"\n---\n\n## Findings\n\n- "+specLine+"\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "docs(T-1): spec judged")
		findingsVerdict(t, wt, "fail", important, nitLine)
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" || got.Next != "sf-ship" {
			t.Fatalf("an observed fail reads %s → %s, want verified → sf-ship", got.State, got.Next)
		}
		item := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md")
		toolsWrite(t, wt, "docs/work-items/T-1.md", strings.Replace(item, "status: in-progress", "status: done", 1), 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): done")

		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Errorf("an observed fail drafted the pull request:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		tests := observedSec(body, "tests")
		for _, want := range []string{"docs/work-items/T-1/judgments/tests.md: verdict fail", "current at the pushed head", "routed as a pass", "- " + important, "- " + nitLine} {
			if !strings.Contains(tests, want) {
				t.Errorf("Observed judge: tests lacks %q:\n%s", want, body)
			}
		}
		spec := observedSec(body, "spec")
		for _, want := range []string{"docs/work-items/T-1/judgments/spec.md: verdict fail", "current at the pushed head", "- " + specLine} {
			if !strings.Contains(spec, want) {
				t.Errorf("Observed judge: spec lacks %q:\n%s", want, body)
			}
		}
		if strings.Index(body, "## Observed judge: tests") > strings.Index(body, "## Observed judge: spec") || strings.Index(body, "## Observed judge: spec") > strings.Index(body, "## Not checked") {
			t.Errorf("sections out of order:\n%s", body)
		}
		nc := notChecked(body)
		for _, l := range []string{important, nitLine, specLine, "The tests judge:"} {
			if strings.Contains(nc, l) {
				t.Errorf("Not checked holds %q:\n%s", l, nc)
			}
		}
		_, tj, _ := strings.Cut(body, "## Tests judge\n")
		if !strings.Contains(tj, ": fail, observed. It covers the pushed head") {
			t.Errorf("Tests judge lacks the observed cover line:\n%s", body)
		}
		// The engine reads that line back: the open pull request is shipped.
		// The forge answers with the body factory pr wrote: unasked, a done
		// branch reads as before ship (BUG-021).
		prEnv, _ := reviewGH(t, body, nil)
		out, errs, code := shipRun(t, w, prEnv, "--json", "state", "T-1")
		if code != 0 {
			t.Fatalf("factory state exited %d:\n%s%s", code, out, errs)
		}
		if got := states(t, out)["T-1"]; got.State != "shipped" {
			t.Errorf("after pr, the observed item reads %s → %s, want shipped", got.State, got.Next)
		}

		// An edit to the item beyond its status makes the spec verdict not current.
		toolsWrite(t, wt, "docs/work-items/T-1.md", strings.Replace(item, "status: in-progress", "status: done", 1)+"\nAn edit.\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): edit")
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if spec := observedSec(shipRead(t, bodyFile), "spec"); !strings.Contains(spec, "not current at the pushed head") {
			t.Errorf("an edited item's spec verdict reads current:\n%s", spec)
		}
	})

	t.Run("T-050 AC-3: without observe, a current fail drafts and no Observed judge section is written", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		findingsVerdict(t, wt, "fail", important)
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(shipRead(t, logFile), "--draft") {
			t.Errorf("an enforced fail did not draft")
		}
		if body := shipRead(t, bodyFile); strings.Contains(body, "## Observed judge") {
			t.Errorf("an enforced judge got an Observed judge section:\n%s", body)
		}
	})
}
