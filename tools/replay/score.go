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

// Failing is a held-out test that did not pass: own or bug (with the bug's
// id), and why: fail, build (its package did not compile) or missing (no
// result for it).
type Failing struct {
	Test  string `json:"test"`
	File  string `json:"file"`
	Kind  string `json:"kind"`
	Bug   string `json:"bug,omitempty"`
	Cause string `json:"cause"`
}

// Score is what the held-out tests said of one tree.
type Score struct {
	Own, Bug Count
	Failing  []Failing
	Err      error
}

// heldTest is one held-out top-level test.
type heldTest struct{ name, file, kind, bug string }

// heldFile is one held-out file: where it is, the commit it is read at,
// own or bug, and the bug's id.
type heldFile struct{ file, at, kind, bug string }

// score scores rev, pushed from the repository from into <dir>/score, in
// rounds: the case's own files, then each bug's files, so a bug's test that
// cannot compile before its fix does not take the own tests of its package
// with it. In each round the round's held-out files are written at their
// paths as their merges left them, a result test file that redeclares a
// held-out name is removed, go test -json runs per package on the round's
// tests alone (decision §4), and the tree is put back.
func (r *run) score(c replaycase.Case, from, rev, dir string) Score {
	var s Score
	sd := filepath.Join(dir, "score")
	env := r.environ()
	for _, args := range [][]string{
		{"init", "-q", "-b", "replay-unborn", sd},
		{"-C", from, "-c", "core.hooksPath=/dev/null", "push", "-q", "--no-tags", sd, rev + ":refs/heads/score"},
		{"-C", sd, "checkout", "-q", "score"},
	} {
		if out, err := environ.Command(env, "git", args...).CombinedOutput(); err != nil {
			s.Err = fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
			return s
		}
	}
	parent := c.Merge + "^1"
	if p, err := replaycase.Git(r.src, "rev-parse", parent); err == nil {
		parent = p
	}
	var added []string
	if out, err := replaycase.Git(sd, "diff", "--no-renames", "--name-only", "--diff-filter=A", parent, "HEAD"); err == nil {
		added = strings.Split(out, "\n")
	}
	var rounds [][]heldFile
	var own []heldFile
	for _, p := range c.Own {
		own = append(own, heldFile{p, c.Merge, "own", ""})
	}
	rounds = append(rounds, own)
	for _, b := range c.Bugs {
		var round []heldFile
		for _, p := range b.Tests {
			round = append(round, heldFile{p, b.Merge, "bug", b.Item})
		}
		if len(round) > 0 {
			rounds = append(rounds, round)
		}
	}
	for _, round := range rounds {
		err := r.scoreRound(&s, c.Item, sd, round, added)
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

// scoreRound writes one round's held-out files into the score tree sd and
// counts their tests into s.
func (r *run) scoreRound(s *Score, item, sd string, files []heldFile, added []string) error {
	byPkg := map[string][]heldTest{}
	declared := map[string]map[string]bool{} // package dir: names the held-out files declare
	heldPath := map[string]bool{}
	for _, h := range files {
		body, err := replaycase.Git(r.src, "show", h.at+":"+h.file)
		if err != nil {
			return err
		}
		body += "\n"
		heldPath[h.file] = true
		to := filepath.Join(sd, filepath.FromSlash(h.file))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, []byte(body), 0o644); err != nil {
			return err
		}
		names, tests := decls(h.file, body)
		pkg := path.Dir(h.file)
		if declared[pkg] == nil {
			declared[pkg] = map[string]bool{}
		}
		for _, n := range names {
			declared[pkg][n] = true
		}
		for _, t := range tests {
			byPkg[pkg] = append(byPkg[pkg], heldTest{name: t, file: h.file, kind: h.kind, bug: h.bug})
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
			names = append(names, regexp.QuoteMeta(t.name))
		}
		cmd := environ.Command(r.environ(), "go", "test", "-json", "-count=1", "-run", "^("+strings.Join(names, "|")+")$", "./"+pkg)
		cmd.Dir = sd
		out, _ := cmd.Output()
		result, ran := readJSON(out)
		for _, t := range tests {
			cnt := &s.Own
			if t.kind == "bug" {
				cnt = &s.Bug
			}
			cnt.Total++
			cause := ""
			switch a := result[t.name]; {
			case a == "pass":
				cnt.Passed++
				continue
			case a != "":
				cause = "fail"
			case !ran:
				cause = "build"
			default:
				cause = "missing"
			}
			s.Failing = append(s.Failing, Failing{Test: t.name, File: t.file, Kind: t.kind, Bug: t.bug, Cause: cause})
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

// readJSON reads go test -json: each top-level test's last action, and
// whether any test ran at all (none: the package did not build).
func readJSON(out []byte) (map[string]string, bool) {
	res := map[string]string{}
	ran := false
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var e struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" {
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
	return res, ran
}
