package tools

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// pr is the built-in pr <ID> (D-007 §1, D-021 §4, §5): in the item's own
// worktree it builds the pull request's body (the repository's template,
// the session's ship-notes.md, the decisions the branch adds or changes,
// the evidence table, the gate record, the smoke, the tests verdict and
// Not checked), pushes the branch and opens or updates its pull request,
// or with forge none commits the body as shipped.md and pushes. It never
// refuses for a red result: it opens a draft and says why.
type pr struct{}

func (pr) Name() string   { return "pr" }
func (pr) Source() Source { return BuiltIn }

func (pr) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "builds the pull request's body from the notes, the evidence and the gate, pushes the branch and opens or updates its pull request"}
}

// templatePaths are where GitHub looks for a pull request template, in
// order.
var templatePaths = []string{".github/pull_request_template.md", ".github/PULL_REQUEST_TEMPLATE.md", "docs/pull_request_template.md", "docs/PULL_REQUEST_TEMPLATE.md", "pull_request_template.md", "PULL_REQUEST_TEMPLATE.md"}

func (pr) Run(env Env) error {
	id, a := env.Vars.ID, env.Engine.Adapter
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	if err := dirtyWorktree(wt); err != nil {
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
	gateText, gateOK, status := gateSection(env, wt, head)
	smokeText, smokeOK, smokeLine := smokeSection(env, wt, head)
	testsText, testsOK, testsLine, findings := testsSection(env, wt, head, ev.SHA)
	observedText := observedSection(env, head)
	decisionsText := decisionsSection(env, wt, head)
	// The changed checks, with the added decisions naming each (T-044,
	// D-117 §3, §4): reported, never part of the draft rule.
	checksText := changedSections(env, head, true)
	if checksText != "" {
		checksText += "\n"
	}
	body, notChecked := "", []string{}
	shipNotes := ""
	if b, err := showAt(env, wt, head, path.Join(a.ItemsDir, id, "ship-notes.md")); err == nil {
		shipNotes = string(b)
	}
	// The ship session fills the template in ship-notes.md (BUG-023): notes
	// holding every ## heading of it take its place; notes holding some get
	// only the sections they lack, after their own, so no heading is there
	// twice (BUG-025, D-154); notes holding none, or none at all, leave it as
	// written before them. Short of every heading, Not checked says so.
	// Presence only, never the answers (D-001).
	templateLine, lacking := "", ""
	for _, p := range templatePaths {
		if b, err := showAt(env, wt, head, p); err == nil {
			heads := templateHeadings(string(b))
			missing := missingHeadings(heads, shipNotes)
			switch {
			case len(heads) == 0 || len(missing) == len(heads):
				body = strings.TrimRight(string(b), "\n") + "\n\n"
			case len(missing) > 0:
				lacking = templateSections(string(b), missing)
			}
			if len(missing) > 0 {
				templateLine = fmt.Sprintf("- The pull request template (`%s`): not filled in by the ship session; ship-notes.md lacks `%s`", p, strings.Join(missing, "`, `"))
			}
			break
		}
	}
	// The build's ## Verify is the body's own section (T-048), so the
	// notes copied above Decisions leave it out.
	shipNotes, verifyNotes, hasVerify := splitSection(shipNotes, verifyRe)
	verifyText, verifyOK, verifyLine := verifySection(a.Verify, verifyNotes, hasVerify)
	if a.Verify != "" {
		// The briefs name no skill the base lacks (brief.verifySkill), so
		// the build was never told to run it: said, not a draft.
		if _, ok := env.Engine.Show(a.Base, a.Verify+"/SKILL.md"); !ok {
			missing := fmt.Sprintf("`%s/SKILL.md` is not at %s, so no verify skill was named", a.Verify, adapter.Short(a.Base))
			verifyText, verifyOK, verifyLine = "verify: "+missing+"\n", true, "- The verify skill: "+missing
		}
	}
	if shipNotes != "" {
		notes, bullets := splitNotChecked(shipNotes)
		if strings.TrimSpace(notes) != "" {
			body += strings.TrimSpace(notes) + "\n\n"
		}
		notChecked = append(notChecked, bullets...)
	}
	if lacking != "" {
		body += lacking + "\n\n"
	}
	// Under a current merge verdict that names a box, the risk section
	// ticks it alone, with the judge's reason (T-087, D-155 §7).
	if a.MergeJudged() {
		if v, current, _ := env.Engine.MergeVerdict(head, id); current && v.Verdict == state.MergeVerdictMerge && v.Box != "" {
			vp := path.Join(a.ItemsDir, id, "judgments", "merge.md")
			var found bool
			if body, found = retick(body, v.Box, v.Reason, vp); !found {
				line := fmt.Sprintf("- The merge judge's box %q: no checkbox in the body reads it", v.Box)
				notChecked = append(notChecked, line)
			}
		}
	}
	notChecked = carryFindings(notChecked, findings)
	var mine []string
	for _, r := range ev.Rows {
		if r.Result != "pass" && r.Result != AcceptedByAPerson {
			mine = append(mine, fmt.Sprintf("- %s: %s", cell(r.Criterion), r.Result))
		}
	}
	if !gateOK {
		mine = append(mine, "- The gate: not a current pass (see Gate)")
	}
	if smokeLine != "" {
		mine = append(mine, smokeLine)
	}
	if verifyLine != "" {
		mine = append(mine, verifyLine)
	}
	if !testsOK {
		mine = append(mine, "- The tests judge: "+testsLine)
	}
	if templateLine != "" {
		mine = append(mine, templateLine)
	}
	mine = append(mine, "- CI on the forge: not read by the factory")
	notChecked = append(mine, notChecked...)
	if ev.Issue > 0 {
		// Fixed text, so shipped.md stays the same across runs; GitHub
		// closes the issue when the pull request merges (D-068).
		body += fmt.Sprintf("Closes #%d\n\n", ev.Issue)
	}
	body += "## Decisions\n\n" + decisionsText + checksText + "## Evidence\n\n" + ev.Markdown() + "\n## Gate\n\n" + gateText + "\n## Smoke\n\n" + smokeText + "\n## Verify\n\n" + verifyText + "\n## Tests judge\n\n" + testsText + observedText + "\n## Not checked\n\n" + strings.Join(notChecked, "\n") + "\n"

	typ, _, _ := strings.Cut(env.Vars.Branch, "/")
	s := Shipment{
		Branch: env.Vars.Branch,
		Base:   strings.TrimPrefix(adapter.Short(a.Base), remote+"/"),
		Title:  fmt.Sprintf("%s: %s (%s)", typ, ev.Title, id),
		Body:   body,
		Draft:  !gateOK || !smokeOK || !verifyOK || !testsOK || ev.NotPassing() > 0,
		SHA:    head,
		Gate:   status,
		ID:     id,
		Issue:  ev.Issue,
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
		state = "draft: the gate, the smoke, the verify, the tests judge or a criterion is not green; see Not checked"
	}
	_, err = fmt.Fprintf(env.Stdout, "pr: pushed %s; %s (%s)\n", s.Branch, where, state)
	return err
}

// GateStatus is the factory/gate commit status pr posts on the pushed
// sha (D-022 §2, §8): success for a current pass, failure for a current
// fail, else pending with the reason. Path is gate.md's path when there is
// a record to link, else empty.
type GateStatus struct {
	State, Description, Path string
}

// statusLimit is GitHub's cap on a status description, in bytes.
const statusLimit = 140

// cutBytes is s cut to at most n bytes on a rune boundary.
func cutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// gateSection is the Gate section from gate.md at head, whether the
// record is a current pass (result pass, the adapter's own gate command,
// and only items_dir changed since its sha: state.Engine.OnlyItemsChangedSince),
// and the factory/gate status that says the same.
func gateSection(env Env, wt, head string) (string, bool, GateStatus) {
	text, ok, st := gateRead(env, wt, head)
	st.Description = cutBytes(st.Description, statusLimit)
	return text, ok, st
}

func gateRead(env Env, wt, head string) (string, bool, GateStatus) {
	rel := path.Join(env.Engine.Adapter.ItemsDir, env.Vars.ID, "gate.md")
	b, err := showAt(env, wt, head, rel)
	if err != nil {
		return "No gate record (" + rel + "): run factory gate " + env.Vars.ID + ".\n", false,
			GateStatus{State: "pending", Description: "no gate record: run factory gate " + env.Vars.ID}
	}
	var rec GateRecord
	rest, err := items.Frontmatter(b, &rec)
	if err != nil {
		return "The gate record " + rel + " does not parse: " + err.Error() + ".\n", false,
			GateStatus{State: "pending", Description: "gate record does not parse", Path: rel}
	}
	short := rec.SHA
	if len(short) > 7 {
		short = short[:7]
	}
	text := fmt.Sprintf("`%s` at %s: %s (exit %d).", rec.Command, rec.SHA, rec.Result, rec.Exit)
	ours, current := gateChecks(env.Engine, rec, head)
	if !current {
		text += " The record is stale: the branch changed since " + short + "."
	}
	// The hand-off is read by the engine's rule, so the body and status
	// agree on when a push ends it (BUG-024).
	_, _, handed := env.Engine.HandedOff(head, env.Vars.ID)
	owner := ours && current && handed
	if owner {
		text += fmt.Sprintf(" Exit %d is the adapter's gate_owner_exit: the gate asks the owner to read the check files this branch changes, whose copy on %s it fails by construction, and to merge this draft by hand; the factory does not merge it, and a push runs the gate again (BUG-024).", rec.Exit, adapter.Short(env.Engine.Adapter.Base))
	}
	if tail, _ := splitGateBody(string(rest)); tail != "" {
		text += "\n\n" + tail
	}
	// A record the gate tool did not write for the adapter's own gate
	// command is shown, never counted as a pass.
	command := strings.TrimSpace(env.Engine.Adapter.Commands["gate"])
	if !ours {
		text += " It is not a gate record for the adapter's gate command."
	}
	st := GateStatus{State: "pending", Path: rel}
	switch {
	case !ours:
		st.Description = "not a record of " + command
	case !current:
		st.Description = "stale: the branch changed since " + short
	case rec.Result == "pass":
		st.State, st.Description = "success", fmt.Sprintf("%s passed at %s", rec.Command, short)
	case owner:
		st.State, st.Description = "failure", fmt.Sprintf("%s exit %d at %s: the owner reads the changed check files", rec.Command, rec.Exit, short)
	case rec.Result == "fail":
		st.State, st.Description = "failure", fmt.Sprintf("%s failed (exit %d) at %s", rec.Command, rec.Exit, short)
	default:
		st.Description = "result " + rec.Result + " is neither pass nor fail"
	}
	return text + "\n", current && ours && rec.Result == "pass", st
}

// gateChecks says whether rec is the gate tool's record of the adapter's
// own gate command, and whether only items_dir changed since its sha up
// to head (D-021 §4).
func gateChecks(e *state.Engine, rec GateRecord, head string) (ours, current bool) {
	ours = rec.Tool == "gate" && rec.Command == strings.TrimSpace(e.Adapter.Commands["gate"])
	return ours, e.OnlyItemsChangedSince(rec.SHA, head)
}

// GatePass parses a gate record and says whether it is the current pass
// factory pr counts for factory/gate at head (D-021 §4, D-022 §8): the
// gate tool's record of the adapter's gate command, result pass, and only
// items_dir changed since its sha. A record that does not parse is no
// pass. log --outcomes reads it for each merge (T-049).
func GatePass(e *state.Engine, record []byte, head string) (GateRecord, bool) {
	var rec GateRecord
	if _, err := items.Frontmatter(record, &rec); err != nil {
		return GateRecord{}, false
	}
	if rec.Result != "pass" {
		return rec, false
	}
	ours, current := gateChecks(e, rec, head)
	return rec, ours && current
}

// splitGateBody splits gate.md's body into the gate's fenced tail and
// what follows its closing fence (the ## Smoke section, T-018). The
// closing fence is found by the opening one's length, which is longer
// than any backtick run in the tail, so output that prints "## Smoke"
// stays in the tail. A body with no fence gives two empties.
func splitGateBody(rest string) (tail, after string) {
	i := strings.Index(rest, "```")
	if i < 0 {
		return "", ""
	}
	n := i
	for n < len(rest) && rest[n] == '`' {
		n++
	}
	fence := rest[i:n]
	j := strings.Index(rest[n:], "\n"+fence+"\n")
	if j < 0 {
		return strings.TrimSpace(rest[i:]), ""
	}
	end := n + j + 1 + len(fence)
	return rest[i:end], strings.TrimSpace(rest[end:])
}

// smokeSection is the Smoke section from gate.md at head (T-018, D-033
// §4), whether it lets the pull request be ready, and the Not checked
// line, if any. A current pass of the adapter's own smoke command is ok;
// no smoke declared, recorded as none, is ok with a Not checked line
// saying so; anything else (a fail, a stale record, another command's,
// no record, or a record from before the smoke) is not ok. Like the gate,
// it only makes the pull request a draft; pr never refuses for it.
func smokeSection(env Env, wt, head string) (text string, ok bool, line string) {
	a := env.Engine.Adapter
	rel := path.Join(a.ItemsDir, env.Vars.ID, "gate.md")
	declared := strings.TrimSpace(a.Commands["smoke"])
	b, err := showAt(env, wt, head, rel)
	if err != nil {
		if declared == "" {
			return "No smoke command is declared (commands.smoke).\n", true, "- The running application: no smoke command is declared"
		}
		return "No gate record (" + rel + "), so no smoke result: run factory gate " + env.Vars.ID + ".\n", false, "- The smoke: no result (no gate record)"
	}
	var rec GateRecord
	rest, err := items.Frontmatter(b, &rec)
	if err != nil {
		return "The gate record " + rel + " does not parse: " + err.Error() + ".\n", false, "- The smoke: the gate record does not parse"
	}
	if rec.SmokeResult == "" {
		return "The gate record has no smoke result: it predates commands.smoke; run factory gate " + env.Vars.ID + " again.\n", false, "- The smoke: the gate record has no smoke result"
	}
	if rec.SmokeResult == "none" {
		if declared == "" {
			return "No smoke command is declared (commands.smoke).\n", true, "- The running application: no smoke command is declared"
		}
		return "The gate record ran no smoke, but the adapter declares `" + declared + "`: run factory gate " + env.Vars.ID + " again.\n", false, "- The smoke: not run by the gate record"
	}
	short := rec.SmokeSHA
	if len(short) > 7 {
		short = short[:7]
	}
	text = fmt.Sprintf("`%s` at %s: %s (exit %d).", rec.SmokeCommand, rec.SmokeSHA, rec.SmokeResult, rec.SmokeExit)
	current := env.Engine.OnlyItemsChangedSince(rec.SmokeSHA, head)
	ours := rec.Tool == "gate" && rec.SmokeCommand == declared
	switch {
	case !ours:
		text += " It is not a record of the adapter's smoke command."
		line = "- The smoke: the gate record is not a record of the adapter's smoke command"
	case !current:
		text += " The record is stale: the branch changed since " + short + "."
		line = "- The smoke: the record is stale (the branch changed since " + short + ")"
	case rec.SmokeResult == "pass":
		ok = true
	default:
		line = fmt.Sprintf("- The smoke: `%s` %s (exit %d) at %s", cell(rec.SmokeCommand), rec.SmokeResult, rec.SmokeExit, short)
	}
	if _, after := splitGateBody(string(rest)); after != "" {
		if i := strings.Index(after, "```"); i >= 0 {
			text += "\n\n" + strings.TrimSpace(after[i:])
		}
	}
	return text + "\n", ok, line
}

// maxUnjudged caps the commits a stale verdict's Not checked line names.
const maxUnjudged = 10

// unjudged names, newest first, the branch's own changes outside items_dir
// and the bookkeeping paths (Adapter.WorkPathspec, T-042) since the
// verdict's sha (D-041 §3): its commits not reachable from the
// base that change something there (merges aside, since a clean one
// differs from both parents), and its merges whose tree there differs from
// the one git merge-tree writes for their parents, named "(how it resolved
// the merge)". The base's commits and a clean merge are never named.
func unjudged(env Env, wt, sha, head string) []string {
	e := env.Engine
	full, err := git(wt, "rev-parse", "--verify", "--quiet", sha+"^{commit}")
	if err != nil {
		return nil
	}
	rng := []string{strings.TrimSpace(string(full)) + ".." + head, "^" + e.Adapter.Base}
	out, err := git(wt, append(append([]string{"log", "--no-merges", "--format=%H"}, rng...), e.Adapter.WorkPathspec()...)...)
	if err != nil {
		return nil
	}
	own := map[string]bool{}
	for _, h := range strings.Fields(string(out)) {
		own[h] = true
	}
	out, err = git(wt, append([]string{"log", "--format=%H%x00%h%x00%P%x00%s", "--abbrev=7"}, rng...)...)
	if err != nil {
		return nil
	}
	var named []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.SplitN(l, "\x00", 4)
		if len(f) < 4 {
			continue
		}
		parents := strings.Fields(f[2])
		switch {
		case own[f[0]]:
			named = append(named, f[1]+" "+f[3])
		case len(parents) > 1 && !cleanMergeOf(env, wt, f[0], parents):
			named = append(named, f[1]+" "+f[3]+" (how it resolved the merge)")
		}
	}
	return named
}

