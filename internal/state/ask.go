package state

import (
	"regexp"
	"strings"
)

// Ask is what a person verdict asks the person (T-091): what the work was
// doing when it stopped, the options, the pick and what stays blocked, each
// read from its own `## ` section of the verdict's body. A section the
// verdict lacks is empty. Informational: the engine routes on none of it and
// never requires it (D-001); the owner judge's step does.
type Ask struct {
	Doing          string   `json:"doing,omitempty"`
	Options        []string `json:"options,omitempty"`
	Recommendation string   `json:"recommendation,omitempty"`
	Blocked        string   `json:"blocked,omitempty"`
}

// Ask reads the four sections of the verdict's body.
func (v Verdict) Ask() Ask {
	a := Ask{
		Doing:          section(v.Body, "Doing"),
		Recommendation: section(v.Body, "Recommendation"),
		Blocked:        section(v.Body, "Blocked"),
	}
	// A line with a list marker starts an option; a line without one
	// continues the marked option above it, or is an option of its own.
	marked := false
	for _, l := range strings.Split(section(v.Body, "Options"), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case t == "":
			marked = false
		case markerRe.MatchString(t):
			a.Options, marked = append(a.Options, unmark(t)), true
		case marked:
			a.Options[len(a.Options)-1] += " " + t
		default:
			a.Options = append(a.Options, t)
		}
	}
	return a
}

// asked sets the row's Ask from the person verdict it read.
func (s *State) asked(v Verdict) { s.Ask = v.Ask() }

// FirstLine is s's first non-blank line, without a list marker: what
// `factory status` shows of a Recommendation or a Blocked.
func FirstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = unmark(l); l != "" {
			return l
		}
	}
	return ""
}

var markerRe = regexp.MustCompile(`^(?:[-*]|\d+[.)])\s+`)

func unmark(l string) string {
	return strings.TrimSpace(markerRe.ReplaceAllString(strings.TrimSpace(l), ""))
}

// section is the trimmed text under the line `## <name>`, up to the next
// heading of level one or two; empty when there is none.
func section(body, name string) string {
	var out []string
	in := false
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		t := strings.TrimRight(l, " \t")
		if strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ") {
			if in {
				break
			}
			in = t == "## "+name
			continue
		}
		if in {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
