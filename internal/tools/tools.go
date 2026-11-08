// Package tools holds the factory's deterministic tools (D-007): named
// operations a step calls with {{tool "name"}} instead of describing them in
// prose. The engine ships a default for each; a repository swaps one with
// its adapter's tools: map.
//
// A tool reports what it did; it never decides whether work is good
// (D-001). The registry reads no item from git: the values a tool needs
// (the item, its branch, the base) come from the engine it is handed; it
// asks git only where the main worktree is. Built-ins run git through
// git.go, every value as its own argument.
package tools

import (
	"fmt"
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

// IDRe is what a work item id looks like.
var IDRe = regexp.MustCompile(`^[A-Z]+-\d+$`)

// safe is what a branch, base or items_dir may hold to go into a shell line:
// no quote, $, backtick, space or newline, and no leading '-'. Nothing is
// quoted: inside an author's own quotes a quoted value is still shell.
var safe = regexp.MustCompile(`^[A-Za-z0-9._/][A-Za-z0-9._/-]*$`)

// Expand fills {id}, {branch}, {base} and {items_dir} in an override's
// line; any other {…} is left as written. It fails closed: a value that is
// empty (no branch claims the item) or outside the safe set ({id} an item
// id; the others [A-Za-z0-9._/-], not starting with '-') is not spliced in.
// Its placeholder stays as written and the error says why, so a brief can
// still show the line and running it is refused. An override that needs
// such a value reads it from $FACTORY_BRANCH and the like instead.
func Expand(line string, v Vars) (string, error) {
	var first error
	out := placeholder.ReplaceAllStringFunc(line, func(m string) string {
		var val string
		ok := false
		switch m {
		case "{id}":
			val, ok = v.ID, IDRe.MatchString(v.ID)
		case "{branch}":
			if v.Branch == "" {
				if first == nil {
					first = fmt.Errorf("{branch}: no branch claims %s", v.ID)
				}
				return m
			}
			val, ok = v.Branch, safe.MatchString(v.Branch)
		case "{base}":
			val, ok = v.Base, safe.MatchString(v.Base)
		case "{items_dir}":
			val, ok = v.ItemsDir, safe.MatchString(v.ItemsDir)
		}
		if !ok {
			if first == nil {
				first = fmt.Errorf("%s is %q, which is not spliced into a shell line (want [A-Za-z0-9._/-], not starting with -; read $FACTORY_%s instead)", m, val, envName(m))
			}
			return m
		}
		return val
	})
	return out, first
}

func envName(placeholder string) string {
	switch placeholder {
	case "{id}":
		return "ID"
	case "{branch}":
		return "BRANCH"
	case "{base}":
		return "BASE"
	}
	return "ITEMS_DIR"
}

// readsArgs is a line that reads what only factory hands it: a FACTORY_*
// variable or a positional parameter.
var readsArgs = regexp.MustCompile(`\$\{?(FACTORY_|[0-9@*#])`)

// Render is what {{tool "name" args…}} shows in a brief (D-018 §7). The
// command is `factory <name> <args>`, or `factory <name> <ID>` with no
// arguments. An adapter's override is shown as its own line, expanded, only
// when the call has no arguments and the line reads no $FACTORY_* or $1…:
// only factory sets those, so a session running the line itself would run
// it without them. Otherwise the brief shows factory's command with the
// override's line beside it. A value Expand refuses shows as its
// placeholder. It does not check that the tool exists; running it does.
func Render(a *adapter.Adapter, name string, v Vars, args ...string) string {
	cmd := "`factory " + name + " " + v.ID + "`"
	if len(args) > 0 {
		cmd = "`factory " + name + " " + strings.Join(args, " ") + "`"
	}
	line, ok := a.Tools[name]
	switch {
	case !ok:
		return cmd
	case len(args) > 0 || readsArgs.MatchString(line):
		return cmd + " (the adapter's override: `" + line + "`)"
	}
	out, err := Expand(line, v)
	if err != nil {
		return "`" + out + "` (refused: a value is empty or not safe to put in a shell line; run factory tools for the line)"
	}
	return "`" + out + "`"
}