// cleanMergeOf: merge commit c's tree outside items_dir and the
// bookkeeping paths is the one git merge-tree writes for its two parents,
// conflicts only in items_dir or the bookkeeping paths allowed. A merge of more than two parents is never counted clean.
func cleanMergeOf(env Env, wt, c string, parents []string) bool {
	e := env.Engine
	if len(parents) != 2 {
		return false
	}
	tree, ok := e.CleanMerge(parents[0], parents[1])
	if !ok {
		return false
	}
	_, err := git(wt, append([]string{"diff", "--quiet", tree, c}, e.Adapter.WorkPathspec()...)...)
	return err == nil
}

// outsideWork names where the branch's work lies, for a stale verdict's
// text: outside items_dir, and the bookkeeping paths when the adapter names
// any, so a body with none reads as before T-042 (D-024 §2).
func outsideWork(a *adapter.Adapter) string {
	if len(a.Bookkeeping) == 0 {
		return a.ItemsDir
	}
	return a.ItemsDir + " and the bookkeeping paths"
}

// testsSection is the Tests judge section, whether a passing tests verdict
// is current at head, and, when not, the Not checked line saying why
// (BUG-008). The head is named by code, its last commit outside
// items_dir, as the evidence table is, so a record committed after it
// leaves the body as it was. It reads the verdict as Engine.tested does: Engine.Verdict,
// and current while the branch's own change outside items_dir is the one
// the judge saw, a clean merge of the base included
// (Engine.OwnWorkUnchangedSince, D-041). With the adapter's judges not
// naming tests no verdict is read and it counts as ok, as for the state.
// Like the gate record, it only makes the pull request a draft; pr never
// refuses for it (D-001, D-021 §4).
//
// For a current pass it also returns the verdict's finding lines, which pr
// carries under Not checked (T-047); any other verdict does not cover the
// head, and carries none.
func testsSection(env Env, wt, head, code string) (text string, ok bool, line string, findings []string) {
	e, id := env.Engine, env.Vars.ID
	if !e.Adapter.Runs("tests") {
		return "The adapter's judges do not name tests: no verdict is read.\n", true, "", nil
	}
	rel := path.Join(e.Adapter.ItemsDir, id, "judgments", "tests.md")
	short := func(s string) string {
		if len(s) > 7 {
			return s[:7]
		}
		return s
	}
	h := state.PushedHead(code)
	v, found := e.Verdict(head, id, "tests")
	sha := strings.ToLower(strings.TrimSpace(v.SHA))
	verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
	switch {
	case !found:
		why := "no tests verdict (" + rel + ") at " + h
		if v.Note != "" {
			why += ": " + v.Note
		}
		return "No tests verdict covers " + h + ": " + why + ".\n", false, why + "; the judge has not seen this branch", nil
	case !e.IsCommit(sha):
		why := "the tests verdict's sha " + strconv.Quote(cell(v.SHA)) + " names no commit, so it counts as none"
		return "No tests verdict covers " + h + ": " + why + ".\n", false, why, nil
	case !e.OwnWorkUnchangedSince(sha, head):
		commits := unjudged(env, wt, sha, head)
		named := "the branch changed outside " + outsideWork(e.Adapter)
		if n := len(commits); n > 0 {
			if n > maxUnjudged {
				commits = append(commits[:maxUnjudged], fmt.Sprintf("and %d more", n-maxUnjudged))
			}
			named = "the branch's own commits outside " + outsideWork(e.Adapter) + " the judge never saw: " + strings.Join(commits, "; ")
		}
		text = fmt.Sprintf("%s at %s (%s). It does not cover %s: %s.\n", rel, cell(short(sha)), cell(verdict), h, named)
		return text, false, fmt.Sprintf("the tests verdict at %s is stale; %s", cell(short(sha)), named), nil
	}
	// For a pass the engine reads CoversHead back to tell that pr has named this head (T-023).
	text = fmt.Sprintf("%s at %s: %s. It covers %s: outside %s, the branch's own change is the one judged (a clean merge of %s does not count).\n", rel, short(sha), cell(verdict), h, outsideWork(e.Adapter), adapter.Short(e.Adapter.Base))
	if (verdict == "pass" || verdict == "fail") && e.Adapter.Observes("tests") {
		// An observed verdict routes as a pass (D-126 §4): not a draft, and
		// its findings go under Observed judge, never Not checked.
		text = fmt.Sprintf("%s %s: outside %s, the branch's own change is the one judged (a clean merge of %s does not count). The tests judge is observed: see Observed judge: tests.\n", rel, state.ObservedCoversHead(sha, verdict, code), outsideWork(e.Adapter), adapter.Short(e.Adapter.Base))
		return text, true, "", nil
	}
	if verdict == "pass" {
		text = fmt.Sprintf("%s %s: outside %s, the branch's own change is the one judged (a clean merge of %s does not count).\n", rel, state.CoversHead(sha, code), outsideWork(e.Adapter), adapter.Short(e.Adapter.Base))
		return text, true, "", v.Standing()
	}
	if verdict == "fail" {
		return text, false, "the tests judge failed the branch at " + short(sha) + " (see " + rel + ")", nil
	}
	return text, false, "the tests verdict at " + short(sha) + " is " + cell(verdict) + ", neither pass nor fail", nil
}

