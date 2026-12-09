package runner

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/product"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// StudyOptions narrows a study: Journey walks only that journey; Analyze,
// a date YYYY-MM-DD, runs no walk and reads that date's branch. The zero
// value walks every journey today.
type StudyOptions struct {
	Journey, Analyze string
}

// observeDeny is what an observed study's analyst may not run: factory,
// and the binary as a path from the checkout it runs in. A path elsewhere,
// or go run, matches none of them: a known limit, not a fence (D-145).
var observeDeny = []string{"Bash(factory:*)", "Bash(bin/factory:*)", "Bash(./bin/factory:*)"}

// studyDayRe is a study's directory name under <dir>/studies/.
var studyDayRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Study runs a study of the product (T-080): at one base commit and one
// day it walks every journey, each persona it names, product.repeats times,
// one walk at a time paced as factory run is; then one sf-study session,
// the analyst, writes <dir>/studies/<day>/report.md on docs/study-<day>,
// which the runner pushes and opens a pull request for. It succeeds only
// when, after a fetch, origin's branch holds the report at a blob it did
// not hold before the session, with a row for every journey, persona and
// expectation (product.ReportMissing); anything else is stuck, one run-log
// line, no retry. A stuck walk does not stop the study; a study with no
// record at all is stuck before the analyst. It returns the report's path.
func (r *Runner) Study(ctx context.Context, o StudyOptions) (string, error) {
	if o.Analyze != "" {
		if _, err := time.Parse("2006-01-02", o.Analyze); err != nil {
			return "", fmt.Errorf("--analyze takes a date YYYY-MM-DD, not %q", o.Analyze)
		}
	}
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return "", err
	}
	e, err := r.Engine()
	if err != nil {
		return "", err
	}
	a := e.Adapter
	e.Close()
	if a.Product == nil {
		return "", ErrNoProduct
	}
	if o.Analyze == "" && strings.TrimSpace(a.Commands["stage"]) == "" {
		return "", ErrNoStage
	}
	dir := strings.Trim(a.Product.Dir, "/")
	base := a.Base
	out, err := gitOut(r.Root, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
	if err != nil {
		return "", err
	}
	sha := strings.TrimSpace(string(out))
	cat := gitcat.New(r.Root)
	defer cat.Close()
	if o.Analyze != "" {
		// The walks are read against the commit they ran on, not the base
		// as it is now, which may hold expectations no walk saw.
		ref := "refs/remotes/origin/docs/study-" + o.Analyze
		if _, err := gitOut(r.Root, "rev-parse", "-q", "--verify", ref+"^{commit}"); err != nil {
			return "", fmt.Errorf("no study branch docs/study-%s on origin", o.Analyze)
		}
		walked, err := walkedSHA(cat, ref, dir+"/studies/"+o.Analyze+"/walks")
		if err != nil {
			return "", err
		}
		if walked != "" {
			sha = walked
		}
	}
	p, err := product.Load(cat, sha, dir)
	if err != nil {
		return "", err
	}
	if len(p.Journeys) == 0 {
		return "", fmt.Errorf("no journey under %s/journeys at %s", dir, adapter.Short(base))
	}
	walked := p.Journeys
	if o.Journey != "" {
		i := slices.IndexFunc(p.Journeys, func(j product.Journey) bool { return j.ID == o.Journey })
		if i < 0 {
			return "", fmt.Errorf("journey %s is not under %s/journeys at %s", o.Journey, dir, adapter.Short(base))
		}
		walked = p.Journeys[i : i+1]
	}
	repeats := *a.Product.Repeats
	day := o.Analyze
	if day == "" {
		day = r.now().Format("2006-01-02")
	}
	branch := "docs/study-" + day
	ref := "refs/remotes/origin/" + branch

	var walkErrs []string
	if o.Analyze == "" {
		for _, j := range walked {
			for _, persona := range j.Personas {
				for k := 1; k <= repeats; k++ {
					if err := ctx.Err(); err != nil {
						return "", fmt.Errorf("study interrupted: %w", err)
					}
					if err := r.pace(ctx, a, "walk"); err != nil {
						return "", err
					}
					if _, err := r.walk(j.ID, persona, walkAt{Day: day, SHA: sha}); err != nil {
						walkErrs = append(walkErrs, fmt.Sprintf("%s %s walk %d: %s", j.ID, persona, k, firstLine(err.Error())))
						r.logf("%s", walkErrs[len(walkErrs)-1])
					}
				}
			}
		}
	}

	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return "", err
	}
	stuckEarly := func(err error) (string, error) {
		r.record(Entry{Time: r.now(), Item: "-", Step: "study", Attempt: 1, Outcome: "stuck", Error: err.Error()})
		return "", fmt.Errorf("study: %w", err)
	}
	if _, err := gitOut(r.Root, "rev-parse", "-q", "--verify", ref+"^{commit}"); err != nil {
		if o.Analyze != "" {
			return "", fmt.Errorf("no study branch %s on origin", branch)
		}
		return stuckEarly(fmt.Errorf("no walk left a record on origin/%s", branch))
	}
	studyDir := dir + "/studies/" + day
	records, err := treeFiles(cat, ref+":"+studyDir+"/walks", ".md")
	if err != nil {
		return "", err
	}
	if len(records) == 0 {
		return stuckEarly(fmt.Errorf("no walk left a record on origin/%s", branch))
	}
	data, err := treeFiles(cat, ref+":"+studyDir+"/data", ".txt")
	if err != nil {
		return "", err
	}
	reportPath := studyDir + "/report.md"
	before := blobAt(r.Root, ref+":"+reportPath)
	last, err := lastStudy(cat, sha, dir, day)
	if err != nil {
		return "", err
	}

	e, err = r.Engine()
	if err != nil {
		return "", err
	}
	defer e.Close()
	st, prompt, err := brief.Project(e, "study", "")
	if err != nil {
		return "", err
	}
	prompt += studyPrompt(studyInput{dir: dir, day: day, branch: branch, ref: ref, sha: sha, base: base, p: p, repeats: repeats,
		records: records, data: data, walkErrs: walkErrs, last: last, filings: *a.Product.Filings})
	// Observe is the tool's absence, not only a sentence (D-145 §6): with
	// filings 0 the session may not run factory, whatever --allow-cmd or
	// allowed_tools say; the deny is what holds under permission_mode auto.
	var opts sessionOpts
	if *a.Product.Filings == 0 {
		opts = sessionOpts{drop: []string{"factory"}, deny: observeDeny}
	}
	known := knownIDs(e)

	if err := r.pace(ctx, a, st.Step); err != nil {
		return "", err
	}
	start := time.Now()
	r.logf("study analyst in %s", r.Root)
	sess, runErr := r.claudeWith(e.Adapter, r.Root, st, prompt, "", "study", opts)
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.Transcript = transcriptOf(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("study: the session ended: %v", runErr)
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
	if *a.Product.Filings > 0 {
		// A nested factory file cannot push from a locked session: the
		// runner pushes the filing branches it left (D-121).
		r.pushFiled(&entry, known, false)
	}
	stuck := func(err error) (string, error) {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+err.Error())
		r.record(entry)
		return "", fmt.Errorf("study: %w", err)
	}
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return stuck(err)
	}
	after := blobAt(r.Root, ref+":"+reportPath)
	if after == "" || after == before {
		return stuck(fmt.Errorf("no new report at %s on origin/%s", reportPath, branch))
	}
	body, err := readBlob(cat, after)
	if err != nil {
		return stuck(err)
	}
	if missing := product.ReportMissing(body, p); len(missing) > 0 {
		return stuck(fmt.Errorf("the report has no row for %s", strings.Join(missing, ", ")))
	}
	entry.Outcome, entry.Reached = "advanced", "study"
	r.record(entry)
	r.logf("%s on %s ($%.2f, %d turns)", reportPath, branch, entry.CostUSD, entry.Turns)
	return reportPath, nil
}

