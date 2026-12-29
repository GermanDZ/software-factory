package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/product"
	"github.com/GermanDZ/software-factory/internal/release"
	"github.com/GermanDZ/software-factory/internal/tools"
	"github.com/GermanDZ/software-factory/steps"
)

// ErrNoStage is Walk's answer for an adapter with no commands.stage.
var ErrNoStage = errors.New("no stage command is declared: the adapter has no commands.stage")

// NoProductData is the data file of a walk whose adapter declares no
// commands.product_data.
const NoProductData = "No product data command is declared (commands.product_data).\n"

// WalkResult is where a walk's record and the product's data were
// committed, on Branch.
type WalkResult struct {
	Branch, Record, Data string
}

// walkFront is the frontmatter the runner writes over a walk's record,
// from what it ran, never from the session (D-140 §5.4, D-112).
type walkFront struct {
	Journey  string `yaml:"journey"`
	Persona  string `yaml:"persona"`
	Repeat   int    `yaml:"repeat"`
	SHA      string `yaml:"sha"`
	Seed     string `yaml:"seed"`
	Model    string `yaml:"model"`
	Effort   string `yaml:"effort"`
	StepHash string `yaml:"step_hash"`
	Release  string `yaml:"release"`
}

// Walk runs the sf-walk project step once: the adapter's commands.stage in
// an export of the base's tree, outside the checkout, with FACTORY_STAGE an
// empty directory and FACTORY_SEED the journey's seed; one session in that
// directory, as the persona doing the journey; commands.product_data after
// it; and one commit of the session's record, under the runner's
// frontmatter, and the data, pushed to origin's docs/study-<date>
// (T-079, D-144). Whatever the stage started is stopped by process group,
// and both directories removed, when it returns, by any path.
func (r *Runner) Walk(journey, persona string) (WalkResult, error) {
	return r.walk(journey, persona, walkAt{})
}

// walkAt is the day and the base's commit a study fixes for every walk it
// runs, so a study that crosses midnight stays on one branch and every walk
// ran on one commit (T-080). Empty, as factory walk passes it, the walk
// resolves the base itself and takes the day when it commits (D-144 §6).
type walkAt struct {
	Day, SHA string
}