// observedSection writes one "## Observed judge: <judge>" section per judge
// the adapter observes, tests then spec (T-050, D-126 §4): the verdict's
// path, value and sha, whether it holds at head, and every finding line as
// written, so a judge that routed as a pass is still read. It names no sha
// of the head and no date, so shipped.md stays the same across runs (D-024
// §2). It never drafts: an observed verdict routes as a pass.
func observedSection(env Env, head string) string {
	e, id := env.Engine, env.Vars.ID
	var b strings.Builder
	for _, j := range adapter.ObservableJudges {
		if !e.Adapter.Observes(j) {
			continue
		}
		rel := path.Join(e.Adapter.ItemsDir, id, "judgments", j+".md")
		fmt.Fprintf(&b, "\n## Observed judge: %s\n\n", j)
		v, found := e.Verdict(head, id, j)
		if !found {
			fmt.Fprintf(&b, "No %s verdict (%s) at the pushed head.\n", j, rel)
			continue
		}
		sha := strings.ToLower(strings.TrimSpace(v.SHA))
		short := sha
		if len(short) > 7 {
			short = short[:7]
		}
		var current bool
		if j == "tests" {
			current = e.IsCommit(sha) && e.OwnWorkUnchangedSince(sha, head)
		} else {
			current = e.SpecCurrent(sha, head, id)
		}
		holds := "current at the pushed head"
		if !current {
			holds = "not current at the pushed head"
		}
		fmt.Fprintf(&b, "%s: verdict %s at %s, %s; observed: this verdict routed as a pass (D-126).\n\n", rel, cell(strings.ToLower(strings.TrimSpace(v.Verdict))), cell(short), holds)
		if f := v.Findings(); len(f) > 0 {
			for _, l := range f {
				b.WriteString("- " + l + "\n")
			}
		} else {
			b.WriteString("No findings listed.\n")
		}
	}
	return b.String()
}

