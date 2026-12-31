// Package state works out where each work item stands from what the
// repository already holds: its frontmatter, its branch, its plan, the
// tests that name its criteria, and its pull request. Nothing is stored;
// the same inputs always give the same state (D-001).
package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/environ"
	"io"
	"maps"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/items"
)

// Name is a node of the graph (docs/design.md).
type Name string

const (
	Done       Name = "done"        // status: done
	Parked     Name = "parked"      // status: parked
	Blocked    Name = "blocked"     // a dependency isn't done on the base
	Unready    Name = "unready"     // no testable criteria
	Ready      Name = "ready"       // can start: no branch yet
	Claimed    Name = "claimed"     // branch pushed, no plan, no work
	Questioned Name = "questioned"  // open owner questions, no current questions verdict
	NeedsOwner Name = "needs-owner" // open owner questions the judge kept, or no questions judge
	Planned    Name = "planned"     // plan.md, no work yet
	Building   Name = "building"    // work on the branch, criteria not all named
	Built      Name = "built"       // every criterion named by a test on the branch, no current tests verdict
	Verified   Name = "verified"    // built, and the tests judge passed the work at the branch's head
	Refuted    Name = "refuted"     // built, and the tests judge failed the work at the branch's head
	Filing     Name = "filing"      // a pull request that only files or plans the item
	Shipped    Name = "shipped"     // pull request open with the work
	Commented  Name = "commented"   // pull request open with review threads to answer (T-023)
	Conflicted Name = "conflicted"  // pull request open, its branch conflicts with the base's tip (T-024)
)

// Next is the step that moves an item on: a skill a session runs, or
// "owner" for an edge the engine never crosses.
var nextStep = map[Name]string{
	Ready:      "sf-plan",
	Claimed:    "sf-plan",
	Planned:    "sf-build",
	Building:   "sf-build",
	Built:      "sf-judge-tests", // sf-ship when the adapter runs no tests judge (next)
	Verified:   "sf-ship",
	Refuted:    "sf-build",
	Filing:     "merge",
	Shipped:    "merge",
	Commented:  "sf-build",
	Conflicted: "sf-ship",
	Questioned: "sf-judge-questions",
	NeedsOwner: "owner",
	Blocked:    "",
	// The decision rows (T-031, D-055 §2).
	Proposed:    "sf-judge-owner",
	Judged:      "merge",
	NeedsPerson: "person",
	Decided:     "",
	// A person's try of a [tried] criterion of a done item (T-037).
	Try: "person",
	// A discussion's rows, beside the item's or decision's own (T-149).
	ReplyOwed: "sf-discuss",
	Asked:     "person",
	Settled:   "",
	Unready:   "owner",
}

// routed are the skills only Engine.next returns, not nextStep: the spec
// judge's route from ready and claimed, and its fail route from unready
// (T-008), the merge judge's from shipped (T-087), and the acceptance
// tests' from planned (T-127). Skills lists them so every one has a step (TestStepsMatchTheGraph).
var routed = []string{"sf-judge-spec", "sf-revise-item", "sf-judge-owner", "sf-judge-merge", "sf-acceptance"}

// Names lists every state the engine derives.
func Names() []Name {
	return []Name{Done, Parked, Blocked, Unready, Ready, Claimed, Questioned, NeedsOwner, Planned, Building, Built, Verified, Refuted, Filing, Shipped, Commented, Conflicted, Proposed, Judged, NeedsPerson, Decided, Try, ReplyOwed, Asked, Settled}
}

