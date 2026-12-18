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
	t.Run("a marker with a note before its colon starts the section, and only a known field or a heading outside a fence ends it", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		body := "# D-1 — Gates are tests\n\n**status**: accepted\n\n**Context** (from the plan): why words.\n\n**Decision** (agent's choice):\n\n1. first words.\n\n```sh\n# a comment in a fence\n```\n\n**Not taken, and why**: other words.\n\n## Rejected\n\nlast words.\n\n**Consequences**: none.\n"
		r.write("docs/decisions/D-1.md", body)
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("accept", "x"))
		r.commit("decided")
		r.git("push", "-q", "origin", "main")
		e := r.parsed(decYml)
		got := e.AsProposed(e.OwnerCalls()[0])
		if got.Context != "**Context** (from the plan): why words." {
			t.Errorf("Context = %q", got.Context)
		}
		want := "**Decision** (agent's choice):\n\n1. first words.\n\n```sh\n# a comment in a fence\n```\n\n**Not taken, and why**: other words."
		if got.Decision != want {
			t.Errorf("Decision = %q, want %q", got.Decision, want)
		}
	})
	t.Run("a decision renamed into its id reads its first version under that name, not the judge's", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/decisions/D-9.md", dec("proposed", "why words.", "1. first words."))
		r.commit("propose as D-9")
		r.git("mv", "docs/decisions/D-9.md", "docs/decisions/D-1.md")
		r.commit("renumber")
		r.write("docs/decisions/D-1.md", dec("accepted", "why words.", "1. judge words."))
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("accept", "x"))
		r.commit("judged")
		r.git("push", "-q", "origin", "main")
		e := r.parsed(decYml)
		if got := e.AsProposed(e.OwnerCalls()[0]); got.Decision != "**Decision**:\n\n1. first words." {
			t.Errorf("Decision = %q", got.Decision)
		}
	})
}