// reasonRe is the reason carryFindings ends a bullet with.
var reasonRe = regexp.MustCompile(`\(tests judge: [A-Za-z-]+\)$`)

// carryFindings adds a current passing verdict's finding lines to the
// Not checked bullets, each with the reason "(tests judge: <Severity>)"
// (state.Severity), once (T-047): the first notes bullet not yet standing
// for another finding that holds a finding's text stands for it, and gains
// the reason unless it already ends with one, so what the ship wrote beside
// it (the id a Pre-existing line was filed as) stays; the others follow in
// the verdict's order. Only the notes' own bullets can stand for a finding,
// never a line carried here.
func carryFindings(bullets, findings []string) []string {
	notes := len(bullets)
	used := make([]bool, notes)
	for _, f := range findings {
		reason := "(tests judge: " + state.Severity(f) + ")"
		held := false
		for i := 0; i < notes && !held; i++ {
			if !used[i] && strings.Contains(bullets[i], f) {
				held, used[i] = true, true
				if !reasonRe.MatchString(bullets[i]) {
					bullets[i] += " " + reason
				}
			}
		}
		if !held {
			bullets = append(bullets, "- "+f+" "+reason)
		}
	}
	return bullets
}

var (
	verifyRe       = regexp.MustCompile(`(?im)^##[ \t]+verify[ \t]*$`)
	verifyResultRe = regexp.MustCompile(`(?i)^[ \t]*result:[ \t]*(pass|fail)[ \t]*$`)
	sectionEndRe   = regexp.MustCompile(`(?m)^## `)
)