// Skills lists the skills the engine names as a next step.
func Skills() []string {
	var out []string
	for _, s := range append(slices.Collect(maps.Values(nextStep)), routed...) {
		if strings.HasPrefix(s, "sf-") && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

// State is one item's derived state and the evidence for it.
type State struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	State   Name     `json:"state"`
	Next    string   `json:"next,omitempty"`
	Branch  string   `json:"branch,omitempty"`
	PR      string   `json:"pr,omitempty"`
	Missing []string `json:"missing,omitempty"` // criteria no test names yet
	Waiting []string `json:"waiting,omitempty"` // dependencies not done
	// Tried are the criteria marked [tried]: a person's, never a test's,
	// so never Missing (T-037).
	Tried []string `json:"tried,omitempty"`
	// Criterion is a try row's acceptance line: the criterion and how to
	// try it (T-037); empty on every other row.
	Criterion string `json:"criterion,omitempty"`
	// Issue is a discussion row's issue, Comment the newest trusted
	// person's comment on it, and Discussion the thread itself, which only
	// a brief prints (T-149); empty on every other row.
	Issue      int         `json:"issue,omitempty"`
	Comment    int64       `json:"comment,omitempty"`
	Discussion *Discussion `json:"-"`
	Notes      []string    `json:"notes,omitempty"`
	Priority   string      `json:"priority,omitempty"`
	// Base is the item's own base, short (origin/integration/x), when the
	// adapter's item_base gives it one other than the default (T-140).
	Base string `json:"base,omitempty"`
	// GateBehind is how many of the base's commits the gate record's sha
	// has not seen, for an item with an open pull request and work; 0
	// when the gate ran at the base's tip or there is no usable record. A
	// detail: it routes nothing (T-024).
	GateBehind int `json:"gate_behind,omitempty"`
	// OwnerReads: the open pull request is the draft the ship opened for a
	// gate that exited the adapter's gate_owner_exit at the branch's head
	// (BUG-024): shipped, next none, and the merge tool leaves it to the
	// owner. A commit on the branch after the gate's record ends it.
	OwnerReads bool `json:"owner_reads,omitempty"`
	// MergeHeld: the merge judge's current verdict holds the open pull
	// request for the owner (T-087, D-155 §4): shipped, next none, and the
	// merge tool leaves it. A commit of the branch's own after the verdict
	// ends it.
	MergeHeld bool `json:"merge_held,omitempty"`
	// Rounds are the failed rounds of the judge whose loop sent the item to
	// needs-owner (or needs-person), each with its findings; empty under
	// the limit (T-055).
	Rounds []Round `json:"rounds,omitempty"`
	// Threads are a commented item's unrouted review threads, at most
	// maxThreadNotes, each with only the comments since its last answer:
	// the reviewers' words, which the brief fences apart from the notes
	// (T-040). The notes name each thread by id and path:line only.
	Threads []Thread `json:"threads,omitempty"`
	// Verdicts are the judges' verdicts the derivation read and found
	// current, in the order it read them, each with what it records it was
	// judged by (T-039, D-112). Informational: nothing routes on them.
	Verdicts []Verdict `json:"verdicts,omitempty"`
	// WaitingSince is when a person's queue row (needs-person, try, or a
	// discussion's asked, from its last reply's time on the forge)
	// began to wait, read from git: a try row's from the first-parent
	// commit on the base that made its item done, a needs-person row's
	// from the commit that wrote the verdict it read (T-089).
	// Informational: nothing routes on it. Nil on every other row.
	WaitingSince *time.Time `json:"waiting_since,omitempty"`
	// Ask is what a needs-person row's current person verdict asks: its
	// Doing, Options, Recommendation and Blocked sections, flattened onto
	// the row in JSON (T-091). Informational: nothing routes on it. Empty
	// on every other row and for a verdict without the sections.
	Ask
	// OwnerQuestions, Decision and DecidedBy are what a wait on the owner
	// is for, filled by Engine.Explain, which only factory state calls
	// (T-096): a needs-owner item's kept plan questions; a proposed
	// decision's decision text and who decides it. Informational: nothing
	// routes on them. Empty on every other row and in every list.
	OwnerQuestions string `json:"owner_questions,omitempty"`
	Decision       string `json:"decision,omitempty"`
	DecidedBy      string `json:"decided_by,omitempty"`
	// questionsAt is the ref planned read the plan's open questions at,
	// set only when it sent the item to the owner; Explain reads it.
	questionsAt string
}

// PR is what the forge says about a branch's pull request.
type PR struct {
	Number int    `json:"number"`
	State  string `json:"state"` // OPEN, MERGED, CLOSED
	URL    string `json:"url"`
	Body   string `json:"body"` // read for its Tests judge section only (T-023)
	// HeadRefOid is the commit the pull request's head held: when it
	// merged or closed, the last commit it carried (BUG-036). Empty when
	// the forge did not say.
	HeadRefOid string `json:"headRefOid"`
	// HeadRefName is the pull request's head branch, read from the
	// listing of every pull request (T-122); a lookup by branch leaves it
	// empty.
	HeadRefName string `json:"headRefName,omitempty"`
}

// PRLookup finds a branch's pull request; nil means offline.
type PRLookup func(branch string) (*PR, error)

// PRList lists the repository's pull requests, newest first, in one
// forge command (T-122). complete is false when the listing stopped at
// its bound, so a branch it does not hold may still have an older one.
type PRList func() (prs []PR, complete bool, err error)

// PRListLimit bounds GitHubPRs' listing.
const PRListLimit = 1000

// Thread is an unresolved review thread on a pull request, its comments
// oldest first (T-023).
type Thread struct {
	ID       string    `json:"id"`
	Path     string    `json:"path"`
	Line     int       `json:"line"` // 0 for a thread on the file
	Comments []Comment `json:"comments"`
}

// At is the thread's path:line, or its path for a thread on the file.
func (t Thread) At() string {
	if t.Line > 0 {
		return t.Path + ":" + strconv.Itoa(t.Line)
	}
	return t.Path
}

// Comment is one comment of a review thread.
type Comment struct {
	Author string `json:"author"`
	Body   string `json:"body"`
	URL    string `json:"url"`
}

// ThreadLookup lists a pull request's unresolved review threads; nil
// means none are read (offline, or a forge other than github).
type ThreadLookup func(number int) ([]Thread, error)

// Engine derives states for one repository.
type Engine struct {
	Root    string
	Adapter *adapter.Adapter
	Items   map[string]items.Item
	// BaseItems are the items as the base holds them, before any branch.
	BaseItems map[string]items.Item
	// Broken are the item files that do not parse, as the base or the
	// item's own branch holds them; Of reads each as unready (BUG-002).
	Broken   items.Broken
	LookupPR PRLookup
	// ListPRs (NewListed, NewIn) lists every pull request in one command, the
	// first time any branch's is asked; a branch the listing covers costs
	// no LookupPR call (T-122). nil asks each branch on its own.
	ListPRs PRList
	// LookupThreads, set after New, reads an open pull request's review
	// threads where it would read shipped (T-023); nil reads none.
	LookupThreads ThreadLookup
	// LookupDiscussions, set after New, lists the open issues with their
	// trusted comments (T-149); nil reads none. Discussions keeps its
	// answer in disc.
	LookupDiscussions func() ([]Issue, error)
	disc              *discussions
	// Decisions are the base's decision files, by id (T-031); empty when
	// the adapter's decisions is unset or names one file.
	Decisions map[string]Decision
	branches  []string
	// cat is the engine's one git cat-file --batch: every blob, tree and
	// commit lookup goes through it (T-062). Close ends it.
	cat *gitcat.Reader
	// tips are each branch's commit, as for-each-ref listed it, by the
	// name in branches; a ref that does not point at a commit is absent.
	tips map[string]string
	// mergedSet lists, once asked, the branches whose tip the base holds.
	mergedSet map[string]bool
	// mergedCache memoises merged: whether the base holds a branch's head.
	mergedCache map[string]bool
	// aheadCache memoises ahead, by local and remote.
	aheadCache map[string]bool
	// staleCache memoises stale, by branch and item.
	staleCache map[string]staleBranch
	// prCache memoises every path's pull request lookups (Of, Ref,
	// staleOf, decisionOf, PullRequest), by branch, errors included.
	prCache map[string]prAnswer
	// listing is ListPRs' answer, read once (T-122).
	listing *prListing
	// releaseCache memoises releases, by branch and pull request head.
	releaseCache map[string]bool
	// upstreams are the local branches as the refs listing had them, with
	// their upstream and its track, by short name (T-086).
	upstreams map[string]adapter.Ref
	// bases memoises mergeBases: each listed branch's merge-bases with the
	// base, from one git rev-parse (T-086); basesOK is false when it failed.
	bases     map[string][]string
	basesDone bool
	basesOK   bool
	// named memoises criteria: per ref, the "<ID> AC-n" its test files
	// name, from one git grep over every ref (T-086); namedOK as bases.
	named     map[string]map[string]bool
	namedDone bool
	namedOK   bool
	// tries is the base's try records, read once (Engine.tryIndex, T-091).
	tries *tryIndex
	// refs is the command's refs listing, kept for sub-engines (T-140).
	refs *adapter.Refs
	// parent is the engine a sub-engine was built from, for an item whose
	// base is a group's branch (T-140); nil on the command's engine.
	parent *Engine
	// subs are the sub-engines built so far, by full base ref.
	subs map[string]*Engine
	// itemNames memoises ItemFiles: per items directory tree, each id's
	// file names (T-141).
	itemNames map[string]map[string][]string
}

// New loads the items and branches of the repository at root. Items are
// read from git, never the working tree: the base's items, then on top the
// item each branch names, as that branch has it. An item filed or moved to
// in-progress on its own branch is seen before it merges, and an
// uncommitted edit in some checkout changes nothing.
func New(root string, a *adapter.Adapter, lookup PRLookup) (*Engine, error) {
	return NewListed(root, a, lookup, nil)
}

// NewListed is New with list as the engine's ListPRs, set before the
// engine reads any branch: building it already reads stale branches'
// pull requests (T-122).
func NewListed(root string, a *adapter.Adapter, lookup PRLookup, list PRList) (*Engine, error) {
	refs, err := adapter.ListRefs(root)
	if err != nil {
		return nil, err
	}
	return NewIn(root, a, lookup, list, refs, gitcat.New(root))
}

// NewIn is New on a refs listing and a git cat-file the caller made, which
// the engine then owns and Close ends: a command that read its adapter
// through them (adapter.FromBaseIn) starts no second listing or cat-file
// for the engine (T-086, D-156). Both must be taken after the command's
// last write, as an engine is. list, when set, is ListPRs (NewListed).
func NewIn(root string, a *adapter.Adapter, lookup PRLookup, list PRList, refs *adapter.Refs, cat *gitcat.Reader) (*Engine, error) {
	// From here Base is a full refs/remotes/ name, so no tag or local branch
	// called origin/<branch> can stand in for it in any later git call.
	full, err := refs.RemoteRef(root, a.Base)
	if err != nil {
		cat.Close()
		return nil, err
	}
	a.Base = full
	if a.Home == "" {
		a.Home = full
	}
	e, err := load(root, a, lookup, list, cat, refs)
	if err != nil {
		cat.Close()
		return nil, err
	}
	// An engine nobody closes ends its git cat-file when it is collected,
	// and at the latest when the process exits and its stdin closes.
	runtime.AddCleanup(e, func(c *gitcat.Reader) { c.Close() }, cat)
	return e, nil
}

func load(root string, a *adapter.Adapter, lookup PRLookup, list PRList, cat *gitcat.Reader, refs *adapter.Refs) (*Engine, error) {
	its, broken, err := items.LoadCat(cat, a.Base, a.ItemsDir)
	if err != nil {
		return nil, err
	}
	// Full names, so a local branch called origin/x can't pass for a remote.
	// Tags are listed only to tell a branch name git would read as a tag.
	var brs []string
	tips, seen := map[string]string{}, map[string]int{}
	upstreams := map[string]adapter.Ref{}
	for _, r := range refs.List {
		var name string
		switch ref := r.Name; {
		case ref == "refs/remotes/origin/HEAD":
			continue
		case strings.HasPrefix(ref, "refs/tags/"):
			seen[strings.TrimPrefix(ref, "refs/tags/")]++
			continue
		case strings.HasPrefix(ref, "refs/heads/"):
			name = strings.TrimPrefix(ref, "refs/heads/")
			upstreams[name] = r
		case strings.HasPrefix(ref, "refs/remotes/origin/"):
			name = strings.TrimPrefix(ref, "refs/remotes/")
		default:
			continue
		}
		brs = append(brs, name)
		seen[name]++
		if r.Type == "commit" {
			tips[name] = r.SHA
		}
	}
	// A name two refs share (a local branch called origin/x, a tag called
	// as a branch) is left to git, which resolves it as git rev-parse does.
	for name, n := range seen {
		if n > 1 {
			delete(tips, name)
		}
	}
	base := make(map[string]items.Item, len(its))
	for k, v := range its {
		base[k] = v
	}
	e := &Engine{Root: root, Adapter: a, Items: its, BaseItems: base, Broken: broken, LookupPR: lookup, ListPRs: list, branches: brs, cat: cat, tips: tips, upstreams: upstreams, refs: refs}
	e.overlayBranches()
	if err := e.loadDecisions(); err != nil {
		return nil, err
	}
	return e, nil
}

// Close ends the engine's git cat-file. An engine is a snapshot of the
// repository: one built before a command's own commits reads them only
// after a new one is built.
func (e *Engine) Close() error { return e.cat.Close() }

// object is name as the engine's batch reads it, with its content; false
// when git has no such object or fails, as a git show that fails. A stream
// that broke is tried once more on a new process.
func (e *Engine) object(name string) (gitcat.Object, bool) {
	obj, ok, err := e.cat.Read(name)
	if err != nil {
		obj, ok, err = e.cat.Read(name)
	}
	return obj, ok && err == nil
}

// info is object without the content: the sha, type and size.
func (e *Engine) info(name string) (gitcat.Object, bool) {
	obj, ok, err := e.cat.Info(name)
	if err != nil {
		obj, ok, err = e.cat.Info(name)
	}
	return obj, ok && err == nil
}

// commit is the full sha of the commit rev names, as git rev-parse
// --verify rev^{commit} prints it.
func (e *Engine) commit(rev string) (string, bool) {
	obj, ok := e.info(rev + "^{commit}")
	if !ok || obj.Type != "commit" {
		return "", false
	}
	return obj.SHA, true
}

// tip is branch's commit: the one for-each-ref listed, else git's.
func (e *Engine) tip(branch string) (string, bool) {
	if sha, ok := e.tips[branch]; ok {
		return sha, true
	}
	return e.commit(branch)
}

// branchIDRe finds each id a branch's name carries as a whole segment, the
// rule claim applies: feat/T-1-x carries T-1; feat/T-12-x does not.
var branchIDRe = regexp.MustCompile(`(?:^|/)([A-Z]+-\d+)(?:-|$)`)

// overlayBranches takes, for each branch, the version of its own item that
// the branch holds, when that differs from the base's. A version that does
// not parse makes the item broken; one that does mends a broken base file.
// An item's file is <items_dir>/<ID>.md or <items_dir>/<ID>-<slug>.md, top
// level only, as on the base (items.LoadCat, D-106, D-208): the overlay
// compares an id's files, not one path, so a rename on the branch keeps the
// item, and two files for the id there make it broken. A branch whose
// files of every item its name carries are the base's changes nothing, so
// it costs no git diff (T-067): the tree and blob ids come through the
// engine's cat-file.
func (e *Engine) overlayBranches() {
	seen := map[string]bool{}
	baseTip, _ := e.commit(e.Adapter.Base)
	for _, b := range e.branches {
		short := strings.TrimPrefix(b, "origin/")
		if t, ok := e.tips[b]; ok && t == baseTip {
			continue // at the base's tip: it changes nothing
		}
		if e.sameItems(b, short) {
			continue // its items are the base's: it changes nothing
		}
		for _, id := range e.changedItems(b, short) {
			ref, _ := e.branchFor(id)
			if ref != b || seen[id] {
				continue
			}
			fs := e.ItemFiles(b, id)
			switch len(fs) {
			case 0:
				continue // deleted on the branch
			case 1:
			default:
				seen[id] = true
				e.Broken[id] = fmt.Errorf("%s:%w", b, items.Duplicate(id, fs))
				delete(e.Items, id)
				continue
			}
			body, ok := e.Show(b, fs[0])
			if !ok {
				continue
			}
			seen[id] = true
			it, err := items.ParseAs(id, body)
			if err != nil {
				e.Broken[id] = fmt.Errorf("%s:%s: %w", b, fs[0], err)
				delete(e.Items, id)
				continue
			}
			delete(e.Broken, id)
			e.Items[id] = it
		}
	}
}

// changedItems are the ids branch b's name carries whose files b changed
// since it left the base, as git diff --name-only base...b -- items_dir
// would list them (the only items the overlay reads). It compares each
// id's files, paths and blobs, at the merge-base git diff uses, the first,
// with b's, through the engine's cat-file (T-086); with no merge-base
// listed it asks git diff as before, and unrelated histories change
// nothing.
func (e *Engine) changedItems(b, short string) []string {
	dir := e.itemDir()
	mbs, ok := e.mergeBase(b)
	if !ok {
		out, err := git(e.Root, "diff", "--name-only", e.Adapter.Base+"..."+b, "--", e.Adapter.ItemsDir)
		if err != nil {
			return nil // unrelated history, or a branch git can't compare
		}
		var ids []string
		for _, f := range strings.Fields(string(out)) {
			if path.Dir(f) != dir {
				continue // under an item's directory: not an item (D-106)
			}
			id, ok := items.IDOf(path.Base(f))
			if ok && carries(short, id) && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		return ids
	}
	if len(mbs) == 0 {
		return nil // unrelated history: git diff fails, and the branch is not read
	}
	var ids []string
	for _, m := range branchIDRe.FindAllStringSubmatch(short, -1) {
		if !e.sameFiles(mbs[0], b, m[1]) {
			ids = append(ids, m[1])
		}
	}
	return ids
}

// carries: the branch's short name carries id as a whole segment.
func carries(short, id string) bool {
	return regexp.MustCompile(`(^|/)` + regexp.QuoteMeta(id) + `(-|$)`).MatchString(short)
}

// mergeBase is branch's merge-bases with the base, as one git rev-parse
// base...<tip> for every listed branch printed them; false when the branch
// was not listed or git failed, and the caller asks git as before.
func (e *Engine) mergeBase(branch string) ([]string, bool) {
	if !e.basesDone {
		e.basesDone = true
		e.bases, e.basesOK = e.listMergeBases()
	}
	if !e.basesOK {
		return nil, false
	}
	mbs, ok := e.bases[branch]
	return mbs, ok
}

// MergeBaseOf is the base's one merge-base with sha when sha is the tip of
// a branch the engine listed, as git merge-base <sha> <base> prints it;
// false when no listed branch is at sha, or it has none or several, and
// the caller asks git (T-086).
func (e *Engine) MergeBaseOf(sha string) (string, bool) {
	for _, b := range e.branches {
		if e.tips[b] != sha {
			continue
		}
		if mbs, ok := e.mergeBase(b); ok && len(mbs) == 1 {
			return mbs[0], true
		}
	}
	return "", false
}

// listMergeBases runs one git rev-parse with base...<tip> for each branch
// for-each-ref listed. git prints each argument's right side, its left
// side, then one ^<sha> line per merge-base (none for unrelated
// histories); tips are shas, so the positive lines are checked against
// what was asked.
func (e *Engine) listMergeBases() (map[string][]string, bool) {
	baseTip, ok := e.commit(e.Adapter.Base)
	if !ok {
		return nil, false
	}
	// One argument per tip: branches at one commit share their answer, and
	// a branch at the base's tip has the base as its merge-base.
	out := map[string][]string{}
	var asked []string
	for _, b := range e.branches {
		t, ok := e.tips[b]
		switch {
		case !ok:
		case t == baseTip:
			out[b] = []string{baseTip}
		case !slices.Contains(asked, t):
			asked = append(asked, t)
		}
	}
	if len(asked) == 0 {
		return out, true
	}
	args := []string{"rev-parse"}
	for _, t := range asked {
		args = append(args, baseTip+"..."+t)
	}
	raw, err := git(e.Root, args...)
	if err != nil {
		return nil, false
	}
	var lines []string
	for _, l := range strings.Fields(string(raw)) {
		if l != "--end-of-options" {
			lines = append(lines, l)
		}
	}
	byTip := map[string][]string{}
	i := 0
	for _, t := range asked {
		if i+1 >= len(lines) || lines[i] != t || lines[i+1] != baseTip {
			return nil, false
		}
		i += 2
		mbs := []string{}
		for i < len(lines) && strings.HasPrefix(lines[i], "^") {
			mbs = append(mbs, lines[i][1:])
			i++
		}
		byTip[t] = mbs
	}
	if i != len(lines) {
		return nil, false
	}
	for _, b := range e.branches {
		if t, ok := e.tips[b]; ok && t != baseTip {
			out[b] = byTip[t]
		}
	}
	return out, true
}

// sameItems: for every id branch b's name carries, b's files of that id
// are the base's, by path and blob, or both lack any. A name that carries
// none changes nothing either, and neither does an items directory whose
// tree is the base's (one read). A read git fails is not the same, so the
// diff decides.
func (e *Engine) sameItems(b, short string) bool {
	ms := branchIDRe.FindAllStringSubmatch(short, -1)
	if len(ms) == 0 {
		return true
	}
	mine, err1 := e.dirTree(b)
	base, err2 := e.dirTree(e.Adapter.Base)
	if err1 == nil && err2 == nil && mine == base {
		return true
	}
	for _, m := range ms {
		if !e.sameFiles(b, e.Adapter.Base, m[1]) {
			return false
		}
	}
	return true
}

// blob is the object id name gives through the engine's cat-file, "" when
// there is none; an error when git fails, tried once more as info does.
func (e *Engine) blob(name string) (string, error) {
	obj, ok, err := e.cat.Info(name)
	if err != nil {
		obj, ok, err = e.cat.Info(name)
	}
	if err != nil || !ok {
		return "", err
	}
	return obj.SHA, nil
}

// branchFor finds the item's branch; see claim.
func (e *Engine) branchFor(id string) (ref, name string) {
	ref, name, _ = e.claim(id)
	return ref, name
}

// claim finds the item's branch: a remote one (the claim) before a local
// one, unless the local branch of the same name is strictly ahead of it: a
// session that built and committed but hasn't pushed yet has moved the item
// on. A branch belongs to an item when the id is a whole segment:
// feat/T-15-x is T-15's, not T-156's. A branch the base has merged and moved
// past claims nothing: everything it had is on the base, so a merged filing
// branch neither hides the branch building the item nor keeps it claimed
// offline (BUG-006). Of several branches still unmerged, the first in name
// order with commits outside items_dir is read, else the first; others are
// the rest, for the item's notes. A stale branch claims nothing (see stale).
func (e *Engine) claim(id string) (ref, name string, others []string) {
	re := regexp.MustCompile(`(^|/)` + regexp.QuoteMeta(id) + `(-|$)`)
	var locals, remotes []string
	for _, b := range e.branches {
		short, isRemote := strings.CutPrefix(b, "origin/")
		if b == e.Adapter.Base || short == "main" || short == "master" || !re.MatchString(short) || e.merged(b) {
			continue
		}
		if _, stale := e.stale(b, id); stale {
			continue
		}
		if isRemote {
			remotes = append(remotes, b)
		} else {
			locals = append(locals, b)
		}
	}
	if len(remotes) > 0 {
		remote, rest := e.preferWork(remotes)
		short := strings.TrimPrefix(remote, "origin/")
		if slices.Contains(locals, short) && e.ahead(short, remote) {
			return short, short, rest
		}
		return remote, short, rest
	}
	if len(locals) > 0 {
		local, rest := e.preferWork(locals)
		return local, local, rest
	}
	return "", "", nil
}

// preferWork picks, from branches in name order, the first with work, else
// the first, and returns the others.
func (e *Engine) preferWork(branches []string) (string, []string) {
	pick := 0
	if len(branches) > 1 {
		for i, b := range branches {
			if e.hasWork(b, "") {
				pick = i
				break
			}
		}
	}
	rest := slices.Delete(slices.Clone(branches), pick, pick+1)
	return branches[pick], rest
}

// merged: the base holds the branch's head and has moved past it. A branch
// at the base's tip itself still claims: refs alone cannot tell it from a
// claim that has no commit yet (an interrupted claim), so it is read as one
// (D-020). Memoised per engine, since every item's state asks about every
// branch named after it.
func (e *Engine) merged(branch string) bool {
	if m, ok := e.mergedCache[branch]; ok {
		return m
	}
	m := false
	tip, ok := e.tip(branch)
	base, okBase := e.commit(e.Adapter.Base)
	if ok && okBase && tip != base {
		if mbs, listed := e.mergeBase(branch); listed && e.tips[branch] == tip {
			// The base holds tip exactly when tip is their one merge-base.
			m = len(mbs) == 1 && mbs[0] == tip
		} else if set, listed := e.mergedBranches(); listed && e.tips[branch] == tip {
			m = set[branch]
		} else {
			_, err := git(e.Root, "merge-base", "--is-ancestor", tip, base)
			m = err == nil
		}
	}
	if e.mergedCache == nil {
		e.mergedCache = map[string]bool{}
	}
	e.mergedCache[branch] = m
	return m
}

// mergedBranches lists, with one git for-each-ref --merged, every branch
// whose tip the base holds; false when git fails, and merged asks for each.
func (e *Engine) mergedBranches() (map[string]bool, bool) {
	if e.mergedSet != nil {
		return e.mergedSet, true
	}
	out, err := git(e.Root, "for-each-ref", "--merged="+e.Adapter.Base, "--format=%(refname)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, false
	}
	set := map[string]bool{}
	for _, ref := range strings.Fields(string(out)) {
		if name, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			set[name] = true
		} else if name, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
			set[name] = true
		}
	}
	e.mergedSet = set
	return set, true
}

