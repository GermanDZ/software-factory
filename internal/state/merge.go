package state

import (
	"fmt"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// The merge judge's verdict values (T-087, D-155 §4): not pass, fail or
// owner, since owner routes to the owner judge and a hold never does.
const (
	MergeVerdictMerge = "merge"
	MergeVerdictHold  = "hold"
)

// MergeVerdict reads the merge judge's verdict on id at ref,
// <items_dir>/<ID>/judgments/merge.md, and says whether it is current: its
// verdict is merge or hold (any case) and the branch's own work outside
// items_dir and the bookkeeping paths is what the judge saw at its sha
// (OwnWorkUnchangedSince, D-041), so its own commit, the gate's record, the
// ship notes and a clean merge of the base keep it (D-155 §5). The returned
// verdict's Verdict is folded to lower case. note says why an existing file
// counts as none; empty when there is no file or it is current.
func (e *Engine) MergeVerdict(ref, id string) (v Verdict, current bool, note string) {
	v, ok := e.Verdict(ref, id, "merge")
	if !ok {
		return v, false, v.Note
	}
	v.Verdict = strings.ToLower(strings.TrimSpace(v.Verdict))
	v.Box = strings.TrimSpace(v.Box)
	v.Reason = strings.TrimSpace(v.Reason)
	if v.Verdict != MergeVerdictMerge && v.Verdict != MergeVerdictHold {
		return v, false, fmt.Sprintf("the merge verdict is %q, not merge or hold: it counts as none", v.Verdict)
	}
	if !e.OwnWorkUnchangedSince(v.SHA, ref) {
		return v, false, "the merge verdict at " + short(v.SHA) + " is stale: the branch changed since"
	}
	return v, true, ""
}

// gatePassAt: the gate record at ref is a pass of the adapter's gate
// command and only items_dir changed since the sha it ran at, as
// tools.GatePass reads it (the state package does not import tools).
func (e *Engine) gatePassAt(ref, id string) bool {
	b, ok := e.Show(ref, e.Adapter.ItemsDir+"/"+id+"/gate.md")
	if !ok {
		return false
	}
	var rec struct {
		Tool    string `yaml:"tool"`
		Command string `yaml:"command"`
		SHA     string `yaml:"sha"`
		Result  string `yaml:"result"`
	}
	if _, err := items.Frontmatter(b, &rec); err != nil {
		return false
	}
	return rec.Tool == "gate" && rec.Result == "pass" &&
		rec.Command == strings.TrimSpace(e.Adapter.Commands["gate"]) &&
		e.OnlyItemsChangedSince(rec.SHA, ref)
}

// mergeRoute is the next step of an open pull request that reads shipped
// under a merge rubric (T-087, D-155 §4), with a note saying why: a
// current merge verdict routes the ship (merge) or nothing (hold, the
// owner's); with none, the merge judge once a current passing gate record
// holds, the ship (which runs the gate) before. A current verdict is
// reported in s.Verdicts.
func (e *Engine) mergeRoute(s *State, ref, id string) string {
	v, current, note := e.MergeVerdict(ref, id)
	if note != "" {
		s.Notes = append(s.Notes, note)
	}
	if current {
		s.judged(v)
		reason := v.Reason
		if reason == "" {
			reason = "no reason given"
		}
		if v.Verdict == MergeVerdictHold {
			s.MergeHeld = true
			s.Notes = append(s.Notes, "the pull request waits on the owner: the merge judge holds it at "+short(v.SHA)+": "+reason)
			return "none"
		}
		s.Notes = append(s.Notes, "the merge judge passed it at "+short(v.SHA)+": "+reason)
		return "sf-ship"
	}
	if !e.gatePassAt(ref, id) {
		s.Notes = append(s.Notes, "the merge judge waits on a current passing gate record")
		return "sf-ship"
	}
	s.Notes = append(s.Notes, "no current merge verdict: the merge judge reads the pull request next")
	return "sf-judge-merge"
}

func short(sha string) string {
	sha = strings.TrimSpace(sha)
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// BranchDiff is what the merge judge reads of a branch (T-087, D-155 §6):
// git diff --stat and the patch of <base>...<ref>, the branch's own change
// against its merge-base, less items_dir and the bookkeeping paths.
func (e *Engine) BranchDiff(ref string) (stat, patch string, err error) {
	rng := e.Adapter.Base + "..." + ref
	out, err := git(e.Root, append([]string{"diff", "--stat", "--no-renames", rng}, e.Adapter.WorkPathspec()...)...)
	if err != nil {
		return "", "", err
	}
	p, err := git(e.Root, append([]string{"diff", "--no-renames", "--no-color", rng}, e.Adapter.WorkPathspec()...)...)
	if err != nil {
		return "", "", err
	}
	return string(out), string(p), nil
}
