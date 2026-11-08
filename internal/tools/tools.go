// Package tools holds the factory's deterministic tools (D-007): named
// operations a step calls with {{tool "name"}} instead of describing them in
// prose. The engine ships a default for each; a repository swaps one with
// its adapter's tools: map.
//
// A tool reports what it did; it never decides whether work is good
// (D-001). The registry knows nothing of git: the values a tool needs (the
// item, its branch, the base) are handed to it.
package tools

import (
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// Vars are the values an override's placeholders expand to.
type Vars struct {
	ID       string // {id}: the item
	Branch   string // {branch}: the branch that claims it; empty when none does
	Base     string // {base}: the ref branches start from
	ItemsDir string // {items_dir}: the work-items directory
}

var placeholder = regexp.MustCompile(`\{(id|branch|base|items_dir)\}`)

// safe is what a value may hold and still go into a shell line unquoted.
var safe = regexp.MustCompile(`^[A-Za-z0-9._/@:+=-]+$`)

// Expand fills {id}, {branch}, {base} and {items_dir} in an override's
// line; any other {…} is left as written. A value with a character outside
// [A-Za-z0-9._/@:+=-] is single-quoted, so it cannot inject shell. An empty
// {branch} (no branch claims the item) stays as the literal {branch}.
func Expand(line string, v Vars) string {
	return placeholder.ReplaceAllStringFunc(line, func(m string) string {
		var val string
		switch m {
		case "{id}":
			val = v.ID
		case "{branch}":
			if v.Branch == "" {
				return m
			}
			val = v.Branch
		case "{base}":
			val = v.Base
		case "{items_dir}":
			val = v.ItemsDir
		}
		return quote(val)
	})
}

func quote(s string) string {
	if safe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Render is what {{tool "name"}} shows in a brief: the adapter's override,
// expanded, when the adapter has one, else `factory <name> <ID>`. It does
// not check that the tool exists; running it does.
func Render(a *adapter.Adapter, name string, v Vars) string {
	if line, ok := a.Tools[name]; ok {
		return "`" + Expand(line, v) + "`"
	}
	return "`factory " + name + " " + v.ID + "`"
}