// staleBranch is what stale found for one branch and item.
type staleBranch struct {
	stale   bool
	behind  int  // the base's commits the branch lacks
	checked bool // the forge answered for the branch
	closed  string
}

// stale: branch is stale for item id when the base says the item is done
// or parked, the branch never saw that (the commit that last changed the
// item's status line on the base, else its file, is not in it), its copy of
// the item does not say the same, and no open pull request carries it, as
// far as the forge answered: offline or on a failed lookup a stale branch
// reads stale (D-077). A stale branch claims nothing, so the base's copy is
// the one read everywhere. Memoised per engine.
func (e *Engine) stale(branch, id string) (staleBranch, bool) {
	key := branch + "\x00" + id
	if sb, ok := e.staleCache[key]; ok {
		return sb, sb.stale
	}
	sb := e.staleOf(branch, id)
	if e.staleCache == nil {
		e.staleCache = map[string]staleBranch{}
	}
	e.staleCache[key] = sb
	return sb, sb.stale
}

func (e *Engine) staleOf(branch, id string) staleBranch {
	closed := e.BaseItems[id].Status
	if closed != "done" && closed != "parked" {
		return staleBranch{}
	}
	path := e.ItemPath(e.Adapter.Base, id)
	out, err := git(e.Root, "log", "-1", "--format=%H", "-G^status:", e.Adapter.Base, "--", path)
	last := strings.TrimSpace(string(out))
	if err == nil && last == "" {
		out, err = git(e.Root, "log", "-1", "--format=%H", e.Adapter.Base, "--", path)
		last = strings.TrimSpace(string(out))
	}
	if err != nil || last == "" {
		return staleBranch{}
	}
	if _, err := git(e.Root, "merge-base", "--is-ancestor", last, branch); err == nil {
		return staleBranch{}
	}
	if body, ok := e.Show(branch, path); ok {
		if it, err := items.Parse(body); err == nil && it.Status == closed {
			return staleBranch{}
		}
	}
	sb := staleBranch{stale: true, closed: closed}
	if e.LookupPR != nil {
		pr, err := e.lookupPR(strings.TrimPrefix(branch, "origin/"))
		if err == nil {
			sb.checked = true
			if pr != nil && pr.State == "OPEN" {
				return staleBranch{}
			}
		}
	}
	if n, err := git(e.Root, "rev-list", "--count", branch+".."+e.Adapter.Base); err == nil {
		sb.behind, _ = strconv.Atoi(strings.TrimSpace(string(n)))
	}
	return sb
}

// staleNotes names each branch stale for item id, for its notes.
func (e *Engine) staleNotes(id string) []string {
	re := regexp.MustCompile(`(^|/)` + regexp.QuoteMeta(id) + `(-|$)`)
	var notes []string
	seen := map[string]bool{}
	for _, b := range e.branches {
		short, _ := strings.CutPrefix(b, "origin/")
		if b == e.Adapter.Base || short == "main" || short == "master" || !re.MatchString(short) || seen[short] || e.merged(b) {
			continue
		}
		sb, stale := e.stale(b, id)
		if !stale {
			continue
		}
		seen[short] = true
		base := adapter.Short(e.Adapter.Base)
		unit := "commits"
		if sb.behind == 1 {
			unit = "commit"
		}
		note := fmt.Sprintf("stale branch %s: forked before %s set %s, %d %s behind %s; not read", short, base, sb.closed, sb.behind, unit, base)
		if e.Adapter.Forge != "none" && !sb.checked {
			note += "; its pull request was not checked"
		}
		notes = append(notes, note)
	}
	return notes
}

// ahead: local holds every commit of remote and at least one more, from
// one git rev-list --left-right --count. Memoised per engine.
func (e *Engine) ahead(local, remote string) bool {
	key := local + "\x00" + remote
	if a, ok := e.aheadCache[key]; ok {
		return a
	}
	a := false
	if n, ok := e.aheadByTrack(local, remote); ok {
		a = n
	} else if out, err := git(e.Root, "rev-list", "--left-right", "--count", remote+"..."+local); err == nil {
		// The commits only remote has, then the ones only local has.
		if f := strings.Fields(string(out)); len(f) == 2 && f[0] == "0" && f[1] != "0" {
			a = true
		}
	}
	if e.aheadCache == nil {
		e.aheadCache = map[string]bool{}
	}
	e.aheadCache[key] = a
	return a
}

// aheadByTrack answers ahead from the refs listing's upstream track when
// local's upstream is remote and git counted it (T-086): "ahead N" alone is
// ahead; in sync or behind is not. false when the listing cannot say (no
// such upstream, gone, a name two refs share), and ahead asks git.
func (e *Engine) aheadByTrack(local, remote string) (bool, bool) {
	r, ok := e.upstreams[local]
	if !ok || r.Upstream != "refs/remotes/"+remote {
		return false, false
	}
	if _, ok := e.tips[local]; !ok {
		return false, false
	}
	if _, ok := e.tips[remote]; !ok {
		return false, false
	}
	switch t := r.Track; {
	case t == "":
		return false, true
	case strings.HasPrefix(t, "ahead ") && !strings.Contains(t, ","):
		return true, true
	case strings.HasPrefix(t, "behind ") || strings.HasPrefix(t, "ahead "):
		return false, true
	}
	return false, false
}

// Ref is the git ref the item's state is read from: its branch, or the
// base when no branch claims it. Name is the branch's short name. A branch
// a merged or closed pull request released (see releases) is read as Of
// reads it, at the base, and still named: claim and the worktree reuse it
// for the item's next stage (BUG-036).
func (e *Engine) Ref(id string) (ref, name string) {
	if e.IsDecision(id) {
		if ref = e.judgeBranch(id); ref != "" {
			return ref, strings.TrimPrefix(ref, "origin/")
		}
		return e.Adapter.Base, ""
	}
	ref, name = e.branchFor(id)
	if ref == "" {
		return e.Adapter.Base, ""
	}
	if e.LookupPR != nil {
		if pr, err := e.lookupPR(name); err == nil && e.releases(pr, ref) {
			return e.Adapter.Base, name
		}
	}
	return ref, name
}

// Tip is what the item's work stands at, for factory run to tell whether
// anything moved since it stuck (BUG-040): the commit of the branch Ref
// reads, or, when Ref reads the base, "blob:" and the item's (or the
// decision's) file's blob there, so an edit to the item moves it and a merge that leaves the file
// alone does not. "" when neither can be read.
func (e *Engine) Tip(id string) string {
	if ref, _ := e.Ref(id); ref != e.Adapter.Base {
		if sha, ok := e.tip(ref); ok {
			return sha
		}
		return ""
	}
	file := e.ItemPath(e.Adapter.Base, id)
	if len(e.ItemFiles(e.Adapter.Base, id)) > 1 {
		// Two files for one id (D-208 §3): the items directory's tree, so
		// a fix to either file moves it.
		file = e.itemDir()
	}
	if d, ok := e.Decisions[id]; ok {
		file = d.Path // a decision with no judge branch: its own file
	}
	sha, err := e.blob(e.Adapter.Base + ":" + file)
	if err != nil || sha == "" {
		return ""
	}
	return "blob:" + sha
}

// LookupFailedNote starts the note of an item whose branch's pull request
// lookup failed; the forge's error follows it. Such an item's next step is
// "none" (BUG-041).
const LookupFailedNote = "pull request lookup failed: "

// LookupFailed is the note s holds when the forge could not be read for
// its branch, and whether it holds one.
func LookupFailed(s State) (string, bool) {
	for _, n := range s.Notes {
		if strings.HasPrefix(n, LookupFailedNote) {
			return n, true
		}
	}
	return "", false
}

// prAnswer is what the forge said of a branch's pull request.
type prAnswer struct {
	pr  *PR
	err error
}

// prListing is what ListPRs said: each head branch's newest pull
// request, whether the listing held every pull request, and its error.
type prListing struct {
	byHead   map[string]*PR
	complete bool
	usable   bool
	err      error
}

// lookupPR is a branch's pull request, asked once per engine by every
// path that reads one. With ListPRs it is read from the one listing: a
// failed listing fails every branch, and a branch the listing does not
// hold is asked on its own only when the listing stopped at its bound
// (T-122).
func (e *Engine) lookupPR(name string) (*PR, error) {
	if e.parent != nil {
		return e.parent.lookupPR(name) // one listing per command (T-122, T-140)
	}
	if a, ok := e.prCache[name]; ok {
		return a.pr, a.err
	}
	pr, covered, err := e.listed(name)
	if !covered && e.LookupPR != nil {
		pr, err = e.LookupPR(name)
	}
	if e.prCache == nil {
		e.prCache = map[string]prAnswer{}
	}
	e.prCache[name] = prAnswer{pr, err}
	return pr, err
}

// PullRequest is branch's pull request as the engine's other reads have
// it: from the one listing, asked once (T-122). nil, nil offline.
func (e *Engine) PullRequest(branch string) (*PR, error) {
	if e.LookupPR == nil && e.ListPRs == nil {
		return nil, nil
	}
	return e.lookupPR(branch)
}

// listed is name's pull request as the one listing has it, and whether
// the listing answers for name. A listing whose entries do not name their
// head branch answers for none.
func (e *Engine) listed(name string) (*PR, bool, error) {
	if e.ListPRs == nil {
		return nil, false, nil
	}
	if e.listing == nil {
		l := &prListing{}
		prs, complete, err := e.ListPRs()
		l.err, l.complete, l.usable = err, complete, err == nil
		if err == nil {
			l.byHead = map[string]*PR{}
			for i := range prs {
				h := prs[i].HeadRefName
				if h == "" {
					l.usable = false
					break
				}
				if _, ok := l.byHead[h]; !ok { // newest first: the first wins
					l.byHead[h] = &prs[i]
				}
			}
		}
		e.listing = l
	}
	l := e.listing
	switch {
	case l.err != nil:
		return nil, true, l.err
	case !l.usable:
		return nil, false, nil
	}
	if pr, ok := l.byHead[name]; ok {
		return pr, true, nil
	}
	return nil, l.complete, nil
}

