package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// Count is a held-out kind's passed of total.
type Count struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

func (c *Count) String() string {
	if c == nil {
		return "-"
	}
	return fmt.Sprintf("%d/%d", c.Passed, c.Total)
}

// Failing is what did not pass: a criterion, or a bug's test (with its file
// and the bug's id), and why: fail (a skip too), build (its package did not
// compile) or missing (no result for it).
type Failing struct {
	Kind      string `json:"kind"`
	Criterion string `json:"criterion,omitempty"`
	Test      string `json:"test,omitempty"`
	File      string `json:"file,omitempty"`
	Bug       string `json:"bug,omitempty"`
	Cause     string `json:"cause"`
}

// Score is what the checks and the bugs' tests said of one tree.
type Score struct {
	Criteria, Bug Count
	Failing       []Failing
	Err           error
}

// heldTest is one top-level test of a bug's fix, and its file.
type heldTest struct{ name, file string }

// tree checks rev, pushed from the repository from, out in <dir>/score.
func (r *run) tree(from, rev, dir string) (sd string, err error) {
	sd = filepath.Join(dir, "score")
	env := r.environ()
	for _, args := range [][]string{
		{"init", "-q", "-b", "replay-unborn", sd},
		{"-C", from, "-c", "core.hooksPath=/dev/null", "push", "-q", "--no-tags", sd, rev + ":refs/heads/score"},
		{"-C", sd, "checkout", "-q", "score"},
	} {
		if out, err := environ.Command(env, "git", args...).CombinedOutput(); err != nil {
			return "", fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	return sd, nil
}

// score scores rev of the repository from, in rounds: the checks of the
// case's criteria, then each bug's files, so a bug's test that cannot compile
// before its fix does not take another's with it. The tree is put back after
// each round.
func (r *run) score(c replaycase.Case, from, rev, dir string) Score {
	var s Score
	sd, err := r.tree(from, rev, dir)
	if err != nil {
		s.Err = err
		return s
	}
	env := r.environ()
	parent := c.Merge + "^1"
	if p, err := replaycase.Git(r.src, "rev-parse", parent); err == nil {
		parent = p
	}
	var added []string
	if out, err := replaycase.Git(sd, "diff", "--no-renames", "--name-only", "--diff-filter=A", parent, "HEAD"); err == nil {
		added = strings.Split(out, "\n")
	}
	rounds := []func() error{func() error { _, err := r.scoreChecks(&s, c, sd); return err }}
	for _, b := range c.Bugs {
		if !leftOut(b) {
			rounds = append(rounds, func() error { return r.scoreBug(&s, c.Item, sd, b, added) })
		}
	}
	for _, round := range rounds {
		err := round()
		if out, rerr := environ.Command(env, "git", "-C", sd, "reset", "-q", "--hard").CombinedOutput(); rerr != nil && err == nil {
			err = fmt.Errorf("git reset: %v\n%s", rerr, out)
		}
		if out, cerr := environ.Command(env, "git", "-C", sd, "clean", "-fdq").CombinedOutput(); cerr != nil && err == nil {
			err = fmt.Errorf("git clean: %v\n%s", cerr, out)
		}
		if err != nil {
			s.Err = err
			return s
		}
	}
	return s
}

// checksPkg is where a case's check file runs: a package of its own under
// cmd/factory, so it may use the tree's internal test helpers and no name in
// the build's test files can clash with one of its own.
const checksPkg = "cmd/factory/replaychecks"

// scoreChecks runs the case's check file in the tree sd, counts its criteria
// into s and returns what go test printed.
func (r *run) scoreChecks(s *Score, c replaycase.Case, sd string) (string, error) {
	acs, err := c.Checked()
	if err != nil || len(acs) == 0 {
		return "", err
	}
	pkg := filepath.Join(sd, filepath.FromSlash(checksPkg))
	if err := os.RemoveAll(pkg); err != nil {
		return "", err
	}
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(pkg, strings.TrimSuffix(replaycase.CheckFile, ".txt")), []byte(c.Check), 0o644); err != nil {
		return "", err
	}
	var names []string
	for _, ac := range acs {
		names = append(names, "TestAC"+strings.TrimPrefix(ac, "AC-"))
	}
	causes, out := r.goTest(sd, checksPkg, names)
	for i, ac := range acs {
		s.Criteria.Total++
		if causes[i] == "" {
			s.Criteria.Passed++
			continue
		}
		s.Failing = append(s.Failing, Failing{Kind: "criterion", Criterion: ac, Cause: causes[i]})
	}
	return out, nil
}

// goTest runs the named top-level tests of one package of the tree sd. It
// returns, for each, "" when it passed or why it did not, and what the
// commands printed. A test that panics or hangs ends the process, and the
// others with it: each left with no result is run again alone.
func (r *run) goTest(sd, pkg string, names []string) (causes []string, printed string) {
	causes, printed = r.goTestOnce(sd, pkg, names)
	if len(names) == 1 {
		return causes, printed
	}
	for i, n := range names {
		if causes[i] == "missing" {
			alone, out := r.goTestOnce(sd, pkg, []string{n})
			causes[i], printed = alone[0], printed+out
		}
	}
	return causes, printed
}

// goTestOnce is goTest's one run of go test.
func (r *run) goTestOnce(sd, pkg string, names []string) (causes []string, printed string) {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = regexp.QuoteMeta(n)
	}
	cmd := environ.Command(r.environ(), "go", "test", "-json", "-count=1", "-run", "^("+strings.Join(quoted, "|")+")$", "./"+pkg)
	cmd.Dir = sd
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output()
	result, printed, ran := readJSON(out)
	for _, n := range names {
		cause := ""
		switch a := result[n]; {
		case a == "pass":
		case a != "":
			cause = "fail"
		case !ran:
			cause = "build"
		default:
			cause = "missing"
		}
		causes = append(causes, cause)
	}
	return causes, printed + stderr.String()
}

