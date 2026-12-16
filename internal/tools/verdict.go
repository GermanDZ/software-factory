package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/release"
	"github.com/GermanDZ/software-factory/internal/state"
	"gopkg.in/yaml.v3"
)

// verdict is the built-in verdict <ID> [tests] [--answer <file>] (T-112,
// D-007's tool table): it writes the tests judge's verdict file from the
// judge's answer, a JSON file, with the frontmatter the engine supplies
// (sha, step_hash, release, model, effort), and commits it in the item's
// own worktree. It pushes nothing; a step's after list pushes. It checks
// the answer's form, never its judgment (D-001).
type verdict struct{}

func (verdict) Name() string   { return "verdict" }
func (verdict) Source() Source { return BuiltIn }

func (verdict) Args() Args {
	return Args{Check: checkVerdict, Known: true, State: true, Usage: "<ID> [tests] [--answer <file>]",
		Summary: "writes the tests judge's verdict from its JSON answer (judgments/tests.answer.json, removed once read) and commits it in the item's worktree; pushes nothing"}
}

// verdictJudge is the one judge the tool writes for; the others write
// their own files until their items move them (T-112's scope).
const verdictJudge = "tests"

// verdictStep is the judge step whose verdict the tool writes.
const verdictStep = "judge-tests"

// answerFlag names an answer file other than the default.
const answerFlag = "--answer"

// verdictArgs are verdict's arguments, parsed.
type verdictArgs struct{ id, judge, answer string }

func parseVerdictArgs(args []string) (verdictArgs, error) {
	var v verdictArgs
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == answerFlag {
			if i+1 >= len(args) || args[i+1] == "" {
				return v, errors.New("--answer takes a file")
			}
			if v.answer != "" {
				return v, errors.New("--answer given twice")
			}
			v.answer = args[i+1]
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	if len(rest) < 1 || len(rest) > 2 {
		return v, errors.New("verdict takes an item id and, optionally, the judge")
	}
	v.id, v.judge = rest[0], verdictJudge
	if !IDRe.MatchString(v.id) {
		return v, fmt.Errorf("%q is not a work item id (want e.g. T-12)", v.id)
	}
	if len(rest) == 2 {
		v.judge = rest[1]
	}
	if v.judge != verdictJudge {
		return v, fmt.Errorf("verdict writes the tests judge's verdict only, not yet %q's: the other judges write their own until an item moves them (T-112)", v.judge)
	}
	return v, nil
}

func checkVerdict(args []string) (string, error) {
	v, err := parseVerdictArgs(args)
	return v.id, err
}

// Answer is the judge's answer: its verdict, the body above the findings
// (the criteria table and the rest, no list lines), and its findings.
type Answer struct {
	Verdict  string    `json:"verdict"`
	Body     string    `json:"body"`
	Findings []Finding `json:"findings"`
}

// Finding is one finding of an answer: a severity and its text.
type Finding struct {
	Severity string `json:"severity"`
	Text     string `json:"text"`
}

// AnswerPath is where the judge leaves its answer for the tool, relative
// to the worktree.
func AnswerPath(itemsDir, id string) string {
	return path.Join(itemsDir, id, "judgments", "tests.answer.json")
}

// ParseAnswer reads an answer and says what is wrong with its form: JSON
// that does not parse or has an unknown key, a verdict other than pass or
// fail, a severity other than Important, Nit or Pre-existing, an empty
// finding, or a body line the engine would read as a finding. Severities
// come back in their canonical case.
func ParseAnswer(b []byte) (Answer, error) {
	var a Answer
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&a); err != nil {
		return a, fmt.Errorf("the answer is not the JSON verdict wants: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return a, errors.New("the answer holds more than one JSON value")
	}
	switch a.Verdict {
	case "pass", "fail":
	case "":
		return a, errors.New("the answer has no verdict (want pass or fail)")
	default:
		return a, fmt.Errorf("the answer's verdict is %q (want pass or fail)", a.Verdict)
	}
	for i, f := range a.Findings {
		sev, ok := canonicalSeverity(f.Severity)
		if !ok {
			return a, fmt.Errorf("finding %d has the severity %q (want Important, Nit or Pre-existing)", i+1, f.Severity)
		}
		a.Findings[i].Severity = sev
		if len(strings.Fields(f.Text)) == 0 {
			return a, fmt.Errorf("finding %d has no text", i+1)
		}
	}
	for n, l := range strings.Split(a.Body, "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
			return a, fmt.Errorf("body line %d starts with %q, which the engine reads as a finding: put findings in findings, and the rest in a table or prose", n+1, t[:2])
		}
	}
	return a, nil
}

func canonicalSeverity(s string) (string, bool) {
	for _, c := range []string{state.Important, state.Nit, state.PreExisting} {
		if strings.EqualFold(strings.TrimSpace(s), c) {
			return c, true
		}
	}
	return "", false
}

// verdictFront is the verdict file's frontmatter, in the order the judge
// step has always written it (D-017 §1, D-112).
type verdictFront struct {
	Judge    string `yaml:"judge"`
	Verdict  string `yaml:"verdict"`
	SHA      string `yaml:"sha"`
	StepHash string `yaml:"step_hash"`
	Release  string `yaml:"release"`
	Model    string `yaml:"model"`
	Effort   string `yaml:"effort"`
}