// releases: pr, ref's pull request, merged or closed, no longer lets ref
// claim its item when ref's tip is the request's head or behind it. A
// commit past the head, pushed after the request merged (the next stage on
// a reused branch), is work no request carried, and the branch still
// claims (BUG-036). A head the forge did not give, or that is not a commit
// this clone holds (a squash-merged head whose branch the forge deleted),
// releases the branch as before: the tip cannot be past a commit the clone
// lacks. Memoised per engine, as Of and Ref both ask.
func (e *Engine) releases(pr *PR, ref string) bool {
	if pr == nil || pr.State == "OPEN" {
		return false
	}
	head := pr.HeadRefOid
	key := ref + "\x00" + head
	if r, ok := e.releaseCache[key]; ok {
		return r
	}
	r := true
	// IsCommit takes only a hex id, so the forge's text never reaches git
	// as an option.
	if tip, ok := e.tip(ref); ok && tip != head && e.IsCommit(head) {
		_, err := git(e.Root, "merge-base", "--is-ancestor", tip, head)
		r = err == nil
	}
	if e.releaseCache == nil {
		e.releaseCache = map[string]bool{}
	}
	e.releaseCache[key] = r
	return r
}

// Show reads path as ref holds it: a file's content from the engine's
// batch; a directory as git show lists it.
func (e *Engine) Show(ref, path string) ([]byte, bool) {
	obj, ok := e.object(ref + ":" + path)
	if !ok {
		return nil, false
	}
	if obj.Type == "blob" {
		return obj.Body, true
	}
	b, err := git(e.Root, "show", ref+":"+path)
	return b, err == nil
}

// FileSize is the size of path as ref holds it, when it is a file there;
// false for a directory or a missing path. Show cannot tell them apart:
// git show ref:dir prints a listing.
func (e *Engine) FileSize(ref, path string) (int64, bool) {
	obj, ok := e.info(ref + ":" + path)
	if !ok || obj.Type != "blob" {
		return 0, false
	}
	return obj.Size, true
}

// Known is nil when id is an item, a broken item or a decision the engine
// holds, and Of's error otherwise, with none of Of's reads (T-086).
func (e *Engine) Known(id string) error {
	if _, ok := e.Decisions[id]; ok {
		return nil
	}
	if _, ok := e.Broken[id]; ok {
		return nil
	}
	if _, ok := e.Items[id]; ok {
		return nil
	}
	return fmt.Errorf("no work item %s in %s", id, e.Adapter.ItemsDir)
}

// of derives one item's state against the engine's own base.
func (e *Engine) of(id string) (s State, err error) {
	pending, isPending := e.AgreedPending(id)
	pendingNote := "its agreed change waits in " + pending.Where()
	if d, ok := e.Decisions[id]; ok {
		s = e.decisionOf(d)
		if isPending {
			s.Notes = append(s.Notes, pendingNote)
		}
		return s, nil
	}
	if perr, ok := e.Broken[id]; ok {
		// Nothing else about the item can be read; the fix is an edit to
		// its file, on the branch that claims it if one does.
		_, name := e.branchFor(id)
		return State{ID: id, State: Unready, Next: nextStep[Unready], Branch: name,
			Notes: []string{"work item does not parse: " + perr.Error()}}, nil
	}
	it, ok := e.Items[id]
	if !ok {
		return State{}, fmt.Errorf("no work item %s in %s", id, e.Adapter.ItemsDir)
	}
	s = State{ID: id, Title: it.Title, Priority: it.Priority}
	if isPending {
		s.Notes = append(s.Notes, pendingNote)
	}
	// routedNext, when set, is the next step a verdict chose (the spec
	// judge's route); otherwise the state's usual next.
	var routedNext string
	// vref is the ref the item's verdicts are read at: its branch, or the
	// base ("") when none claims it.
	var vref string
	// unread: the forge was asked about the item's branch and the lookup
	// failed, so an open pull request cannot be told from none.
	unread := false
	defer func() {
		s.Next = e.next(it, s.State)
		if routedNext != "" {
			s.Next = routedNext
		}
		// The branch's state stands, but no session is started on it
		// until the forge answers: a shipped item waiting for its merge or
		// its owner would read verified, next sf-ship (BUG-041, D-196).
		if unread && strings.HasPrefix(s.Next, "sf-") {
			s.Next = "none"
		}
		e.reportCurrent(&s, vref, id)
	}()

	ref, name, others := e.claim(id)
	s.Notes = append(s.Notes, e.staleNotes(id)...)
	if len(others) > 0 {
		s.Notes = append(s.Notes, "also named after it, not read: "+strings.Join(others, ", "))
	}
	var pr *PR
	// asked: the forge was asked about the branch and answered, so a nil
	// pr means it holds no pull request for it, open or closed.
	asked := false
	if ref != "" && e.LookupPR != nil {
		if pr, err = e.lookupPR(name); err != nil {
			s.Notes = append(s.Notes, LookupFailedNote+err.Error())
			pr, err = nil, nil
			unread = true
		} else {
			asked = true
		}
	}
	open := pr != nil && pr.State == "OPEN"
	released := e.releases(pr, ref)
	if released {
		// A merged or closed PR's branch no longer claims the item: a
		// filing PR merged, or a stage merged and the next one is owed.
		s.Notes = append(s.Notes, strings.ToLower(pr.State)+" "+pr.URL)
		ref, name = "", ""
	} else if pr != nil && !open {
		// Commits past the request's head: the branch still claims, and
		// no pull request carries them yet (BUG-036). A merged request's
		// branch reads as one with none; a closed one stays, the owner's
		// release of a done the branch says (below).
		s.Notes = append(s.Notes, strings.ToLower(pr.State)+" "+pr.URL+" ended at "+short(pr.HeadRefOid)+"; the branch has commits past it")
		if pr.State == "MERGED" {
			pr = nil
		}
	}
	noForge := e.Adapter.Forge == "none"
	s.Branch = name
	vref = ref
	if open {
		s.PR = pr.URL
	}

	// The ship step sets status: done on the branch before the PR merges,
	// so done counts only once no open PR carries it.
	// With no forge there is no pull request to wait for: the ship step
	// fast-forwards the base, so done counts once the base says so.
	// With a forge, a branch that says done while the base does not, and
	// for which the forge holds no pull request at all, is a ship that
	// ended before factory pr: it reads as it did before ship (BUG-011).
	// When the forge was not asked (offline) or the lookup failed, an open
	// pull request cannot be told from a merged one, so done is read from
	// the base too: a merge carries the done commit there (BUG-021).
	// A closed pull request is the owner's release and keeps done.
	baseDone := e.BaseItems[id].Status == "done"
	switch {
	case it.Status == "done" && noForge && !baseDone:
		s.Notes = append(s.Notes, "done on its branch, not yet in "+adapter.Short(e.Adapter.Base))
	case it.Status == "done" && !noForge && ref != "" && pr == nil && !baseDone:
		switch {
		case asked:
			s.Notes = append(s.Notes, "done on its branch, but no pull request: not shipped until factory pr opens one")
		case e.LookupPR == nil:
			s.Notes = append(s.Notes, "done on its branch, not yet in "+adapter.Short(e.Adapter.Base)+": the forge was not asked about its pull request")
		default:
			s.Notes = append(s.Notes, "done on its branch, not yet in "+adapter.Short(e.Adapter.Base)+": pull request lookup failed")
		}
	case it.Status == "done" && !open:
		s.State = Done
		return s, nil
	case it.Status == "parked":
		s.State = Parked
		return s, nil
	}
	// Past done and parked, which the released branch's copy still says
	// (a closed pull request keeps done), a released item is read as the
	// base holds it, as Ref reads it (BUG-036).
	if b, ok := e.BaseItems[id]; ok && released {
		it = b
		s.Title, s.Priority = it.Title, it.Priority
	}
	// A dependency counts once the base holds it done: a branch's done is
	// committed before its pull request merges, and a dependent claimed
	// then starts from a base without the dependency's code (BUG-032).
	for _, d := range it.DependsOn {
		if dep, ok := e.BaseItems[d]; !ok || dep.Status != "done" {
			s.Waiting = append(s.Waiting, d)
			if e.Items[d].Status == "done" {
				s.Notes = append(s.Notes, d+" is done on its branch, not yet in "+adapter.Short(e.Adapter.Base))
			}
		}
	}
	criteria := it.Criteria()

	if ref == "" {
		switch {
		case len(s.Waiting) > 0:
			s.State = Blocked
		case len(criteria) == 0 && it.Kind != "chore":
			s.State = Unready
			s.Notes = append(s.Notes, "no AC-n criteria")
		case e.PlanRef("", id) != "":
			s.State = e.planned(&s, e.Adapter.Base, e.Adapter.Base, id)
			if s.State == Planned {
				routedNext = e.acceptanceRoute(&s, it.Kind, "", id)
			}
		default:
			if it.Status == "in-progress" && pr == nil {
				s.Notes = append(s.Notes, "status is in-progress but no branch claims it")
			}
			s.State, routedNext = e.spec(&s, Ready, e.Adapter.Base, id)
		}
		return s, nil
	}

	planRef := e.PlanRef(ref, id)
	plan := planRef != ""
	work := e.hasWork(ref, id)
	s.Missing = e.missing(ref, id, it.Untried())
	s.Tried = it.Tried()
	// A current spec-mismatch build stop is read first on the branch,
	// whatever it holds: only done and parked, above, and a dependency not
	// done on the base before work starts, win (T-070, D-116 §4).
	stop := e.stopped(&s, ref, id)
	switch {
	case !work && !open && len(s.Waiting) > 0:
		// A claim with no work yet waits on its dependencies as an
		// unclaimed item does: filing, claiming, judging or planning it
		// would start sessions on code that is not there (BUG-046).
		// Work already started is not taken back, below (D-206).
		s.State = Blocked
		s.Missing = nil
	case stop:
		// The judge_rounds-th stop in a row on unchanged criteria goes to
		// the owner judge, not to another revise (T-076, D-138).
		if n, ok := e.stopRoute(&s, ref, id); ok {
			s.State = n
		} else {
			s.State, routedNext = Unready, "sf-revise-item"
		}
		s.Missing = nil // the next step rewrites the criteria
	case work && e.buildOwed(&s, ref, id):
		// What the branch built is not what was agreed since, whatever
		// its pull request or its verdicts say (T-150).
		s.State = Building
	case open && !work:
		s.State = Filing
		s.Missing = nil
	case open:
		s.State = e.openPR(&s, pr, ref, name, id, len(s.Missing) == 0 && (len(criteria) > 0 || it.Kind == "chore"))
		if s.State == Shipped {
			s.State = e.conflicted(&s, ref)
		}
		s.GateBehind = e.gateBehind(ref, id)
		if s.State == Shipped && e.ownerReads(&s, ref, id) {
			routedNext = "none"
		} else if s.State == Shipped && e.Adapter.MergeJudged() {
			routedNext = e.mergeRoute(&s, ref, id)
		}
	case work && len(s.Missing) == 0 && (len(criteria) > 0 || it.Kind == "chore"):
		s.State = e.tested(&s, ref, id)
	case work:
		s.State = Building
	case plan:
		s.State = e.planned(&s, ref, planRef, id)
		if s.State == Planned {
			routedNext = e.acceptanceRoute(&s, it.Kind, ref, id)
		}
	default:
		s.State, routedNext = e.spec(&s, Claimed, ref, id)
	}
	var owed bool
	if s.State, owed = e.branchDecided(&s, ref, s.State); owed {
		routedNext = "sf-judge-owner"
	}
	return s, nil
}

// planned is the state of an item whose plan, read at ref, exists and that
// has no work yet. The verdict is read at verdictRef (the branch, where the
// judge commits it) and judged against the plan read at ref, which is the
// base when the branch holds no copy of the plan. Open owner questions go to the questions judge unless
// its verdict for this very plan kept them for the owner, or the adapter
// runs no questions judge (D-005, D-011).
func (e *Engine) planned(s *State, verdictRef, ref, id string) Name {
	if !e.openQuestions(ref, id) {
		return Planned
	}
	plan := e.Adapter.ItemsDir + "/" + id + "/plan.md"
	if !e.Adapter.Runs("questions") {
		s.Notes = append(s.Notes, "plan.md has open owner questions")
		return e.ownerQuestions(s, verdictRef, ref, id, plan)
	}
	v, ok := e.Verdict(verdictRef, id, "questions")
	v.Verdict = strings.ToLower(strings.TrimSpace(v.Verdict))
	switch {
	case !ok:
		if v.Note != "" {
			s.Notes = append(s.Notes, v.Note)
		}
		s.Notes = append(s.Notes, "plan.md has open owner questions and no questions verdict at its sha")
		return Questioned
	case !e.current(v.SHA, ref, e.Adapter.ItemsDir+"/"+id+"/plan.md"):
		s.Notes = append(s.Notes, "plan.md has open owner questions; the questions verdict is stale")
		return Questioned
	case v.Verdict == "owner":
		s.judged(v)
		s.Notes = append(s.Notes, "the questions judge kept questions for the owner")
		return e.ownerQuestions(s, verdictRef, ref, id, plan)
	case v.Verdict == "pass":
		s.judged(v)
		s.Notes = append(s.Notes, "plan.md has open owner questions after a pass: the questions judge did not finish")
		return Questioned
	}
	s.Notes = append(s.Notes, "the questions verdict is "+strconv.Quote(v.Verdict)+", not pass or owner: it counts as none")
	return Questioned
}

