// Package adapter reads a repository's factory.yml: where its work items
// live, how its branches and tests name them, and the commands each step
// runs. The engine names no repository's tooling itself (D-001).
package adapter

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// DefaultPath is where a repository keeps its adapter.
const DefaultPath = ".claude/factory.yml"

// Adapter is one repository's factory.yml.
type Adapter struct {
	// ItemsDir holds one <ID>.md or <ID>-<slug>.md per work item (D-208);
	// <ID>/plan.md is its plan.
	ItemsDir string `yaml:"items_dir"`
	// ItemFile is the form factory new item names an item's file in:
	// {id} (<ID>.md, the default) or {id}-{slug} (<ID>-<slug>.md). The
	// engine reads both whatever it says (T-141, D-208 §5). Parse refuses
	// any other value.
	ItemFile string `yaml:"item_file"`
	// Base is the ref branches are compared with, e.g. origin/main.
	Base string `yaml:"base"`
	// TestGlobs are the pathspecs a criterion's name is searched in.
	TestGlobs []string `yaml:"test_globs"`
	// Order sorts ready items: any of milestone, priority, id.
	Order []string `yaml:"order"`
	// Small kinds skip the plan step (default bug and chore).
	SkipPlanKinds []string `yaml:"skip_plan_kinds"`
	// Commands are the repository's own tools, by name, run by the skills
	// and never by the engine's state function. A step shows a command's
	// placeholders ({packages}, {prefix}) as written. What runs one:
	//   - gate, then smoke: factory gate, in the item's worktree or, with
	//     --base, at the base's tip (tools.gate, tools.gateBase);
	//   - test, test_build and mutants: factory evidence and factory pr,
	//     which fill {paths} and {packages}, and mutants' {base}, {max} and
	//     {out} (tools.collectEvidence, fillBase, fillMutants). test_build
	//     compiles a test without running it. mutants writes one unified
	//     patch per mutant into {out}, each one git apply takes on the
	//     head's tree, and exits 0;
	//   - worktree: tools.Worktree, once in each item worktree it makes,
	//     and factory adopt's check. It copies or links what the worktree
	//     lacks from $FACTORY_SOURCE, commits and fetches nothing;
	//   - sweep: factory run, at the start of each pass (Runner.sweep);
	//   - stage and product_data: factory walk, in an export of the base
	//     with FACTORY_STAGE and FACTORY_SEED set (runner.Walk).
	Commands map[string]string `yaml:"commands"`
	// GateOwnerExit is the exit code of commands.gate that hands the pull
	// request to the owner rather than failing (BUG-024, D-151): the gate
	// tool records it and the ship opens a draft the factory never merges,
	// which reads next none until the branch's head moves. Unset (0) means
	// every non-zero exit is a failure. The code's meaning is the
	// repository's (D-001). Parse refuses a value outside 1 to 255, and the
	// field under forge: none.
	GateOwnerExit int `yaml:"gate_owner_exit"`
	// Tools overrides the engine's deterministic tools by name (D-007): a
	// shell line in which {id}, {branch}, {base} and {items_dir} are
	// expanded (internal/tools). Unlike Commands, the engine expands these.
	Tools map[string]string `yaml:"tools"`
	// Decisions is where decisions live: a directory of <ID>.md files, or
	// one .md file with a "## D-NNN" heading per decision.
	Decisions string `yaml:"decisions"`
	// ReadFirst is what a session reads before working, in order: a list
	// for every step, or a map of step name (or all) to lists (T-021, D-027).
	// An entry is a path, which the brief lists, or path#heading, a section
	// the brief inlines.
	ReadFirst ReadList `yaml:"read_first"`
	// Merge is who merges a green pull request: self (Claude) or owner
	// (the default). Parse refuses any other value.
	Merge string `yaml:"merge"`
	// MergeRubric is a repository-relative markdown file of the rules a
	// merge judge reads each shipped pull request against (T-087, D-155).
	// It is read at Base, never from the branch or the checkout (D-010).
	// Unset is none: merge: self merges every green pull request. Parse
	// refuses a path that is blank, absolute or holds "..", and the field
	// under merge: owner or forge: none.
	MergeRubric string `yaml:"merge_rubric"`
	// AcceptanceAuthor, when true, routes a planned feature whose branch
	// holds no acceptance record to sf-acceptance before sf-build: its
	// acceptance tests are written by a session that never sees the build
	// (T-127). Unset or false routes as before.
	AcceptanceAuthor bool `yaml:"acceptance_author"`
	// Forge is where pull requests live: github (default), or none for a
	// repository whose only remote is a plain git one. With none, the ship
	// step fast-forwards the base itself and an item is done only once the
	// base says so. Parse refuses any other value.
	Forge string `yaml:"forge"`
	// Session is how `factory step` starts each claude -p session.
	Session Session `yaml:"session"`
	// Judges are the judges this repository runs, by name (KnownJudges).
	// Unset means all of them; an explicit [] means none, and the route
	// skips every judge (D-005 §5, D-011 §5). It names which judges run,
	// not which step a judge reviews, nor any model. Parse refuses a name
	// not in KnownJudges.
	Judges []string `yaml:"judges"`
	// JudgeRounds is how many failed rounds of the spec or the tests judge
	// in a row, or build stops on an unchanged acceptance list (T-076), send
	// an item to needs-owner instead of another fix (T-055): 3 when unset, 0 for no limit; a negative value is refused. A pointer, so 0
	// and unset differ.
	JudgeRounds *int `yaml:"judge_rounds"`
	// Observe lists the judges whose verdicts are written but route as a
	// pass, so a new or changed judge is measured before it sends work back
	// (T-050, D-126). Only ObservableJudges, and only judges Judges runs;
	// Parse refuses any other entry. Nil means every judge is enforced.
	Observe []string `yaml:"observe"`
	// Models overrides a step's model and effort by step name (build, not
	// sf-build) for factory step, run and file (D-006 §3, D-040). A skill
	// run by hand keeps its frontmatter.
	Models map[string]ModelOverride `yaml:"models"`
	// Budget paces factory run: it waits instead of starting a session
	// the budget has no room for (T-032, D-054 §5). Zero or absent means
	// no limit.
	Budget Budget `yaml:"budget"`
	// PersonQueue is how many rows may wait on a person (try and
	// needs-person together, as factory status lists them) before factory
	// run starts no ready item with an AC-n [tried] criterion; it picks
	// the next one with none (T-090, D-164). Pacing in the runner, not a
	// gate: the engine reads it never. 0 or absent is no limit; Parse
	// refuses a negative value.
	PersonQueue int `yaml:"person_queue"`
	// MutantsMax bounds how many of commands.mutants' patches factory
	// evidence tries an item (T-120): MutantsLimit, DefaultMutantsMax when
	// unset; Parse refuses a value below 1. A pointer, so 0 and unset differ.
	MutantsMax *int `yaml:"mutants_max"`
	// Inbox files the repository's open GitHub issues as items (T-034,
	// D-054 §3). nil, a bare `inbox:` included, is off; `inbox: {}` is on.
	Inbox *Inbox `yaml:"inbox"`
	// Discussions has a session answer the trusted comments on an item's
	// or a decision's open GitHub issue, round after round (T-149, D-272).
	// Off unless true: each reply is a paid session.
	Discussions bool `yaml:"discussions"`
	// Bookkeeping are repository-relative paths outside items_dir, a
	// directory covering what is under it, whose change on a branch is not
	// the branch's work (T-042, D-109): it neither makes the tests verdict
	// stale nor makes work. The gate record still sees it. Parse refuses an
	// entry that is empty or ".", absolute, holds "..", or lies under
	// items_dir, and keeps each one cleaned.
	Bookkeeping []string `yaml:"bookkeeping"`
	// Checks are repository-relative paths, a file, a directory covering
	// what is under it, or a git glob, that judge a change: the gate's own
	// machinery (T-044, D-117). A branch that changes one is reported by
	// factory evidence, factory pr and the tests judge's brief; nothing is
	// gated on it. Parse refuses an entry that is empty or ".", has spaces
	// around it, is absolute, holds ".." or "**", starts with ":", has a
	// first segment of wildcards alone, or is a glob path.Match cannot read.
	Checks []string `yaml:"checks"`
	// Review is a repository-relative markdown file of review rules, each
	// a `### R-<n> <check>` entry with a paths: line of globs and a from:
	// line of ids (T-045). It is read at Base, never from the branch or the
	// checkout (D-010), and the briefs of the build, the ship and the tests
	// judge carry the entries the diff triggers. Unset is none. Parse
	// refuses a path that is absolute or holds "..".
	Review string `yaml:"review"`
	// Verify is a repository-relative directory holding a SKILL.md that
	// drives the running application as a user would (T-048). Its SKILL.md
	// is read at Base, never on the branch or the checkout (D-010), and the
	// briefs of the build and the tests judge name it; factory pr carries
	// the result the build wrote under ship-notes' ## Verify. Unset is
	// none. Parse refuses a path that is absolute or holds "..".
	Verify string `yaml:"verify"`
	// Product names the directory of the product's personas and journeys,
	// read at Base, and how a study walks them (T-077, D-140, D-141). nil, a bare
	// `product:` included, is none; Parse refuses a set product with no dir.
	Product *Product `yaml:"product"`
	// Milestones names the milestones items write in their milestone:
	// field, each with a name and a sentence of what it delivers (T-133,
	// D-203 §1). Only factory board reads it: no state, row or route
	// does (D-001). Parse refuses an entry with no id or no name and an
	// id given twice.
	Milestones []Milestone `yaml:"milestones"`
	// ItemBase takes an item's base from a front-matter field of its own,
	// so a group of items ships into one integration branch (T-140, D-207).
	// Read only from origin's default branch's adapter: a base: hop's copy
	// is ignored (D-010 §2). nil is off: every item reads Base.
	ItemBase *ItemBase `yaml:"item_base"`

	// Home is the default base's full ref: Base as the command resolved it
	// before any item's own base replaced it in a copy of the adapter
	// (T-140). state.NewIn sets it when empty.
	Home string `yaml:"-"`
	// Default is origin's default branch's full ref, as FromBase read it;
	// empty for an adapter from a file. item_base never names it (T-140).
	Default string `yaml:"-"`
	// ReadAt is the full remote-tracking ref FromBase and FromBaseIn read
	// this adapter at, and Read its bytes there (T-100): factory brief
	// compares them with the checkout's file. DefaultRead is the default
	// branch's bytes when the hop to another base was taken, so a checkout
	// of the default branch as origin holds it reads as unchanged. All
	// empty for an adapter read from a file (Load) or parsed from bytes.
	ReadAt      string `yaml:"-"`
	Read        []byte `yaml:"-"`
	DefaultRead []byte `yaml:"-"`
	// Unknown are the keys the adapter's text holds that no field reads,
	// dotted (session.retrys), with their line, in the order written
	// (BUG-038, D-193): a note, never an error, since a newer release may
	// read them and the adapter comes from the base.
	Unknown []string `yaml:"-"`
}

