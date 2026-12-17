package tools

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// evidence is the built-in evidence <ID> (D-007 §1, D-021 §3): one row per
// AC-n of the item as its branch's head holds it, the tests that name it by
// file:line, the result of the adapter's test command run on them, and the
// result of the same lines on the base's code with the branch's tests laid
// over it (On base, T-017). It prints the table; it records nothing and
// grades nothing. It exits 1 when a row's head result is not pass, after
// the whole table; the On base column never changes that.
//
// With --read-only (T-104) it reads the item's pushed branch, not its
// worktree: the same table from a detached scratch worktree of
// <remote>/<branch>, for a reader who has no worktree of the item.
type evidence struct{}

func (evidence) Name() string   { return "evidence" }
func (evidence) Source() Source { return BuiltIn }
func (evidence) Args() Args {
	return Args{Check: checkEvidence, Known: true, Usage: "<ID> [" + readOnlyFlag + "]",
		Summary: "prints each criterion's tests and their results on the item's branch and on the base; " + readOnlyFlag + " reads the pushed branch, with no worktree of the item"}
}

// readOnlyFlag is evidence's argument for the pushed branch instead of
// the item's worktree (T-104).
const readOnlyFlag = "--read-only"

// checkEvidence takes one item id, and --read-only before or after it.
func checkEvidence(args []string) (string, error) {
	var id string
	flag := false
	for _, a := range args {
		switch {
		case a == readOnlyFlag && !flag:
			flag = true
		case IDRe.MatchString(a) && id == "":
			id = a
		default:
			return "", fmt.Errorf("evidence takes one item id and, optionally, %s; not %q", readOnlyFlag, a)
		}
	}
	if id == "" {
		return "", fmt.Errorf("evidence takes one item id")
	}
	return id, nil
}

func (evidence) Run(env Env) error {
	var ev Evidence
	section := "" // the changed checks, the branch path only (D-117 §5)
	readOnly := slices.Contains(env.Args, readOnlyFlag)
	if env.Vars.Branch == "" && mergedItem(env) {
		// A try happens after the merge, so its evidence is read then
		// too: at the base's tip, in a scratch worktree (T-037, D-089).
		dir, cleanup, err := baseTip(env)
		defer cleanup()
		if err != nil {
			return err
		}
		if ev, err = collectEvidence(env, dir); err != nil {
			return err
		}
	} else if readOnly {
		dir, cleanup, err := pushedTip(env)
		defer cleanup()
		if err != nil {
			return err
		}
		if ev, err = collectEvidence(env, dir); err != nil {
			return err
		}
		section = changedSections(env, ev.SHA, false)
	} else {
		wt, err := itemWorktree(env)
		if err != nil {
			// No worktree here, and a pushed branch to read: say how.
			if !isDir(env.Engine.Adapter.WorktreePath(env.Root, env.Vars.ID)) {
				if _, perr := pushedRef(env); perr == nil {
					return fmt.Errorf("%w; factory evidence %s %s reads its pushed branch instead", err, env.Vars.ID, readOnlyFlag)
				}
			}
			return err
		}
		if err := dirtyWorktree(wt); err != nil {
			return err
		}
		if ev, err = collectEvidence(env, wt); err != nil {
			return err
		}
		section = changedSections(env, ev.SHA, false)
	}
	if _, err := fmt.Fprint(env.Stdout, ev.Markdown()); err != nil {
		return err
	}
	if err := printChecks(env.Stdout, section); err != nil {
		return err
	}
	if n := ev.NotPassing(); n > 0 {
		return fmt.Errorf("%d of %d criteria are not pass at %s", n, ev.Counted(), ev.SHA[:7])
	}
	return nil
}

// Evidence is the table for one item at one commit.
type Evidence struct {
	ID, SHA, Command string
	Title            string // the item's title at SHA
	Issue            int    // the item's issue: at SHA, 0 for none (T-034)
	Rows             []EvidenceRow
	// BaseSHA is the merge base the On base column ran at; empty when it
	// did not run. BaseSplit is whether commands.test_build told a failed
	// test from one that does not build there.
	BaseSHA   string
	BaseSplit bool
	// Mutants is whether the Mutants column is printed: commands.mutants
	// is set (T-120). MutantsRan is how many patches were tried, against
	// MutantsBase, the merge base the command was given; empty when the
	// column did not run.
	Mutants     bool
	MutantsRan  int
	MutantsBase string
}