// Verdict is a judge's file, <items_dir>/<ID>/judgments/<judge>.md (D-005 §2).
type Verdict struct {
	Judge   string `yaml:"judge" json:"judge"`
	Verdict string `yaml:"verdict" json:"verdict"` // pass, fail or owner
	SHA     string `yaml:"sha" json:"sha"`         // what the judge judged; each judge picks its subject
	// StepHash, Release, Model and Effort are what the verdict records it
	// was judged by: the judge step's blob id, the factory's release, and
	// the model and effort it ran with (T-039, D-112). Read and reported,
	// never routed on; empty in a verdict written without them.
	StepHash string `yaml:"step_hash" json:"step_hash,omitempty"`
	Release  string `yaml:"release" json:"release,omitempty"`
	Model    string `yaml:"model" json:"model,omitempty"`
	Effort   string `yaml:"effort" json:"effort,omitempty"`
	// Box and Reason are the merge judge's (T-087, D-155 §2): the risk box
	// the rubric gives, a checkbox label of the pull request template, and
	// the verdict's one-line reason. Empty in every other judge's verdict.
	Box    string `yaml:"box" json:"box,omitempty"`
	Reason string `yaml:"reason" json:"reason,omitempty"`
	Body   string `yaml:"-" json:"-"` // the findings
	Note   string `yaml:"-" json:"-"` // why a file that exists was not read
}

// judged records v as a verdict found current: State.Verdicts reports it,
// its verdict as the engine reads it, and nothing reads it back (T-039).
func (s *State) judged(v Verdict) {
	v.Verdict = strings.ToLower(strings.TrimSpace(v.Verdict))
	s.Verdicts = append(s.Verdicts, v)
}

// blobJudges are the judges whose verdict pins a blob, and the values each
// writes: a current one is reported on every path, not only where it routes.
var blobJudges = []struct {
	judge  string
	values []string
}{
	{"spec", []string{"pass", "fail", "owner"}},
	{"questions", []string{"pass", "owner"}},
	{"owner", []string{"answered", "person"}},
}

// reportCurrent adds to s.Verdicts the spec, questions and owner verdicts
// at ref (the base when "") that are current and that the derivation did
// not already report: an item past its spec judge, a plan with no question
// left, still carries what it was judged by (T-039, D-112 §6). The spec
// verdict pins the item file, the questions verdict the plan, the owner's
// either. The tests verdict is reported only where the derivation checks
// it (tested), since its currency costs a diff. Routes nothing.
func (e *Engine) reportCurrent(s *State, ref, id string) {
	if ref == "" {
		ref = e.Adapter.Base
	}
	itemPath := e.ItemPath(ref, id)
	planPath, planRef := e.PlanPath(id), e.PlanRef(ref, id)
	for _, j := range blobJudges {
		if slices.ContainsFunc(s.Verdicts, func(v Verdict) bool { return v.Judge == j.judge }) {
			continue
		}
		v, ok := e.Verdict(ref, id, j.judge)
		if !ok || !slices.Contains(j.values, strings.ToLower(strings.TrimSpace(v.Verdict))) {
			continue
		}
		switch j.judge {
		case "spec":
			ok = e.current(v.SHA, ref, itemPath)
		case "questions":
			ok = e.current(v.SHA, planRef, planPath)
		default:
			ok = e.current(v.SHA, planRef, planPath) || e.current(v.SHA, ref, itemPath)
		}
		if ok {
			s.judged(v)
		}
	}
}

// Verdict reads the named judge's verdict on id at ref. A missing file is
// false; so is one that does not parse, with Note saying why: a broken
// verdict counts as none, it never fails the engine.
func (e *Engine) Verdict(ref, id, judge string) (Verdict, bool) {
	path := e.Adapter.ItemsDir + "/" + id + "/judgments/" + judge + ".md"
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

// Findings are the lines of the verdict's body that start with "- " or
// "* ", without the marker: one per finding (D-017 §4).
func (v Verdict) Findings() []string {
	var out []string
	for _, l := range strings.Split(v.Body, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") {
			if f := strings.TrimSpace(l[2:]); f != "" {
				out = append(out, f)
			}
		}
	}
	return out
}

// Standing are the verdict's findings without the "no findings" line a
// clean verdict writes (steps/judge-tests.md): the lines that name something.
func (v Verdict) Standing() []string {
	var out []string
	for _, f := range v.Findings() {
		if !strings.EqualFold(strings.TrimSpace(f), "no findings") {
			out = append(out, f)
		}
	}
	return out
}

// maxFindingNotes caps the findings a refuted item carries as notes; the
// rest are in the verdict file.
const maxFindingNotes = 10

// tested is the state of a built item: every criterion is named by a test
// on ref, its branch. With the tests judge running, a current pass is
// verified and a current fail refuted, with its findings as notes, or
// needs-owner once the judge has failed it judge_rounds times (roundsRoute,
// T-055); no
// verdict, a stale or broken one, or one that is neither pass nor fail
// leaves it built, owed to the judge (D-005 §2, D-017).
func (e *Engine) tested(s *State, ref, id string) Name {
	if !e.Adapter.Runs("tests") {
		return Built
	}
	v, ok := e.Verdict(ref, id, "tests")
	verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
	sha := strings.ToLower(strings.TrimSpace(v.SHA))
	short := sha
	if len(short) > 7 {
		short = short[:7]
	}
	switch {
	case !ok:
		if v.Note != "" {
			s.Notes = append(s.Notes, v.Note)
		}
		s.Notes = append(s.Notes, "no tests verdict at the branch's head")
		return Built
	case !shaRe.MatchString(sha):
		s.Notes = append(s.Notes, "the tests verdict's sha "+strconv.Quote(v.SHA)+" is not 7 to 64 hex digits: it counts as none")
		return Built
	case !e.IsCommit(sha):
		s.Notes = append(s.Notes, "the tests verdict's sha "+short+" names no commit: it counts as none")
		return Built
	case !e.OwnWorkUnchangedSince(sha, ref):
		s.Notes = append(s.Notes, "the tests verdict is stale: the branch changed since "+short)
		return Built
	case (verdict == "pass" || verdict == "fail") && e.Adapter.Observes("tests"):
		s.judged(v)
		s.Notes = append(s.Notes, observedNote("tests", verdict, short, e.Adapter.ItemsDir+"/"+id+"/judgments/tests.md"))
		return Verified
	case verdict == "pass":
		s.judged(v)
		s.Notes = append(s.Notes, "the tests judge passed the branch at "+short)
		return Verified
	case verdict == "fail":
		s.judged(v)
		s.Notes = append(s.Notes, refutedNotes(v.Standing(), short, e.Adapter.ItemsDir+"/"+id)...)
		if n, ok := e.roundsRoute(s, ref, id, "tests"); ok {
			return n
		}
		return Refuted
	}
	s.Notes = append(s.Notes, "the tests verdict is "+strconv.Quote(v.Verdict)+", not pass or fail: it counts as none")
	return Built
}

// PushedHead names the head factory pr pushes by its last commit outside
// items_dir, code, as pr's Tests judge section names it (D-024 §2).
func PushedHead(code string) string {
	if len(code) > 7 {
		code = code[:7]
	}
	return "the pushed head (its code at " + code + ")"
}

// CoversHead is what factory pr's Tests judge section says when a current
// passing verdict, pinned at verdict, covers the head whose code is at
// code. pr writes it and openPR reads it, so the two cannot drift (T-023).
// Naming the verdict too means a new verdict, or a fail, is not read as
// the pull request being up to date.
func CoversHead(verdict, code string) string {
	if len(verdict) > 7 {
		verdict = verdict[:7]
	}
	return "at " + verdict + ": pass. It covers " + PushedHead(code)
}

// ObservedCoversHead is CoversHead for an observed tests judge (D-126 §4):
// its current verdict, pass or fail, routes as a pass, and pr names it so.
// namesHead reads it as it reads CoversHead's.
func ObservedCoversHead(sha, verdict, code string) string {
	if len(sha) > 7 {
		sha = sha[:7]
	}
	return "at " + sha + ": " + strings.ToLower(strings.TrimSpace(verdict)) + ", observed. It covers " + PushedHead(code)
}

// observedNote is the one note an observed judge's current verdict leaves
// (D-126 §4): its findings are in the verdict file and the pull request,
// never in a note, so no brief carries them.
func observedNote(judge, verdict, short, path string) string {
	return "the " + judge + " judge's verdict is " + verdict + " at " + short + ", observed: it routes as a pass (its findings are in " + path + ", carried to the pull request)"
}

var (
	testsSectionRe = regexp.MustCompile(`(?m)^##[ \t]*Tests judge[ \t]*\r?$`)
	nextSectionRe  = regexp.MustCompile(`(?m)^##[ \t]`)
	coversRe       = regexp.MustCompile(`at ([0-9a-f]{7,64}): (?:pass|(?:pass|fail), observed)\. It covers the pushed head \(its code at ([0-9a-f]{7,64})\)`)
)

// namesHead: the pull request's body, in its Tests judge section, says the
// passing verdict at verdict covers the head whose last commit outside
// items_dir is ref's: factory pr has updated the pull request to it. The
// draft flag is not read: a pull request drafted for a red gate has been
// updated too.
func (e *Engine) namesHead(body, ref, verdict string) bool {
	loc := testsSectionRe.FindStringIndex(body)
	if loc == nil {
		return false
	}
	sec := body[loc[1]:]
	if n := nextSectionRe.FindStringIndex(sec); n != nil {
		sec = sec[:n[0]]
	}
	m := coversRe.FindStringSubmatch(sec)
	verdict = strings.ToLower(strings.TrimSpace(verdict))
	if m == nil || !strings.HasPrefix(verdict, m[1]) && !strings.HasPrefix(m[1], verdict) {
		return false
	}
	out, err := git(e.Root, "rev-list", "-1", ref, "--", ".", ":(exclude)"+e.Adapter.ItemsDir)
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), m[2])
}

// openPR is the state of an item with work whose pull request is open
// (D-A, T-023). With the tests judge running and every criterion named, the
// head is read as tested reads a branch: no current verdict is built, a
// current fail refuted; a current pass is verified until factory pr has
// named that head in the pull request, then shipped. With no tests judge it
// is shipped, unless its claim is a local branch whose code its remote
// lacks: built, next sf-ship, so a fix committed after the pull request
// opened is pushed. A stage of several (a criterion unnamed) is shipped.
func (e *Engine) openPR(s *State, pr *PR, ref, name, id string, named bool) Name {
	if !named {
		return e.reviewed(s, pr)
	}
	if e.Adapter.Runs("tests") {
		n := e.tested(s, ref, id)
		if n != Verified {
			return n
		}
		v, _ := e.Verdict(ref, id, "tests")
		if !e.namesHead(pr.Body, ref, v.SHA) {
			s.Notes = append(s.Notes, "the pull request does not name this head yet: factory pr updates it")
			return Verified
		}
		return e.reviewed(s, pr)
	}
	remote := "refs/remotes/origin/" + name
	if _, ok := e.commit(remote); ok && !strings.HasPrefix(ref, "origin/") {
		out, err := git(e.Root, "diff", "--name-only", remote, ref, "--", ".", ":(exclude)"+e.Adapter.ItemsDir)
		if err == nil && strings.TrimSpace(string(out)) != "" {
			s.Notes = append(s.Notes, "commits outside "+e.Adapter.ItemsDir+" on "+name+" are not pushed to its pull request")
			return Built
		}
	}
	return e.reviewed(s, pr)
}

// answerRe is a session's answer to a review thread: the first non-blank
// line of the thread's last comment (D-043).
var answerRe = regexp.MustCompile(`(?i)^factory: (fixed in [0-9a-f]{7,40}\b|no change: \S)`)

// Answer: the comment's first non-blank line is in the answer form.
func Answer(body string) bool {
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return answerRe.MatchString(l)
		}
	}
	return false
}

const (
	maxThreadNotes = 10   // unrouted threads carried; the rest are on the pull request
	maxCommentText = 1000 // bytes of a comment's text carried
	maxThreadText  = 4000 // bytes of a thread's comments carried
)