// splitSection takes every "## " section whose heading re matches out of
// notes and returns the rest, the last such section's text without its
// heading, trimmed (a verify run again appended rather than replaced: the
// last is the current one), and whether there was one.
func splitSection(notes string, re *regexp.Regexp) (rest, section string, found bool) {
	for {
		loc := re.FindStringIndex(notes)
		if loc == nil {
			return notes, section, found
		}
		after := notes[loc[1]:]
		end := len(after)
		if m := sectionEndRe.FindStringIndex(after); m != nil {
			end = m[0]
		}
		notes, section, found = notes[:loc[0]]+after[end:], strings.TrimSpace(after[:end]), true
	}
}

// TemplatePaths is a copy of where pr looks for a pull request template,
// in order; the ship step names them in this order (BUG-023).
func TemplatePaths() []string { return append([]string(nil), templatePaths...) }

// headingLines are the ## heading lines of md outside fenced blocks
// (``` or ~~~) and HTML comments, each once, trailing blanks cut, keyed by
// headingKey.
func headingLines(md string) (heads []string, keys map[string]bool) {
	keys = map[string]bool{}
	lines := strings.Split(md, "\n")
	for i, k := range headingKeys(lines) {
		if k != "" && !keys[k] {
			keys[k] = true
			heads = append(heads, strings.TrimRight(lines[i], " \t\r"))
		}
	}
	return heads, keys
}