func (r *Runner) walk(journey, persona string, at walkAt) (res WalkResult, err error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return res, err
	}
	e, err := r.Engine()
	if err != nil {
		return res, err
	}
	defer e.Close()
	if e.Adapter.Product == nil {
		return res, ErrNoProduct
	}
	dir := strings.Trim(e.Adapter.Product.Dir, "/")
	base := e.Adapter.Base
	// Everything is read at one commit, so the export, the prompt and the
	// record's sha agree even if origin moves during the walk.
	sha := at.SHA
	if sha == "" {
		out, err := gitOut(r.Root, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
		if err != nil {
			return res, err
		}
		sha = strings.TrimSpace(string(out))
	}
	cat := gitcat.New(r.Root)
	defer cat.Close()
	p, err := product.Load(cat, sha, dir)
	if err != nil {
		return res, err
	}
	var j *product.Journey
	for i := range p.Journeys {
		if p.Journeys[i].ID == journey {
			j = &p.Journeys[i]
		}
	}
	if j == nil {
		return res, fmt.Errorf("journey %s is not under %s/journeys at %s", journey, dir, adapter.Short(base))
	}
	per, ok := p.Personas[persona]
	if !ok {
		return res, fmt.Errorf("persona %s is not under %s/personas at %s", persona, dir, adapter.Short(base))
	}
	if !slices.Contains(j.Personas, persona) {
		return res, fmt.Errorf("journey %s does not name persona %s (it names %s)", journey, persona, strings.Join(j.Personas, ", "))
	}
	stageCmd := strings.TrimSpace(e.Adapter.Commands["stage"])
	if stageCmd == "" {
		return res, ErrNoStage
	}
	personaFile, err := readBlob(cat, sha+":"+per.Path)
	if err != nil {
		return res, err
	}
	journeyFile, err := readBlob(cat, sha+":"+j.Path)
	if err != nil {
		return res, err
	}
	task, err := items.Frontmatter(journeyFile, &struct{}{})
	if err != nil {
		return res, fmt.Errorf("%s: %w", j.Path, err)
	}

	// The stage: two directories apart, outside the checkout, torn down
	// on every path from here on.
	var groups []int
	var dirs []string
	defer func() {
		stopGroups(groups)
		for _, d := range dirs {
			environ.RemoveAll(d)
		}
	}()
	work, err := os.MkdirTemp("", "factory-walk-*")
	if err != nil {
		return res, err
	}
	dirs = append(dirs, work)
	stage, err := os.MkdirTemp("", "factory-walk-stage-*")
	if err != nil {
		return res, err
	}
	dirs = append(dirs, stage)
	if stage, err = filepath.EvalSymlinks(stage); err != nil {
		return res, err
	}
	if err := outsideCheckout(r.Root, work, stage); err != nil {
		return res, err
	}
	src := filepath.Join(work, "src")
	if err := os.Mkdir(src, 0o755); err != nil {
		return res, err
	}
	if err := exportTree(r.Root, sha, src); err != nil {
		return res, err
	}
	vars := []string{"FACTORY_STAGE=" + stage, "FACTORY_SEED=" + j.Seed}
	code, staged, err := r.walkShell(stageCmd, src, filepath.Join(work, "stage.log"), vars, &groups)
	if err != nil {
		return res, err
	}
	if code != 0 {
		return res, fmt.Errorf("commands.stage exited %d:\n%s", code, staged)
	}

	st, err := steps.Get("walk")
	if err != nil {
		return res, err
	}
	st.Model, st.Effort = e.Adapter.ModelFor(st.Step, st.Model, st.Effort)
	record := filepath.Join(stage, "record.md")
	prompt, err := walkPrompt(brief.Ctx(e, ""), st, personaFile, j.Title, task, staged, record)
	if err != nil {
		return res, err
	}
	start := time.Now()
	r.logf("walk %s %s in %s", journey, persona, stage)
	sess, runErr := r.claudeWith(e.Adapter, stage, st, prompt, "", "walk", sessionOpts{pushURL: stageOrigin(stage)})
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.fromStream(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("walk: the session ended: %v", runErr)
	}
	stuck := func(err error) (WalkResult, error) {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+err.Error())
		r.record(entry)
		return WalkResult{}, fmt.Errorf("walk %s %s: %w", journey, persona, err)
	}
	body, rerr := os.ReadFile(record)
	if rerr != nil || strings.TrimSpace(string(body)) == "" {
		return stuck(fmt.Errorf("no record at %s", record))
	}

	data := []byte(NoProductData)
	if line := strings.TrimSpace(e.Adapter.Commands["product_data"]); line != "" {
		code, got, err := r.walkShell(line, src, filepath.Join(work, "data.log"), vars, &groups)
		switch {
		case err != nil:
			data = []byte(fmt.Sprintf("factory: commands.product_data did not run: %v\n", err))
		case code != 0:
			data = []byte(fmt.Sprintf("factory: commands.product_data exited %d\n\n%s", code, got))
		default:
			data = []byte(got)
		}
	}

	front := walkFront{Journey: journey, Persona: persona, SHA: sha, Seed: j.Seed, Model: st.Model, Effort: st.Effort, StepHash: st.Hash, Release: release.String()}
	day := at.Day
	if day == "" {
		day = r.now().Format("2006-01-02")
	}
	res, err = r.commitWalk(&entry, cat, base, dir, day, front, body, data)
	if err != nil {
		return stuck(err)
	}
	entry.Outcome, entry.Reached = "advanced", "walk"
	r.record(entry)
	r.logf("%s and %s on %s ($%.2f, %d turns)", res.Record, res.Data, res.Branch, entry.CostUSD, entry.Turns)
	return res, nil
}