// reviewed is the state of an open pull request that would read shipped:
// commented, next sf-build, when an unresolved review thread's last comment
// is not an answer (unrouted), with one note counting open and answered
// threads, one naming each unrouted thread by id and path:line, and the
// threads' comments in s.Threads (T-040); otherwise shipped. A failed
// lookup is a note, and shipped (D-043).
func (e *Engine) reviewed(s *State, pr *PR) Name {
	if e.LookupThreads == nil {
		return Shipped
	}
	threads, err := e.LookupThreads(pr.Number)
	if err != nil {
		s.Notes = append(s.Notes, "review threads lookup failed: "+err.Error())
		return Shipped
	}
	if len(threads) == 0 {
		return Shipped
	}
	var unrouted []string
	var kept []Thread
	answered := 0
	for _, t := range threads {
		last := -1
		for i, c := range t.Comments {
			if Answer(c.Body) {
				last = i
			}
		}
		if len(t.Comments) > 0 && last == len(t.Comments)-1 {
			answered++
			continue
		}
		unrouted = append(unrouted, "review thread "+t.ID+" at "+t.At())
		if len(kept) < maxThreadNotes {
			kept = append(kept, Thread{ID: t.ID, Path: t.Path, Line: t.Line, Comments: since(t.Comments[last+1:])})
		}
	}
	s.Notes = append(s.Notes, fmt.Sprintf("review threads: %d open, %d answered", len(threads), answered))
	if len(unrouted) == 0 {
		return Shipped
	}
	if rest := len(unrouted) - maxThreadNotes; rest > 0 {
		more := fmt.Sprintf("%d more review threads", rest)
		if rest == 1 {
			more = "1 more review thread"
		}
		unrouted = append(unrouted[:maxThreadNotes:maxThreadNotes], more+" in "+pr.URL)
	}
	s.Notes = append(s.Notes, unrouted...)
	s.Threads = kept
	return Commented
}

// since is a thread's comments since its last answer as carried: each
// body, its lines kept, cut at maxCommentText bytes with its URL, and no
// more once maxThreadText bytes are kept, the last one cut with its URL.
func since(cs []Comment) []Comment {
	var out []Comment
	left := maxThreadText
	for _, c := range cs {
		if left <= 0 {
			break
		}
		c.Body = cut(strings.TrimSpace(c.Body), min(maxCommentText, left), c.URL)
		if strings.HasPrefix(c.Body, "…") {
			break // the limit left none of its text
		}
		left -= len(c.Body)
		out = append(out, c)
	}
	return out
}

// cut is t cut at n bytes on a rune boundary, then "… (url)".
func cut(t string, n int, url string) string {
	if len(t) <= n {
		return t
	}
	for n > 0 && !utf8.RuneStart(t[n]) {
		n--
	}
	return t[:n] + "… (" + url + ")"
}

// refutedNotes are a refuted item's notes (T-047): the Important findings
// and those with no severity first, as the build's job, then the Nit and
// Pre-existing ones under a heading of their own that says where a line the
// build leaves goes. Each group is capped by findingNotes; a heading shows
// only with lines under it, and the first note always names the refutation.
func refutedNotes(f []string, short, dir string) []string {
	path := dir + "/judgments/tests.md"
	opening := "the tests judge refuted the branch at " + short + "; "
	if len(f) == 0 {
		return []string{opening + "its findings are in " + path}
	}
	var job, rest []string
	for _, l := range f {
		if Severity(l) == Important {
			job = append(job, l)
		} else {
			rest = append(rest, l)
		}
	}
	var notes []string
	if len(job) > 0 {
		notes = append(notes, opening+"the build's job, its Important findings:")
		notes = append(notes, findingNotes(job, path)...)
		opening = ""
	}
	if len(job) == 0 {
		notes = append(notes, opening+"it names no Important finding, though only one fails a verdict (D-079 §3): fix or leave the lines below, and the deleted verdict sends the item back to the judge")
		opening = ""
	}
	if len(rest) > 0 {
		notes = append(notes, opening+"its Nit and Pre-existing findings: fix each, or leave it under ## Not checked in "+dir+"/ship-notes.md with its reason:")
		notes = append(notes, findingNotes(rest, path)...)
	}
	return notes
}

// findingNotes are a verdict's findings as notes: at most maxFindingNotes,
// then one line naming how many more are in path. The tests and spec judges
// both carry their findings this way (D-017 §4, T-008).
func findingNotes(f []string, path string) []string {
	if rest := len(f) - maxFindingNotes; rest > 0 {
		more := fmt.Sprintf("%d more findings", rest)
		if rest == 1 {
			more = "1 more finding"
		}
		f = append(f[:maxFindingNotes:maxFindingNotes], more+" in "+path)
	}
	return f
}

// spec routes an item that would otherwise be usual (Ready or Claimed) by
// the spec judge's verdict at ref, the ref the item is read from. The
// verdict is current when its sha is a prefix of the item file's blob at
// ref (current, as for the questions verdict), so any edit to the item
// makes it stale. It returns the state and the next step the verdict
// chooses, "" for the state's usual next. With no current verdict the item
// keeps its state and is owed the judge; a pass keeps the usual next; a
// fail is unready, next sf-revise-item, with the findings as notes, or
// needs-owner once the judge has failed it judge_rounds times (roundsRoute,
// T-055); owner is needs-owner. Anything else counts as none, with a note (D-005, T-008).
func (e *Engine) spec(s *State, usual Name, ref, id string) (Name, string) {
	if !e.Adapter.Runs("spec") {
		return usual, ""
	}
	path := e.Adapter.ItemsDir + "/" + id + "/judgments/spec.md"
	v, ok := e.Verdict(ref, id, "spec")
	verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
	sha := strings.ToLower(strings.TrimSpace(v.SHA))
	switch {
	case !ok:
		if v.Note != "" {
			s.Notes = append(s.Notes, v.Note)
		}
		s.Notes = append(s.Notes, "no spec verdict at the item's sha")
		return usual, "sf-judge-spec"
	case !shaRe.MatchString(sha):
		s.Notes = append(s.Notes, "the spec verdict's sha "+strconv.Quote(v.SHA)+" is not 7 to 64 hex digits: it counts as none")
		return usual, "sf-judge-spec"
	case !e.current(sha, ref, e.ItemPath(ref, id)):
		s.Notes = append(s.Notes, "the spec verdict is stale: the item changed since it was judged")
		return usual, "sf-judge-spec"
	case (verdict == "fail" || verdict == "owner") && e.Adapter.Observes("spec"):
		s.judged(v)
		short := sha
		if len(short) > 7 {
			short = short[:7]
		}
		s.Notes = append(s.Notes, observedNote("spec", verdict, short, path))
		return usual, ""
	case verdict == "pass":
		s.judged(v)
		s.Notes = append(s.Notes, "the spec judge passed the item")
		return usual, ""
	case verdict == "fail":
		s.judged(v)
		s.Notes = append(s.Notes, "the spec judge failed the item; its findings:")
		f := v.Findings()
		if len(f) == 0 {
			f = []string{"in " + path}
		}
		s.Notes = append(s.Notes, findingNotes(f, path)...)
		if n, ok := e.roundsRoute(s, ref, id, "spec"); ok {
			return n, "" // e.next names the owner judge, or the owner without one
		}
		return Unready, "sf-revise-item"
	case verdict == "owner":
		s.judged(v)
		s.Notes = append(s.Notes, "the spec judge kept the item for the owner; its findings:")
		s.Notes = append(s.Notes, findingNotes(v.Findings(), path)...)
		// e.next names the owner judge, or the owner without one (T-031).
		return e.owner(s, ref, ref, id, e.ItemPath(ref, id)), ""
	}
	s.Notes = append(s.Notes, "the spec verdict is "+strconv.Quote(v.Verdict)+", not pass, fail or owner: it counts as none")
	return usual, "sf-judge-spec"
}

// OnlyItemsChangedSince: sha, 7 to 64 hex digits, names a commit, and the
// tree at ref equals the tree at that commit everywhere outside items_dir.
// It is how a record pinned to a commit stays current across the commits
// that only file, plan or record (the record's own commit among them): the
// gate and smoke records (T-013, T-018). The spec verdict (T-008) pins the
// item file's blob instead, through current. It compares trees, not history,
// with hasWork's pathspec, so a base merge that brings code makes it false
// (D-017 §1, D-041 §4). A change to an adapter's bookkeeping path makes it
// false too: what the gate tested moved (T-042). The tests verdict's rule
// is OwnWorkUnchangedSince, which starts from WorkUnchangedSince instead.
func (e *Engine) OnlyItemsChangedSince(sha, ref string) bool {
	sha = strings.ToLower(strings.TrimSpace(sha))
	if !shaRe.MatchString(sha) {
		return false // nothing but hex reaches git, never an option
	}
	full, ok := e.commit(sha)
	if !ok {
		return false // no such commit, or an ambiguous prefix
	}
	out, err := git(e.Root, "diff", "--name-only", full, ref, "--", ".", ":(exclude)"+e.Adapter.ItemsDir)
	return err == nil && strings.TrimSpace(string(out)) == ""
}

// OwnWorkUnchangedSince is the tests verdict's currency (D-041): sha, 7 to
// 64 hex digits, names a commit, and what the branch itself changed outside
// items_dir and the adapter's bookkeeping paths (T-042) is what the judge
// saw there. It holds when WorkUnchangedSince does, and when ref's tree
// there equals
// the tree git merge-tree writes for the judged commit merged with the
// base's commit ref has merged (the merge-base of the base and ref): a
// clean merge of the base since the verdict. A conflict outside items_dir
// and the bookkeeping paths in that rebuilt merge, or any git error, is
// false: how the branch resolved it is a change of its own. A conflict
// only inside them does not count. Comparing the two diffs against their merge-bases as
// text cannot do this: a base change in a file the branch changed shifts
// the branch's hunks.
func (e *Engine) OwnWorkUnchangedSince(sha, ref string) bool {
	sha = strings.ToLower(strings.TrimSpace(sha))
	if !shaRe.MatchString(sha) {
		return false // nothing but hex reaches git, never an option
	}
	full, ok := e.commit(sha)
	if !ok {
		return false
	}
	return e.ownWorkUnchanged(full, ref, e.Adapter.Base)
}

// OwnWorkUnchangedAgainst is OwnWorkUnchangedSince with base in place of
// the adapter's: the outcomes read a merged branch against its merge's
// first parent, since the base's tip now holds the branch (T-050).
func (e *Engine) OwnWorkUnchangedAgainst(sha, ref, base string) bool {
	sha = strings.ToLower(strings.TrimSpace(sha))
	if !shaRe.MatchString(sha) {
		return false
	}
	full, ok := e.commit(sha)
	if !ok {
		return false
	}
	return e.ownWorkUnchanged(full, ref, base)
}

func (e *Engine) ownWorkUnchanged(full, ref, base string) bool {
	if e.WorkUnchangedSince(full, ref) {
		return true
	}
	mb, err := git(e.Root, "merge-base", base, ref)
	if err != nil {
		return false
	}
	tree, ok := e.CleanMerge(full, strings.TrimSpace(string(mb)))
	if !ok {
		return false
	}
	_, err = git(e.Root, append([]string{"diff", "--quiet", tree, ref}, e.Adapter.WorkPathspec()...)...)
	return err == nil
}

// WorkUnchangedSince: the trees at commit and ref are equal outside
// items_dir and the adapter's bookkeeping paths (Adapter.WorkPathspec,
// T-042). It is OnlyItemsChangedSince for the branch's work, the tests
// verdict's first test; the records keep OnlyItemsChangedSince, which a
// bookkeeping change does move (D-041 §4). commit reaches git as given:
// pass a full sha or a ref, never a verdict's text.
func (e *Engine) WorkUnchangedSince(commit, ref string) bool {
	out, err := git(e.Root, append([]string{"diff", "--name-only", commit, ref}, e.Adapter.WorkPathspec()...)...)
	return err == nil && strings.TrimSpace(string(out)) == ""
}

// CleanMerge is the tree git merge-tree writes for a merge of commits a
// and b, and whether every conflict it found, if any, is inside items_dir
// or a bookkeeping path (T-042).
// a and b reach git as given: pass full shas or refs, never a verdict's text.
func (e *Engine) CleanMerge(a, b string) (string, bool) {
	tree, paths, conflict, err := e.mergeTree(a, b)
	if err != nil || (conflict && len(paths) == 0) {
		return "", false // a conflict git names no path for is not clean
	}
	dir := strings.Trim(e.Adapter.ItemsDir, "/") + "/"
	for _, p := range paths {
		if !strings.HasPrefix(p, dir) && !e.Adapter.Bookkept(p) {
			return "", false
		}
	}
	return tree, true
}

// mergeTree runs git merge-tree --write-tree on a and b, touching no
// worktree: the tree it writes and the conflicted paths, none for a clean
// merge. Exit 1 is a conflict (conflict true, with or without a path
// listed); any other failure is the error. a and b reach git as given:
// pass full shas or refs, never text from a file.
func (e *Engine) mergeTree(a, b string) (tree string, paths []string, conflict bool, err error) {
	out, err := git(e.Root, "merge-tree", "--write-tree", "--name-only", "--no-messages", "-z", a, b)
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return "", nil, false, err
	}
	f := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if len(f) == 0 || !shaRe.MatchString(f[0]) {
		return "", nil, false, fmt.Errorf("git merge-tree %s %s: no tree in its output", a, b)
	}
	for _, p := range f[1:] {
		if p != "" && !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	return f[0], paths, err != nil, nil
}

// gateBehind is how many commits of the base the gate record at ref
// (<items_dir>/<ID>/gate.md, its sha the merged head the gate ran at) has
// not seen: git rev-list --count <sha>..<base>. A missing record, one that
// does not parse, or a sha that is not 7 to 64 hex digits naming a commit
// is 0, with no note: factory pr says when a record is stale or broken.
func (e *Engine) gateBehind(ref, id string) int {
	b, ok := e.Show(ref, e.Adapter.ItemsDir+"/"+id+"/gate.md")
	if !ok {
		return 0
	}
	var rec struct {
		SHA string `yaml:"sha"`
	}
	if _, err := items.Frontmatter(b, &rec); err != nil {
		return 0
	}
	sha := strings.ToLower(strings.TrimSpace(rec.SHA))
	if !shaRe.MatchString(sha) {
		return 0 // never text from a file to git unless it is hex
	}
	out, err := git(e.Root, "rev-list", "--count", sha+"^{commit}.."+e.Adapter.Base)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 0
	}
	return n
}

