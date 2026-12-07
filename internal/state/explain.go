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
// (T-096, D-177): a needs-owner item's kept plan questions, as plan.md
// words them at the ref planned read them at, and a proposed decision's
// decision text and who decides it. Every other row is left as it is.
// Only factory state calls it; the lists keep one row each.
func (e *Engine) Explain(s *State) {
	if s.State == NeedsOwner && s.questionsAt != "" {
		if text, ok := e.questionsSection(s.questionsAt, s.ID); ok {
			s.OwnerQuestions = trimText(text)
		}
		return
	}
	d, ok := e.Decisions[s.ID]
	if !ok || s.State != Proposed {
		return
	}
	if b, ok := e.Show(e.Adapter.Base, d.Path); ok {
		s.Decision = DecisionText(b)
	}
	if s.Decision == "" {
		s.Decision = d.Path + " has no decision part"
	}
	edit := "set " + d.ID + "'s **status** to something other than proposed on " + adapter.Short(e.Adapter.Base) + ", and it reads decided"
	if e.Adapter.Runs("owner") {
		s.DecidedBy = "the owner judge (sf-judge-owner) decides it in the owner's place, unless the owner decides it first: " + edit
	} else {
		s.DecidedBy = "the owner alone: " + edit
	}
}

// trimText is text with CRLF read as LF and no blank lines or trailing
// blanks at either end; the lines' own leading blanks stay.
func trimText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

var (
	// labelRe is a `**Label**:` line: `**Label**:`, `**Label:**` or
	// `**Label** (a note):`, the label in the first group, what follows on
	// the line in the second.
	labelRe   = regexp.MustCompile(`^\*\*([^*\n]+?)(?::\*\*|\*\*[ \t]*(?:\([^)\n]*\))?[ \t]*:)[ \t]*(.*)$`)
	headingRe = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)[ \t#]*$`)
	fenceRe   = regexp.MustCompile("^ {0,3}(```|~~~)")
)

// DecisionText is a decision's decision part (D-177 §2), as written: the
// text after a `**Decision**:` label (`**Decision:**`, `**Decision** (a
// note):` too) up to the next label line or heading; or the section under
// a heading of level two or more that starts with Decision (`## Decision`,
// `### Decision Outcome`) up to the next heading of its level or above;
// whichever comes first. Lines inside a fence never end it. "" when there
// is neither.
func DecisionText(body []byte) string {
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	var out []string
	start, level := -1, 0 // level 0: a label's part
	fenced := false
	for i, l := range lines {
		if fenceRe.MatchString(l) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if m := labelRe.FindStringSubmatch(l); m != nil && strings.EqualFold(strings.TrimSpace(m[1]), "decision") {
			start, out = i, []string{m[2]}
			break
		}
		if m := headingRe.FindStringSubmatch(l); m != nil && len(m[1]) >= 2 && strings.HasPrefix(strings.ToLower(m[2]), "decision") {
			start, level = i, len(m[1])
			break
		}
	}
	if start < 0 {
		return ""
	}
	fenced = false
	for _, l := range lines[start+1:] {
		if fenceRe.MatchString(l) {
			fenced = !fenced
		} else if !fenced {
			if m := headingRe.FindStringSubmatch(l); m != nil && (level == 0 || len(m[1]) <= level) {
				break
			}
			if level == 0 && labelRe.MatchString(l) {
				break
			}
		}
		out = append(out, l)
	}
	return trimText(strings.Join(out, "\n"))
}
