package state

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// AgreedBranch is the branch a change agreed in id's discussion goes to the
// base on (T-150): n is the newest comment the reply read, or the issue's
// number when it read the issue's body alone (T-154), whose 0 every issue
// has. The id is not
// a whole segment, so the branch never claims the item (D-065 §2).
func AgreedBranch(id string, n int64) string {
	return "docs/discuss-" + id + "-" + strconv.FormatInt(n, 10)
}

var agreedBranchRe = regexp.MustCompile(`^docs/discuss-([A-Z]+-\d+)-(\d+)$`)

// Pending is an agreed change its item's base does not hold yet.
type Pending struct {
	ID, Branch string
	Ref        string // the branch as origin has it
	URL        string // its pull request; "" when none was found or asked
}

// Where names the pending change for a person: its pull request, else its
// branch.
func (p Pending) Where() string {
	if p.URL != "" {
		return p.URL
	}
	return "branch " + p.Branch
}

// AgreedPending is id's docs/discuss-<ID>-<n> branch on the origin that the
// item's base has not merged, if any (T-150). A merged or closed pull
// request releases it; a lookup that failed, or none, does not. While it
// stands factory run and claim start nothing on the id, since a branch
// claimed now would carry the old text.
func (e *Engine) AgreedPending(id string) (Pending, bool) {
	return e.AgreedPendingBy(id, e.PullRequest)
}

// AgreedPendingBy is AgreedPending with pull requests asked of ask, for an
// engine built without the forge's lookups (claim's).
func (e *Engine) AgreedPendingBy(id string, ask func(branch string) (*PR, error)) (Pending, bool) {
	if e.Adapter.Forge == "none" {
		return Pending{}, false
	}
	prefix := "origin/docs/discuss-" + id + "-"
	if !slices.ContainsFunc(e.branches, func(b string) bool { return strings.HasPrefix(b, prefix) }) {
		return Pending{}, false
	}
	if f, err := e.For(id); err == nil {
		e = f
	}
	for _, b := range e.branches {
		short, remote := strings.CutPrefix(b, "origin/")
		if m := agreedBranchRe.FindStringSubmatch(short); !remote || m == nil || m[1] != id || e.merged(b) {
			continue
		}
		p := Pending{ID: id, Branch: short, Ref: "refs/remotes/" + b}
		if pr, err := ask(short); err == nil && pr != nil {
			if e.releases(pr, b) {
				continue
			}
			p.URL = pr.URL
		}
		return p, true
	}
	return Pending{}, false
}

// ReadAt is the ref id's file is read at: its branch, else its base, else
// the default base for an item filed there after its group's branch was cut
// (T-140).
func (e *Engine) ReadAt(id string) string {
	ref, _ := e.Ref(id)
	if ref == e.Adapter.Base && e.Adapter.Home != "" && !e.IsDecision(id) && len(e.ItemFiles(ref, id)) == 0 {
		return e.Adapter.Home
	}
	return ref
}

// AllPending are every id's pending agreed change, in branch order.
func (e *Engine) AllPending() []Pending {
	var out []Pending
	seen := map[string]bool{}
	for _, b := range e.branches {
		m := agreedBranchRe.FindStringSubmatch(strings.TrimPrefix(b, "origin/"))
		if m == nil || seen[m[1]] || e.Known(m[1]) != nil {
			continue
		}
		seen[m[1]] = true
		if p, ok := e.AgreedPending(m[1]); ok {
			out = append(out, p)
		}
	}
	return out
}

// BuildOwed is Agreed.Build's one value.
const BuildOwed = "owed"

// Agreed is <items_dir>/<ID>/agreed.md on an item's branch: a change agreed
// in its discussion that outdated what the branch held (T-150). factory
// discuss writes it; the build deletes it in the commit that answers it.
type Agreed struct {
	Issue   int   `yaml:"issue"`
	Comment int64 `yaml:"comment"`
	// Plan is the blob of the base's plan the change voids: deleting the
	// branch's copy alone would leave that one in force.
	Plan string `yaml:"plan,omitempty"`
	// Build is "owed" while the change is not built.
	Build string `yaml:"build,omitempty"`
	Body  string `yaml:"-"`
	Note  string `yaml:"-"` // why a file that exists was not read
}

// AgreedPath is where id's record of an agreed change lives.
func (e *Engine) AgreedPath(id string) string { return e.Adapter.ItemsDir + "/" + id + "/agreed.md" }

// PlanPath is where id's plan lives.
func (e *Engine) PlanPath(id string) string { return e.Adapter.ItemsDir + "/" + id + "/plan.md" }

// Agreed reads id's record at ref. A missing file is false; so is one that
// does not parse, with Note saying why.
func (e *Engine) Agreed(ref, id string) (Agreed, bool) {
	b, ok := e.Show(ref, e.AgreedPath(id))
	if !ok {
		return Agreed{}, false
	}
	var a Agreed
	body, err := items.Frontmatter(b, &a)
	if err != nil {
		return Agreed{Note: e.AgreedPath(id) + " does not parse, so it counts as none: " + err.Error()}, false
	}
	a.Body = string(body)
	return a, true
}

// PlanRef is the ref the plan in force for id is read at, ref being the
// item's branch or the base: ref when it holds one, else the base, else ""
// for none. A base plan whose blob the branch's agreed.md names is none
// (T-150). Every reader of a plan goes through it.
func (e *Engine) PlanRef(ref, id string) string {
	path, base := e.PlanPath(id), e.Adapter.Base
	if ref != "" && ref != base && e.exists(ref, path) {
		return ref
	}
	if !e.exists(base, path) {
		return ""
	}
	if ref != "" && ref != base {
		if a, ok := e.Agreed(ref, id); ok && e.current(a.Plan, base, path) {
			return ""
		}
	}
	return base
}

// buildOwed says whether the branch's record of an agreed change still owes
// a build, and notes it.
func (e *Engine) buildOwed(s *State, ref, id string) bool {
	a, ok := e.Agreed(ref, id)
	if !ok || !strings.EqualFold(strings.TrimSpace(a.Build), BuildOwed) {
		if a.Note != "" {
			s.Notes = append(s.Notes, a.Note)
		}
		return false
	}
	s.Notes = append(s.Notes, "a change agreed on issue #"+strconv.Itoa(a.Issue)+" is not built yet: "+e.AgreedPath(id)+" says what changed, and the build deletes it")
	return true
}

// HasWork says whether id's branch holds work (hasWork).
func (e *Engine) HasWork(ref, id string) bool { return e.hasWork(ref, id) }

// Named are the criteria of id, out of acs, that a test file on ref names.
func (e *Engine) Named(ref, id string, acs []string) []string {
	missing := e.missing(ref, id, acs)
	var out []string
	for _, ac := range acs {
		if !slices.Contains(missing, ac) && !slices.Contains(out, ac) {
			out = append(out, ac)
		}
	}
	return out
}

// WithoutStatus is an item file with its frontmatter's status line blanked.
func WithoutStatus(b []byte) []byte { return withoutStatus(b) }

// ItemText is an item file's text after its frontmatter.
func ItemText(b []byte) []byte { return withoutFront(b) }