// studyInput is what the analyst's prompt names, past the step.
type studyInput struct {
	dir, day, branch, ref, sha, base string
	p                                product.Product
	repeats                          int
	records, data                    []string
	walkErrs                         []string
	last                             string
	filings                          int
}

// studyPrompt is the part of the analyst's prompt after brief.Project's:
// what the study walked, the journeys with their expectations, every
// record and data path, the walks that left none, and the last study, by
// name and not by content.
func studyPrompt(in studyInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n\n`<date>` is %s and `<dir>` is `%s`: the branch is `%s`, and the report is `%s/studies/%s/report.md`.\n",
		in.day, in.dir, in.branch, in.dir, in.day)
	fmt.Fprintf(&b, "\n## What the study walked\n\nThe base's commit `%s` (%s). The walks are on `%s`; read them at `%s`, as `git show %s:<path>`.\n",
		in.sha, adapter.Short(in.base), in.branch, in.ref, in.ref)
	b.WriteString("\n## The journeys\n\nThe expectations each journey was walked against, as the base holds them. The report's rows are keyed by these ids.\n")
	for _, j := range in.p.Journeys {
		fmt.Fprintf(&b, "\n### %s: %s\n\nPersonas: %s.\n\n", j.ID, j.Title, strings.Join(j.Personas, ", "))
		for _, x := range j.Expectations {
			fmt.Fprintf(&b, "- %s [%s] %s\n", x.ID, x.Kind, x.Text)
		}
	}
	b.WriteString("\n## The records\n\nEach walk's record, then each walk's data file:\n\n")
	for _, f := range in.records {
		fmt.Fprintf(&b, "- `%s/studies/%s/walks/%s`\n", in.dir, in.day, f)
	}
	for _, f := range in.data {
		fmt.Fprintf(&b, "- `%s/studies/%s/data/%s`\n", in.dir, in.day, f)
	}
	b.WriteString("\n## Walks that left none\n\n")
	short := false
	for _, j := range in.p.Journeys {
		for _, persona := range j.Personas {
			held := 0
			for _, f := range in.records {
				if strings.HasPrefix(f, j.ID+"."+persona+".") {
					held++
				}
			}
			if held < in.repeats {
				fmt.Fprintf(&b, "- %s %s: %d of %d walks left a record\n", j.ID, persona, held, in.repeats)
				short = true
			}
		}
	}
	if !short {
		b.WriteString("Every walk left a record.\n")
	}
	if len(in.walkErrs) > 0 {
		b.WriteString("\nThis run's walks that ended in error:\n\n")
		for _, w := range in.walkErrs {
			fmt.Fprintf(&b, "- %s\n", w)
		}
	}
	b.WriteString("\n## The last study\n\n")
	if in.last == "" {
		fmt.Fprintf(&b, "There is no earlier study on %s: every row's last study is new.\n", adapter.Short(in.base))
	} else {
		fmt.Fprintf(&b, "`%s`, on the base: read it with `git show %s:%s`.\n", in.last, in.sha, in.last)
	}
	b.WriteString("\n## Filings\n\n")
	if in.filings == 0 {
		b.WriteString("This study is observed (`product.filings` is 0): file nothing. Write each finding with the sentence that would file it, under `## Filed` as not filed.\n")
	} else {
		fmt.Fprintf(&b, "You may file at most %d findings with `factory file \"<sentence>\"`, the most severe first; list the rest under `## Filed` with their sentences.\n", in.filings)
	}
	return b.String()
}

