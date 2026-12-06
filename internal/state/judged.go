package state

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/items"
)

// OwnerCall is one decision the owner judge judged in the owner's place
// (T-092): its owner verdict as the file holds it, the decision's title,
// and the day the verdict was last written on the ref it was read from.
// factory decisions and the dashboard read the same list (D-168 to D-171).
type OwnerCall struct {
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	Verdict string     `json:"verdict"`
	Date    string     `json:"date"` // YYYY-MM-DD in the commit's own offset; "" when undated
	When    *time.Time `json:"-"`    // the moment, for the order; nil when undated
	Path    string     `json:"-"`    // the verdict file
	Ref     string     `json:"-"`    // where it was read: a judge branch or the base
	Body    string     `json:"-"`    // the verdict's body after its front matter
}

var acceptedByJudge = regexp.MustCompile(`(?im)^\*\*Accepted by\*\*:[ \t]*owner judge,[ \t]*(\d{4}-\d{2}-\d{2})`)

// OwnerCalls lists every decision with a judge: owner verdict: from each
// base decision's judge branch first, then the base's judgments directory,
// a path on both listed once, from the branch. Newest first; undated calls
// last; a tie goes to the higher id. Nil with no decisions directory.
func (e *Engine) OwnerCalls() []OwnerCall {
	dir := e.DecisionsDir()
	if dir == "" {
		return nil
	}
	jdir := dir + "/judgments"
	var out []OwnerCall
	seen := map[string]bool{}
	add := func(ref, id string, when *time.Time) {
		p := jdir + "/" + id + ".md"
		if seen[p] {
			return
		}
		b, ok := e.Show(ref, p)
		if !ok {
			return
		}
		var fm struct{ Judge, Verdict string }
		body, err := items.Frontmatter(b, &fm)
		if err != nil || strings.TrimSpace(fm.Judge) != "owner" {
			return
		}
		seen[p] = true
		c := OwnerCall{ID: id, Verdict: strings.TrimSpace(fm.Verdict), Path: p, Ref: ref, Body: string(body), When: when}
		dec, _ := e.Show(ref, dir+"/"+id+".md")
		if m := decisionTitleRe.FindSubmatch(dec); m != nil {
			c.Title = string(m[1])
		} else {
			c.Title = e.Decisions[id].Title
		}
		if c.When != nil {
			c.Date = c.When.Format("2006-01-02")
		} else if m := acceptedByJudge.FindSubmatch(dec); m != nil {
			if t, err := time.Parse("2006-01-02", string(m[1])); err == nil {
				c.When, c.Date = &t, string(m[1])
			}
		}
		out = append(out, c)
	}
	ids := make([]string, 0, len(e.Decisions))
	for id := range e.Decisions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if ref := e.judgeBranch(id); ref != "" {
			add(ref, id, e.lastWrite(ref, jdir+"/"+id+".md"))
		}
	}
	if entries, ok, err := e.cat.Tree(e.Adapter.Base + ":" + jdir); err == nil && ok {
		dates := e.lastWrites(e.Adapter.Base, jdir)
		for _, en := range entries {
			if decisionFileRe.MatchString(en.Name) {
				add(e.Adapter.Base, strings.TrimSuffix(en.Name, ".md"), dates[jdir+"/"+en.Name])
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case a.When == nil || b.When == nil:
			if (a.When == nil) != (b.When == nil) {
				return b.When == nil
			}
		case !a.When.Equal(*b.When):
			return a.When.After(*b.When)
		}
		return idNum(a.ID) > idNum(b.ID)
	})
	return out
}

// lastWrites dates every file under dir at ref by the last commit that
// wrote it, from one git log: the first date seen per path wins. Merge
// commits name no paths without -m, so a merge never dates a file.
func (e *Engine) lastWrites(ref, dir string) map[string]*time.Time {
	out := map[string]*time.Time{}
	b, err := git(e.Root, "log", "--no-show-signature", "--format=@%cI", "--name-only", "--end-of-options", ref, "--", dir+"/")
	if err != nil {
		return out
	}
	var when *time.Time
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasPrefix(l, "@"):
			when = parseWhen(l[1:])
		default:
			if _, ok := out[l]; !ok && when != nil {
				out[l] = when
			}
		}
	}
	return out
}

func idNum(id string) int {
	_, n, _ := strings.Cut(id, "-")
	v, _ := strconv.Atoi(n)
	return v
}

// ParseSince checks a --since or ?since= value: a YYYY-MM-DD date.
func ParseSince(s string) error {
	_, err := time.Parse("2006-01-02", s)
	return err
}

// OwnerCallsSince keeps the calls judged strictly after since (a
// YYYY-MM-DD date, compared as the printed date), and every undated one.
// An empty since keeps all.
func OwnerCallsSince(list []OwnerCall, since string) []OwnerCall {
	out := []OwnerCall{}
	for _, c := range list {
		if since == "" || c.Date == "" || c.Date > since {
			out = append(out, c)
		}
	}
	return out
}