// EvidenceRow is one criterion: its line in the item, the tests naming it
// as file:line, and the result: pass, fail, none (no test names it) or
// not run (…). Base is the same lines' result on the base: green, red (…),
// or the head's none / not run (…). AC is the criterion's id.
type EvidenceRow struct {
	Criterion, AC string
	Tests         []string
	Result, Base  string
	// Mutants is killed over tried of the mutants commands.mutants made
	// (T-120), or the head's word, or not run (…).
	Mutants string
}

// WaitingForATry is the result of a criterion marked [tried] that no
// person has accepted or rejected yet (T-037).
const WaitingForATry = "waiting for a try"

// AcceptedByAPerson is the result of a marked criterion whose recorded try
// accepted it; a rejected one reads "rejected (<bug>)".
const AcceptedByAPerson = "accepted by a person"

// PersonsWord is whether a result is a person's (a marked criterion's),
// not a test's: it never counts toward the exit code or the draft rule.
func PersonsWord(result string) bool {
	return result == WaitingForATry || result == AcceptedByAPerson || strings.HasPrefix(result, "rejected (")
}

// Counted is the number of rows a test decides: every row but a person's.
func (e Evidence) Counted() int {
	n := 0
	for _, r := range e.Rows {
		if !PersonsWord(r.Result) {
			n++
		}
	}
	return n
}

// NotPassing is the number of rows whose result is not pass, a person's
// word apart.
func (e Evidence) NotPassing() int {
	n := 0
	for _, r := range e.Rows {
		if r.Result != "pass" && !PersonsWord(r.Result) {
			n++
		}
	}
	return n
}

