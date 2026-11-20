package outcome

import (
	"regexp"
	"sort"
	"strings"

	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// Merge is one first-parent commit of the base and how it was verified
// (T-049): which of gate, tests, smoke and verify hold for it, read at the
// commit from its item's records.
type Merge struct {
	SHA     string `json:"sha"`
	Subject string `json:"-"`
	// Item is the id the subject names, as a whole segment, that has an
	// item file at the commit; nil when none does.
	Item *string `json:"item"`
	// Head is the merged head: the second parent of a merge commit, the
	// commit itself when it has one parent.
	Head string `json:"-"`
	// Verified holds gate, tests, smoke and verify, in that order, each
	// when it holds; empty, never nil, for none.
	Verified []string `json:"verified"`
	// Reworked: a fix commit after the merge names its item (D-025 §4's
	// rule); never for a merge with no item.
	Reworked bool `json:"-"`
}

// VerifiedTotal is one VERIFIED value's merges and how many of them were
// reworked.
type VerifiedTotal struct {
	Value    string `json:"value"`
	Merges   int    `json:"merges"`
	Reworked int    `json:"reworked"`
}

// NoItemNote is what the none line adds: rework is found by an id, so a
// merge naming no item cannot be counted.
const NoItemNote = "(no-item merges are never counted as reworked)"

// SumVerified is a VerifiedTotal per distinct value of merges, by merges
// descending, then value; empty, never nil, for none.
func SumVerified(merges []Merge) []VerifiedTotal {
	by := map[string]*VerifiedTotal{}
	totals := []VerifiedTotal{}
	for _, m := range merges {
		v := Value(m)
		if by[v] == nil {
			by[v] = &VerifiedTotal{Value: v}
		}
		by[v].Merges++
		if m.Reworked && m.Item != nil {
			by[v].Reworked++
		}
	}
	for _, t := range by {
		totals = append(totals, *t)
	}
	sort.Slice(totals, func(i, j int) bool {
		if totals[i].Merges != totals[j].Merges {
			return totals[i].Merges > totals[j].Merges
		}
		return totals[i].Value < totals[j].Value
	})
	return totals
}

// Ways are the ways of verifying a merge, in the order Value joins them.
var Ways = []string{"gate", "tests", "smoke", "verify"}

// Value is m's VERIFIED: its ways joined by +, or none.
func Value(m Merge) string {
	if len(m.Verified) == 0 {
		return "none"
	}
	return strings.Join(m.Verified, "+")
}

var idTokenRe = regexp.MustCompile(`[A-Z][A-Z0-9]*-[0-9]+`)

// IDs are the item-shaped tokens of subject that stand as whole segments,
// in order: T-1 in "x/feat/T-1-a", not in "ST-1", "xT-1" or "T-1a".
func IDs(subject string) []string {
	var ids []string
	for _, loc := range idTokenRe.FindAllStringIndex(subject, -1) {
		if loc[0] > 0 && alnum(subject[loc[0]-1]) || loc[1] < len(subject) && alnum(subject[loc[1]]) {
			continue
		}
		ids = append(ids, subject[loc[0]:loc[1]])
	}
	return ids
}

func alnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// Merges is a Merge per first-parent commit of the base, oldest first, the
// whole base as D-025 reads it. Each way is read at the commit's tree from
// <items_dir>/<ID>/: gate is factory pr's current pass at the merged head
// (tools.GatePass), tests the verdict reading pass, current or not (D-025
// §5), smoke the smoke_result pass of that gate.md, verify the last
// ## Verify of the ship notes reading result: pass (tools.VerifyPassed).
func Merges(e *state.Engine) ([]Merge, error) {
	base, dir := e.Adapter.Base, e.Adapter.ItemsDir
	// No pathspec: parent rewriting would drop the second parent.
	out, err := git(e.Root, "log", "--first-parent", "--reverse", "--format=%H%x00%P%x00%s", base)
	if err != nil {
		return nil, err
	}
	fixes, err := fixSubjects(e.Root, base)
	if err != nil {
		return nil, err
	}
	merges := []Merge{}
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		f := strings.SplitN(l, "\x00", 3)
		if len(f) != 3 {
			continue
		}
		m := Merge{SHA: f[0], Subject: f[2], Head: f[0], Verified: []string{}}
		if parents := strings.Fields(f[1]); len(parents) > 1 {
			m.Head = parents[1]
		}
		for _, id := range IDs(m.Subject) {
			if _, ok := e.Show(m.SHA, dir+"/"+id+".md"); ok {
				id := id
				m.Item = &id
				break
			}
		}
		if m.Item != nil {
			m.Verified = ways(e, m.SHA, m.Head, dir+"/"+*m.Item, *m.Item)
			if m.Reworked, err = reworkedAfter(e.Root, base, m.SHA, *m.Item, fixes); err != nil {
				return nil, err
			}
		}
		merges = append(merges, m)
	}
	return merges, nil
}

// fixSubjects are the subjects of the base's fix commits, read once, so a
// merge whose item no fix names costs no git call.
func fixSubjects(root, base string) ([]string, error) {
	out, err := git(root, "log", "--format=%s", base)
	if err != nil {
		return nil, err
	}
	var fixes []string
	for _, s := range strings.Split(out, "\n") {
		if fixTypeRe.MatchString(s) {
			fixes = append(fixes, s)
		}
	}
	return fixes, nil
}

// reworkedAfter says whether a fix in m..base names id; it asks git only
// when some fix on the base names it.
func reworkedAfter(root, base, m, id string, fixes []string) (bool, error) {
	named := false
	for _, s := range fixes {
		if Reworks(s, id) {
			named = true
			break
		}
	}
	if !named {
		return false, nil
	}
	f, err := reworked(root, base, m, id)
	return len(f) > 0, err
}

// ways are the ways that hold for the commit sha whose merged head is
// head, read from the item's directory at sha.
func ways(e *state.Engine, sha, head, itemDir, id string) []string {
	held := map[string]bool{}
	if b, ok := e.Show(sha, itemDir+"/gate.md"); ok {
		rec, pass := tools.GatePass(e, b, head)
		held["gate"] = pass
		held["smoke"] = rec.SmokeResult == "pass"
	}
	held["tests"] = testsPassed(e, sha, id)
	if b, ok := e.Show(sha, itemDir+"/ship-notes.md"); ok {
		held["verify"] = tools.VerifyPassed(string(b))
	}
	got := []string{}
	for _, w := range Ways {
		if held[w] {
			got = append(got, w)
		}
	}
	return got
}
