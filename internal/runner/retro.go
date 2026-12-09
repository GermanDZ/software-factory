package runner

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// Reports are what `factory log` and `factory log --outcomes` print, as
// text, with the number of rows each printed: a report with none is empty.
type Reports struct {
	Log, Outcomes        string
	LogRows, OutcomeRows int
}

// The lines a retrospective's prompt carries for a report with no rows
// (D-050 §6).
const (
	LogEmpty      = "`factory log` is empty: this clone's run log has no session."
	OutcomesEmpty = "`factory log --outcomes` is empty: no item is done."
)

// RetroDir is where a retrospective's file lives on its branch.
const RetroDir = "docs/retros/"

// Retro runs the sf-retro project step once, in the main checkout, with the
// two reports in its prompt and the adapter's session settings, and returns
// the retrospective file it wrote. It succeeds only when, after a fetch,
// origin's docs/retro-<date> branch holds a path under docs/retros/ it did
// not hold before the session; <date> is the local day it runs. Anything
// else is stuck. One line in the run log; no retry, as File (D-050). The
// filing branches its session's nested factory file left local are pushed,
// and their pull requests opened, after its own (D-121, T-083).
func (r *Runner) Retro(rep Reports) (string, error) {
	day := r.now().Format("2006-01-02")
	branch := "docs/retro-" + day
	ref := "refs/remotes/origin/" + branch
	// Fetch first, so a retrospective pushed earlier today is known before
	// the session runs and is not mistaken for its own.
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return "", err
	}
	known, err := r.retros(ref)
	if err != nil {
		return "", err
	}
	e, err := r.Engine()
	if err != nil {
		return "", err
	}
	// A branch started from the base carries the retrospectives already
	// merged there: they are not this session's.
	base := e.Adapter.Base
	merged, err := r.retros(base)
	if err != nil {
		return "", err
	}
	for p := range merged {
		known[p] = true
	}
	st, prompt, err := brief.Project(e, "retro", "")
	if err != nil {
		return "", err
	}
	// The engine's day, not the session's clock, names the branch it checks.
	prompt += fmt.Sprintf("\n\n`<date>` is %s: the branch is `%s`.", day, branch)
	prompt += retroReports(rep)
	// The ids before the session, so its nested factory file's filing is
	// told apart from what was there (D-121).
	ids := knownIDs(e)
	start := time.Now()
	r.logf("retrospective in %s", r.Root)
	sess, runErr := r.claude(e.Adapter, r.Root, st, prompt, "", "retro")
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.Transcript = transcriptOf(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("retrospective: the session ended: %v", runErr)
	}
	// The session holds no credentials (T-041): the runner pushes the
	// branch it committed and opens its pull request.
	if r.toolFunc(&entry, "push", func(out io.Writer) error {
		return tools.PushBranch(r.Root, base, branch, out)
	}) == nil {
		r.toolFunc(&entry, "open-pr", func(out io.Writer) error {
			where, err := tools.OpenPRIfNone(r.Root, r.Environ, e.Adapter.Forge, base, branch)
			if err == nil {
				fmt.Fprintf(out, "open-pr: %s\n", where)
			}
			return err
		})
	}
	// A nested factory file cannot push from a locked session either: the
	// runner pushes the filing branches it left (D-121, T-083).
	r.pushFiled(&entry, ids, false)
	path, err := r.newRetro(ref, base, known)
	if err == nil && path == "" {
		err = fmt.Errorf("no new file under %s on origin/%s", RetroDir, branch)
	}
	if err != nil {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+err.Error())
		r.record(entry)
		return "", fmt.Errorf("retrospective did not leave a new file: %w", err)
	}
	entry.Outcome, entry.Reached = "advanced", "retro"
	r.record(entry)
	r.logf("%s on %s ($%.2f, %d turns)", path, branch, entry.CostUSD, entry.Turns)
	return path, nil
}

// newRetro fetches and returns the first path under RetroDir that ref holds
// and neither known nor base (as it is after the fetch) does, or "" when
// there is none.
func (r *Runner) newRetro(ref, base string, known map[string]bool) (string, error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return "", err
	}
	merged, err := r.retros(base)
	if err != nil {
		return "", err
	}
	for p := range merged {
		known[p] = true
	}
	after, err := r.retros(ref)
	if err != nil {
		return "", err
	}
	var news []string
	for p := range after {
		if !known[p] {
			news = append(news, p)
		}
	}
	if len(news) == 0 {
		return "", nil
	}
	slices.Sort(news)
	return news[0], nil
}

// retros lists the files under RetroDir at ref, a full ref name; a ref that
// does not exist holds none, and any other git failure is an error.
func (r *Runner) retros(ref string) (map[string]bool, error) {
	got := map[string]bool{}
	exists, err := gitOut(r.Root, "for-each-ref", "--format=%(refname)", "--end-of-options", ref)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(exists)) != ref {
		return got, nil
	}
	out, err := gitOut(r.Root, "ls-tree", "-r", "--name-only", "--end-of-options", ref, "--", RetroDir)
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if p != "" {
			got[p] = true
		}
	}
	return got, nil
}

// retroReports is the two reports as the prompt carries them: each under its
// heading, fenced verbatim, after a line saying it is empty when it is.
func retroReports(rep Reports) string {
	var b strings.Builder
	part := func(heading, text string, rows int, empty string) {
		b.WriteString("\n\n## " + heading + "\n\n")
		if rows == 0 {
			b.WriteString(empty + "\n\n")
		}
		// A fence longer than any run of backticks in the report, so the
		// report cannot close it (as brief.fence does).
		f := "````"
		for strings.Contains(text, f) {
			f += "`"
		}
		b.WriteString(f + "text\n" + text)
		if !strings.HasSuffix(text, "\n") {
			b.WriteString("\n")
		}
		b.WriteString(f + "\n")
	}
	part("The run log (`factory log`)", rep.Log, rep.LogRows, LogEmpty)
	part("The outcomes (`factory log --outcomes`)", rep.Outcomes, rep.OutcomeRows, OutcomesEmpty)
	return b.String()
}

// now is the runner's clock: Now when a test sets it, else time.Now.
func (r *Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
