package tools

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// The overrules an overrule refuses, before anything is written or pushed
// (T-097, D-178 §5). Each door words and codes them itself: the dashboard
// as an HTTP status, factory overrule as its exit.
var (
	ErrNoSentence   = errors.New("overruling takes the owner's call as a sentence")
	ErrNoDecision   = errors.New("no such decision")
	ErrSuperseded   = errors.New("already superseded")
	ErrNoStatusLine = errors.New("no **status** line")
)

// overruleErr says what an overrule refused in its own words and is one
// of the errors above for errors.Is.
type overruleErr struct {
	kind error
	msg  string
}

func (o *overruleErr) Error() string { return o.msg }
func (o *overruleErr) Unwrap() error { return o.kind }

func refused(kind error, format string, a ...any) error {
	return &overruleErr{kind, fmt.Sprintf(format, a...)}
}

// OverruleReq is one overrule: the decision, the owner's sentence, the
// moment, and the door it came through, which the new decision, its
// commit and its pull request name.
type OverruleReq struct {
	ID, Sentence string
	Now          time.Time
	// Via is the door as Accepted by names it ("factory dashboard",
	// "factory overrule"); From says it in the title and the Context
	// ("from the dashboard"); Footer ends the pull request's body.
	Via, From, Footer string
	// PR opens the pull request through the forge; false pushes the
	// branch alone (factory --offline overrule).
	PR bool
	// Environ is what gh is started with (OpenPR).
	Environ []string
}

// Overrule writes the next D id accepted, with the sentence as its
// Decision and Supersedes the decision, and sets the decision's first
// **status** line, the one the engine reads, to superseded, in one commit
// on the base's tip pushed to docs/<new>-overrule-<id>, then opens its
// pull request when asked (D-065 §2, §4; T-097, D-178). It answers the
// branch and where the pull request is (the branch when none was opened);
// a failure after the push still answers the branch.
func Overrule(e *state.Engine, o OverruleReq) (branch, where string, err error) {
	sentence := strings.TrimSpace(o.Sentence)
	if sentence == "" {
		return "", "", ErrNoSentence
	}
	d, old, err := decisionToSupersede(e, o.ID)
	if err != nil {
		return "", "", err
	}
	newID, err := NextID(e, "D")
	if err != nil {
		return "", "", err
	}
	date := o.Now.Format("2006-01-02")
	who := "the owner"
	if out, err := git(e.Root, "config", "user.name"); err == nil && strings.TrimSpace(string(out)) != "" {
		who = strings.TrimSpace(string(out))
	}
	edits := []FileEdit{
		OwnerDecision{ID: newID, Title: "overrules " + o.ID + ": " + TitleOf(sentence), Date: date,
			By:      who + " (owner), " + date + ", via " + o.Via,
			Context: "Overruled " + o.From + ": " + o.ID + ", \"" + d.Title + "\".",
			Text:    sentence, Supersedes: o.ID}.edit(e),
		{Path: d.Path, Body: old},
	}
	remote, baseBranch, err := BaseRemote(e.Adapter.Base)
	if err != nil {
		return "", "", err
	}
	title := "docs(" + newID + "): overrule " + o.ID + " " + o.From
	branch = "docs/" + newID + "-overrule-" + o.ID
	sha, err := CommitOnRef(e.Root, e.Adapter.Base, edits, title)
	if err != nil {
		return "", "", err
	}
	if err := PushSHA(e.Root, remote, sha, branch); err != nil {
		return "", "", err
	}
	if !o.PR {
		return branch, branch, nil
	}
	// The branch is pushed: an error from here on still answers it, so the
	// owner opens the pull request by hand rather than overrule again.
	where, err = OpenPR(e.Root, o.Environ, e.Adapter.Forge, Shipment{Branch: branch, Base: baseBranch, Title: title,
		Body: newID + " overrules " + o.ID + ": " + sentence + "\n\n" + o.Footer + "\n"})
	return branch, where, err
}

// OwnerDecision is a decision the owner made, as factory overrule, the
// dashboard and an agreed discussion (T-150) record it: one text, so the
// three cannot drift (D-178 §1).
type OwnerDecision struct {
	ID, Title, Date string
	By              string // what follows **Accepted by**
	Context, Text   string
	Supersedes      string // the decision it replaces, "" for none
}

// edit is the decision as a new file of the adapter's decisions directory.
func (o OwnerDecision) edit(e *state.Engine) FileEdit {
	after, supersedes := "none beyond the call.", "nothing."
	if o.Supersedes != "" {
		after, supersedes = o.Supersedes+" is superseded.", o.Supersedes+"."
	}
	return FileEdit{Path: e.DecisionsDir() + "/" + o.ID + ".md", Body: []byte("# " + o.ID + " — " + o.Title + "\n\n" +
		"**Date**: " + o.Date + "\n\n" +
		"**status**: accepted\n\n" +
		"**Accepted by**: " + o.By + "\n\n" +
		"**Context**: " + o.Context + "\n\n" +
		"**Decision**: " + o.Text + "\n\n" +
		"**Consequences**: " + after + "\n\n" +
		"**Supersedes**: " + supersedes + "\n")}
}

// decisionToSupersede is decision id as the base holds it and its file
// with the first **status** line, the one state.DecisionStatus reads, set
// to superseded: a later one (a quoted template) is the decision's text
// (D-178 §3). It refuses one the base lacks, one superseded already and
// one with no status line.
func decisionToSupersede(e *state.Engine, id string) (state.Decision, []byte, error) {
	d, ok := e.Decisions[id]
	if !ok {
		return d, nil, refused(ErrNoDecision, "no decision %s on %s", id, adapter.Short(e.Adapter.Base))
	}
	if d.Status == "superseded" {
		return d, nil, refused(ErrSuperseded, "%s is already superseded", id)
	}
	old, ok := e.Show(e.Adapter.Base, d.Path)
	loc := state.DecisionStatus.FindIndex(old)
	if !ok || loc == nil {
		return d, nil, refused(ErrNoStatusLine, "%s has no **status** line", d.Path)
	}
	line := "**status**: superseded"
	if bytes.HasSuffix(old[loc[0]:loc[1]], []byte("\r")) {
		line += "\r" // a CRLF file keeps its line ending
	}
	return d, []byte(string(old[:loc[0]]) + line + string(old[loc[1]:])), nil
}

// TitleOf is a sentence's first line cut to 80 characters, by character,
// never inside one.
func TitleOf(sentence string) string {
	first, _, _ := strings.Cut(sentence, "\n")
	if r := []rune(first); len(r) > 80 {
		first = string(r[:80])
	}
	return first
}
