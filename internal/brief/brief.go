// Package brief builds the one input a session gets for one step of one
// item: the step's instructions with the repository's commands filled in,
// the item and its plan as its branch holds them, the decisions they cite,
// the files to read first, and what the engine says is still missing.
//
// Like the state, the brief is read from git, never from a working tree, so
// two sessions asking for it get the same text.
package brief

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
	"github.com/GermanDZ/software-factory/steps"
)

// MaxDecisions caps how many cited decisions the brief copies in full; the
// rest are listed by id, for the session to read if it needs them.
const MaxDecisions = 12

// Brief is a rendered brief and what it was built from.
type Brief struct {
	Step  steps.Step
	State state.State
	Text  string
	// Parts tile Text in order: their Bytes sum to len(Text). A part the
	// step does not read is absent (D-026 §5).
	Parts []Part
	// ReadFirst sizes each path the read_first part lists, at the item's ref.
	ReadFirst []File
}

// Part is one block of a brief and its size: head, step, read_first,
// commands, item, plan, items, decisions, or "decision D-NNN".
type Part struct {
	Name  string `json:"name"`
	Bytes int    `json:"bytes"`
}

// File is a path the brief says to read first and its size at the item's
// ref; Bytes is nil and Note says why when the path is not a file there.
// It is reported, never refused (D-001).
type File struct {
	Path  string `json:"path"`
	Bytes *int64 `json:"bytes"`
	Note  string `json:"note,omitempty"`
}