// ItemBase is the adapter's item_base: (T-140, D-207 §1, §2).
type ItemBase struct {
	// Field is the item's front-matter key whose value names its group.
	Field string `yaml:"field"`
	// Ref is the group's ref, {value} standing for the field's value once:
	// origin/integration/{value}. It starts with the base's remote.
	Ref string `yaml:"ref"`
	// Pattern is a Go regexp the value must match: the value becomes part
	// of a ref's name.
	Pattern string `yaml:"pattern"`
	// CreateFrom is the ref claim makes a missing group branch from; the
	// adapter's base when empty.
	CreateFrom string `yaml:"create_from"`
}

// itemFieldRe is the form of item_base.field: a lower-case YAML key.
var itemFieldRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ItemFields are the yaml names of items.Item's own fields, which
// item_base.field must not name. Kept here, not read from the items
// package, which imports nothing of the adapter's; a test holds them equal.
var ItemFields = []string{"id", "title", "status", "kind", "priority", "milestone", "depends_on", "acceptance", "reads", "issue", "finding"}

// checkItemBase refuses an item_base the engine could not read safely
// (D-207 §2).
func (a *Adapter) checkItemBase(name string) error {
	ib := a.ItemBase
	if ib == nil {
		return nil
	}
	switch {
	case !itemFieldRe.MatchString(ib.Field):
		return fmt.Errorf("%s: item_base.field %q must be a lower-case key, [a-z][a-z0-9_]*", name, ib.Field)
	case slices.Contains(ItemFields, ib.Field):
		return fmt.Errorf("%s: item_base.field %q is an item's own field", name, ib.Field)
	case strings.Count(ib.Ref, "{value}") != 1:
		return fmt.Errorf("%s: item_base.ref %q must hold {value} once", name, ib.Ref)
	case !strings.HasPrefix(ib.Ref, "origin/"):
		return fmt.Errorf("%s: item_base.ref %q must start with origin/: claim pushes the group's branch there", name, ib.Ref)
	case strings.TrimSpace(ib.Pattern) == "":
		return fmt.Errorf("%s: item_base.pattern is empty: the value becomes part of a ref's name", name)
	case strings.HasPrefix(ib.CreateFrom, "-"):
		return fmt.Errorf("%s: item_base.create_from %q is not a ref", name, ib.CreateFrom)
	}
	if _, err := regexp.Compile(ib.Pattern); err != nil {
		return fmt.Errorf("%s: item_base.pattern %q does not compile: %v", name, ib.Pattern, err)
	}
	return nil
}

