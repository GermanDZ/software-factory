package runner

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/product"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// ErrNoProduct is StudyDesign's answer for an adapter with no product:
// there is no directory for a design to write into (T-078 AC-4). It is the
// sentence `factory journeys` prints, though that command exits 0.
//
//lint:ignore ST1005 the error is the sentence factory journeys prints, its colon naming the adapter key
var ErrNoProduct = errors.New("no product directory is declared: the adapter has no product:")

// NoDesign is the line a study design's prompt carries when the base holds
// no persona and no journey under dir.
func NoDesign(dir string) string {
	return fmt.Sprintf("The base holds no persona and no journey under `%s`: this run writes the first.", dir)
}

// StudyDesign runs the sf-study-design project step once, in the main
// checkout, with the product directory and what the base holds of it in its
// prompt, and returns the persona and journey files it wrote or changed. It
// succeeds only when, after a fetch, origin's docs/study-design-<date>
// branch holds a persona or journey file whose blob neither the base nor
// that branch held there before the session, and product.Load at the
// branch reports no fault; <date> is the local day it runs. Anything else
// is stuck. One line in the run log; no retry, as Retro (T-078, D-050).
func (r *Runner) StudyDesign() ([]string, error) {
	// Fetch first, so a design pushed earlier today is known before the
	// session runs and is not mistaken for its own, and the engine reads
	// the base as origin holds it.
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return nil, err
	}
	e, err := r.Engine()
	if err != nil {
		return nil, err
	}
	defer e.Close()
	if e.Adapter.Product == nil {
		return nil, ErrNoProduct
	}
	dir := strings.Trim(e.Adapter.Product.Dir, "/")
	day := r.now().Format("2006-01-02")
	branch := "docs/study-design-" + day
	ref := "refs/remotes/origin/" + branch
	base := e.Adapter.Base
	cat := gitcat.New(r.Root)
	defer cat.Close()
	known, err := designKnown(cat, dir, ref, base)
	if err != nil {
		return nil, err
	}
	st, prompt, err := brief.Project(e, "study-design", "")
	if err != nil {
		return nil, err
	}
	// The engine's day, not the session's clock, names the branch it checks.
	prompt += fmt.Sprintf("\n\n`<date>` is %s: the branch is `%s`.", day, branch)
	prompt += designSection(cat, base, dir)
	start := time.Now()
	r.logf("study design in %s", r.Root)
	sess, runErr := r.claude(e.Adapter, r.Root, st, prompt, "", "study-design")
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.Transcript = transcriptOf(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("study design: the session ended: %v", runErr)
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
	paths, err := r.newDesign(cat, dir, ref, base, known)
	if err == nil && len(paths) == 0 {
		err = fmt.Errorf("no new or changed persona or journey under %s on origin/%s", dir, branch)
	}
	if err != nil {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+err.Error())
		r.record(entry)
		return nil, fmt.Errorf("study design did not leave a new persona or journey: %w", err)
	}
	entry.Outcome, entry.Reached = "advanced", "study-design"
	r.record(entry)
	r.logf("%s on %s ($%.2f, %d turns)", strings.Join(paths, ", "), branch, entry.CostUSD, entry.Turns)
	return paths, nil
}

// designKnown is every (path, blob) pair of dir's persona and journey files
// that the given refs hold: a file the session leaves at one of them is not
// its own.
func designKnown(cat *gitcat.Reader, dir string, refs ...string) (map[string]map[string]bool, error) {
	known := map[string]map[string]bool{}
	for _, ref := range refs {
		fs, err := product.Files(cat, ref, dir)
		if err != nil {
			return nil, err
		}
		for p, blob := range fs {
			if known[p] == nil {
				known[p] = map[string]bool{}
			}
			known[p][blob] = true
		}
	}
	return known, nil
}

// newDesign fetches and returns, sorted, the persona and journey files ref
// holds at a blob neither known nor base (as it is after the fetch) holds
// there; when there are some, a fault product.Load reports at ref is the
// error, naming each file.
func (r *Runner) newDesign(cat *gitcat.Reader, dir, ref, base string, known map[string]map[string]bool) ([]string, error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return nil, err
	}
	merged, err := designKnown(cat, dir, base)
	if err != nil {
		return nil, err
	}
	after, err := product.Files(cat, ref, dir)
	if err != nil {
		return nil, err
	}
	var news []string
	for p, blob := range after {
		if !known[p][blob] && !merged[p][blob] {
			news = append(news, p)
		}
	}
	if len(news) == 0 {
		return nil, nil
	}
	slices.Sort(news)
	if _, err := product.Load(cat, ref, dir); err != nil {
		return nil, err
	}
	return news, nil
}

// designSection is the prompt's `## The product directory`: the directory,
// and the personas and journeys the base holds, or the line saying there
// are none; when they do not load, the files and the faults, for the
// session to fix.
func designSection(cat *gitcat.Reader, base, dir string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n\n## The product directory\n\nThe product directory is `%s`: personas under `%s/personas/`, journeys under `%s/journeys/`.\n\n", dir, dir, dir)
	p, err := product.Load(cat, base, dir)
	if err != nil {
		fs, ferr := product.Files(cat, base, dir)
		paths := make([]string, 0, len(fs))
		for path := range fs {
			paths = append(paths, path)
		}
		slices.Sort(paths)
		b.WriteString("The base holds these files, which do not load; fix them in this run:\n\n")
		for _, path := range paths {
			fmt.Fprintf(&b, "- `%s`\n", path)
		}
		if ferr != nil {
			err = errors.Join(err, ferr)
		}
		b.WriteString("\n" + brief.Fence([]byte(err.Error())) + "\n")
		return b.String()
	}
	if len(p.Personas) == 0 && len(p.Journeys) == 0 {
		b.WriteString(NoDesign(dir) + "\n")
		return b.String()
	}
	ids := make([]string, 0, len(p.Personas))
	for id := range p.Personas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	b.WriteString("Personas the base holds:\n\n")
	for _, id := range ids {
		per := p.Personas[id]
		fmt.Fprintf(&b, "- `%s` (%s): `%s`\n", per.ID, per.Name, per.Path)
	}
	if len(ids) == 0 {
		b.WriteString("- none\n")
	}
	b.WriteString("\nJourneys the base holds:\n\n")
	for _, j := range p.Journeys {
		fmt.Fprintf(&b, "- `%s` %s (personas: %s; %d expectations): `%s`\n", j.ID, j.Title, strings.Join(j.Personas, ", "), len(j.Expectations), j.Path)
	}
	if len(p.Journeys) == 0 {
		b.WriteString("- none\n")
	}
	return b.String()
}