// walkedSHA is the base commit the records under tree at ref name in their
// frontmatter's sha, the one most of them name (the first read on a tie),
// or "" when none names a commit this clone holds.
func walkedSHA(cat *gitcat.Reader, ref, tree string) (string, error) {
	files, err := treeFiles(cat, ref+":"+tree, ".md")
	if err != nil {
		return "", err
	}
	count := map[string]int{}
	best := ""
	for _, f := range files {
		body, err := readBlob(cat, ref+":"+tree+"/"+f)
		if err != nil {
			return "", err
		}
		var front walkFront
		if _, err := items.Frontmatter(body, &front); err != nil || front.SHA == "" {
			continue
		}
		if obj, ok, err := cat.Info(front.SHA); err != nil {
			return "", err
		} else if !ok || obj.Type != "commit" {
			continue
		}
		count[front.SHA]++
		if count[front.SHA] > count[best] {
			best = front.SHA
		}
	}
	return best, nil
}

// treeFiles lists the files under tree whose name ends in suffix, sorted; none
// when the tree is not there.
func treeFiles(cat *gitcat.Reader, tree, suffix string) ([]string, error) {
	es, _, err := cat.Tree(tree)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, en := range es {
		if strings.HasSuffix(en.Name, suffix) && !strings.HasPrefix(en.Mode, "04") {
			out = append(out, en.Name)
		}
	}
	slices.Sort(out)
	return out, nil
}

// lastStudy is the report.md under <dir>/studies/<d>/ at sha with the
// greatest date d before day, or "" when there is none.
func lastStudy(cat *gitcat.Reader, sha, dir, day string) (string, error) {
	es, _, err := cat.Tree(sha + ":" + dir + "/studies")
	if err != nil {
		return "", err
	}
	var days []string
	for _, en := range es {
		if studyDayRe.MatchString(en.Name) && en.Name < day {
			days = append(days, en.Name)
		}
	}
	slices.Sort(days)
	for i := len(days) - 1; i >= 0; i-- {
		path := dir + "/studies/" + days[i] + "/report.md"
		if _, ok, err := cat.Info(sha + ":" + path); err != nil {
			return "", err
		} else if ok {
			return path, nil
		}
	}
	return "", nil
}

// blobAt is the object name rev names, "" when it names none.
func blobAt(root, rev string) string {
	out, err := gitOut(root, "rev-parse", "-q", "--verify", rev)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// pace waits, as factory run does before each session, until the budget
// windows allow a session of step (the run log's median for it) and the
// account's usage allows one; an account usage that cannot be read is
// noted and paced on the run log alone (D-054 §5).
func (r *Runner) pace(ctx context.Context, a *adapter.Adapter, step string) error {
	b := budgetFor(a, r.Environ)
	for {
		if b.HourlyUSD > 0 || b.DailyUSD > 0 {
			entries, err := r.readLog()
			if err != nil {
				return err
			}
			need, _, _, _ := NewMedians(entries, nil).Of("", step)
			if at, why := windowOpen(entries, r.now(), need, b); at.After(r.now()) {
				if err := r.wait(ctx, WaitBudget, why, at); err != nil {
					return err
				}
				continue
			}
		}
		if b.BlockUSD > 0 || b.WeeklyUSD > 0 {
			blocks, err := readUsage(ctx, r.Environ, b.UsageCommand)
			switch {
			case err != nil && ctx.Err() != nil:
				return fmt.Errorf("interrupted while reading the account's usage: %w", ctx.Err())
			case err != nil:
				r.logf("account usage not read (%s); pacing on the run log's budgets", firstLine(err.Error()))
			default:
				now := r.now()
				if at, why := usageOpen(blocks, now, b.BlockUSD, b.WeeklyUSD); at.After(now) {
					if err := r.wait(ctx, WaitUsage, why, at); err != nil {
						return err
					}
					continue
				}
			}
		}
		return nil
	}
}