// GroupRef is the full ref item_base.ref names for value, refs/remotes/
// first, or an error saying why value cannot name one: it fails pattern,
// or the ref is no ref name git takes, or it is the default branch
// (D-207 §3). It never falls back to Base.
func (a *Adapter) GroupRef(value string) (string, error) {
	ib := a.ItemBase
	re, err := regexp.Compile(ib.Pattern)
	if err != nil {
		return "", err
	}
	if !re.MatchString(value) {
		return "", fmt.Errorf("does not match item_base.pattern %s", ib.Pattern)
	}
	short := strings.Replace(ib.Ref, "{value}", value, 1)
	if strings.HasPrefix(short, "-") {
		return "", fmt.Errorf("makes %q, which git would read as an option", short)
	}
	full := "refs/remotes/" + short
	if err := CheckRefFormat(full); err != nil {
		return "", fmt.Errorf("makes %q, not a ref name: %v", short, err)
	}
	home := a.Home
	if home == "" {
		home = a.Base
	}
	// Never a.Base itself: a sub-engine's adapter has the group as its base.
	if full == home || (a.Default != "" && full == a.Default) || full == "refs/remotes/origin/HEAD" {
		return "", fmt.Errorf("makes %s, the default branch: a group item never ships straight into it", short)
	}
	return full, nil
}

// CheckRefFormat refuses a ref name git check-ref-format refuses, in Go so
// that reading an item starts no process (T-140).
func CheckRefFormat(ref string) error {
	if ref == "" || strings.HasSuffix(ref, "/") || strings.HasSuffix(ref, ".") || strings.Contains(ref, "..") || strings.Contains(ref, "@{") || strings.Contains(ref, "//") || ref == "@" {
		return fmt.Errorf("%q is not a valid ref name", ref)
	}
	for _, r := range ref {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(" ~^:?*[\\", r) {
			return fmt.Errorf("%q holds %q", ref, r)
		}
	}
	for _, c := range strings.Split(ref, "/") {
		if c == "" || strings.HasPrefix(c, ".") || strings.HasSuffix(c, ".lock") {
			return fmt.Errorf("%q has a component %q git refuses", ref, c)
		}
	}
	return nil
}

// Milestone is one entry of the adapter's milestones: (T-133, D-203 §1):
// its id as items write it, its name, and one sentence of what it
// delivers, in product words; Delivers may be empty.
type Milestone struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Delivers string `yaml:"delivers"`
}

// Milestone is the adapter's entry for the milestone id, if it names one.
func (a *Adapter) Milestone(id string) (Milestone, bool) {
	for _, m := range a.Milestones {
		if m.ID == id {
			return m, true
		}
	}
	return Milestone{}, false
}

// checkMilestones refuses a milestones: entry with no id or no name, and
// an id given twice, naming the entry by its index (D-203 §1).
func (a *Adapter) checkMilestones(name string) error {
	seen := map[string]bool{}
	for i, m := range a.Milestones {
		switch {
		case strings.TrimSpace(m.ID) == "":
			return fmt.Errorf("%s: milestones[%d].id is empty: each milestone names its id as items write it", name, i)
		case strings.TrimSpace(m.ID) != m.ID:
			return fmt.Errorf("%s: milestones[%d].id %q has spaces around it: write it as items write it", name, i, m.ID)
		case strings.TrimSpace(m.Name) == "":
			return fmt.Errorf("%s: milestones[%d].name is empty: each milestone has a name", name, i)
		case seen[m.ID]:
			return fmt.Errorf("%s: milestones[%d].id %s is given twice", name, i, m.ID)
		}
		seen[m.ID] = true
	}
	return nil
}

// Product is the adapter's product: (T-077, D-141 §1, from D-140 §4, §5.6, §6).
type Product struct {
	// Dir is the repository-relative directory holding personas/ and
	// journeys/; required when product: is set.
	Dir string `yaml:"dir"`
	// Repeats is how many times a study walks each journey and persona
	// pair: DefaultRepeats when unset, 1 or more.
	Repeats *int `yaml:"repeats"`
	// Filings is how many findings a study may file: 0 (observe) when
	// unset, at most MaxFilings. factory study reads it: at 0 its analyst
	// is denied factory (T-080, D-145 §6).
	Filings *int `yaml:"filings"`
}

// DefaultRepeats is product.repeats when unset (D-141 §1, D-140 §5.6).
const DefaultRepeats = 2

// MaxFilings caps product.filings (D-141 §1, D-140 §6, D-050 §4).
const MaxFilings = 5

// ChecksPathspec is the pathspec, "--" first, of the adapter's checks, each
// entry read with glob magic so steps/judge-*.md matches the judge steps
// and a directory matches what is under it. nil when no checks are named.
func (a *Adapter) ChecksPathspec() []string {
	if len(a.Checks) == 0 {
		return nil
	}
	spec := []string{"--"}
	for _, c := range a.Checks {
		spec = append(spec, ":(glob)"+c)
	}
	return spec
}

// ChecksEntry is the first checks entry the repository-relative path p
// matches, as git's glob pathspec reads it: the path itself, a directory
// above it, or a glob over it or a directory above it ("*" not crossing
// "/"); "" when none does.
func (a *Adapter) ChecksEntry(p string) string {
	for _, c := range a.Checks {
		for q := p; q != "." && q != "/" && q != ""; q = path.Dir(q) {
			if q == c {
				return c
			}
			if ok, _ := path.Match(c, q); ok {
				return c
			}
		}
	}
	return ""
}

// checkChecks refuses an entry that would reach past the repository or be
// read as pathspec magic of its own, and cleans the rest.
func (a *Adapter) checkChecks(name string) error {
	for i, b := range a.Checks {
		c := path.Clean(b)
		switch {
		case strings.TrimSpace(b) == "" || c == ".":
			return fmt.Errorf("%s: checks entry %q names the whole repository: an entry must name a path inside it", name, b)
		case strings.TrimSpace(b) != b:
			return fmt.Errorf("%s: checks entry %q has spaces around it: git would read them as part of the path", name, b)
		case path.IsAbs(b) || filepath.IsAbs(b):
			return fmt.Errorf("%s: checks entry %q is absolute: an entry must be relative to the repository", name, b)
		case slices.Contains(strings.Split(b, "/"), ".."):
			return fmt.Errorf("%s: checks entry %q holds ..: an entry must stay inside the repository", name, b)
		case strings.HasPrefix(b, ":") || strings.HasPrefix(c, ":"):
			return fmt.Errorf("%s: checks entry %q starts with \":\": git would read it as pathspec magic", name, b)
		case strings.Contains(c, "**"):
			return fmt.Errorf("%s: checks entry %q holds **: name the directory instead, which covers what is under it", name, b)
		case strings.Trim(strings.Split(c, "/")[0], "*?") == "":
			return fmt.Errorf("%s: checks entry %q matches the whole repository: its first segment must name something", name, b)
		}
		if _, err := path.Match(c, ""); err != nil {
			return fmt.Errorf("%s: checks entry %q is not a glob git and the engine read alike: %v", name, b, err)
		}
		a.Checks[i] = c
	}
	return nil
}

