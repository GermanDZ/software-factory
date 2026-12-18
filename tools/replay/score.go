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

// score scores rev, pushed from the repository from into <dir>/score: each
// held-out file written at its path as its merge left it, a result test
// file that redeclares a held-out name removed, and go test -json run per
// package on the held-out tests alone (decision §4).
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
	type held struct{ file, at, kind, bug string }
	var files []held
	for _, p := range c.Own {
		files = append(files, held{p, c.Merge, "own", ""})
	}
	for _, b := range c.Bugs {
		for _, p := range b.Tests {
			files = append(files, held{p, b.Merge, "bug", b.Item})
		}
	}
	byPkg := map[string][]heldTest{}
	declared := map[string]map[string]bool{} // package dir: names the held-out files declare
	heldPath := map[string]bool{}
	for _, h := range files {
		body, err := replaycase.Git(r.src, "show", h.at+":"+h.file)
		if err != nil {
			s.Err = err
			return s
		}
		body += "\n"
		heldPath[h.file] = true
		to := filepath.Join(sd, filepath.FromSlash(h.file))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			s.Err = err
			return s
		}
		if err := os.WriteFile(to, []byte(body), 0o644); err != nil {
			s.Err = err
			return s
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
	parent := c.Merge + "^1"
	if p, err := replaycase.Git(r.src, "rev-parse", parent); err == nil {
		parent = p
	}
	if added, err := replaycase.Git(sd, "diff", "--no-renames", "--name-only", "--diff-filter=A", parent, "HEAD"); err == nil {
		for _, f := range strings.Split(added, "\n") {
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
					r.logf("%s: removing %s, which redeclares the held-out %s", c.Item, f, n)
					os.Remove(filepath.Join(sd, filepath.FromSlash(f)))
					break
				}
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
		cmd := environ.Command(env, "go", "test", "-json", "-count=1", "-run", "^("+strings.Join(names, "|")+")$", "./"+pkg)
		cmd.Dir = sd
		out, _ := cmd.Output()
		result, ran := readJSON(out)
		for _, t := range tests {
			cnt := &s.Own
			if t.kind == "bug" {
				cnt = &s.Bug
			}
			cnt.Total++
			switch a := result[t.name]; {
			case a == "pass":
				cnt.Passed++
				continue
			case a != "":
				s.Failing = append(s.Failing, Failing{Test: t.name, File: t.file, Kind: t.kind, Bug: t.bug, Cause: "fail"})
			case !ran:
				s.Failing = append(s.Failing, Failing{Test: t.name, File: t.file, Kind: t.kind, Bug: t.bug, Cause: "build"})
			default:
				s.Failing = append(s.Failing, Failing{Test: t.name, File: t.file, Kind: t.kind, Bug: t.bug, Cause: "missing"})
			}
		}
	}
	return s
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