// Table is the markdown table, with pipes in criterion text escaped.
func (e Evidence) Table() string {
	var b strings.Builder
	if e.Mutants {
		b.WriteString("| Criterion | Test | Result | On base | Mutants |\n|---|---|---|---|---|\n")
	} else {
		b.WriteString("| Criterion | Test | Result | On base |\n|---|---|---|---|\n")
	}
	for _, r := range e.Rows {
		test := "none"
		if len(r.Tests) > 0 {
			cells := make([]string, len(r.Tests))
			for i, t := range r.Tests {
				cells[i] = "`" + strings.ReplaceAll(t, "`", "'") + "`"
			}
			test = strings.Join(cells, "<br>")
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |", cell(r.Criterion), cell(test), r.Result, r.Base)
		if e.Mutants {
			fmt.Fprintf(&b, " %s |", r.Mutants)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Markdown is the line naming the item, the commit and the command, the
// table, and, when the On base column ran, the criteria green there and
// the column's limits.
func (e Evidence) Markdown() string {
	cmd := e.Command
	if cmd == "" {
		cmd = "no test command"
	}
	s := fmt.Sprintf("Evidence for %s at %s (`%s`):\n\n%s", e.ID, e.SHA[:7], cmd, e.Table())
	if e.BaseSHA == "" {
		return s + e.mutantsNote()
	}
	var green []string
	for _, r := range e.Rows {
		if r.Base == baseGreen && r.Result == "pass" {
			green = append(green, r.AC)
		}
	}
	if len(green) > 0 {
		s += fmt.Sprintf("\nPassing without the change (green on %s): %s.\n", e.BaseSHA[:7], strings.Join(green, ", "))
	}
	s += fmt.Sprintf("\nOn base runs the same lines at %s, the merge base, with the branch's test files over it: "+
		"a file or a package, not one test, so a red one can hide a green test beside it; "+
		"`does not build` is a weaker red than a failed assertion.", e.BaseSHA[:7])
	if !e.BaseSplit {
		s += " With no commands.test_build, a failed test and one that does not build read alike."
	}
	return s + "\n" + e.mutantsNote()
}

// mutantsNote is the Mutants column's explanation, when it ran (T-120).
func (e Evidence) mutantsNote() string {
	if e.MutantsBase == "" {
		return ""
	}
	return fmt.Sprintf("\nMutants runs each criterion's lines against %d mutants commands.mutants made in the lines the branch changed against %s: "+
		"killed over tried; a mutant that does not apply or build is not tried, and a survivor may be equivalent, so the number is a report.\n",
		e.MutantsRan, e.MutantsBase[:7])
}

func cell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", `\|`)
}

// collectEvidence builds the table in the item's worktree wt at its HEAD:
// criteria from the item there, tests found by state.CriterionPattern over
// the adapter's test_globs, and commands.test run once per distinct line,
// {paths} the test file and {packages} ./<its directory>.
func collectEvidence(env Env, wt string) (Evidence, error) {
	id, a := env.Vars.ID, env.Engine.Adapter
	out, err := git(wt, "rev-parse", "HEAD")
	if err != nil {
		return Evidence{}, err
	}
	sha := strings.TrimSpace(string(out))
	raw, err := showAt(env, wt, sha, env.Engine.ItemPath(sha, id))
	if err != nil {
		return Evidence{}, err
	}
	it, err := items.Parse(raw)
	if err != nil {
		return Evidence{}, fmt.Errorf("%s at %s: %w", id, sha[:7], err)
	}
	ev := Evidence{ID: id, SHA: sha, Title: it.Title, Issue: it.Issue, Command: strings.TrimSpace(a.Commands["test"])}
	// The tests are the branch's code: they run locked (BUG-033).
	vars, done, err := lockedEnv(env)
	defer done()
	if err != nil {
		return Evidence{}, err
	}
	ran := map[string]bool{} // expanded line → passed
	run := func(line string) bool {
		if ok, done := ran[line]; done {
			return ok
		}
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = wt
		cmd.Env = vars
		cmd.Stdout, cmd.Stderr = env.Stderr, env.Stderr
		ran[line] = cmd.Run() == nil
		return ran[line]
	}
	var rowFiles [][]string
	for _, text := range it.Acceptance {
		m := acRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		row := EvidenceRow{Criterion: strings.TrimSpace(text), AC: m[1]}
		if items.TriedRe.MatchString(text) {
			// A person's to accept: no test is looked for or run (T-037).
			row.Result = triedResult(env, id, m[1])
			ev.Rows = append(ev.Rows, row)
			rowFiles = append(rowFiles, nil)
			continue
		}
		files, locs, err := naming(wt, sha, state.CriterionPattern(id, m[1]), a.TestGlobs)
		if err != nil {
			return Evidence{}, err
		}
		row.Tests = locs
		switch {
		case len(files) == 0:
			row.Result = "none"
		case ev.Command == "":
			row.Result = "not run (no test command)"
		default:
			row.Result = "pass"
			for _, f := range files {
				line, ok := expandTest(ev.Command, f)
				switch {
				case !ok:
					if row.Result == "pass" {
						row.Result = "not run (unsafe path)"
					}
				case !run(line):
					row.Result = "fail"
				}
			}
		}
		ev.Rows = append(ev.Rows, row)
		rowFiles = append(rowFiles, files)
	}
	if env.Vars.Branch == "" {
		// Merged: the base is the head, so there is no other side.
		for i := range ev.Rows {
			if ev.Rows[i].Base == "" && !PersonsWord(ev.Rows[i].Result) {
				ev.Rows[i].Base = "not run (merged)"
			} else if ev.Rows[i].Base == "" {
				ev.Rows[i].Base = ev.Rows[i].Result
			}
		}
		if strings.TrimSpace(a.Commands["mutants"]) != "" {
			ev.Mutants = true
			for i := range ev.Rows {
				ev.Rows[i].Mutants = "not run (merged)"
				if PersonsWord(ev.Rows[i].Result) {
					ev.Rows[i].Mutants = ev.Rows[i].Result
				}
			}
		}
		return ev, nil
	}
	fillBase(env, wt, sha, &ev, rowFiles)
	fillMutants(env, wt, sha, &ev, rowFiles)
	return ev, nil
}

var acRe = items.ACRe

// triedResult is a marked criterion's word: waiting for a try until a
// record at the base accepts or rejects it (T-037): its own, or another's
// whose also names it (T-091, D-167).
func triedResult(env Env, id, ac string) string {
	by, ok := env.Engine.TriedFor(id, ac)
	r := by.Record
	switch {
	case !ok:
		return WaitingForATry
	case r.Verdict == "accepted":
		return AcceptedByAPerson
	case r.Bug != "":
		return "rejected (" + r.Bug + ")"
	}
	return "rejected (no bug named)"
}

// mergedItem is whether the base says the item is done: evidence of an
// item no branch claims any more reads the base (D-089).
func mergedItem(env Env) bool {
	it, ok := env.Engine.BaseItems[env.Vars.ID]
	return ok && it.Status == "done"
}

// baseTip is a detached scratch worktree of the base's tip, outside the
// checkout; cleanup removes it and must be called whatever happened.
func baseTip(env Env) (dir string, cleanup func(), err error) {
	return scratchAt(env, "factory-merged-", env.Engine.Adapter.Base)
}

// pushedTip is a detached scratch worktree of the item's pushed branch,
// origin/<branch> as the engine reads a claim (Engine.Ref's name; the
// engine counts only origin/ as pushed), never a local branch of that
// name, which may hold commits not pushed (T-104). It fetches nothing.
// cleanup must be called whatever happened.
func pushedTip(env Env) (dir string, cleanup func(), err error) {
	ref, err := pushedRef(env)
	if err != nil {
		return "", func() {}, err
	}
	return scratchAt(env, "factory-readonly-", ref)
}

// pushedRef is refs/remotes/origin/<branch> for the item's branch when it
// exists, else why not.
func pushedRef(env Env) (string, error) {
	id, branch := env.Vars.ID, env.Vars.Branch
	if branch == "" {
		return "", fmt.Errorf("no branch claims %s; %s reads an item's pushed branch", id, readOnlyFlag)
	}
	ref := "refs/remotes/origin/" + branch
	if !safe.MatchString(branch) {
		return "", fmt.Errorf("%s's branch %q is not read", id, branch)
	}
	if _, err := git(env.Root, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
		return "", fmt.Errorf("%s's branch %s is not pushed (no origin/%s); %s reads the pushed branch", id, branch, branch, readOnlyFlag)
	}
	return ref, nil
}

// scratchAt is a detached worktree of ref in a new temporary directory,
// outside the checkout; cleanup removes that worktree alone (never a
// global prune) and must be called whatever happened.
func scratchAt(env Env, prefix, ref string) (dir string, cleanup func(), err error) {
	cleanup = func() {}
	dir, err = os.MkdirTemp("", prefix)
	if err != nil {
		return "", cleanup, err
	}
	cleanup = func() {
		git(env.Root, "worktree", "remove", "--force", dir)
		os.RemoveAll(dir)
	}
	if out, err := git(env.Root, "worktree", "add", "-q", "--detach", dir, ref); err != nil {
		return "", cleanup, fmt.Errorf("a worktree of %s: %v: %s", ref, err, out)
	}
	return dir, cleanup, nil
}

// naming is every file:line at sha in dir matching pattern over globs, in
// git's order, and the distinct files among them.
func naming(dir, sha, pattern string, globs []string) (files, locs []string, err error) {
	args := append([]string{"grep", "-n", "-z", "-I", "-E", "-e", pattern, sha, "--"}, globs...)
	out, err := git(dir, args...)
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return nil, nil, nil // no match
		}
		return nil, nil, err
	}
	seen := map[string]bool{}
	for _, l := range bytes.Split(bytes.TrimRight(out, "\n"), []byte("\n")) {
		parts := bytes.SplitN(l, []byte{0}, 3)
		if len(parts) < 3 {
			continue
		}
		f := strings.TrimPrefix(string(parts[0]), sha+":")
		n, err := strconv.Atoi(string(parts[1]))
		if err != nil {
			continue
		}
		locs = append(locs, fmt.Sprintf("%s:%d", f, n))
		if !seen[f] {
			seen[f] = true
			files = append(files, f)
		}
	}
	return files, locs, nil
}

// expandTest fills {paths} with file and {packages} with ./<its directory>
// in the test command, and nothing else; a value outside the safe set is
// never spliced in (D-012 §2): ok is false and the line must not run.
func expandTest(command, file string) (line string, ok bool) {
	pkg := "./" + path.Dir(file)
	if path.Dir(file) == "." {
		pkg = "."
	}
	needs := strings.Contains(command, "{paths}") || strings.Contains(command, "{packages}")
	if needs && !(safe.MatchString(file) && safe.MatchString(pkg)) {
		return "", false
	}
	line = strings.ReplaceAll(command, "{paths}", file)
	return strings.ReplaceAll(line, "{packages}", pkg), true
}