// checkReview refuses a review path that would reach past the repository,
// and cleans the rest.
func (a *Adapter) checkReview(name string) error {
	r := a.Review
	if r == "" {
		return nil
	}
	switch {
	case strings.TrimSpace(r) != r || path.Clean(r) == ".":
		return fmt.Errorf("%s: review %q must name a file inside the repository", name, r)
	case path.IsAbs(r) || filepath.IsAbs(r):
		return fmt.Errorf("%s: review %q is absolute: it must be relative to the repository", name, r)
	case slices.Contains(strings.Split(r, "/"), ".."):
		return fmt.Errorf("%s: review %q holds ..: it must stay inside the repository", name, r)
	}
	a.Review = path.Clean(r)
	return nil
}

// checkMergeRubric refuses a merge rubric that would reach past the
// repository, or that no merge judge would read (merge: owner, forge:
// none), and cleans the rest (T-087, D-155 §1).
func (a *Adapter) checkMergeRubric(name string) error {
	r := a.MergeRubric
	if r == "" {
		return nil
	}
	switch {
	case strings.TrimSpace(r) != r || path.Clean(r) == ".":
		return fmt.Errorf("%s: merge_rubric %q must name a file inside the repository", name, r)
	case path.IsAbs(r) || filepath.IsAbs(r):
		return fmt.Errorf("%s: merge_rubric %q is absolute: it must be relative to the repository", name, r)
	case slices.Contains(strings.Split(r, "/"), ".."):
		return fmt.Errorf("%s: merge_rubric %q holds ..: it must stay inside the repository", name, r)
	case a.Merge != "self":
		return fmt.Errorf("%s: merge_rubric needs merge: self: under merge: %s the owner merges every pull request", name, a.Merge)
	case a.Forge == "none":
		return fmt.Errorf("%s: merge_rubric needs a forge: with forge none there is no pull request to judge", name)
	}
	a.MergeRubric = path.Clean(r)
	return nil
}

// MergeJudged says whether a merge judge reads each shipped pull request:
// merge: self, a forge, and a merge rubric named (T-087, D-155 §3).
func (a *Adapter) MergeJudged() bool {
	return a.Merge == "self" && a.Forge != "none" && a.MergeRubric != ""
}

// checkVerify refuses a verify path that would reach past the repository,
// and cleans the rest.
func (a *Adapter) checkVerify(name string) error {
	v := a.Verify
	if v == "" {
		return nil
	}
	switch {
	case strings.TrimSpace(v) != v || path.Clean(v) == ".":
		return fmt.Errorf("%s: verify %q must name a directory inside the repository", name, v)
	case path.IsAbs(v) || filepath.IsAbs(v):
		return fmt.Errorf("%s: verify %q is absolute: it must be relative to the repository", name, v)
	case slices.Contains(strings.Split(v, "/"), ".."):
		return fmt.Errorf("%s: verify %q holds ..: it must stay inside the repository", name, v)
	}
	a.Verify = path.Clean(v)
	return nil
}

// checkProduct refuses a product: whose dir would reach past the
// repository or whose repeats or filings are out of range, naming the field,
// and cleans dir.
func (a *Adapter) checkProduct(name string) error {
	p := a.Product
	if p == nil {
		return nil
	}
	d := p.Dir
	switch {
	case d == "":
		return fmt.Errorf("%s: product.dir is empty: product: must name its directory", name)
	case strings.TrimSpace(d) != d || path.Clean(d) == ".":
		return fmt.Errorf("%s: product.dir %q must name a directory inside the repository", name, d)
	case path.IsAbs(d) || filepath.IsAbs(d):
		return fmt.Errorf("%s: product.dir %q is absolute: it must be relative to the repository", name, d)
	case slices.Contains(strings.Split(d, "/"), ".."):
		return fmt.Errorf("%s: product.dir %q holds ..: it must stay inside the repository", name, d)
	}
	p.Dir = path.Clean(d)
	if *p.Repeats < 1 {
		return fmt.Errorf("%s: product.repeats is %d: it must be 1 or more", name, *p.Repeats)
	}
	if *p.Filings < 0 || *p.Filings > MaxFilings {
		return fmt.Errorf("%s: product.filings is %d: it must be 0 to %d", name, *p.Filings, MaxFilings)
	}
	return nil
}

// WorkPathspec is the pathspec, "--" first, of what counts as a branch's
// work: everything outside items_dir and the bookkeeping paths, each entry
// literal so no character in it is pathspec magic. With no bookkeeping it
// is items_dir's exclusion alone, as before T-042.
func (a *Adapter) WorkPathspec() []string {
	spec := []string{"--", ".", ":(exclude)" + a.ItemsDir}
	for _, b := range a.Bookkeeping {
		spec = append(spec, ":(exclude,literal)"+path.Clean(b))
	}
	return spec
}

// Bookkept says whether the repository-relative path p is a bookkeeping
// entry or lies under one. Entries are read cleaned, as Parse keeps them,
// so an adapter built in code reads the same.
func (a *Adapter) Bookkept(p string) bool {
	for _, b := range a.Bookkeeping {
		b = path.Clean(b)
		if p == b || strings.HasPrefix(p, b+"/") {
			return true
		}
	}
	return false
}

// checkBookkeeping refuses an entry that would widen what is not work past
// the repository's own paths outside items_dir, and cleans the rest. It
// runs after defaults, so the items_dir compared is the one the engine uses.
func (a *Adapter) checkBookkeeping(name string) error {
	dir := path.Clean(strings.TrimSuffix(a.ItemsDir, "/"))
	for i, b := range a.Bookkeeping {
		c := path.Clean(b)
		switch {
		case strings.TrimSpace(b) == "" || c == ".":
			return fmt.Errorf("%s: bookkeeping entry %q names the whole repository: an entry must name a path inside it", name, b)
		case strings.TrimSpace(b) != b:
			return fmt.Errorf("%s: bookkeeping entry %q has spaces around it: git would read them as part of the path", name, b)
		case path.IsAbs(b) || filepath.IsAbs(b):
			return fmt.Errorf("%s: bookkeeping entry %q is absolute: an entry must be relative to the repository", name, b)
		case slices.Contains(strings.Split(b, "/"), ".."):
			return fmt.Errorf("%s: bookkeeping entry %q holds ..: an entry must stay inside the repository", name, b)
		case c == dir || strings.HasPrefix(c, dir+"/"):
			return fmt.Errorf("%s: bookkeeping entry %q lies under items_dir %s, which is never work already", name, b, dir)
		}
		a.Bookkeeping[i] = c
	}
	return nil
}

// InboxAuthors are the GitHub author associations the inbox files by
// default and the most it ever files: the repository's owner, members and
// collaborators, who can already push what sessions read.
var InboxAuthors = []string{"OWNER", "MEMBER", "COLLABORATOR"}

