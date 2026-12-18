package state

import "testing"

func TestAsProposed(t *testing.T) {
	t.Parallel()
	dec := func(status, context, decision string) string {
		s := "# D-1 — Gates are tests\n\n**Date**: 2026-11-01\n\n**status**: " + status + "\n\n**Origin**: origin words.\n\n"
		if context != "" {
			s += "**Context**: " + context + "\n\n"
		}
		return s + "**Decision**:\n\n" + decision + "\n\n**Consequences**: none.\n"
	}
	t.Run("the judge branch's edit and a later base edit are not read: the first version is", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/decisions/D-1.md", dec("proposed", "why words.", "1. first words."))
		r.commit("propose")
		r.write("docs/decisions/D-1.md", dec("proposed", "why words.", "1. later base words."))
		r.commit("later")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "docs/D-1-judge")
		r.write("docs/decisions/D-1.md", dec("accepted", "why words.", "1. judge words."))
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("accept", "x"))
		r.commit("judge D-1")
		r.git("push", "-q", "-u", "origin", "docs/D-1-judge")
		r.git("switch", "-q", "main")
		e := r.parsed(decYml)
		calls := e.OwnerCalls()
		if len(calls) != 1 {
			t.Fatalf("OwnerCalls = %v", calls)
		}
		got := e.AsProposed(calls[0])
		want := AsProposedDecision{ID: "D-1", Title: "Gates are tests", Context: "**Context**: why words.", Decision: "**Decision**:\n\n1. first words."}
		if got != want {
			t.Errorf("AsProposed = %#v, want %#v", got, want)
		}
	})
	t.Run("a decision with no Context reads its Decision alone", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/decisions/D-1.md", dec("accepted", "", "1. only words."))
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("person", "x"))
		r.commit("decided")
		r.git("push", "-q", "origin", "main")
		e := r.parsed(decYml)
		got := e.AsProposed(e.OwnerCalls()[0])
		if got.Context != "" || got.Decision != "**Decision**:\n\n1. only words." {
			t.Errorf("AsProposed = %#v", got)
		}
	})
}