// OwnerExit: a gate record's tool, command, result and exit are a run of
// the adapter's gate command that exited its gate_owner_exit, the
// repository's "the owner reads it" (BUG-024, D-151). The engine reads the
// code; what it means is the repository's (D-001).
func OwnerExit(a *adapter.Adapter, tool, command, result string, exit int) bool {
	return a.GateOwnerExit != 0 && tool == "gate" && result == "fail" && exit == a.GateOwnerExit &&
		command == strings.TrimSpace(a.Commands["gate"])
}

// ownerReads: the hand-off holds at ref (HandedOff); it says so in a
// note and sets s.OwnerReads.
func (e *Engine) ownerReads(s *State, ref, id string) bool {
	exit, sha, ok := e.HandedOff(ref, id)
	if !ok {
		return false
	}
	if len(sha) > 7 {
		sha = sha[:7]
	}
	s.OwnerReads = true
	s.Notes = append(s.Notes, fmt.Sprintf("the draft waits on the owner's reading of the gate: exit %d at %s is gate_owner_exit, so the factory does not merge it; a push runs the gate again", exit, sha))
	return true
}

// HandedOff: the gate record at ref is an OwnerExit run, and the commit
// that recorded it is ref's tip, so nothing was committed since the gate
// handed the draft to the owner (BUG-024, D-151); with the record's exit
// and sha. factory pr reads it as status does. A missing record, one that
// does not parse, or a git error is false: the item reads as any open pull
// request does.
func (e *Engine) HandedOff(ref, id string) (exit int, sha string, ok bool) {
	p := e.Adapter.ItemsDir + "/" + id + "/gate.md"
	b, found := e.Show(ref, p)
	if !found {
		return 0, "", false
	}
	var rec struct {
		Tool    string `yaml:"tool"`
		Command string `yaml:"command"`
		SHA     string `yaml:"sha"`
		Result  string `yaml:"result"`
		Exit    int    `yaml:"exit"`
	}
	if _, err := items.Frontmatter(b, &rec); err != nil || !OwnerExit(e.Adapter, rec.Tool, rec.Command, rec.Result, rec.Exit) {
		return 0, "", false
	}
	tip, found := e.commit(ref)
	if !found {
		return 0, "", false
	}
	out, err := git(e.Root, "rev-list", "-1", tip, "--", p)
	if err != nil || strings.TrimSpace(string(out)) != tip {
		return 0, "", false
	}
	return rec.Exit, rec.SHA, true
}

const maxConflictPaths = 10 // conflicted paths named in the note; the rest are counted

// conflicted is the state of an open pull request that would read shipped:
// conflicted, next sf-ship, when the branch at ref does not merge into the
// base's tip, with the conflicted paths in a note (any path, items_dir
// included: the pull request cannot merge either way); otherwise shipped.
// It reads git alone. A git error is a note, and shipped: an error never
// routes (T-024).
func (e *Engine) conflicted(s *State, ref string) Name {
	base := adapter.Short(e.Adapter.Base)
	_, paths, conflict, err := e.mergeTree(e.Adapter.Base, ref)
	if err != nil {
		s.Notes = append(s.Notes, "could not merge-tree with "+base+": "+err.Error())
		return Shipped
	}
	if !conflict {
		return Shipped
	}
	if len(paths) == 0 {
		s.Notes = append(s.Notes, "conflicts with "+base)
		return Conflicted
	}
	named := paths
	if rest := len(paths) - maxConflictPaths; rest > 0 {
		named = append(paths[:maxConflictPaths:maxConflictPaths], fmt.Sprintf("%d more", rest))
	}
	s.Notes = append(s.Notes, "conflicts with "+base+" in "+strings.Join(named, ", "))
	return Conflicted
}

// IsCommit: sha, 7 to 64 hex digits, names exactly one commit.
func (e *Engine) IsCommit(sha string) bool {
	if !shaRe.MatchString(sha) {
		return false
	}
	_, ok := e.commit(sha)
	return ok
}

var shaRe = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// current: sha, 7 or more hex digits, is a prefix of path's blob at ref.
func (e *Engine) current(sha, ref, path string) bool {
	sha = strings.ToLower(strings.TrimSpace(sha))
	if !shaRe.MatchString(sha) {
		return false
	}
	obj, ok := e.info(ref + ":" + path)
	return ok && strings.HasPrefix(obj.SHA, sha)
}

func (e *Engine) next(it items.Item, n Name) string {
	step := nextStep[n]
	if (n == Ready || n == Claimed) && slices.Contains(e.Adapter.SkipPlanKinds, it.Kind) {
		return "sf-build"
	}
	if n == Built && !e.Adapter.Runs("tests") {
		return "sf-ship"
	}
	if n == NeedsOwner && e.Adapter.Runs("owner") {
		return "sf-judge-owner"
	}
	if n == Shipped && e.MergesSelf() {
		// The ship step merges it, or runs the gate again (T-035, D-054 §6).
		return "sf-ship"
	}
	return step
}

// MergesSelf: the adapter says merge: self with a forge, so a green pull
// request is the ship step's to merge, not a person's (T-035). With no
// forge the ship step fast-forwards the base itself and nothing reads
// shipped.
func (e *Engine) MergesSelf() bool {
	return e.Adapter.Merge == "self" && e.Adapter.Forge != "none"
}

// All derives every item's state, open items only unless all is set,
// ordered as the adapter says, with the person's rows (needs-person and
// try) last, oldest first (T-089).
func (e *Engine) All(all bool) ([]State, error) {
	list := make([]items.Item, 0, len(e.Items)+len(e.Broken))
	for _, it := range e.Items {
		list = append(list, it)
	}
	for id := range e.Broken {
		list = append(list, items.Item{ID: id}) // no milestone or priority: sorts last
	}
	items.Sort(list, e.Adapter.Order)
	// Decisions come first, lowest id first (D-055 §4), but for a
	// needs-person one, which personLast moves to the person's rows, and
	// after the replies owed on discussions (T-149).
	out := append(e.discussionRows(ReplyOwed), e.decisionRows()...)
	for _, it := range list {
		s, err := e.Of(it.ID)
		if err != nil {
			return nil, err
		}
		if all || s.State != Done {
			if s.State == Done {
				s.Notes = append(s.Notes, e.TriedNotes(it.ID)...)
			}
			out = append(out, s)
		}
	}
	// A person's tries come after the items (T-037, D-088); the person's
	// rows, needs-person and try, come last, oldest first (T-089).
	return personLast(append(append(out, e.tryRows()...), e.discussionRows(Asked)...)), nil
}

// NextReady is the first item, in the adapter's order, that is ready to
// start: no branch claims it and its dependencies are done. Items already
// in flight are not "next"; `factory status` lists them. It is Queue's
// first row, so the two cannot disagree (T-132).
func (e *Engine) NextReady() (*State, error) {
	q, err := e.queue(true)
	if err != nil || len(q) == 0 {
		return nil, err
	}
	return &q[0], nil
}

// Queue is what NextReady would take in turn (T-132, D-191 §6): the
// replies owed on discussions, with the forge read (T-149), then the
// proposed decisions (and, under merge: self, the judged ones, T-035),
// then under merge: self the shipped items whose next is a session, then
// the ready items, each group in the adapter's order. Items in flight
// are not in it.
func (e *Engine) Queue() ([]State, error) { return e.queue(false) }

// queue lists Queue; first stops at the first row found, so NextReady
// derives no more items than it did before.
func (e *Engine) queue(first bool) ([]State, error) {
	// A reply owed on a discussion comes before everything (T-149).
	out := e.discussionRows(ReplyOwed)
	if first && len(out) > 0 {
		return out, nil
	}
	// A proposed decision comes before any ready item (D-055 §4).
	for _, s := range e.decisionRows() {
		// Under merge: self a judged decision's pull request is the
		// factory's to merge (T-035).
		if s.State == Proposed || s.State == Judged && e.MergesSelf() {
			out = append(out, s)
			if first {
				return out, nil
			}
		}
	}
	list := make([]items.Item, 0, len(e.Items))
	for _, it := range e.Items {
		if it.Status == "pending" || it.Status == "in-progress" {
			list = append(list, it)
		}
	}
	items.Sort(list, e.Adapter.Order)
	var ready []State
	for _, it := range list {
		s, err := e.Of(it.ID)
		if err != nil {
			return nil, err
		}
		// Under merge: self a shipped pull request is the merge queue, and
		// comes before any ready item (T-035).
		if e.MergesSelf() && s.State == Shipped && strings.HasPrefix(s.Next, "sf-") {
			out = append(out, s)
			if first {
				return out, nil
			}
		}
		if s.State == Ready {
			if first && !e.MergesSelf() {
				return append(out, s), nil
			}
			ready = append(ready, s)
		}
	}
	return append(out, ready...), nil
}

func (e *Engine) exists(ref, path string) bool {
	_, ok := e.info(ref + ":" + path)
	return ok
}

// hasWork: the branch's tree differs from its merge-base with the base
// outside items_dir and the adapter's bookkeeping paths (T-042), files it
// adds under the adapter's decisions directory aside (D-028). It compares trees, not history, as OnlyItemsChangedSince
// does: a merge of the base brings nothing the merge-base lacks, so it is
// never work, and a commit with its revert is none either. Filing,
// claiming or planning an item, or filing a decision beside it, is not work;
// editing a decision the base has is. With an item's id, the acceptance
// tests its record names on ref are not work either (T-127): only here,
// never in WorkPathspec, so a build's edit of one still stales a tests
// verdict. preferWork passes "" and counts them.
func (e *Engine) hasWork(ref, id string) bool {
	spec := append(e.Adapter.WorkPathspec(), e.acceptanceExclude(ref, id)...)
	out, err := git(e.Root, append([]string{"diff", "--no-renames", "--name-status", "-z", e.Adapter.Base + "..." + ref}, spec...)...)
	if err != nil {
		return false
	}
	dir := strings.Trim(e.Adapter.Decisions, "/")
	f := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i+1 < len(f); i += 2 {
		if f[i] == "A" && dir != "" && strings.HasPrefix(f[i+1], dir+"/") {
			continue
		}
		return true
	}
	return false
}

// CriterionPattern is the extended regular expression a test file must
// match to name criterion ac of item id: "<id> <ac>" not followed by a
// digit. missing counts with it, and the evidence tool finds with it, so
// the table and built agree.
func CriterionPattern(id, ac string) string {
	return regexp.QuoteMeta(id+" "+ac) + `([^0-9]|$)`
}

// missing lists the criteria whose "<ID> AC-n" no test file on ref names.
// Like the repositories' own conformance tests, the id and criterion must
// appear together; a word boundary keeps AC-1 from matching AC-10.
func (e *Engine) missing(ref, id string, criteria []string) []string {
	if names, ok := e.criteriaNamed(ref, id, criteria); ok {
		var out []string
		for _, ac := range criteria {
			if !names[id+" "+ac] {
				out = append(out, ac)
			}
		}
		return out
	}
	var out []string
	for _, ac := range criteria {
		args := []string{"grep", "-q", "-E", CriterionPattern(id, ac), ref, "--"}
		args = append(args, e.Adapter.TestGlobs...)
		if _, err := git(e.Root, args...); err != nil {
			out = append(out, ac)
		}
	}
	return out
}

var (
	plainIDRe = regexp.MustCompile(`^[A-Z]+-\d+$`)
	plainACRe = regexp.MustCompile(`^AC-\d+$`)
)

// criteriaNamed is every "<ID> AC-n" the test files on ref name, as
// CriterionPattern matches them, from one git grep the engine runs over
// the base and every branch the first time it is asked (T-086, D-156).
// false when it cannot say as the per-criterion grep would: an id or
// criterion of another shape, a ref the grep did not cover, or a grep
// that failed; missing then greps as before.
func (e *Engine) criteriaNamed(ref, id string, criteria []string) (map[string]bool, bool) {
	if !plainIDRe.MatchString(id) {
		return nil, false
	}
	for _, ac := range criteria {
		if !plainACRe.MatchString(ac) {
			return nil, false
		}
	}
	if !e.namedDone {
		e.namedDone = true
		e.named, e.namedOK = e.grepCriteria()
	}
	if !e.namedOK {
		return nil, false
	}
	names, ok := e.named[ref]
	return names, ok
}