// Inbox is which open issues factory inbox files: those whose author's
// association is in Authors (default InboxAuthors, which it can only
// narrow) and, when Label is set, that carry it.
type Inbox struct {
	Label   string   `yaml:"label"`
	Authors []string `yaml:"authors"`
}

// Allowed is the inbox's author associations, upper-cased, and the ones it
// drops because they would widen InboxAuthors.
func (in *Inbox) Allowed() (allowed, dropped []string) {
	if in == nil || len(in.Authors) == 0 {
		return slices.Clone(InboxAuthors), nil
	}
	for _, a := range in.Authors {
		u := strings.ToUpper(strings.TrimSpace(a))
		if slices.Contains(InboxAuthors, u) {
			if !slices.Contains(allowed, u) {
				allowed = append(allowed, u)
			}
		} else {
			dropped = append(dropped, a)
		}
	}
	return allowed, dropped
}

// InboxOff says why the inbox does not run on this adapter: forge none,
// or no inbox: at all; "" when it runs.
func (a *Adapter) InboxOff() string {
	switch {
	case a.Forge == "none":
		return "forge none"
	case a.Inbox == nil:
		return "no inbox: in the adapter"
	}
	return ""
}

// DiscussionsOff says why no discussion is read on this adapter: forge
// none, which has no issues, or no discussions: true; "" when they are.
func (a *Adapter) DiscussionsOff() string {
	switch {
	case a.Forge == "none":
		return "forge none"
	case !a.Discussions:
		return "no discussions: true in the adapter"
	}
	return ""
}

// Budget is what factory run paces itself to. HourlyUSD and DailyUSD bound
// the run log's cost over the last 60 minutes and the last 24 hours;
// BlockUSD and WeeklyUSD bound the account's usage as UsageCommand reports
// it (the active 5-hour block, the blocks that started in the last 7 days),
// and UsageCommand (default ccusage blocks --json) runs only when one of them
// is set (T-032). FACTORY_BLOCK_USD, FACTORY_WEEKLY_USD and
// FACTORY_USAGE_COMMAND override those three, which are the account's, not
// the repository's. factory status places its due dates against HourlyUSD and
// DailyUSD.
type Budget struct {
	HourlyUSD    float64 `yaml:"hourly_usd"`
	DailyUSD     float64 `yaml:"daily_usd"`
	BlockUSD     float64 `yaml:"block_usd"`
	WeeklyUSD    float64 `yaml:"weekly_usd"`
	UsageCommand string  `yaml:"usage_command"`
}

// ModelOverride is one step's entry in models:. An empty field keeps the
// step's own.
type ModelOverride struct {
	Model  string `yaml:"model"`
	Effort string `yaml:"effort"`
}

// ModelFor is the model and effort step runs with: the step's own, each
// replaced by the adapter's override when that field is set.
func (a *Adapter) ModelFor(step, model, effort string) (string, string) {
	o := a.Models[step]
	if o.Model != "" {
		model = o.Model
	}
	if o.Effort != "" {
		effort = o.Effort
	}
	return model, effort
}

// DefaultJudgeRounds is judge_rounds when the adapter leaves it unset.
const DefaultJudgeRounds = 3

// Rounds is how many failed rounds of one judge send an item to
// needs-owner: judge_rounds, DefaultJudgeRounds when unset, 0 for no limit.
func (a *Adapter) Rounds() int {
	if a.JudgeRounds == nil {
		return DefaultJudgeRounds
	}
	return *a.JudgeRounds
}

// DefaultMutantsMax is mutants_max when the adapter leaves it unset (T-120).
const DefaultMutantsMax = 10

// MutantsLimit is how many mutants factory evidence tries an item:
// mutants_max, DefaultMutantsMax when unset.
func (a *Adapter) MutantsLimit() int {
	if a.MutantsMax == nil {
		return DefaultMutantsMax
	}
	return *a.MutantsMax
}

// KnownJudges are the judges the engine reads a verdict from:
// <items_dir>/<ID>/judgments/<judge>.md. questions picks which of a plan's
// owner questions reach the owner (T-007); tests tries to refute a built
// item's criteria before it ships (T-009); spec says whether an item's
// criteria are good enough to plan or build before a session starts (T-008);
// owner accepts or supersedes each proposed decision in the owner's place,
// its verdict <decisions>/judgments/<D-NNN>.md, and passes only D-054 §2's
// cases to a person (T-031).
var KnownJudges = []string{"questions", "tests", "spec", "owner"}

// Runs says whether the repository runs the named judge.
func (a *Adapter) Runs(judge string) bool { return slices.Contains(a.Judges, judge) }

// ObservableJudges are the judges observe: may list (D-126 §1): the
// questions and owner judges decide rather than review, so they have no
// pass to fall back to.
var ObservableJudges = []string{"tests", "spec"}

// Observes says whether the repository runs the named judge in observe
// mode: its verdict is written and read, and routes as a pass (D-126).
func (a *Adapter) Observes(judge string) bool {
	return a.Runs(judge) && slices.Contains(a.Observe, judge)
}

// checkObserve refuses an observe: entry that names no observable judge
// or one judges: does not run. It runs after defaults(), so an unset
// judges: reads as every known judge.
func (a *Adapter) checkObserve(name string) error {
	for _, j := range a.Observe {
		if !slices.Contains(ObservableJudges, j) {
			return fmt.Errorf("%s: observe: judge %q cannot be observed: only tests and spec can (D-126)", name, j)
		}
		if !a.Runs(j) {
			return fmt.Errorf("%s: observe: judge %q is not run: judges does not name it", name, j)
		}
	}
	return nil
}

// Session configures the headless sessions the engine starts.
type Session struct {
	// PermissionMode is claude's --permission-mode, auto when unset. The
	// runner starts no session on one other than auto, acceptEdits,
	// default, dontAsk and plan.
	PermissionMode string `yaml:"permission_mode"`
	// AllowedTools are Bash(<cmd>:*) rules for a command on
	// runner.SafeCommands or one the operator names with --allow-cmd; the
	// runner drops any other, so the adapter cannot widen a session.
	AllowedTools []string `yaml:"allowed_tools"`
	MaxBudgetUSD float64  `yaml:"max_budget_usd"` // per session; 0 means no cap
	// Worktrees is the directory item worktrees go in, relative to the
	// repository (default ../<repo>-worktrees); with {id} in it, the
	// worktree itself, such as ../<repo>-{id} (T-053).
	Worktrees string `yaml:"worktrees"`
	Retries   int    `yaml:"retries"` // re-prompts before stuck (default 3)
	// Timeout bounds each session's time: at it, the runner ends the
	// session's process group (T-110). Unset is DefaultSessionTimeout; 0
	// is no limit. Parse refuses a negative value and a bare number.
	Timeout *Duration `yaml:"timeout"`
	// KeepDays: factory run removes kept session files older than this
	// many days when it starts (T-124). Unset or 0 is DefaultKeepDays.
	KeepDays int `yaml:"keep_days"`
	// Sandbox runs every session factory step starts under the OS sandbox
	// (T-126, D-217): it writes only in its worktree, the clone's git
	// directory and the runner's short list, and reads no credential
	// directory. Off by default. Only macOS has one: elsewhere a session
	// under it is refused.
	Sandbox bool `yaml:"sandbox"`
	// Network names the hosts a sandboxed session reaches through the
	// runner's proxy, besides the CLI's own (D-218): exact host names.
	// Read, and checked, only under Sandbox.
	Network []string `yaml:"network"`
}

