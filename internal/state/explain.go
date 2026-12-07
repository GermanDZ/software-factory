package state

import (
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// ownerQuestions is planned's route to the owner: Engine.owner, with the
// plan's ref kept on the row when the item reads needs-owner, so Explain
// can show the questions (T-096).
func (e *Engine) ownerQuestions(s *State, verdictRef, ref, id, plan string) Name {
	n := e.owner(s, verdictRef, ref, id, plan)
	if n == NeedsOwner {
		s.questionsAt = ref
	}
	return n
}

// Explain fills what a wait on the owner is for, on the row Of returned
// (T-096, D-173): a needs-owner item's kept plan questions, as plan.md
// words them at the ref planned read them at, and a proposed decision's
// decision text and who decides it. Every other row is left as it is.
// Only factory state calls it; the lists keep one row each.
func (e *Engine) Explain(s *State) {
	if s.State == NeedsOwner && s.questionsAt != "" {
		if text, ok := e.questionsSection(s.questionsAt, s.ID); ok {
			s.OwnerQuestions = strings.Trim(text, "\n")
		}
		return
	}
	d, ok := e.Decisions[s.ID]
	if !ok || s.State != Proposed {
		return
	}
	s.Decision = d.Text
	if s.Decision == "" {
		s.Decision = d.Path + " has no decision part"
	}
	edit := "set " + d.ID + "'s **status** to something other than proposed on " + adapter.Short(e.Adapter.Base) + ", and it reads decided"
	if e.Adapter.Runs("owner") {
		s.DecidedBy = "the owner judge (sf-judge-owner) decides it in the owner's place, unless the owner decides it first: " + edit
	} else {
		s.DecidedBy = "the owner: no owner judge runs; " + edit
	}
}

var (
	decisionPartRe    = regexp.MustCompile(`(?ims)^\*\*decision\*\*:[ \t]*(.*?)(?:^\*\*[^*\n]+\*\*:|\z)`)
	decisionHeadingRe = regexp.MustCompile(`(?ims)^##[ \t]*decision[ \t]*$(.*?)(?:^##?\s|\z)`)
)

// DecisionText is a decision's decision part (D-173 §2): the text after
// `**Decision**:` up to the next `**<Label>**:` line; else the section
// under a `## Decision` heading, as written; else "".
func DecisionText(body []byte) string {
	b := strings.ReplaceAll(string(body), "\r\n", "\n")
	if m := decisionPartRe.FindStringSubmatch(b); m != nil {
		return strings.Trim(strings.TrimRight(m[1], " \t\n"), "\n")
	}
	if m := decisionHeadingRe.FindStringSubmatch(b); m != nil {
		return strings.Trim(strings.TrimRight(m[1], " \t\n"), "\n")
	}
	return ""
}
