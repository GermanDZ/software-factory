package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// mergeTool is the built-in merge <ID> (T-041, D-E): under merge: self the
// runner merges the pull request of the item's or the decision's own branch
// after the ship or merge session, which holds no credentials, on the
// conditions steps/merge.md and D-071 §2 already set. A pull request it
// does not merge is not a failure: it says why and exits 0.
type mergeTool struct{}

func (mergeTool) Name() string   { return "merge" }
func (mergeTool) Source() Source { return BuiltIn }

func (mergeTool) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "merges the pull request of the item's or the decision's branch, or of a change agreed in its discussion, under merge: self when its conditions hold, else says why"}
}

type prView struct {
	Number     int    `json:"number"`
	State      string `json:"state"`
	IsDraft    bool   `json:"isDraft"`
	Mergeable  string `json:"mergeable"`
	HeadRefOid string `json:"headRefOid"`
	Files      []struct {
		Path string `json:"path"`
	} `json:"files"`
	Checks []struct {
		State      string `json:"state"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	} `json:"statusCheckRollup"`
}

func (mergeTool) Run(env Env) error {
	e, id := env.Engine, env.Vars.ID
	say := func(f string, a ...any) error {
		_, err := fmt.Fprintf(env.Stdout, "merge: "+f+"\n", a...)
		return err
	}
	if e.Adapter.Merge != "self" {
		return say("the owner merges (merge: %s)", e.Adapter.Merge)
	}
	// The state is read from the base and the branches as the origin holds
	// them now, not as the last fetch left them (BUG-037): a gate run
	// behind a base that moved since reads behind. A failed fetch leaves
	// the state unknown, so it stops the tool.
	if remoteOf(e.Adapter.Base) != "" {
		fresh, done, err := freshEngine(env)
		if err != nil {
			return err
		}
		defer done()
		e = fresh
		env.Engine = fresh
	}
	// Nothing of an item is merged while its owner has said something no
	// reply has read, or has a question or a proposal to answer: what is
	// being agreed would miss the merge (T-150).
	if why := talking(e, id); why != "" {
		return say("%s; not merged", why)
	}
	s, err := e.Of(id)
	if err != nil {
		return err
	}
	ref, branch := e.Ref(id)
	// A change agreed in the discussion and not merged yet comes before
	// the item's own branch, as it does in factory run.
	pending, agreed := e.AgreedPending(id)
	if agreed && e.LookupPR == nil {
		// Offline, what its owner said since cannot be read.
		return say("%s has an agreed change on %s, which is merged online only; not merged", id, pending.Branch)
	}
	if agreed {
		ref, branch = pending.Ref, pending.Branch
	}
	if branch == "" {
		return say("no branch holds %s", id)
	}
	decision := e.IsDecision(id)
	switch {
	case agreed:
	case decision && s.State != state.Judged:
		return say("%s reads %s, not judged; not merged", id, s.State)
	case !decision && e.Adapter.Forge != "none" && s.State != state.Shipped:
		return say("%s reads %s, not shipped; not merged", id, s.State)
	case !decision && s.GateBehind > 0:
		return say("the gate ran %d commits behind the base; not merged", s.GateBehind)
	case !decision && s.OwnerReads:
		// The repository's gate handed it to the owner (BUG-024, D-151).
		return say("the gate exited gate_owner_exit: the owner reads the changed check files and merges; not merged")
	case !decision && e.Adapter.MergeJudged():
		// The repository's merge rubric, read by the merge judge, decides
		// (T-087, D-155 §7); the body's box is never read.
		v, current, _ := e.MergeVerdict(ref, id)
		switch {
		case !current:
			return say("no current merge verdict at %s; not merged: the merge judge reads it, or the owner merges it", shortRef(e, ref))
		case v.Verdict == state.MergeVerdictHold:
			reason := v.Reason
			if reason == "" {
				reason = "no reason given"
			}
			return say("the merge judge holds it: %s; not merged: the owner merges it", reason)
		}
	}
	if e.Adapter.Forge == "none" {
		return mergeNoForge(env, id, branch, say)
	}
	// An item merged while its file reads in-progress no longer claims
	// itself and reads ready on the base (BUG-019): merge only once the
	// pushed branch says done, as mergeNoForge does (D-107).
	if !decision && !agreed && !pushedDone(e, id, branch) {
		return say("%s is not done on %s; not merged", id, branch)
	}
	g := newGitHub(env, env.Root)
	out, err := g.gh("pr", "view", branch, "--json", "number,state,isDraft,mergeable,headRefOid,files,statusCheckRollup")
	if err != nil {
		return err
	}
	var pr prView
	if err := json.Unmarshal(out, &pr); err != nil {
		return fmt.Errorf("gh pr view: %w", err)
	}
	switch {
	case pr.State != "OPEN":
		return say("the pull request of %s is %s; not merged", branch, pr.State)
	case pr.IsDraft:
		return say("the pull request of %s is a draft; not merged", branch)
	case pr.Mergeable != "MERGEABLE":
		if pr.Mergeable == "UNKNOWN" {
			env.unsettled("the forge has not said whether " + branch + " merges")
		}
		return say("the pull request of %s is %s, not MERGEABLE; not merged", branch, pr.Mergeable)
	}
	// The forge's head must be the pushed branch's and the ref's the state
	// was read at (BUG-037): the done check, the verdicts and a decision's
	// files are read there, and the merge below names this head. A local
	// branch ahead of the pushed one is not what the forge would merge.
	for _, r := range []string{"refs/remotes/" + remoteOf(e.Adapter.Base) + "/" + branch, ref} {
		head, err := git(env.Root, "rev-parse", "--verify", "--end-of-options", r+"^{commit}")
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(head)) != pr.HeadRefOid {
			return say("the pull request's head %.12s is not %s's; not merged", pr.HeadRefOid, r)
		}
	}
	if decision || agreed {
		// Every file the branch changes, from git, not the forge's list,
		// which stops at its page size.
		var dirs []string
		if d := e.DecisionsDir(); d != "" {
			dirs = append(dirs, d+"/")
		}
		if agreed {
			dirs = append(dirs, itemsDir(e.Adapter))
		}
		outside := func(p string) bool {
			return !slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(p, d) })
		}
		within := strings.Join(dirs, " and ")
		names, err := git(env.Root, "diff", "--no-renames", "--name-only", "-z", e.Adapter.Base+"..."+ref)
		if err != nil {
			return err
		}
		for _, f := range strings.Split(strings.TrimRight(string(names), "\x00"), "\x00") {
			if f != "" && outside(f) {
				return say("the branch changes %s, outside %s; not merged", f, within)
			}
		}
		for _, f := range pr.Files {
			if outside(f.Path) {
				return say("the pull request changes %s, outside %s; not merged", f.Path, within)
			}
		}
		running := false
		for _, c := range pr.Checks {
			if c.State == "PENDING" || c.State == "EXPECTED" || c.State == "" && c.Status != "" && c.Status != "COMPLETED" {
				running = true
				continue
			}
			if c.State != "" && c.State != "SUCCESS" || c.Status != "" && c.Status != "COMPLETED" || c.Conclusion != "" && c.Conclusion != "SUCCESS" && c.Conclusion != "NEUTRAL" && c.Conclusion != "SKIPPED" {
				return say("a check is not green; not merged")
			}
		}
		if running {
			env.unsettled("a check of " + branch + " still runs")
			return say("a check is not green yet; not merged")
		}
	} else {
		st, err := g.gateState(pr.HeadRefOid)
		if err != nil {
			return err
		}
		if st != "success" {
			return say("factory/gate at %.12s is %q, not success; not merged", pr.HeadRefOid, st)
		}
	}
	// The forge merges only the head read above, whose gate or checks were
	// read: a push since makes it refuse (BUG-037), which is a "not merged"
	// answer like any other, its words on stderr.
	if _, err := g.gh("pr", "merge", fmt.Sprint(pr.Number), "--merge", "--match-head-commit", pr.HeadRefOid); err != nil {
		fmt.Fprintf(env.Stderr, "merge: %v\n", err)
		return say("the forge refused pull request #%d at %s; not merged", pr.Number, pr.HeadRefOid)
	}
	if remote := remoteOf(e.Adapter.Base); remote != "" {
		if _, err := git(env.Root, "fetch", "--quiet", remote); err != nil {
			return err
		}
	}
	return say("merged pull request #%d of %s", pr.Number, branch)
}

// unsettled hands the caller why merge may do it in a moment.
func (env Env) unsettled(why string) {
	if env.Unsettled != nil {
		*env.Unsettled = why
	}
}

// freshEngine fetches the base's remote and reads the repository again
// with every lookup of env.Engine, for a tool that acts on where the item
// env names stands now: against its own base, as Run gave it. The listing
// may not hold yet the pull request a tool just opened: read as one that
// stopped at its bound, a branch it lacks is asked of the forge on its own
// (BUG-048). done closes it.
func freshEngine(env Env) (fresh *state.Engine, done func(), err error) {
	e := env.Engine
	if _, err := git(env.Root, "fetch", "--quiet", "--prune", "--end-of-options", remoteOf(e.Adapter.Base)); err != nil {
		return nil, nil, err
	}
	list := e.ListPRs
	if list != nil && e.LookupPR != nil {
		full := list
		list = func() ([]state.PR, bool, error) {
			prs, _, err := full()
			return prs, false, err
		}
	}
	// From the default base, then to the item's: a group's engine alone
	// lacks an item filed after the group's branch was cut (T-140).
	a := *e.Adapter
	if a.Home != "" {
		a.Base, a.Home = a.Home, ""
	}
	top, err := state.NewListed(env.Root, &a, e.LookupPR, list)
	if err != nil {
		return nil, nil, err
	}
	done = func() { top.Close() }
	// Without its lookup a guard on the discussions reads offline and
	// passes silently.
	top.LookupThreads, top.LookupDiscussions = e.LookupThreads, e.LookupDiscussions
	if fresh, err = top.For(env.Vars.ID); err != nil {
		done()
		return nil, nil, err
	}
	return fresh, done, nil
}

// talking says why id's discussion keeps its merge back, "" when it does
// not: a reply is owed, one waits on a person, or the forge did not say
// and the item names an issue. Discussions off, or offline, hold nothing.
func talking(e *state.Engine, id string) string {
	list, err := e.Discussions()
	if err != nil {
		if errors.Is(err, state.ErrOffline) || e.Items[id].Issue == 0 {
			return ""
		}
		return fmt.Sprintf("the discussion on issue #%d could not be read (%v)", e.Items[id].Issue, err)
	}
	for _, d := range list {
		switch {
		case d.ID != id:
		case d.State == state.ReplyOwed:
			return fmt.Sprintf("a reply is owed on issue #%d", d.Issue.Number)
		case d.State == state.Asked:
			return fmt.Sprintf("issue #%d waits on a person", d.Issue.Number)
		}
	}
	return ""
}

// itemsDir is the adapter's items directory as a path prefix.
func itemsDir(a *adapter.Adapter) string { return path.Clean(strings.Trim(a.ItemsDir, "/")) + "/" }

// mergeNoForge fast-forwards the base to the item's pushed branch under
// forge none, once the item's file there says done and its gate record
// passes: what the ship session did by hand (D-071 §2).
func mergeNoForge(env Env, id, branch string, say func(string, ...any) error) error {
	e := env.Engine
	remote := remoteOf(e.Adapter.Base)
	if remote == "" {
		return fmt.Errorf("base %s names no remote", e.Adapter.Base)
	}
	ref := "refs/remotes/" + remote + "/" + branch
	if !pushedDone(e, id, branch) {
		return say("%s is not done on %s; not merged", id, branch)
	}
	if g, _ := e.Show(ref, e.Adapter.ItemsDir+"/"+id+"/gate.md"); !strings.Contains(string(g), "\nresult: pass\n") {
		return say("%s's gate record on %s does not pass; not merged", id, branch)
	}
	base := strings.TrimPrefix(e.Adapter.Base, "refs/remotes/"+remote+"/")
	if _, err := git(env.Root, "push", "--quiet", "--no-verify", remote, ref+":refs/heads/"+base); err != nil {
		return err
	}
	if _, err := git(env.Root, "fetch", "--quiet", remote); err != nil {
		return err
	}
	return say("fast-forwarded %s to %s", base, branch)
}

// pushedDone says whether the item's file on its pushed branch reads
// status: done.
func pushedDone(e *state.Engine, id, branch string) bool {
	ref := "refs/remotes/" + remoteOf(e.Adapter.Base) + "/" + branch
	item, _ := e.Show(ref, e.ItemPath(ref, id))
	return strings.Contains(string(item), "\nstatus: done\n")
}

// shortRef is ref's commit, seven digits, or ref itself when git cannot
// resolve it.
func shortRef(e *state.Engine, ref string) string {
	out, err := git(e.Root, "rev-parse", "--short=7", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return ref
	}
	return strings.TrimSpace(string(out))
}