// DefaultKeepDays is session.keep_days when the adapter names none (T-124).
const DefaultKeepDays = 30

// DefaultSessionTimeout is session.timeout when the adapter names none
// (T-110).
const DefaultSessionTimeout = 2 * time.Hour

// Limit is the session's time limit, 0 for none: the adapter's
// session.timeout, or DefaultSessionTimeout when it is unset, so an adapter
// built without Parse gets the default too.
func (s Session) Limit() time.Duration {
	if s.Timeout == nil {
		return DefaultSessionTimeout
	}
	return time.Duration(*s.Timeout)
}

// Duration is a time.Duration written as Go's duration string (90m, 2h). A
// bare number is refused, as anything time.ParseDuration does not read, but
// 0 (T-110).
type Duration time.Duration

// UnmarshalYAML reads a duration string; its error names session.timeout,
// the one field of this type.
func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	v, err := time.ParseDuration(n.Value)
	if n.Kind != yaml.ScalarNode || err != nil {
		return fmt.Errorf("line %d: session.timeout: %q is not a duration (such as 2h or 30m)", n.Line, n.Value)
	}
	*d = Duration(v)
	return nil
}

// Load reads the adapter at path and fills defaults.
func Load(path string) (*Adapter, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, path)
}

// Parse reads an adapter's text and fills defaults; name is for errors.
func Parse(b []byte, name string) (*Adapter, error) {
	var a Adapter
	if err := yaml.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if a.JudgeRounds != nil && *a.JudgeRounds < 0 {
		return nil, fmt.Errorf("%s: judge_rounds is %d: it must be 0 (no limit) or more", name, *a.JudgeRounds)
	}
	if a.MutantsMax != nil && *a.MutantsMax < 1 {
		return nil, fmt.Errorf("%s: mutants_max is %d: it must be 1 or more, or unset (%d)", name, *a.MutantsMax, DefaultMutantsMax)
	}
	if a.PersonQueue < 0 {
		return nil, fmt.Errorf("%s: person_queue is %d: it must be 0 (no limit) or more", name, a.PersonQueue)
	}
	if a.GateOwnerExit < 0 || a.GateOwnerExit > 255 {
		return nil, fmt.Errorf("%s: gate_owner_exit is %d: it must be an exit code, 1 to 255, or unset", name, a.GateOwnerExit)
	}
	if t := a.Session.Timeout; t != nil && *t < 0 {
		return nil, fmt.Errorf("%s: session.timeout is %s: it must be 0 (no limit) or more", name, time.Duration(*t))
	}
	a.defaults()
	if err := a.checkNetwork(name); err != nil {
		return nil, err
	}
	if err := a.checkValues(name); err != nil {
		return nil, err
	}
	a.Unknown = unknownKeys(b)
	if a.GateOwnerExit != 0 && a.Forge == "none" {
		return nil, fmt.Errorf("%s: gate_owner_exit needs a forge: with forge none there is no pull request to hand to the owner", name)
	}
	if err := a.checkObserve(name); err != nil {
		return nil, err
	}
	if err := a.checkBookkeeping(name); err != nil {
		return nil, err
	}
	if err := a.checkChecks(name); err != nil {
		return nil, err
	}
	if err := a.checkReview(name); err != nil {
		return nil, err
	}
	if err := a.checkVerify(name); err != nil {
		return nil, err
	}
	if err := a.checkMergeRubric(name); err != nil {
		return nil, err
	}
	if err := a.checkProduct(name); err != nil {
		return nil, err
	}
	if err := a.checkMilestones(name); err != nil {
		return nil, err
	}
	if err := a.checkItemBase(name); err != nil {
		return nil, err
	}
	return &a, nil
}

