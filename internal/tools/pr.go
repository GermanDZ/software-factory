package tools

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
)

// pr is the built-in pr <ID> (D-007 §1, D-021 §4, §5): in the item's own
// worktree it builds the pull request's body (the repository's template,
// the session's ship-notes.md, the evidence table, the gate record and
// Not checked), pushes the branch and opens or updates its pull request,
// or with forge none commits the body as shipped.md and pushes. It never
// refuses for a red result: it opens a draft and says why.
type pr struct{}

func (pr) Name() string   { return "pr" }
func (pr) Source() Source { return BuiltIn }

// templatePaths are where GitHub looks for a pull request template, in
// order.
var templatePaths = []string{".github/pull_request_template.md", ".github/PULL_REQUEST_TEMPLATE.md", "docs/pull_request_template.md", "pull_request_template.md", "PULL_REQUEST_TEMPLATE.md"}

func (pr) Run(env Env) error {
	id, a := env.Vars.ID, env.Engine.Adapter
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	if err := dirtyTracked(wt); err != nil {
		return err
	}
	forge, err := forgeFor(env, wt)
	if err != nil {
		return err
	}
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("the base %q is not a remote-tracking branch; pr pushes to its remote", a.Base)
	}
	ev, err := collectEvidence(env, wt)
	if err != nil {
		return err
	}
	head := ev.SHA
	// The table is labelled with the last commit that changed anything
	// outside items_dir, so a record committed after it (gate.md,
	// shipped.md) leaves the body as it was.
	if out, err := git(wt, "rev-list", "-1", head, "--", ".", ":(exclude)"+a.ItemsDir); err == nil && strings.TrimSpace(string(out)) != "" {
		ev.SHA = strings.TrimSpace(string(out))
	}
	gateText, gateOK := gateSection(env, wt, head)
	body, notChecked := "", []string{}
	for _, p := range templatePaths {
		if b, err := git(wt, "show", head+":"+p); err == nil {
			body = strings.TrimRight(string(b), "\n") + "\n\n"
			break
		}
	}
	if b, err := git(wt, "show", head+":"+path.Join(a.ItemsDir, id, "ship-notes.md")); err == nil {
		notes, bullets := splitNotChecked(string(b))
		if strings.TrimSpace(notes) != "" {
			body += strings.TrimSpace(notes) + "\n\n"
		}
		notChecked = append(notChecked, bullets...)
	}
	var mine []string
	for _, r := range ev.Rows {
		if r.Result != "pass" {
			mine = append(mine, fmt.Sprintf("- %s: %s", cell(r.Criterion), r.Result))
		}
	}
	if !gateOK {
		mine = append(mine, "- The gate: not a current pass (see Gate)")
	}
	mine = append(mine, "- CI on the forge: not read by the factory")
	notChecked = append(mine, notChecked...)
	body += "## Evidence\n\n" + ev.Markdown() + "\n## Gate\n\n" + gateText + "\n## Not checked\n\n" + strings.Join(notChecked, "\n") + "\n"

	typ, _, _ := strings.Cut(env.Vars.Branch, "/")
	s := Shipment{
		Branch: env.Vars.Branch,
		Base:   strings.TrimPrefix(adapter.Short(a.Base), remote+"/"),
		Title:  fmt.Sprintf("%s: %s (%s)", typ, ev.Title, id),
		Body:   body,
		Draft:  !gateOK || ev.NotPassing() > 0,
	}
	if err := forge.Prepare(s); err != nil {
		return err
	}
	if _, err := git(wt, "push", "--quiet", "-u", remote, "HEAD:refs/heads/"+s.Branch); err != nil {
		return err
	}
	where, err := forge.Publish(s)
	if err != nil {
		return err
	}
	state := "ready"
	if s.Draft {
		state = "draft: the gate or a criterion is not green; see Not checked"
	}
	_, err = fmt.Fprintf(env.Stdout, "pr: pushed %s; %s (%s)\n", s.Branch, where, state)
	return err
}

// gateSection is the Gate section from gate.md at head, and whether the
// record is a current pass: result pass, and only items_dir changed since
// its sha (state.Engine.OnlyItemsChangedSince).
func gateSection(env Env, wt, head string) (string, bool) {
	rel := path.Join(env.Engine.Adapter.ItemsDir, env.Vars.ID, "gate.md")
	b, err := git(wt, "show", head+":"+rel)
	if err != nil {
		return "No gate record (" + rel + "): run factory gate " + env.Vars.ID + ".\n", false
	}
	var rec GateRecord
	rest, err := items.Frontmatter(b, &rec)
	if err != nil {
		return "The gate record " + rel + " does not parse: " + err.Error() + ".\n", false
	}
	short := rec.SHA
	if len(short) > 7 {
		short = short[:7]
	}
	text := fmt.Sprintf("`%s` at %s: %s (exit %d).", rec.Command, rec.SHA, rec.Result, rec.Exit)
	current := env.Engine.OnlyItemsChangedSince(rec.SHA, head)
	if !current {
		text += " The record is stale: the branch changed since " + short + "."
	}
	if i := strings.Index(string(rest), "```"); i >= 0 {
		text += "\n\n" + strings.TrimSpace(string(rest[i:]))
	}
	// A record the gate tool did not write for the adapter's own gate
	// command is shown, never counted as a pass.
	ours := rec.Tool == "gate" && rec.Command == strings.TrimSpace(env.Engine.Adapter.Commands["gate"])
	if !ours {
		text += " It is not a gate record for the adapter's gate command."
	}
	return text + "\n", current && ours && rec.Result == "pass"
}

var notCheckedRe = regexp.MustCompile(`(?im)^##\s*not checked\s*$`)

// splitNotChecked takes the "## Not checked" section out of notes and
// returns the rest and that section's lines that are list items.
func splitNotChecked(notes string) (string, []string) {
	loc := notCheckedRe.FindStringIndex(notes)
	if loc == nil {
		return notes, nil
	}
	after := notes[loc[1]:]
	end := len(after)
	if m := regexp.MustCompile(`(?m)^## `).FindStringIndex(after); m != nil {
		end = m[0]
	}
	var bullets []string
	for _, l := range strings.Split(after[:end], "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
			bullets = append(bullets, "- "+strings.TrimSpace(t[2:]))
		}
	}
	return notes[:loc[0]] + after[end:], bullets
}