// headingKeys is, for each of lines, its headingKey, or "" for a line that
// is not a ## heading or sits in a fenced block (``` or ~~~) or a
// multi-line HTML comment.
func headingKeys(lines []string) []string {
	keys := make([]string, len(lines))
	fence, comment := "", false
	for i, l := range lines {
		l = strings.TrimRight(l, " \t\r")
		t := strings.TrimLeft(l, " ")
		switch {
		case comment:
			comment = !strings.Contains(l, "-->")
		case fence != "":
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
		case strings.HasPrefix(t, "```"), strings.HasPrefix(t, "~~~"):
			fence = t[:3]
		case strings.HasPrefix(t, "<!--") && !strings.Contains(t, "-->"):
			comment = true
		default:
			keys[i] = headingKey(l)
		}
	}
	return keys
}

// templateSections are the sections of tmpl under the given ## headings,
// each as the template writes it, from its heading to the next ## heading
// (headingKeys), in the template's order, trimmed (BUG-025, D-154). A
// heading the template holds twice gives its first section.
func templateSections(tmpl string, heads []string) string {
	want := map[string]bool{}
	for _, h := range heads {
		want[headingKey(h)] = true
	}
	lines := strings.Split(tmpl, "\n")
	var sections []string
	start := -1
	flush := func(end int) {
		if start >= 0 {
			sections = append(sections, strings.TrimRight(strings.Join(lines[start:end], "\n"), " \t\r\n"))
		}
		start = -1
	}
	for i, k := range headingKeys(lines) {
		if k == "" {
			continue
		}
		flush(i)
		if want[k] {
			delete(want, k)
			start = i
		}
	}
	flush(len(lines))
	return strings.Join(sections, "\n\n")
}

