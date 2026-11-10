package tools

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// evidence is the built-in evidence <ID> (D-007 §1, D-021 §3): one row per
// AC-n of the item as its branch's head holds it, the tests that name it by
// file:line, and the result of the adapter's test command run on them. It
// prints the table; it records nothing and grades nothing. It exits 1 when
// a row is not pass, after the whole table.
type evidence struct{}

func (evidence) Name() string   { return "evidence" }
func (evidence) Source() Source { return BuiltIn }

func (evidence) Run(env Env) error {
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	if err := dirtyTracked(wt); err != nil {
		return err
	}
	ev, err := collectEvidence(env, wt)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprint(env.Stdout, ev.Markdown()); err != nil {
		return err
	}
	if n := ev.NotPassing(); n > 0 {
		return fmt.Errorf("%d of %d criteria are not pass at %s", n, len(ev.Rows), ev.SHA[:7])
	}
	return nil
}

// Evidence is the table for one item at one commit.
type Evidence struct {
	ID, SHA, Command string
	Title            string // the item's title at SHA
	Rows             []EvidenceRow
}

// EvidenceRow is one criterion: its line in the item, the tests naming it
// as file:line, and the result: pass, fail, none (no test names it) or
// not run (…).
type EvidenceRow struct {
	Criterion string
	Tests     []string
	Result    string
}

// NotPassing is the number of rows whose result is not pass.
func (e Evidence) NotPassing() int {
	n := 0
	for _, r := range e.Rows {
		if r.Result != "pass" {
			n++
		}
	}
	return n
}

// Table is the markdown table, with pipes in criterion text escaped.
func (e Evidence) Table() string {
	var b strings.Builder
	b.WriteString("| Criterion | Test | Result |\n|---|---|---|\n")
	for _, r := range e.Rows {
		test := "none"
		if len(r.Tests) > 0 {
			cells := make([]string, len(r.Tests))
			for i, t := range r.Tests {
				cells[i] = "`" + strings.ReplaceAll(t, "`", "'") + "`"
			}
			test = strings.Join(cells, "<br>")
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", cell(r.Criterion), cell(test), r.Result)
	}
	return b.String()
}

// Markdown is the line naming the item, the commit and the command, then
// the table.
func (e Evidence) Markdown() string {
	cmd := e.Command
	if cmd == "" {
		cmd = "no test command"
	}
	return fmt.Sprintf("Evidence for %s at %s (`%s`):\n\n%s", e.ID, e.SHA[:7], cmd, e.Table())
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
	raw, err := git(wt, "show", sha+":"+path.Join(a.ItemsDir, id+".md"))
	if err != nil {
		return Evidence{}, err
	}
	it, err := items.Parse(raw)
	if err != nil {
		return Evidence{}, fmt.Errorf("%s at %s: %w", id, sha[:7], err)
	}
	ev := Evidence{ID: id, SHA: sha, Title: it.Title, Command: strings.TrimSpace(a.Commands["test"])}
	ran := map[string]bool{} // expanded line → passed
	run := func(line string) bool {
		if ok, done := ran[line]; done {
			return ok
		}
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = wt
		cmd.Env = childEnv(env)
		cmd.Stdout, cmd.Stderr = env.Stderr, env.Stderr
		ran[line] = cmd.Run() == nil
		return ran[line]
	}
	for _, text := range it.Acceptance {
		m := acRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		row := EvidenceRow{Criterion: strings.TrimSpace(text)}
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
	}
	return ev, nil
}

var acRe = items.ACRe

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