// stageOrigin is the bare origin a stage command left at <stage>/origin.git
// (docs/process.md's Seeds), where the walk's session pushes, or empty when
// it left none: the session's lock then keeps its push URL at nothing
// (T-095).
func stageOrigin(stage string) string {
	origin := filepath.Join(stage, "origin.git")
	if fi, err := os.Lstat(origin); err != nil || !fi.IsDir() {
		return ""
	}
	return origin
}

// commitWalk writes the record and the data under
// <dir>/studies/<day>/ at the next free repeat of the pair on origin's
// docs/study-<day> (or the base when it has none), commits them in one
// commit with no worktree and pushes it. A refused push is renumbered and
// tried once more; then the record is kept under the run log's walks/.
func (r *Runner) commitWalk(entry *Entry, cat *gitcat.Reader, base, dir, day string, front walkFront, record, data []byte) (WalkResult, error) {
	remote, _, err := tools.BaseRemote(base)
	if err != nil {
		return WalkResult{}, err
	}
	branch := "docs/study-" + day
	res := WalkResult{Branch: branch}
	var last error
	for try := 0; try < 2; try++ {
		if _, err := gitOut(r.Root, "fetch", "-q", remote); err != nil {
			return res, err
		}
		start := front.SHA
		ref := "refs/remotes/" + remote + "/" + branch
		if _, err := gitOut(r.Root, "rev-parse", "-q", "--verify", ref+"^{commit}"); err == nil {
			start = ref
		}
		n, err := nextRepeat(cat, start, dir, day, front.Journey, front.Persona)
		if err != nil {
			return res, err
		}
		front.Repeat = n
		fm, err := yaml.Marshal(front)
		if err != nil {
			return res, err
		}
		name := fmt.Sprintf("%s.%s.%d", front.Journey, front.Persona, n)
		res.Record = fmt.Sprintf("%s/studies/%s/walks/%s.md", dir, day, name)
		res.Data = fmt.Sprintf("%s/studies/%s/data/%s.txt", dir, day, name)
		file := append(append(append([]byte("---\n"), fm...), "---\n\n"...), record...)
		commit, err := tools.CommitOnRef(r.Root, start, []tools.FileEdit{{Path: res.Record, Body: file}, {Path: res.Data, Body: data}}, fmt.Sprintf("docs(study-%s): walk %s %s %d", day, front.Journey, front.Persona, n))
		if err != nil {
			return res, err
		}
		if last = r.toolFunc(entry, "push", func(out io.Writer) error {
			if err := tools.PushSHA(r.Root, remote, commit, branch); err != nil {
				return err
			}
			fmt.Fprintf(out, "push: %s to %s\n", commit[:min(12, len(commit))], branch)
			return nil
		}); last == nil {
			return res, nil
		}
	}
	kept := "the run log's walks/ could not be written"
	if p, err := r.LogPath(); err == nil {
		d := filepath.Join(filepath.Dir(p), "walks")
		if os.MkdirAll(d, 0o755) == nil {
			// A file of its own: two refused walks of a pair keep two.
			if f, err := os.CreateTemp(d, fmt.Sprintf("%s.%s.%s.%d-*.md", day, front.Journey, front.Persona, front.Repeat)); err == nil {
				_, werr := f.Write(record)
				if cerr := f.Close(); werr == nil && cerr == nil {
					kept = "the record is kept at " + f.Name()
				}
			}
		}
	}
	return res, fmt.Errorf("%w; %s", last, kept)
}