// headingKey is a ## heading line folded for comparison (case, and the
// blanks around and inside it), or "" when l is not one.
func headingKey(l string) string {
	f := strings.Fields(l)
	if len(f) < 2 || f[0] != "##" {
		return ""
	}
	return strings.ToLower(strings.Join(f[1:], " "))
}

// ownSections are the sections pr writes into the body itself, whatever the
// notes hold: a template's heading of the same name is not asked of the
// notes (BUG-023, D-149).
var ownSections = map[string]bool{"decisions": true, "checks changed": true, "evidence": true, "gate": true, "smoke": true, "verify": true, "tests judge": true, "not checked": true}

// templateHeadings are the ## headings of a pull request template that the
// ship session's notes must hold, in order (BUG-023).
func templateHeadings(tmpl string) []string {
	all, _ := headingLines(tmpl)
	var heads []string
	for _, h := range all {
		if !ownSections[headingKey(h)] {
			heads = append(heads, h)
		}
	}
	return heads
}

// missingHeadings are the headings notes does not hold as headings of its
// own (headingLines: a quoted or fenced copy does not count).
func missingHeadings(heads []string, notes string) []string {
	_, have := headingLines(notes)
	var missing []string
	for _, h := range heads {
		if !have[headingKey(h)] {
			missing = append(missing, h)
		}
	}
	return missing
}

// verifySection is the body's Verify section (T-048, D-123 §4, §5): the
// build's ## Verify from ship-notes at head, whether it lets the pull
// request be ready, and the Not checked line, if any. With no verify:
// declared it reads none declared and is ok; declared, a section whose
// first line reads "result: pass" is ok, "result: fail" or no such line
// is not, and no section reads not run. Like the smoke, it only makes the
// pull request a draft; pr never refuses for it, and it grades no prose.
func verifySection(declared, section string, found bool) (text string, ok bool, line string) {
	if declared == "" {
		return "verify: none declared\n", true, ""
	}
	if !found || section == "" {
		return "verify: not run\n", false, fmt.Sprintf("- The verify skill `%s`: not run", declared)
	}
	switch m := verifyResult(section); {
	case m == nil:
		return "verify: no result line\n\n" + section + "\n", false, fmt.Sprintf("- The verify skill `%s`: no result line (see Verify)", declared)
	case strings.EqualFold(m[1], "pass"):
		return section + "\n", true, ""
	default:
		return section + "\n", false, fmt.Sprintf("- The verify skill `%s`: fail (see Verify)", declared)
	}
}

