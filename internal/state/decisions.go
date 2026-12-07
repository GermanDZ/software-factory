package state

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
)

// The decision states (T-031, D-055 §2). A proposed decision is a row with
// its own id, as an item is, so next, brief, step and run take it.
const (
	Proposed    Name = "proposed"     // status proposed, no current owner verdict: the owner judge is owed
	Judged      Name = "judged"       // a current accept or supersede on docs/<ID>-judge the base lacks
	NeedsPerson Name = "needs-person" // a current person verdict: one of D-054 §2's cases waits on a person
	Decided     Name = "decided"      // no longer proposed, or the base holds a current accept or supersede
)

// DecisionStatus is a decision's **status**: line (the decision template's).
// The engine and factory pr's Decisions section read it the same way.
var DecisionStatus = regexp.MustCompile(`(?im)^\*\*status\*\*:[ \t]*(.*?)[ \t\r]*$`)

var (
	decisionFileRe  = regexp.MustCompile(`^D-\d+\.md$`)
	decisionTitleRe = regexp.MustCompile(`(?m)^#\s+D-\d+\s*[—-]+\s*(.*?)\s*$`)
)

// Decision is one decision file of the adapter's decisions directory, as
// the base holds it.
type Decision struct {
	ID, Title, Status, Path string
	// Text is the decision part (DecisionText), for factory state (T-096).
	Text string
}

// DecisionsDir is the adapter's decisions directory, or "" when decisions
// is unset or names one file: then no decision is a row (D-028 §3, AC-15).
func (e *Engine) DecisionsDir() string {
	d := strings.Trim(strings.TrimSpace(e.Adapter.Decisions), "/")
	if d == "" || strings.HasSuffix(d, ".md") {
		return ""
	}
	return d
}

// loadDecisions reads the base's D-NNN.md files of the decisions directory,
// not recursively, so judgments/ stays out.
func (e *Engine) loadDecisions() error {
	e.Decisions = map[string]Decision{}
	dir := e.DecisionsDir()
	if dir == "" {
		return nil
	}
	entries, ok, err := e.cat.Tree(e.Adapter.Base + ":" + strings.Trim(dir, "/"))
	if err != nil {
		return err
	}
	if !ok {
		return nil // no such directory on the base
	}
	for _, en := range entries {
		if !decisionFileRe.MatchString(en.Name) {
			continue
		}
		p := strings.Trim(dir, "/") + "/" + en.Name
		obj, ok, err := e.cat.Read(en.SHA)
		if err != nil {
			return err
		}
		if !ok {
			continue // missing
		}
		body := obj.Body
		id := strings.TrimSuffix(p[strings.LastIndex(p, "/")+1:], ".md")
		d := Decision{ID: id, Path: p}
		if m := DecisionStatus.FindSubmatch(body); m != nil {
			d.Status = strings.ToLower(strings.TrimSpace(string(m[1])))
		}
		if m := decisionTitleRe.FindSubmatch(body); m != nil {
			d.Title = string(m[1])
		}
		d.Text = DecisionText(body)
		e.Decisions[id] = d
	}
	return nil
}

// judgeBranch is the decision's branch, named exactly docs/<id>-judge: the
// local one when strictly ahead of the remote, unmerged (D-055 §3).
func (e *Engine) judgeBranch(id string) string {
	name := "docs/" + id + "-judge"
	remote := "origin/" + name
	hasLocal, hasRemote := slices.Contains(e.branches, name), slices.Contains(e.branches, remote)
	switch {
	case hasRemote && !e.merged(remote):
		if hasLocal && e.ahead(name, remote) {
			return name
		}
		return remote
	case hasLocal && !e.merged(name):
		return name
	}
	return ""
}

// DecisionVerdict reads <decisions>/judgments/<id>.md at ref: accept,
// supersede or person, its sha the decision's blob as the judge was given
// it (D-055 §1). A file that does not parse counts as none, with a note.
func (e *Engine) DecisionVerdict(ref, id string) (Verdict, bool) {
	path := e.DecisionsDir() + "/judgments/" + id + ".md"
	b, ok := e.Show(ref, path)
	if !ok {
		return Verdict{}, false
	}
	var v Verdict
	body, err := items.Frontmatter(b, &v)
	if err != nil {
		return Verdict{Note: path + " does not parse, so it counts as none: " + err.Error()}, false
	}
	v.Body = string(body)
	return v, true
}