// nextRepeat is one more than the highest repeat of journey.persona under
// <dir>/studies/<day>/walks/ at ref, 1 when none.
func nextRepeat(cat *gitcat.Reader, ref, dir, day, journey, persona string) (int, error) {
	es, _, err := cat.Tree(ref + ":" + dir + "/studies/" + day + "/walks")
	if err != nil {
		return 0, err
	}
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(journey+"."+persona+".") + `(\d+)\.md$`)
	n := 0
	for _, en := range es {
		if m := re.FindStringSubmatch(en.Name); m != nil {
			if k, err := strconv.Atoi(m[1]); err == nil && k > n {
				n = k
			}
		}
	}
	return n + 1, nil
}

// walkPrompt is the walk's whole prompt: the step and its judgment, then
// the persona's file, the journey's title and the body after its
// frontmatter (never its expectations), the stage's output and the
// record's path. No read_first and no commands: those are how the product
// is made, not the product (D-140 §5.3).
func walkPrompt(c steps.Ctx, st steps.Step, persona []byte, title string, task []byte, staged, record string) (string, error) {
	c.StepHash, c.Release, c.Model, c.Effort = st.Hash, release.String(), st.Model, st.Effort
	body, err := st.Render(c)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s## The step\n\n%s\n\n## What good looks like\n\n", st.Skill, brief.TurnEnds, body)
	for _, j := range st.Judgment {
		fmt.Fprintf(&b, "- %s\n", j)
	}
	fmt.Fprintf(&b, "\n## Who you are\n\n%s\n\n## What you came to do\n\n%s\n\n%s\n\n## How to reach the product\n\n%s\n\n## Your record\n\nWrite it to `%s`.\n",
		brief.Fence(persona), title, brief.Fence([]byte(strings.TrimSpace(string(task))+"\n")), brief.Fence([]byte(staged)), record)
	return b.String(), nil
}

// walkShell runs line with /bin/sh -c in dir, as the operator, with vars
// added, in a process group of its own whose id it appends to groups, its
// output to the file at log: a file, not a pipe, so a child it leaves
// running holds nothing the runner waits on. It returns the exit code and
// the output.
func (r *Runner) walkShell(line, dir, log string, vars []string, groups *[]int) (int, string, error) {
	f, err := os.Create(log)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, f, f
	cmd.Env = append(slices.Clone(environ.Of(r.Environ)), vars...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return 0, "", err
	}
	*groups = append(*groups, cmd.Process.Pid)
	werr := cmd.Wait()
	out, err := os.ReadFile(log)
	if err != nil {
		return 0, "", err
	}
	var exit *exec.ExitError
	switch {
	case werr == nil:
		return 0, string(out), nil
	case errors.As(werr, &exit):
		code := exit.ExitCode()
		if code < 0 {
			code = 1
		}
		return code, string(out), nil
	}
	return 0, string(out), werr
}

// stopGroups signals each process group: SIGTERM, up to two seconds for it
// to go, then SIGKILL.
func stopGroups(groups []int) {
	for _, g := range groups {
		if syscall.Kill(-g, syscall.SIGTERM) != nil {
			continue // the group is empty
		}
		for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			if syscall.Kill(-g, 0) != nil {
				break
			}
		}
		_ = syscall.Kill(-g, syscall.SIGKILL)
	}
}

// outsideCheckout refuses a directory inside root, as TMPDIR could put it.
func outsideCheckout(root string, dirs ...string) error {
	rr, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		dd, err := filepath.EvalSymlinks(d)
		if err != nil {
			return err
		}
		if rel, err := filepath.Rel(rr, dd); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			return fmt.Errorf("the walk's directory %s is inside the checkout %s: set TMPDIR elsewhere", dd, rr)
		}
	}
	return nil
}

// exportTree writes sha's tree into dir, with no .git pointing back.
func exportTree(root, sha, dir string) error {
	cmd := exec.Command("/bin/sh", "-c", `git archive --format=tar "$1" | tar -xf - -C "$2"`, "sh", sha, dir)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("export of %s: %w: %s", sha, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func readBlob(cat *gitcat.Reader, name string) ([]byte, error) {
	obj, ok, err := cat.Read(name)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%s: not found", name)
	}
	return obj.Body, nil
}