// verifyResult matches a Verify section's first line against
// "result: pass|fail"; nil when it is neither.
func verifyResult(section string) []string {
	first, _, _ := strings.Cut(section, "\n")
	return verifyResultRe.FindStringSubmatch(first)
}

// VerifyPassed says whether notes' last ## Verify section's first line
// reads result: pass, the rule pr's Verify section applies (D-123 §4, §5)
// without its "none declared" case: no section, or any other first line,
// is no pass. log --outcomes reads it for each merge (T-049).
func VerifyPassed(notes string) bool {
	_, section, found := splitSection(notes, verifyRe)
	m := verifyResult(section)
	return found && m != nil && strings.EqualFold(m[1], "pass")
}

// NotChecked returns the list items of notes' "## Not checked" section, each
// as "- <text>", the lines factory pr carries (T-054 reads them for the brief).
func NotChecked(notes string) []string {
	_, lines := splitNotChecked(notes)
	return lines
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
	if m := sectionEndRe.FindStringIndex(after); m != nil {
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

// decisionsSection is the body's Decisions section (T-027, D-046): every
// .md file under the adapter's decisions directory that the branch adds or
// changes against its merge-base with the base, with its first line and
// its status read at head, the proposed ones first, those with no status
// line last, each list sorted by path. It reads no sha or date, so it changes only with the branch's own
// decisions (D-024 §2), and it never drafts nor refuses (D-001).
func decisionsSection(env Env, wt, head string) string {
	a := env.Engine.Adapter
	if strings.TrimSpace(a.Decisions) == "" {
		return "The repository declares no decisions (the adapter has no decisions).\n\n"
	}
	if strings.HasSuffix(a.Decisions, ".md") {
		return fmt.Sprintf("Decisions are one file, %s: the one-file form is not read.\n\n", cell(a.Decisions))
	}
	dir := strings.Trim(a.Decisions, "/")
	out, err := git(wt, "diff", "--no-renames", "--name-status", "-z", a.Base+"..."+head, "--", dir+"/")
	if err != nil {
		// git's error names the head's sha; the body must not (D-024 §2).
		fmt.Fprintf(env.Stderr, "pr: the decisions could not be read: %v\n", err)
		return fmt.Sprintf("The decisions could not be read: git could not diff %s against its merge-base with the base.\n\n", cell(dir+"/"))
	}
	var paths []string
	f := strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
	for i := 0; i+1 < len(f); i += 2 {
		// judgments/ holds the owner judge's verdicts, not decisions (T-031).
		if (f[i] == "A" || f[i] == "M") && strings.HasSuffix(f[i+1], ".md") && !strings.HasPrefix(f[i+1], dir+"/judgments/") {
			paths = append(paths, f[i+1])
		}
	}
	if len(paths) == 0 {
		return fmt.Sprintf("No decision changed: the branch adds or changes no file under %s/.\n\n", cell(dir))
	}
	sort.Strings(paths)
	var proposed, rest, unread []string
	for _, p := range paths {
		title, status, known := "", "no status line", false
		if b, err := showAt(env, wt, head, p); err == nil {
			first, _, _ := strings.Cut(string(b), "\n")
			title = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(first), "# "))
			if m := state.DecisionStatus.FindStringSubmatch(string(b)); m != nil && m[1] != "" {
				status, known = m[1], true
			}
		} else {
			status = "unreadable at the head"
		}
		line := fmt.Sprintf("- `%s`: %s (%s)", cell(p), cell(title), cell(status))
		switch {
		case !known:
			unread = append(unread, line)
		case strings.HasPrefix(strings.ToLower(status), "proposed"):
			proposed = append(proposed, line)
		default:
			rest = append(rest, line)
		}
	}
	text := ""
	if len(proposed) > 0 {
		text += "Proposed, waiting for the owner:\n\n" + strings.Join(proposed, "\n") + "\n\n"
	}
	if len(rest) > 0 {
		text += "Added or changed, not proposed:\n\n" + strings.Join(rest, "\n") + "\n\n"
	}
	if len(unread) > 0 {
		text += "Status not read (no `**status**:` line):\n\n" + strings.Join(unread, "\n") + "\n\n"
	}
	return text
}
