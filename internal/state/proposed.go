package state

import (
	"regexp"
	"strings"
)

// AsProposedDecision is a decision as it was proposed, for a blind read (T-118,
// D-A): its title and its Context and Decision paragraphs, nothing else of
// the file. A section the decision does not have is "".
type AsProposedDecision struct {
	ID, Title, Context, Decision string
}

// proposedEndRe is a line that ends a Context or Decision paragraph: one
// of the decision template's fields, a note in parentheses allowed before
// its colon. Another bold field (**Not taken, and why**:) is part of the
// paragraph it sits in.
var proposedEndRe = regexp.MustCompile(`(?i)^\*\*(Date|status|Accepted by|Origin|Context|Decision|Consequences|Supersedes)\*\*(\s*\([^)]*\))?:`)

// AsProposed reads c's decision as the oldest commit at c.Ref that added
// it holds it, else as c.Ref holds it, and keeps its title (else c.Title)
// and its Context and Decision paragraphs, each from its marker line up to
// the next of the template's fields or heading. Status, Accepted by, Origin,
// Consequences and Supersedes never reach the result.
func (e *Engine) AsProposed(c OwnerCall) AsProposedDecision {
	path := e.DecisionsDir() + "/" + c.ID + ".md"
	var body []byte
	if out, err := git(e.Root, "log", "--no-show-signature", "--no-renames", "--diff-filter=A", "--format=%H", "--end-of-options", c.Ref, "--", path); err == nil {
		lines := strings.Fields(string(out))
		if len(lines) > 0 {
			body, _ = e.Show(lines[len(lines)-1], path)
		}
	}
	if body == nil {
		body, _ = e.Show(c.Ref, path)
	}
	p := AsProposedDecision{ID: c.ID, Title: c.Title}
	if m := decisionTitleRe.FindSubmatch(body); m != nil {
		p.Title = string(m[1])
	}
	p.Context = proposedSection(string(body), "Context")
	p.Decision = proposedSection(string(body), "Decision")
	return p
}

// proposedSection is the paragraph that starts at the line **<name>**:
// (a note in parentheses allowed before the colon) and runs to the next of
// the template's fields or a heading outside a code fence, trimmed; ""
// when the file has none.
func proposedSection(body, name string) string {
	start := regexp.MustCompile(`^\*\*` + name + `\*\*(\s*\([^)]*\))?:`)
	var keep []string
	in, fence := false, false
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if in {
			if strings.HasPrefix(strings.TrimSpace(l), "```") {
				fence = !fence
			}
			if !fence && (proposedEndRe.MatchString(l) || strings.HasPrefix(l, "#")) {
				break
			}
			keep = append(keep, l)
			continue
		}
		if start.MatchString(l) {
			in = true
			keep = append(keep, l)
		}
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}