// grepCriteria runs one git grep for " AC-" over the base and every
// listed branch not at the base's tip and not merged, in the adapter's
// test_globs, and reads each "<ID> AC-n" off the lines it prints: an id is
// any item id the line holds right before " AC-n" (so "XT-4 AC-1" names
// T-4, as the pattern's grep finds it), and AC-n takes every digit, so
// AC-1 is not AC-10.
func (e *Engine) grepCriteria() (map[string]map[string]bool, bool) {
	ids := map[string]bool{}
	for id := range e.Items {
		ids[id] = true
	}
	for id := range e.BaseItems {
		ids[id] = true
	}
	refs := []string{e.Adapter.Base}
	baseTip, _ := e.commit(e.Adapter.Base)
	for _, b := range e.branches {
		if t, ok := e.tips[b]; !ok || t == baseTip || e.merged(b) {
			continue
		}
		refs = append(refs, b)
	}
	args := append([]string{"grep", "--no-color", "--no-line-number", "--no-column", "-z", "-a", "-F", "-e", " AC-"}, refs...)
	args = append(append(args, "--"), e.Adapter.TestGlobs...)
	cmd := exec.Command("git", args...)
	cmd.Dir = e.Root
	raw, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return nil, false // 1 is no line at all; more is an error
	}
	named := map[string]map[string]bool{}
	for _, r := range refs {
		named[r] = map[string]bool{}
	}
	// Each line is <ref>:<path>\0<text>\n; a ref name holds no colon, and
	// a text no newline. A piece with no NUL comes from a path holding a
	// newline, which could pass its text off as another ref's: then the
	// batched answer is refused, and missing greps per criterion.
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "" {
			continue
		}
		where, text, ok := strings.Cut(line, "\x00")
		if !ok {
			return nil, false
		}
		r, _, _ := strings.Cut(where, ":")
		set, ok := named[r]
		if !ok {
			continue
		}
		for name := range criteriaIn(text, ids) {
			set[name] = true
		}
	}
	return named, true
}

// criteriaIn is every "<ID> AC-n" text holds for an id in ids: each
// " AC-<digits>" with the longest digit run, and each id that ends right
// before it.
func criteriaIn(text string, ids map[string]bool) map[string]bool {
	out := map[string]bool{}
	for i := 0; ; {
		j := strings.Index(text[i:], " AC-")
		if j < 0 {
			return out
		}
		at := i + j
		k := at + 4
		for k < len(text) && text[k] >= '0' && text[k] <= '9' {
			k++
		}
		i = at + 1
		if k == at+4 {
			continue
		}
		ac := text[at+1 : k]
		// The ids ending at at: [A-Z]+-digits, read back from at.
		d := at
		for d > 0 && text[d-1] >= '0' && text[d-1] <= '9' {
			d--
		}
		if d == at || d == 0 || text[d-1] != '-' {
			continue
		}
		for l := d - 1; l > 0 && text[l-1] >= 'A' && text[l-1] <= 'Z'; l-- {
			if id := text[l-1 : at]; ids[id] {
				out[id+" "+ac] = true
			}
		}
	}
}

var questionsRe = regexp.MustCompile(`(?ims)^##+\s*owner questions\s*$(.*?)(^##\s|\z)`)

// openQuestions: plan.md's "Owner questions" section says something other
// than none. Answered questions move to "Answers taken" (kaze's sf-plan).
func (e *Engine) openQuestions(ref, id string) bool {
	text, ok := e.questionsSection(ref, id)
	if !ok {
		return false
	}
	body := strings.ToLower(strings.TrimSpace(text))
	body = strings.Trim(body, "-* .")
	return body != "" && body != "none"
}

// questionsSection is plan.md's "Owner questions" section as the plan
// words it, read at ref, else at the base; false when there is no plan or
// no such section.
func (e *Engine) questionsSection(ref, id string) (string, bool) {
	path := e.Adapter.ItemsDir + "/" + id + "/plan.md"
	b, ok := e.Show(ref, path)
	if !ok {
		if b, ok = e.Show(e.Adapter.Base, path); !ok {
			return "", false
		}
	}
	m := questionsRe.FindSubmatch(b)
	if m == nil {
		return "", false
	}
	return string(m[1]), true
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// threadsQuery reads a pull request's review threads, 100 a page (gh's
// --paginate follows endCursor), with the last 100 comments of each, so the
// newest comment is always read.
const threadsQuery = `query($owner: String!, $name: String!, $number: Int!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      reviewThreads(first: 100, after: $endCursor) {
        pageInfo { hasNextPage endCursor }
        nodes { id isResolved path line originalLine
          comments(last: 100) { totalCount nodes { author { login } authorAssociation state body url } } }
      }
    }
  }
}`

// trustedAuthors are the author associations whose comments a thread
// keeps: text from anyone else never reaches a session's brief, and an
// answer from anyone else answers nothing (D-043 §6).
var trustedAuthors = []string{"OWNER", "MEMBER", "COLLABORATOR"}

// page is one page of threadsQuery's answer.
type page struct {
	Data struct {
		Repository struct {
			PullRequest struct {
				ReviewThreads struct {
					PageInfo struct {
						HasNextPage bool `json:"hasNextPage"`
					} `json:"pageInfo"`
					Nodes []struct {
						ID           string `json:"id"`
						IsResolved   bool   `json:"isResolved"`
						Path         string `json:"path"`
						Line         *int   `json:"line"`
						OriginalLine *int   `json:"originalLine"`
						Comments     struct {
							TotalCount int `json:"totalCount"`
							Nodes      []struct {
								Author *struct {
									Login string `json:"login"`
								} `json:"author"`
								Association string `json:"authorAssociation"`
								State       string `json:"state"`
								Body        string `json:"body"`
								URL         string `json:"url"`
							} `json:"nodes"`
						} `json:"comments"`
					} `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
}

// GitHubThreads lists a pull request's unresolved review threads with gh
// api graphql, run from root so gh resolves {owner} and {repo} (T-023),
// with env as its environment (nil: the process's; T-064).
// Comments by authors outside trustedAuthors are dropped, and a thread left
// with none is not listed.
func GitHubThreads(root string, env []string) ThreadLookup {
	return func(number int) ([]Thread, error) {
		cmd := environ.Command(env, "gh", "api", "graphql", "--paginate", "-F", "owner={owner}", "-F", "name={repo}", "-F", "number="+strconv.Itoa(number), "-f", "query="+threadsQuery)
		cmd.Dir = root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("gh api graphql: %w: %s", err, strings.TrimSpace(stderr.String()))
		}
		// --paginate prints one JSON document per page.
		var threads []Thread
		dec := json.NewDecoder(bytes.NewReader(out))
		for {
			var resp page
			if err := dec.Decode(&resp); err == io.EOF {
				break
			} else if err != nil {
				return nil, err
			}
			threads = append(threads, unresolved(resp)...)
		}
		return threads, nil
	}
}

// unresolved is a page's unresolved threads with their trusted comments.
func unresolved(resp page) []Thread {
	var threads []Thread
	for _, n := range resp.Data.Repository.PullRequest.ReviewThreads.Nodes {
		if n.IsResolved {
			continue
		}
		t := Thread{ID: n.ID, Path: n.Path}
		switch {
		case n.Line != nil:
			t.Line = *n.Line
		case n.OriginalLine != nil:
			t.Line = *n.OriginalLine
		}
		for _, c := range n.Comments.Nodes {
			// A pending review's comments are the reviewer's draft, which
			// the API shows its own author: not written until submitted.
			if !slices.Contains(trustedAuthors, c.Association) || c.State == "PENDING" {
				continue
			}
			author := "ghost"
			if c.Author != nil {
				author = c.Author.Login
			}
			t.Comments = append(t.Comments, Comment{Author: author, Body: c.Body, URL: c.URL})
		}
		// A full window with no trusted comment may hide older trusted
		// ones: the thread routes, unread, rather than reading shipped.
		if len(t.Comments) == 0 && n.Comments.TotalCount > len(n.Comments.Nodes) {
			t.Comments = []Comment{{Author: "factory", Body: fmt.Sprintf("%d comments, none of the last %d by the owner, a member or a collaborator: read the thread on the pull request", n.Comments.TotalCount, len(n.Comments.Nodes))}}
		}
		if len(t.Comments) > 0 {
			threads = append(threads, t)
		}
	}
	return threads
}

// GitHubPR looks a branch's pull request up with the gh CLI, run with env
// as its environment (nil: the process's; T-064).
func GitHubPR(root string, env []string) PRLookup {
	return func(branch string) (*PR, error) {
		cmd := environ.Command(env, "gh", "pr", "list", "--state", "all", "--head", branch, "--json", "number,state,url,body,headRefOid", "--limit", "1")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		var prs []PR
		if err := json.Unmarshal(out, &prs); err != nil {
			return nil, err
		}
		if len(prs) == 0 {
			return nil, nil
		}
		return &prs[0], nil
	}
}

// GitHubPRs lists the repository's pull requests, every state, newest
// first, with the gh CLI in one command bounded by PRListLimit (T-122).
func GitHubPRs(root string, env []string) PRList {
	return func() ([]PR, bool, error) {
		cmd := environ.Command(env, "gh", "pr", "list", "--state", "all", "--limit", strconv.Itoa(PRListLimit), "--json", "headRefName,number,state,url,body,headRefOid")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			return nil, false, err
		}
		var prs []PR
		if err := json.Unmarshal(out, &prs); err != nil {
			return nil, false, err
		}
		return prs, len(prs) < PRListLimit, nil
	}
}

// owner is the state of an item the questions or spec judge kept for the
// owner side (T-031, D-055 §6, §7). With the owner judge running, its
// verdict, <items_dir>/<ID>/judgments/owner.md read at verdictRef, is
// current when its sha pins subject (the plan, or the item file) at
// subjectRef as the judge left it: a current person is needs-person, its
// findings the notes; anything else leaves needs-owner, which e.next sends
// to the owner judge. Without it, needs-owner is the owner's, as before.
func (e *Engine) owner(s *State, verdictRef, subjectRef, id, subject string) Name {
	if !e.Adapter.Runs("owner") {
		return NeedsOwner
	}
	path := e.Adapter.ItemsDir + "/" + id + "/judgments/owner.md"
	v, ok := e.Verdict(verdictRef, id, "owner")
	verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
	switch {
	case !ok:
		if v.Note != "" {
			s.Notes = append(s.Notes, v.Note)
		}
	case !e.current(v.SHA, subjectRef, subject):
		s.Notes = append(s.Notes, "the owner verdict is stale: "+subject+" changed since it was judged")
	case verdict == "person":
		s.judged(v)
		s.asked(v)
		s.WaitingSince = e.lastWrite(verdictRef, path)
		s.Notes = append(s.Notes, "the owner judge passed it to a person; its findings:")
		s.Notes = append(s.Notes, findingNotes(v.Findings(), path)...)
		return NeedsPerson
	case verdict == "answered":
		s.judged(v)
		s.Notes = append(s.Notes, "the owner judge answered, but questions are still open: it did not finish")
	default:
		s.Notes = append(s.Notes, "the owner verdict is "+strconv.Quote(v.Verdict)+", not answered or person: it counts as none")
	}
	return NeedsOwner
}

var (
	doneStatusRe = regexp.MustCompile(`(?m)^status:[ \t]*["']?done["']?[ \t]*\r?$`)
	statusLineRe = regexp.MustCompile(`(?m)^status:.*$`)
)

// SpecCurrent says whether a spec verdict pinned at sha holds for id at
// ref (D-126 §5): its sha is the item file's blob at ref, or ref's item
// reads status: done and differs from the latest earlier first-parent
// version that does not only in its status line, and the verdict pins
// that version. So the ship's done commit, which edits only the status
// line (setStatus), does not make the spec verdict read stale for the pull
// request or for the outcomes; any other edit to the item does.
func (e *Engine) SpecCurrent(sha, ref, id string) bool {
	path := e.ItemPath(ref, id)
	if e.current(sha, ref, path) {
		return true
	}
	cur, ok := e.Show(ref, path)
	if !ok || !doneStatusRe.Match(frontOf(cur)) || !shaRe.MatchString(strings.ToLower(strings.TrimSpace(sha))) {
		return false
	}
	out, err := git(e.Root, "rev-list", "--first-parent", ref, "--", path)
	if err != nil {
		return false
	}
	for _, c := range strings.Fields(string(out)) {
		b, ok := e.Show(c, path)
		if !ok || !bytes.Equal(withoutStatus(b), withoutStatus(cur)) {
			return false
		}
		if !doneStatusRe.Match(frontOf(b)) {
			return e.current(sha, c, path)
		}
	}
	return false
}

// frontOf is an item file's frontmatter, between its leading "---" lines;
// nil when it has none.
func frontOf(b []byte) []byte {
	n := len(withoutFront(b))
	if n == len(b) {
		return nil
	}
	return b[:len(b)-n]
}

// withoutFront is what follows an item file's frontmatter: all of it when
// it has none.
func withoutFront(b []byte) []byte {
	nl := bytes.IndexByte(b, '\n')
	if nl < 0 || string(bytes.TrimRight(b[:nl], "\r")) != "---" {
		return b
	}
	for i := nl + 1; i < len(b); {
		j := bytes.IndexByte(b[i:], '\n')
		end := len(b)
		if j >= 0 {
			end = i + j + 1
		}
		if string(bytes.TrimRight(b[i:end], "\r\n")) == "---" {
			return b[end:]
		}
		i = end
	}
	return b
}

// withoutStatus is b with its frontmatter's status line blanked: what a
// done commit (setStatus) leaves unchanged.
func withoutStatus(b []byte) []byte {
	body := withoutFront(b)
	front := b[:len(b)-len(body)]
	return append(statusLineRe.ReplaceAll(front, nil), body...)
}