// decisionOf derives a decision's state. Currency is always against the
// base's blob of the decision, the one the judge was given, wherever the
// verdict is read; a verdict file's findings are notes in every state.
func (e *Engine) decisionOf(d Decision) (s State) {
	s = State{ID: d.ID, Title: d.Title}
	defer func() {
		s.Next = nextStep[s.State]
		if s.State == Proposed && !e.Adapter.Runs("owner") {
			s.Next = ""
			s.Notes = append(s.Notes, "the adapter runs no owner judge")
		}
	}()
	vpath := e.DecisionsDir() + "/judgments/" + d.ID + ".md"
	ref := e.judgeBranch(d.ID)
	if ref != "" && e.LookupPR != nil {
		short := strings.TrimPrefix(ref, "origin/")
		if pr, err := e.LookupPR(short); err != nil {
			s.Notes = append(s.Notes, "pull request lookup failed: "+err.Error())
		} else if pr != nil && pr.State == "OPEN" {
			s.PR = pr.URL
		} else if pr != nil {
			s.Notes = append(s.Notes, strings.ToLower(pr.State)+" "+pr.URL)
			if pr.State == "CLOSED" {
				ref = ""
			}
		}
	}
	if ref != "" {
		s.Branch = strings.TrimPrefix(ref, "origin/")
	}
	// judged: what a verdict at r says, and whether it is current.
	judged := func(r string) (Verdict, string, bool) {
		v, ok := e.DecisionVerdict(r, d.ID)
		if !ok {
			if v.Note != "" {
				s.Notes = append(s.Notes, v.Note)
			}
			return v, "", false
		}
		verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
		s.Notes = append(s.Notes, "the owner judge's verdict is "+strconv.Quote(verdict)+", in "+vpath+" at "+adapter.Short(r))
		s.Notes = append(s.Notes, findingNotes(v.Findings(), vpath)...)
		switch {
		case verdict != "accept" && verdict != "supersede" && verdict != "person":
			s.Notes = append(s.Notes, "the owner verdict "+strconv.Quote(v.Verdict)+" is not accept, supersede or person: it counts as none")
			return v, "", false
		case !e.current(v.SHA, e.Adapter.Base, d.Path):
			s.Notes = append(s.Notes, "the owner verdict is stale: the decision changed since it was judged")
			return v, "", false
		}
		s.judged(v)
		return v, verdict, true
	}
	if d.Status != "proposed" {
		s.State = Decided
		judged(e.Adapter.Base)
		return s
	}
	if jv, v, ok := judged(e.Adapter.Base); ok {
		s.State = Decided
		if v == "person" {
			s.State = NeedsPerson
			s.asked(jv)
			s.WaitingSince = e.lastWrite(e.Adapter.Base, e.DecisionsDir()+"/judgments/"+d.ID+".md")
		}
		return s
	}
	if ref != "" {
		if jv, v, ok := judged(ref); ok {
			s.State = Judged
			if v == "person" {
				s.State = NeedsPerson
				s.asked(jv)
				s.WaitingSince = e.lastWrite(ref, e.DecisionsDir()+"/judgments/"+d.ID+".md")
			}
			// Under merge: self a judged branch that no longer merges goes
			// back to the owner judge, which merges the base and judges
			// again (T-035, D-071 §6).
			if s.State == Judged && e.MergesSelf() {
				if _, _, conflict, err := e.mergeTree(e.Adapter.Base, ref); err == nil && conflict {
					s.Notes = append(s.Notes, "conflicts with "+adapter.Short(e.Adapter.Base))
					s.State = Proposed
				}
			}
			return s
		}
	}
	s.State = Proposed
	return s
}

// decisionRows are the decisions a list shows, lowest id first: proposed,
// judged and needs-person, and none when the adapter runs no owner judge.
func (e *Engine) decisionRows() []State {
	if !e.Adapter.Runs("owner") {
		return nil
	}
	return e.decisionsIn(Proposed, Judged, NeedsPerson)
}

// ProposedDecisions are the decisions whose derived state is proposed,
// lowest id first, whatever judges the adapter runs: factory decisions
// names them when no decision was judged in the owner's place (BUG-029).
func (e *Engine) ProposedDecisions() []State {
	return e.decisionsIn(Proposed)
}

// decisionsIn derives every decision of the base, lowest id first, and
// keeps those in one of the states.
func (e *Engine) decisionsIn(states ...Name) []State {
	ids := make([]string, 0, len(e.Decisions))
	for id := range e.Decisions {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		x, _ := strconv.Atoi(strings.TrimPrefix(a, "D-"))
		y, _ := strconv.Atoi(strings.TrimPrefix(b, "D-"))
		return x - y
	})
	var out []State
	for _, id := range ids {
		s := e.decisionOf(e.Decisions[id])
		if slices.Contains(states, s.State) {
			out = append(out, s)
		}
	}
	return out
}

// IsDecision says whether id names a decision the base holds.
func (e *Engine) IsDecision(id string) bool {
	_, ok := e.Decisions[id]
	return ok
}