// hostRe is a host name session.network takes: letters, digits, dots and
// dashes, no scheme, port, path or wildcard (D-218 §2).
var hostRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*$`)

// checkNetwork refuses a session.network entry that is not a host name,
// only under session.sandbox: with the sandbox off the list is not read
// (T-126 AC-3).
func (a *Adapter) checkNetwork(name string) error {
	if !a.Session.Sandbox {
		return nil
	}
	for _, h := range a.Session.Network {
		if !hostRe.MatchString(h) {
			return fmt.Errorf("%s: session.network: %q is not a host name: write the host alone (api.example.com), no scheme, port, path or wildcard (D-218)", name, h)
		}
	}
	return nil
}

// Forges and Merges are the values forge: and merge: take; Parse refuses
// any other (BUG-038, D-193).
var (
	Forges = []string{"github", "none"}
	Merges = []string{"self", "owner"}
	// ItemFiles are the values item_file takes (T-141, D-208 §5).
	ItemFiles = []string{ItemFileID, ItemFileSlug}
)

// The two forms of item_file.
const (
	ItemFileID   = "{id}"
	ItemFileSlug = "{id}-{slug}"
)

// checkValues refuses a judge, forge or merge the factory does not know,
// naming the values it does: an unknown one would silently change what
// runs, as judges: [test] running no tests judge (BUG-038, D-193). It runs
// after defaults, so an unset field reads as its default.
func (a *Adapter) checkValues(name string) error {
	for _, j := range a.Judges {
		if !slices.Contains(KnownJudges, j) {
			return fmt.Errorf("%s: judges: %q is not a judge the factory knows: %s (a newer factory release may know it: update this binary)", name, j, strings.Join(KnownJudges, ", "))
		}
	}
	if !slices.Contains(Forges, a.Forge) {
		return fmt.Errorf("%s: forge: %q is not a forge the factory knows: %s (a newer factory release may know it: update this binary)", name, a.Forge, strings.Join(Forges, ", "))
	}
	if !slices.Contains(Merges, a.Merge) {
		return fmt.Errorf("%s: merge: %q is not a value merge takes: %s (a newer factory release may know it: update this binary)", name, a.Merge, strings.Join(Merges, ", "))
	}
	if !slices.Contains(ItemFiles, a.ItemFile) {
		return fmt.Errorf("%s: item_file: %q is not a value item_file takes: %s (a newer factory release may know it: update this binary)", name, a.ItemFile, strings.Join(ItemFiles, ", "))
	}
	return nil
}

// unknownKeys are the mapping keys of the adapter's text that no field of
// Adapter reads, dotted and with their line. It follows the yaml tags into
// structs, pointers to structs and maps of structs; a field whose type reads
// its own node (ReadList, Duration) is not entered. Text that does not
// parse has none: Unmarshal has already said so.
func unknownKeys(b []byte) []string {
	var doc yaml.Node
	if yaml.Unmarshal(b, &doc) != nil || len(doc.Content) == 0 {
		return nil
	}
	var out []string
	walkKeys(doc.Content[0], reflect.TypeFor[Adapter](), "", &out)
	return out
}

var unmarshalerType = reflect.TypeFor[yaml.Unmarshaler]()

func walkKeys(n *yaml.Node, t reflect.Type, prefix string, out *[]string) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if n.Kind != yaml.MappingNode || reflect.PointerTo(t).Implements(unmarshalerType) {
		return
	}
	switch t.Kind() {
	case reflect.Map:
		for i := 0; i+1 < len(n.Content); i += 2 {
			walkKeys(n.Content[i+1], t.Elem(), prefix+n.Content[i].Value+".", out)
		}
	case reflect.Struct:
		fields := map[string]reflect.Type{}
		structFields(t, fields)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Tag == "!!merge" || k.Value == "<<" {
				continue // a merge key: its keys are the alias's, read as written
			}
			ft, ok := fields[k.Value]
			if !ok {
				*out = append(*out, fmt.Sprintf("%s%s (line %d)", prefix, k.Value, k.Line))
				continue
			}
			walkKeys(n.Content[i+1], ft, prefix+k.Value+".", out)
		}
	}
}

// structFields maps each key yaml.v3 reads into t to its field's type: the
// tag's name, or the lower-cased field name when the tag names none, and an
// inline struct's keys as its parent's.
func structFields(t reflect.Type, fields map[string]reflect.Type) {
	for f := range t.Fields() {
		name, opts, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		switch {
		case !f.IsExported() || name == "-":
		case slices.Contains(strings.Split(opts, ","), "inline") && f.Type.Kind() == reflect.Struct:
			structFields(f.Type, fields)
		case name == "":
			fields[strings.ToLower(f.Name)] = f.Type
		default:
			fields[name] = f.Type
		}
	}
}

// Defaults fills what an adapter built in code leaves empty.
func (a *Adapter) Defaults() { a.defaults() }

// Resolve finds the adapter: the path given, or DefaultPath under root.
func Resolve(root, path string) (*Adapter, error) {
	if path == "" {
		path = filepath.Join(root, DefaultPath)
	}
	return Load(path)
}

// WorktreePath is where item id's worktree lives for the repository at
// root: under session.worktrees, relative to root, default
// ../<repo>-worktrees. A session.worktrees holding {id} names the
// worktree itself, {id} replaced by the item's id, so a repository whose
// own tool makes ../<repo>-<ID> can say so (T-053). It says where; it
// makes nothing.
func (a *Adapter) WorktreePath(root, id string) string {
	dir := a.Session.Worktrees
	if strings.Contains(dir, "{id}") {
		p := strings.ReplaceAll(dir, "{id}", id)
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		return filepath.Clean(p)
	}
	if dir == "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			abs = root
		}
		dir = filepath.Join("..", filepath.Base(abs)+"-worktrees")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Join(dir, id)
}

func (a *Adapter) defaults() {
	// Cleaned once here, so every join and comparison reads one spelling:
	// docs/work-items/ joined raw made docs/work-items//T-1/plan.md, which
	// git does not find (BUG-038).
	if a.ItemsDir = cleanDir(a.ItemsDir); a.ItemsDir == "" {
		a.ItemsDir = "docs/work-items"
	}
	a.Decisions = cleanDir(a.Decisions)
	if a.ItemFile == "" {
		a.ItemFile = ItemFileID
	}
	if a.Base == "" {
		a.Base = "origin/main"
	}
	if len(a.Order) == 0 {
		a.Order = []string{"priority", "id"}
	}
	if a.SkipPlanKinds == nil {
		a.SkipPlanKinds = []string{"bug", "chore"}
	}
	if a.Judges == nil {
		a.Judges = slices.Clone(KnownJudges)
	}
	if a.JudgeRounds == nil {
		n := DefaultJudgeRounds
		a.JudgeRounds = &n
	}
	if a.Merge == "" {
		a.Merge = "owner"
	}
	if a.Forge == "" {
		a.Forge = "github"
	}
	if a.Session.PermissionMode == "" {
		a.Session.PermissionMode = "auto"
	}
	if a.Session.Retries == 0 {
		a.Session.Retries = 3
	}
	if a.Session.KeepDays <= 0 {
		a.Session.KeepDays = DefaultKeepDays
	}
	if a.Session.Timeout == nil {
		d := Duration(DefaultSessionTimeout)
		a.Session.Timeout = &d
	}
	if a.Product != nil {
		// Only when nil: a stated 0 stays 0, for checkProduct to refuse.
		if a.Product.Repeats == nil {
			n := DefaultRepeats
			a.Product.Repeats = &n
		}
		if a.Product.Filings == nil {
			n := 0
			a.Product.Filings = &n
		}
	}
}

// cleanDir is a repository-relative path as git names it: no ./ and no
// trailing slash; "" stays "" (unset), and "." stays the repository's root.
func cleanDir(p string) string {
	if p == "" {
		return ""
	}
	return path.Clean(p)
}

// ErrNone is FromBase's error when origin's default branch holds no adapter.
var ErrNone = errors.New("no adapter on origin's default branch")

// DefaultBranch is origin's default branch, as the clone recorded it in
// refs/remotes/origin/HEAD, or main when there is none.
func DefaultBranch(repo string) string {
	out, err := git(repo, "symbolic-ref", "refs/remotes/origin/HEAD") // not --short: a tag named origin/main makes it print remotes/origin/main
	if b := strings.TrimPrefix(strings.TrimSpace(string(out)), "refs/remotes/origin/"); err == nil && b != "" {
		return b
	}
	return "main"
}

// CheckRef refuses a ref git could read as an option, and one that names
// no commit in repo. A base comes from a file any branch can change.
func CheckRef(repo, ref string) error {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return fmt.Errorf("base %q is not a ref", ref)
	}
	if _, err := git(repo, "rev-parse", "--verify", "--quiet", "--end-of-options", ref+"^{commit}"); err != nil {
		return fmt.Errorf("base %q names no commit", ref)
	}
	return nil
}

// FromBase reads the adapter the remote holds, never one a checkout or an
// unmerged branch chose: the one on origin's default branch, and when that
// adapter's base names another ref, the one on that ref. That is one hop,
// taken from the trusted copy only, and the hop's own base is ignored: the
// default branch's adapter says what the base is. An adapter on the default
// branch with no base has that branch as its base. It returns ErrNone when
// the default branch holds no adapter.
func FromBase(repo string) (*Adapter, error) {
	def := "origin/" + DefaultBranch(repo)
	// Read at the fully qualified remote-tracking ref: a tag or a local branch
	// named origin/<branch> would shadow the short name.
	defFull := "refs/remotes/" + def
	b, err := show(repo, defFull)
	if err != nil {
		// Only after a failed read, which reads ref^{commit}: is there a
		// commit, and does it hold the file (T-062)?
		if CheckRef(repo, defFull) != nil {
			return nil, ErrNone
		}
		if _, e := git(repo, "cat-file", "-e", defFull+":"+DefaultPath); e != nil {
			return nil, ErrNone // the branch holds no adapter
		}
		return nil, err // present but unreadable: never fall back to the checkout's
	}
	return fromDefault(b, def, func(base string) (string, error) { return remoteRef(repo, base) },
		func(full string) ([]byte, bool) {
			hb, err := show(repo, full)
			return hb, err == nil
		})
}

// ReadFunc reads an object by a name git cat-file takes (ref:path), with
// its type; false when there is none. A state.Engine's git cat-file
// --batch-command is one (T-086).
type ReadFunc func(name string) (body []byte, typ string, ok bool, err error)

// FromBaseIn is FromBase with no git process of its own: origin's default
// branch and the base come from refs, the adapter's bytes from read (T-086,
// D-156). It refuses what FromBase refuses and returns ErrNone where it
// does.
func FromBaseIn(repo string, refs *Refs, read ReadFunc) (*Adapter, error) {
	def := "origin/" + refs.DefaultBranch()
	defFull := "refs/remotes/" + def
	at := func(full string) ([]byte, bool, error) {
		b, typ, ok, err := read(full + "^{commit}:" + DefaultPath)
		if err != nil {
			return nil, false, err
		}
		if ok && typ != "blob" {
			return nil, false, fmt.Errorf("%s:%s is a %s, not a file", Short(full), DefaultPath, typ)
		}
		return b, ok, nil
	}
	b, ok, err := at(defFull)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNone
	}
	return fromDefault(b, def, func(base string) (string, error) { return refs.RemoteRef(repo, base) },
		func(full string) ([]byte, bool) {
			hb, ok, err := at(full)
			return hb, ok && err == nil
		})
}

// fromDefault is FromBase's reading of the default branch's adapter b:
// its base, then one hop to the base's own adapter when it names another
// ref.
func fromDefault(b []byte, def string, resolve func(string) (string, error), at func(full string) ([]byte, bool)) (*Adapter, error) {
	defFull := "refs/remotes/" + def
	a, err := Parse(b, def+":"+DefaultPath)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Base string `yaml:"base"`
	}
	if yaml.Unmarshal(b, &raw) == nil && raw.Base == "" {
		a.Base = def
	}
	a.ReadAt, a.Read, a.Default = defFull, b, defFull
	if a.Base == def {
		a.Base = defFull
		return a, nil
	}
	full, err := resolve(a.Base)
	if err != nil {
		return nil, fmt.Errorf("%s:%s: %w", def, DefaultPath, err)
	}
	hb, ok := at(full)
	if !ok {
		return a, nil // the base holds no adapter of its own; the trusted copy stands
	}
	h, err := Parse(hb, a.Base+":"+DefaultPath)
	if err != nil {
		return nil, err
	}
	h.Base = full
	h.ItemBase, h.Default = a.ItemBase, defFull // the default branch's alone (D-010 §2, D-207 §1)
	h.ReadAt, h.Read, h.DefaultRead = full, hb, b
	return h, nil
}

// AtRef reads the adapter at ref, which must be a remote-tracking branch,
// with Base set to that ref's full name, so an engine built on it reads the
// items and decisions there. It is the operator's choice of ref (factory
// status --base, factory adopt's check, T-036), never a branch's.
func AtRef(repo, ref string) (*Adapter, error) {
	full, err := remoteRef(repo, ref)
	if err != nil {
		return nil, err
	}
	b, err := show(repo, full)
	if err != nil {
		if _, e := git(repo, "cat-file", "-e", full+":"+DefaultPath); e != nil {
			return nil, fmt.Errorf("no %s on %s", DefaultPath, Short(full))
		}
		return nil, err // present but unreadable
	}
	a, err := Parse(b, Short(full)+":"+DefaultPath)
	if err != nil {
		return nil, err
	}
	a.Base = full
	return a, nil
}

// ResolveBase is the one resolution every engine use of Base goes through:
// the base's fully qualified remote-tracking ref (see remoteRef).
func ResolveBase(repo, base string) (string, error) { return remoteRef(repo, base) }

// Short is a full remote-tracking ref as people write it: origin/main.
func Short(ref string) string { return strings.TrimPrefix(ref, "refs/remotes/") }

// remoteRef resolves a base named by the trusted adapter to its full ref
// name and requires a remote-tracking branch. git resolves a short name
// like origin/main as refs/<name>, refs/tags/<name>, refs/heads/<name>, then
// refs/remotes/<name>, so a tag or local branch of that name would otherwise
// choose which adapter is trusted.
//
// One git rev-parse both checks that ref names a commit, as CheckRef does,
// and prints its full name (T-062): ref^{commit} fails unless it peels to
// one, and --symbolic-full-name prints nothing for it.
func remoteRef(repo, ref string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("base %q is not a ref", ref)
	}
	out, err := git(repo, "rev-parse", "--symbolic-full-name", "--end-of-options", ref, ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("base %q names no commit", ref)
	}
	lines := strings.Fields(string(out))
	full := ""
	if n := len(lines); n > 0 {
		full = lines[n-1] // some git versions echo --end-of-options first
	}
	if err != nil || !strings.HasPrefix(full, "refs/remotes/") {
		return "", fmt.Errorf("base %q is not a remote-tracking branch (it resolves to %q); use origin/<branch>", ref, full)
	}
	return full, nil
}

// show is the adapter at the commit ref names; it fails when ref names
// none, as CheckRef would.
func show(repo, ref string) ([]byte, error) {
	return git(repo, "show", "--end-of-options", ref+"^{commit}:"+DefaultPath)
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

// ReadList is read_first: entries by step name, with "all" for every step.
// A plain YAML list is read as all.
type ReadList map[string][]string

// UnmarshalYAML accepts a sequence (every step) or a mapping of step name or
// all to sequences. A key that names no step is kept and never read.
func (r *ReadList) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		var l []string
		if err := n.Decode(&l); err != nil {
			return err
		}
		*r = ReadList{"all": l}
		return nil
	}
	var m map[string][]string
	if err := n.Decode(&m); err != nil {
		return fmt.Errorf("read_first is a list, or a map of step name or all to lists: %w", err)
	}
	*r = m
	return nil
}

// For is what step reads first: all's entries, then the step's own, each
// once, the first kept.
func (r ReadList) For(step string) []string {
	var out []string
	for _, e := range append(slices.Clone(r["all"]), r[step]...) {
		if !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	return out
}