// RenderVerdict is the verdict file for an answer judged at sha: the
// frontmatter, the body, then ## Findings with one "- <Severity>: <text>"
// line per finding, each text on one line, or "- no findings".
func RenderVerdict(front verdictFront, a Answer) ([]byte, error) {
	fm, err := yaml.Marshal(front)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	b.Write(fm)
	b.WriteString("---\n\n")
	if body := strings.TrimSpace(a.Body); body != "" {
		b.WriteString(body)
		b.WriteString("\n\n")
	}
	b.WriteString("## Findings\n\n")
	if len(a.Findings) == 0 {
		b.WriteString("- no findings\n")
	}
	for _, f := range a.Findings {
		fmt.Fprintf(&b, "- %s: %s\n", f.Severity, strings.Join(strings.Fields(f.Text), " "))
	}
	return b.Bytes(), nil
}

// Run reads the answer, removes it when it is the default file (whether it
// writes or refuses, so no untracked file is left for evidence or the
// gate, BUG-035), checks it, writes the verdict and commits it alone.
// With no answer and the item no longer built, a verdict already holds
// (one the judge committed by hand): it says so and writes nothing.
func (verdict) Run(env Env) error {
	v, err := parseVerdictArgs(env.Args)
	if err != nil {
		return err
	}
	id := env.Vars.ID
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	a := env.Engine.Adapter
	answerRel := AnswerPath(a.ItemsDir, id)
	file := v.answer
	if file == "" {
		file = filepath.Join(wt, filepath.FromSlash(answerRel))
	} else if !filepath.IsAbs(file) {
		file = filepath.Join(env.Here, file)
	}
	raw, err := os.ReadFile(file)
	if v.answer == "" && err == nil {
		if rmErr := os.Remove(file); rmErr != nil {
			return rmErr
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		if v.answer == "" && env.State.State != state.Built {
			_, err := fmt.Fprintf(env.Stdout, "verdict: no answer at %s and %s reads %s, not built; nothing written\n", answerRel, id, env.State.State)
			return err
		}
		return fmt.Errorf("no answer at %s: the judge writes its answer there (verdict, body, findings)", file)
	}
	if err != nil {
		return err
	}
	ans, err := ParseAnswer(raw)
	if err != nil {
		return err
	}
	if err := trackedClean(wt, answerRel); err != nil {
		return err
	}
	sha, err := git(wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if env.Step == nil {
		return errors.New("verdict needs the step library (Env.Step), which this caller did not give")
	}
	st, err := env.Step(verdictStep)
	if err != nil {
		return err
	}
	model, effort := a.ModelFor(verdictStep, st.Model, st.Effort)
	out, err := RenderVerdict(verdictFront{
		Judge: verdictJudge, Verdict: ans.Verdict, SHA: strings.TrimSpace(string(sha)),
		StepHash: st.Hash, Release: release.String(), Model: model, Effort: effort,
	}, ans)
	if err != nil {
		return err
	}
	rel := path.Join(a.ItemsDir, id, "judgments", "tests.md")
	p := filepath.Join(wt, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, out, 0o644); err != nil {
		return err
	}
	paths := []string{rel}
	// An answer the session staged leaves the index; one it committed
	// leaves the tree with the verdict's commit. A path HEAD lacks cannot
	// be named to git commit.
	if _, err := git(wt, "ls-files", "--error-unmatch", "--", answerRel); err == nil {
		if _, err := git(wt, "rm", "--quiet", "--cached", "--ignore-unmatch", "--", answerRel); err != nil {
			return err
		}
		if _, err := git(wt, "cat-file", "-e", "HEAD:"+answerRel); err == nil {
			paths = append(paths, answerRel)
		}
	}
	if err := commitVerdict(wt, rel, id, paths); err != nil {
		undoVerdict(wt, rel)
		return err
	}
	_, err = fmt.Fprintf(env.Stdout, "verdict: %s %s at %s, committed in %s; not pushed\n", id, ans.Verdict, strings.TrimSpace(string(sha))[:12], wt)
	return err
}

// commitVerdict stages the verdict and commits paths. It runs no hook:
// the judge session before it could have written one into the shared
// .git, and the tool runs with the operator's environment (as push does).
func commitVerdict(wt, rel, id string, paths []string) error {
	if _, err := git(wt, "add", "--", rel); err != nil {
		return err
	}
	_, err := git(wt, append([]string{"-c", "core.hooksPath=/dev/null", "commit", "--quiet", "--no-verify", "-m", "docs(" + id + "): tests judged", "--"}, paths...)...)
	return err
}

// undoVerdict puts the verdict's path back as HEAD has it after a failed
// commit, so a retry does not find it as an uncommitted change.
func undoVerdict(wt, rel string) {
	_, _ = git(wt, "reset", "--quiet", "--", rel)
	if _, err := git(wt, "cat-file", "-e", "HEAD:"+rel); err == nil {
		_, _ = git(wt, "checkout", "--", rel)
		return
	}
	_ = os.Remove(filepath.Join(wt, filepath.FromSlash(rel)))
}

// trackedClean refuses a worktree whose tracked files have uncommitted
// changes, the answer's own path aside: the verdict's sha would not be
// what the judge read.
func trackedClean(wt, answerRel string) error {
	out, err := git(wt, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return err
	}
	var dirty []string
	for _, l := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if l == "" || (len(l) > 3 && l[3:] == answerRel) {
			continue
		}
		dirty = append(dirty, l)
	}
	if len(dirty) > 0 {
		return fmt.Errorf("%s has uncommitted changes to tracked files, so its head is not what the judge read; commit or discard them first:\n%s", wt, strings.Join(dirty, "\n"))
	}
	return nil
}