// Build renders the brief for id. stepName is a step (build) or skill
// (sf-build); empty means the step the engine says is next.
func Build(e *state.Engine, id, stepName string) (*Brief, error) {
	s, err := e.Of(id)
	if err != nil {
		return nil, err
	}
	if stepName == "" {
		stepName = s.Next
		if !strings.HasPrefix(stepName, "sf-") {
			why := "no step is owed"
			switch {
			case stepName != "":
				why = "it waits on " + stepName + ", not on a session"
			case len(s.Waiting) > 0:
				why = "it waits on " + strings.Join(s.Waiting, ", ")
			}
			return nil, fmt.Errorf("%s is %s: %s. Name a step with --step to brief one anyway", id, s.State, why)
		}
	}
	st, err := steps.Get(stepName)
	if err != nil {
		return nil, err
	}
	a := e.Adapter
	body, err := st.Render(Ctx(e, id))
	if err != nil {
		return nil, err
	}

	ref, branch := e.Ref(id)
	itemText, _ := e.Show(ref, a.ItemsDir+"/"+id+".md")
	planText, hasPlan := e.Show(ref, a.ItemsDir+"/"+id+"/plan.md")
	if !hasPlan && ref != a.Base {
		planText, hasPlan = e.Show(a.Base, a.ItemsDir+"/"+id+"/plan.md")
	}

	var b strings.Builder
	var parts []Part
	start := 0
	// mark closes the part written since the last mark, if it wrote anything.
	mark := func(name string) {
		if n := b.Len() - start; n > 0 {
			parts = append(parts, Part{Name: name, Bytes: n})
		}
		start = b.Len()
	}
	fmt.Fprintf(&b, "# %s %s: %s\n\n", st.Skill, id, s.Title)
	back := ""
	if len(st.Back) > 0 {
		back = ", or " + orList(st.Back) + " when the step below sends it back"
	}
	fmt.Fprintf(&b, "You are one session doing one step. When you finish, `factory state %s` must read %s%s; the engine checks that from the repository, not from your report.\n\n",
		id, orList(st.To), back)

	b.WriteString("## Where the item stands\n\n")
	fmt.Fprintf(&b, "- State: %s", s.State)
	if !slices.Contains(st.From, string(s.State)) {
		fmt.Fprintf(&b, " (this step starts from %s: check that it is the right one before you change anything)", orList(st.From))
	}
	b.WriteString("\n")
	if branch != "" {
		fmt.Fprintf(&b, "- Branch: `%s`\n", branch)
	} else {
		fmt.Fprintf(&b, "- Branch: none yet; branch from `%s`\n", adapter.Short(a.Base))
	}
	if s.PR != "" {
		fmt.Fprintf(&b, "- Pull request: %s\n", s.PR)
	}
	if len(s.Missing) > 0 && wants(st, "missing") {
		fmt.Fprintf(&b, "- Criteria no test names yet: %s\n", strings.Join(s.Missing, ", "))
	}
	if len(s.Waiting) > 0 {
		fmt.Fprintf(&b, "- Waits on: %s\n", strings.Join(s.Waiting, ", "))
	}
	for _, n := range s.Notes {
		fmt.Fprintf(&b, "- Note: %s\n", n)
	}

	mark("head")
	fmt.Fprintf(&b, "\n## The step\n\n%s\n\n## What good looks like\n\n", body)
	for _, j := range st.Judgment {
		fmt.Fprintf(&b, "- %s\n", j)
	}

	mark("step")
	readFirst := []File{}
	if wants(st, "read_first") && len(a.ReadFirst) > 0 {
		b.WriteString("\n## Read first\n\nThe repository's rules; read them before changing anything.\n\n")
		for _, p := range a.ReadFirst {
			fmt.Fprintf(&b, "- `%s`\n", p)
			readFirst = append(readFirst, fileAt(e, ref, p))
		}
	}
	mark("read_first")

	if len(a.Commands) > 0 {
		b.WriteString("\n## Commands\n\n")
		keys := make([]string, 0, len(a.Commands))
		for k := range a.Commands {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "- %s: `%s`\n", k, a.Commands[k])
		}
		fmt.Fprintf(&b, "- merge: %s\n", a.Merge)
	}
	mark("commands")

	if wants(st, "item") {
		fmt.Fprintf(&b, "\n## The item (`%s/%s.md` at `%s`)\n\n%s\n", a.ItemsDir, id, ref, fence(itemText))
	}
	mark("item")
	if wants(st, "plan") {
		if hasPlan {
			fmt.Fprintf(&b, "\n## The plan (`%s/%s/plan.md`)\n\n%s\n", a.ItemsDir, id, fence(planText))
		} else {
			b.WriteString("\n## The plan\n\nThere is none yet.\n")
		}
	}
	mark("plan")

	cited := string(itemText) + "\n" + string(planText)
	if wants(st, "items") {
		var rel []string
		for _, other := range citedIDs(cited, `[A-Z]+-\d+`) {
			if other == id || strings.HasPrefix(other, "D-") || strings.HasPrefix(other, "AC-") {
				continue
			}
			if it, ok := e.Items[other]; ok {
				rel = append(rel, fmt.Sprintf("- %s (%s): %s", other, it.Status, it.Title))
			}
		}
		if len(rel) > 0 {
			b.WriteString("\n## Items it cites\n\n" + strings.Join(rel, "\n") + "\n")
		}
	}
	mark("items")
	if wants(st, "decisions") && a.Decisions != "" {
		ids := citedIDs(cited, `D-\d+`)
		var shown, listed, shownIDs []string
		for _, d := range ids {
			if len(shown) == MaxDecisions {
				listed = append(listed, d)
				continue
			}
			if text, ok := decision(e, ref, d); ok {
				shown = append(shown, fmt.Sprintf("### %s\n\n%s", d, fence([]byte(text))))
				shownIDs = append(shownIDs, d)
			} else {
				listed = append(listed, d+" (not found in "+a.Decisions+")")
			}
		}
		if len(shown)+len(listed) > 0 {
			b.WriteString("\n## Decisions it cites\n\n")
			mark("decisions")
			for i, block := range shown {
				if i > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString(block)
				mark("decision " + shownIDs[i])
			}
			if len(listed) > 0 {
				if len(shown) > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString("Also cited, not copied here: " + strings.Join(listed, ", ") + ".")
			}
			b.WriteString("\n")
			closing := "decisions" // the "Also cited" line
			if len(listed) == 0 {
				closing = "decision " + shownIDs[len(shownIDs)-1]
			}
			mark(closing)
		}
	}
	return &Brief{Step: st, State: s, Text: b.String(), Parts: merge(parts), ReadFirst: readFirst}, nil
}

// merge joins neighbouring parts of the same name: the decisions heading
// and the "Also cited" line after the last decision are one part.
func merge(parts []Part) []Part {
	var out []Part
	for _, p := range parts {
		if n := len(out); n > 0 && out[n-1].Name == p.Name {
			out[n-1].Bytes += p.Bytes
			continue
		}
		out = append(out, p)
	}
	return out
}

