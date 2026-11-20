package brief

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// ReviewHeading heads the review rules a diff triggers in a brief (T-045).
const ReviewHeading = "## Review rules for this diff"

// Rule is one entry of the adapter's review file (T-045): a `### R-<n>
// <check>` heading up to the next heading of level 3 or above, with a
// paths: line of globs and a from: line of the items, pull requests or
// decisions it came from. Text is the entry as the file holds it.
type Rule struct {
	ID, Check string
	Paths     []string
	From      []string
	Text      string
}

var ruleHead = regexp.MustCompile(`^###[ \t]+(R-[0-9]+)\b[ \t]*(.*)$`)

// ruleLike is a level-3 heading meant as an entry: one starting R-, in
// any case.
var ruleLike = regexp.MustCompile(`(?i)^###[ \t]+r-`)

// ParseRules reads a review file's entries in order. An entry whose paths:
// or from: line is missing or empty, or one of whose globs is bad, is
// skipped and named in skipped ("R-3: no from: line"); nothing else is an
// error, so a file the rules cannot be read from yields none.
func ParseRules(text []byte) (rules []Rule, skipped []string) {
	var cur *Rule
	var lines []string
	fence := "" // the open fence's run of backticks or tildes
	flush := func() {
		if cur == nil {
			return
		}
		cur.Text = strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
		if why := cur.bad(); why != "" {
			skipped = append(skipped, cur.ID+": "+why)
		} else {
			rules = append(rules, *cur)
		}
		cur, lines = nil, nil
	}
	gotPaths, gotFrom := false, false
	for _, l := range strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		// A heading may be indented up to three spaces (CommonMark).
		h := strings.TrimPrefix(l, strings.Repeat(" ", min(len(l)-len(strings.TrimLeft(l, " ")), 3)))
		if fence != "" {
			if run := fenceRun(t); run != "" && run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(t[len(run):]) == "" {
				fence = ""
			}
		} else if run := fenceRun(t); run != "" {
			fence = run
		} else if level := headingLevel(h); level > 0 && level <= 3 {
			flush()
			if m := ruleHead.FindStringSubmatch(h); m != nil {
				cur = &Rule{ID: m[1], Check: strings.TrimSpace(m[2])}
				gotPaths, gotFrom = false, false
			} else if ruleLike.MatchString(h) {
				skipped = append(skipped, fmt.Sprintf("%q: not an R-<n> heading", strings.TrimSpace(strings.TrimLeft(h, "#"))))
			}
		} else if cur != nil {
			if v, ok := strings.CutPrefix(t, "paths:"); ok && !gotPaths {
				cur.Paths, gotPaths = fieldsOf(v), true
				for i, g := range cur.Paths {
					cur.Paths[i] = path.Clean(g)
				}
			} else if v, ok := strings.CutPrefix(t, "from:"); ok && !gotFrom {
				cur.From, gotFrom = fieldsOf(v), true
			}
		}
		if cur != nil {
			lines = append(lines, l)
		}
	}
	flush()
	return rules, skipped
}

func (r *Rule) bad() string {
	switch {
	case len(r.Paths) == 0:
		return "no paths: line"
	case len(r.From) == 0:
		return "no from: line"
	}
	for _, g := range r.Paths {
		for _, seg := range strings.Split(g, "/") {
			if _, err := path.Match(seg, ""); err != nil {
				return fmt.Sprintf("bad glob %q", g)
			}
		}
	}
	return ""
}

// Matches says whether one of r's globs matches one of paths.
func (r Rule) Matches(paths []string) bool {
	for _, g := range r.Paths {
		for _, p := range paths {
			if MatchGlob(g, p) {
				return true
			}
		}
	}
	return false
}

// MatchGlob matches a repository-relative path against a review glob: a
// "**" segment matches any number of segments, none included; any other
// segment is matched by path.Match, so "*" and "?" stay inside one
// segment.
func MatchGlob(pattern, name string) bool {
	return matchSegs(strings.Split(strings.Trim(pattern, "/"), "/"), strings.Split(name, "/"))
}

func matchSegs(pat, segs []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(segs); i++ {
				if matchSegs(pat[1:], segs[i:]) {
					return true
				}
			}
			return false
		}
		if len(segs) == 0 {
			return false
		}
		if ok, err := path.Match(pat[0], segs[0]); err != nil || !ok {
			return false
		}
		pat, segs = pat[1:], segs[1:]
	}
	return len(segs) == 0
}

// fenceRun is the run of three or more backticks or tildes a line opens
// with, "" when it opens none.
func fenceRun(t string) string {
	for _, c := range "`~" {
		n := len(t) - len(strings.TrimLeft(t, string(c)))
		if n >= 3 {
			return t[:n]
		}
	}
	return ""
}

// headingLevel is the ATX heading level of line l, 0 when it is none.
func headingLevel(l string) int {
	n := 0
	for n < len(l) && l[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || (n < len(l) && l[n] != ' ' && l[n] != '\t') {
		return 0
	}
	return n
}

// fieldsOf splits a paths: or from: value on commas and spaces, dropping
// backquotes around each.
func fieldsOf(v string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if f = strings.Trim(f, "`"); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// reviewSection is the review part of st's brief for the item at ref: the
// entries of the adapter's review file, as the base holds it (D-010), one
// of whose globs matches a path the diff changes, and the notes on what was
// left out. The ship's diff is its own commits since a passing tests
// verdict (D-039 §2), else the whole branch, as every other step's. No
// section when nothing matches. The text names no step, sha or date, so
// the same diff gives every step the same section.
func reviewSection(e *state.Engine, st steps.Step, s state.State, ref string) (string, []string) {
	a := e.Adapter
	base := adapter.Short(a.Base)
	text, ok := e.Show(a.Base, a.Review)
	if !ok {
		return "", []string{fmt.Sprintf("`%s` is not at %s, so no rule is given", a.Review, base)}
	}
	rules, skipped := ParseRules(text)
	var notes []string
	if len(skipped) > 0 {
		notes = append(notes, fmt.Sprintf("`%s` at %s: left out of every brief, %s", a.Review, base, strings.Join(skipped, "; ")))
	}
	var paths []string
	var err error
	if v, ok := testsPass(s); ok && st.Step == "ship" && e.IsCommit(v) {
		paths, err = e.ChangedPathsSince(v, ref)
	} else {
		paths, err = e.ChangedPaths(ref)
	}
	if err != nil {
		return "", append(notes, fmt.Sprintf("the changed paths could not be read, so no rule is given: %v", err))
	}
	var matched []string
	for _, r := range rules {
		if r.Matches(paths) {
			matched = append(matched, r.Text)
		}
	}
	if len(matched) == 0 {
		return "", notes
	}
	return fmt.Sprintf("\n%s\n\nThe entries of `%s`, as `%s` holds it, one of whose `paths:` globs matches a path this diff changes. Check each against the diff: a rule that does not hold is a finding like any other.\n\n%s\n",
		ReviewHeading, a.Review, base, Fence([]byte(strings.Join(matched, "\n")))), notes
}

// testsPass is the sha of a current passing tests verdict in s.
func testsPass(s state.State) (string, bool) {
	for _, v := range s.Verdicts {
		if v.Judge == "tests" && v.Verdict == "pass" && v.SHA != "" {
			return v.SHA, true
		}
	}
	return "", false
}
