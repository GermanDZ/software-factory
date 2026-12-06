package state

import (
	"strconv"
	"strings"
)

// BranchDecision is a decision file an item's branch adds, read at the
// branch (T-035, D-071 §3): it is judged on that branch, not as a row.
type BranchDecision struct {
	ID, Path, Status string
	// Blob is the decision's blob at the branch.
	Blob string
	// Verdict is <decisions>/judgments/<ID>.md at the branch, when HasVerdict.
	Verdict    Verdict
	HasVerdict bool
	// Current: the verdict is accept, supersede or person, and its sha pins
	// Blob, the decision as the judge left it.
	Current bool
}

// Owed: the owner judge is owed on it, since it reads proposed or has a
// verdict, and no current accept or supersede pins its blob.
func (d BranchDecision) Owed() bool {
	if d.Current {
		return false
	}
	return d.Status == "proposed" || d.HasVerdict
}

// Person: a current person verdict passes it to a person.
func (d BranchDecision) Person() bool {
	return d.Current && strings.EqualFold(strings.TrimSpace(d.Verdict.Verdict), "person")
}

// BranchDecisions lists the D-NNN.md files directly under the decisions
// directory that ref adds against its merge-base with the base, with their
// verdicts on ref. A decision ref only edits is not listed.
func (e *Engine) BranchDecisions(ref string) []BranchDecision {
	dir := e.DecisionsDir()
	if dir == "" || ref == "" {
		return nil
	}
	out, err := git(e.Root, "diff", "--no-renames", "--name-only", "--diff-filter=A", e.Adapter.Base+"..."+ref, "--", dir+"/")
	if err != nil {
		return nil
	}
	var list []BranchDecision
	for _, p := range strings.Fields(string(out)) {
		name := strings.TrimPrefix(p, dir+"/")
		if strings.Contains(name, "/") || !decisionFileRe.MatchString(name) {
			continue // judgments/ and deeper
		}
		d := BranchDecision{ID: strings.TrimSuffix(name, ".md"), Path: p}
		if obj, ok := e.info(ref + ":" + p); ok {
			d.Blob = obj.SHA
		}
		if text, ok := e.Show(ref, p); ok {
			if m := DecisionStatus.FindSubmatch(text); m != nil {
				d.Status = strings.ToLower(strings.TrimSpace(string(m[1])))
			}
		}
		d.Verdict, d.HasVerdict = e.DecisionVerdict(ref, d.ID)
		switch strings.ToLower(strings.TrimSpace(d.Verdict.Verdict)) {
		case "accept", "supersede", "person":
			d.Current = d.HasVerdict && e.current(d.Verdict.SHA, ref, p)
		}
		list = append(list, d)
	}
	return list
}

// branchDecided routes an item whose branch adds decisions under merge:
// self with the owner judge (T-035, D-071 §3): a current person verdict is
// needs-person, an owed decision sends the item to the owner judge (owed
// true); otherwise n stands.
func (e *Engine) branchDecided(s *State, ref string, n Name) (Name, bool) {
	if e.Adapter.Merge != "self" || !e.Adapter.Runs("owner") {
		return n, false
	}
	if n != Built && n != Verified && n != Shipped {
		return n, false
	}
	list := e.BranchDecisions(ref)
	for _, d := range list {
		if d.Person() {
			s.asked(d.Verdict)
			vpath := e.DecisionsDir() + "/judgments/" + d.ID + ".md"
			s.WaitingSince = e.lastWrite(ref, vpath)
			s.Notes = append(s.Notes, d.ID+", added on the branch: the owner judge passed it to a person; its findings:")
			s.Notes = append(s.Notes, findingNotes(d.Verdict.Findings(), vpath)...)
			return NeedsPerson, false
		}
	}
	owed := false
	for _, d := range list {
		if !d.Owed() {
			continue
		}
		owed = true
		why := "no owner verdict"
		if d.HasVerdict && !d.Current {
			why = "its owner verdict (" + strconv.Quote(d.Verdict.Verdict) + ") does not pin its blob at the branch"
		}
		s.Notes = append(s.Notes, d.ID+", added on the branch, is owed the owner judge: "+why)
	}
	return n, owed
}