// fileAt sizes a read_first path at ref.
func fileAt(e *state.Engine, ref, path string) File {
	f := File{Path: path}
	if n, ok := e.FileSize(ref, strings.TrimSuffix(path, "/")); ok {
		f.Bytes = &n
	} else {
		f.Note = "not a file at " + adapter.Short(ref)
	}
	return f
}

// Ctx is what a step's body is rendered with for one item: the adapter's
// commands, merge rule and forge, and its tools ({{tool "name"}}).
func Ctx(e *state.Engine, id string) steps.Ctx {
	a := e.Adapter
	_, branch := e.Ref(id)
	// A tool gets the base as git should read it, the full ref (D-010); the
	// step's text shows it as people write it (adapter.Short).
	v := tools.Vars{ID: id, Branch: branch, Base: a.Base, ItemsDir: a.ItemsDir}
	base := adapter.Short(a.Base)
	return steps.Ctx{
		ID:    id,
		Base:  base,
		Items: a.ItemsDir,
		Cmd: func(name string) string {
			if c, ok := a.Commands[name]; ok {
				return "`" + c + "`"
			}
			return "the `" + name + "` command (the adapter names none: say so in your report)"
		},
		Merge:      mergeRule(a.Merge, a.Forge, strings.TrimPrefix(base, "origin/")),
		Forge:      a.Forge,
		BaseBranch: strings.TrimPrefix(base, "origin/"),
		Tool: func(name string, args ...string) string {
			return tools.Render(a, name, v, args...)
		},
	}
}

func mergeRule(merge, forge, baseBranch string) string {
	switch {
	case forge == "none" && merge == "self":
		return "Then merge it yourself, since the repository lets Claude merge green work: with no forge that is a fast-forward of the base, `git push origin HEAD:" + baseBranch + "`. If the push is refused because the base moved, merge the base again, run the gate again, and push again."
	case forge == "none":
		return "Don't merge: the owner does. Say the branch is ready and name it."
	case merge == "self":
		return "The repository lets Claude merge its own green pull request: once the gate is green, merge it."
	}
	return "Don't merge: the owner does. Give the owner the pull request's URL."
}

func wants(st steps.Step, part string) bool { return slices.Contains(st.Reads, part) }

func orList(xs []string) string {
	if len(xs) == 1 {
		return xs[0]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " or " + xs[len(xs)-1]
}

// citedIDs lists the ids text names, first mention first, each once.
func citedIDs(text, pattern string) []string {
	re := regexp.MustCompile(`\b` + pattern + `\b`)
	var out []string
	for _, m := range re.FindAllString(text, -1) {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// decision reads one decision, from the item's branch (a decision drafted
// there) or the base: a file of its own, or its section of a single file.
func decision(e *state.Engine, ref, id string) (string, bool) {
	a := e.Adapter
	refs := []string{ref}
	if ref != a.Base {
		refs = append(refs, a.Base)
	}
	for _, r := range refs {
		if strings.HasSuffix(a.Decisions, ".md") {
			b, ok := e.Show(r, a.Decisions)
			if !ok {
				continue
			}
			if sec, ok := section(string(b), id); ok {
				return sec, true
			}
			continue
		}
		if b, ok := e.Show(r, strings.TrimSuffix(a.Decisions, "/")+"/"+id+".md"); ok {
			return strings.TrimSpace(string(b)), true
		}
	}
	return "", false
}

// section is the "## <id> …" heading of a decision log and what follows it,
// up to the next heading of that level.
func section(doc, id string) (string, bool) {
	re := regexp.MustCompile(`(?m)^## ` + regexp.QuoteMeta(id) + `\b`)
	loc := re.FindStringIndex(doc)
	if loc == nil {
		return "", false
	}
	rest := doc[loc[0]:]
	if next := regexp.MustCompile(`(?m)^## `).FindAllStringIndex(rest, 2); len(next) == 2 {
		rest = rest[:next[1][0]]
	}
	return strings.TrimSpace(rest), true
}

// fence quotes a file so its headings don't become the brief's.
func fence(b []byte) string {
	s := strings.TrimSpace(string(b))
	f := "````"
	for strings.Contains(s, f) {
		f += "`"
	}
	return f + "markdown\n" + s + "\n" + f
}