// leftOut says whether a bug's tests are counted, not scored: its pin says
// no result can compile them.
func leftOut(b replaycase.Bug) bool { return strings.TrimSpace(b.LeftOut) != "" }

// scoreBug writes a bug's test files into the score tree sd as its merge left
// them, removes a result test file that redeclares one of their names, runs
// them a package at a time and counts them into s.
func (r *run) scoreBug(s *Score, item, sd string, b replaycase.Bug, added []string) error {
	byPkg := map[string][]heldTest{}
	declared := map[string]map[string]bool{} // package dir: names the held-out files declare
	heldPath := map[string]bool{}
	for _, file := range b.Tests {
		body, err := replaycase.Git(r.src, "show", b.Merge+":"+file)
		if err != nil {
			return err
		}
		body += "\n"
		heldPath[file] = true
		to := filepath.Join(sd, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, []byte(body), 0o644); err != nil {
			return err
		}
		names, tests := decls(file, body)
		pkg := path.Dir(file)
		if declared[pkg] == nil {
			declared[pkg] = map[string]bool{}
		}
		for _, n := range names {
			declared[pkg][n] = true
		}
		for _, t := range tests {
			byPkg[pkg] = append(byPkg[pkg], heldTest{t, file})
		}
	}
	// A test file the result added that redeclares a held-out name would
	// stop the package compiling for a reason that is not the build's.
	for _, f := range added {
		if f == "" || heldPath[f] || !strings.HasSuffix(f, "_test.go") || declared[path.Dir(f)] == nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(sd, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		names, _ := decls(f, string(b))
		for _, n := range names {
			if declared[path.Dir(f)][n] {
				r.logf("%s: removing %s, which redeclares the held-out %s", item, f, n)
				os.Remove(filepath.Join(sd, filepath.FromSlash(f)))
				break
			}
		}
	}
	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		tests := byPkg[pkg]
		var names []string
		for _, t := range tests {
			names = append(names, t.name)
		}
		causes, _ := r.goTest(sd, pkg, names)
		for i, t := range tests {
			s.Bug.Total++
			if causes[i] == "" {
				s.Bug.Passed++
				continue
			}
			s.Failing = append(s.Failing, Failing{Kind: "bug", Test: t.name, File: t.file, Bug: b.Item, Cause: causes[i]})
		}
	}
	return nil
}

// decls reads a Go file's top-level names and its top-level tests.
func decls(name, body string) (names, tests []string) {
	f, err := parser.ParseFile(token.NewFileSet(), name, body, parser.SkipObjectResolution)
	if err != nil {
		return nil, nil
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil {
				continue
			}
			names = append(names, d.Name.Name)
			if strings.HasPrefix(d.Name.Name, "Test") && d.Name.Name != "TestMain" {
				tests = append(tests, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				switch sp := sp.(type) {
				case *ast.TypeSpec:
					names = append(names, sp.Name.Name)
				case *ast.ValueSpec:
					for _, n := range sp.Names {
						if n.Name != "_" {
							names = append(names, n.Name)
						}
					}
				}
			}
		}
	}
	return names, tests
}

// readJSON reads go test -json: each top-level test's last action, what was
// printed, and whether any test ran at all (none: the package did not build).
func readJSON(out []byte) (res map[string]string, printed string, ran bool) {
	res = map[string]string{}
	var text strings.Builder
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var e struct{ Action, Test, Output string }
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		text.WriteString(e.Output)
		if e.Test == "" {
			continue
		}
		ran = true
		if strings.Contains(e.Test, "/") {
			continue
		}
		switch e.Action {
		case "pass", "fail", "skip":
			res[e.Test] = e.Action
		}
	}
	return res, text.String(), ran
}
