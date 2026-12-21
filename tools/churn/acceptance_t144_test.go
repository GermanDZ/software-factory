package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// T-144's acceptance tests for AC-1 and AC-2, written before the build from
// the item and its plan. AC-1 reads the tool's bound and the decisions under
// docs/decisions; AC-2 runs the built tool on a go test -json stream and
// reads tools/process's test files.

// t144Ceiling is AC-1's ceiling as the criteria were revised (a7bd447a): the
// figure T-144 reaches, at most 150,000, below D-236's 173,000. Every bound
// at or under it needs a decision superseding D-236 that records it.
const t144Ceiling = 150000

const t144Root = "../.."

// t144Numbers is every number in s, written with or without separators.
func t144Numbers(s string) map[int64]bool {
	ns := map[int64]bool{}
	for _, m := range regexp.MustCompile(`\d[\d_,]*\d|\d`).FindAllString(s, -1) {
		if n, err := strconv.ParseInt(strings.NewReplacer("_", "", ",", "").Replace(m), 10, 64); err == nil {
			ns[n] = true
		}
	}
	return ns
}

// t144Decision is one decision file: its id and text.
type t144Decision struct{ id, text string }

var t144SupersedesLine = regexp.MustCompile(`(?mi)^\*\*Supersedes\*\*:?(.*)$`)
var t144SupersededByLine = regexp.MustCompile(`(?mi)^\*\*Superseded(?: in part)? by\*\*:?(.*)$`)

// t144Check is AC-1's rule on a bound and the decisions: "" when it holds,
// else why not, naming the bound.
func t144Check(b int64, decisions []t144Decision) string {
	if b > t144Ceiling {
		return fmt.Sprintf("tools/churn's bound is %d files, above AC-1's ceiling of %d, whatever a decision says", b, t144Ceiling)
	}
	var by string
	for _, d := range decisions {
		m := t144SupersedesLine.FindStringSubmatch(d.text)
		if m == nil || !regexp.MustCompile(`\bD-236\b`).MatchString(m[1]) {
			continue
		}
		if !t144Numbers(d.text)[b] {
			continue
		}
		by = d.id
	}
	if by == "" {
		return fmt.Sprintf("tools/churn's bound is %d files, and no decision superseding D-236 records %d", b, b)
	}
	for _, d := range decisions {
		if d.id != "D-236" {
			continue
		}
		m := t144SupersededByLine.FindStringSubmatch(d.text)
		if m == nil || !strings.Contains(m[1], by) {
			return fmt.Sprintf("tools/churn's bound is %d files, recorded by %s superseding D-236, but D-236 has no **Superseded by** line naming %s", b, by, by)
		}
	}
	return ""
}

func t144Decisions(t *testing.T) []t144Decision {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(t144Root, "docs", "decisions", "D-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var ds []t144Decision
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		ds = append(ds, t144Decision{strings.TrimSuffix(filepath.Base(p), ".md"), string(b)})
	}
	return ds
}

func TestAcceptanceT144Bound(t *testing.T) {
	t.Parallel()
	t.Run("T-144 AC-1: tools/churn's bound is at most 150,000 files, with a decision superseding D-236 that records it; above 150,000, or with no such decision, the test fails naming the bound", func(t *testing.T) {
		t.Parallel()

		// The rule itself, at its boundaries.
		sup := t144Decision{"D-900", "# D-900 — the churn bound\n\n**status**: proposed\n\nThe bound is 60,000 files; the engine's worktrees stay because …\n\n**Supersedes**: D-236.\n"}
		old := t144Decision{"D-236", "# D-236\n\n**Supersedes**: nothing.\n\n**Superseded by**: D-900\n"}
		oldBare := t144Decision{"D-236", "# D-236\n\n**Supersedes**: nothing.\n"}
		other := t144Decision{"D-901", "# D-901\n\nThe bound is 60000 files.\n\n**Supersedes**: D-235.\n"}
		for _, c := range []struct {
			name  string
			bound int64
			ds    []t144Decision
			ok    bool
		}{
			{"the base's 173,000", 173000, []t144Decision{sup, old}, false},
			{"one above the ceiling, with a decision", 150001, []t144Decision{{"D-900", "**Supersedes**: D-236\n150001\n"}, {"D-236", "**Superseded by**: D-900\n"}}, false},
			{"at the ceiling, with a decision", 150000, []t144Decision{{"D-900", "**Supersedes**: D-236\nbound 150,000\n"}, {"D-236", "**Superseded by**: D-900\n"}}, true},
			{"at the ceiling, no decision", 150000, []t144Decision{oldBare}, false},
			{"between, with the decision", 60000, []t144Decision{sup, old}, true},
			{"between, a decision superseding another one", 60000, []t144Decision{other, oldBare}, false},
			{"between, a decision superseding D-236 with another figure", 61000, []t144Decision{sup, old}, false},
			{"between, D-236 not marked superseded", 60000, []t144Decision{sup, oldBare}, false},
			{"well below, no decision", 20000, []t144Decision{oldBare}, false},
			{"well below, with the decision", 20000, []t144Decision{{"D-900", "**Supersedes**: D-236\n20,000\n"}, {"D-236", "**Superseded by**: D-900\n"}}, true},
		} {
			why := t144Check(c.bound, c.ds)
			if (why == "") != c.ok {
				t.Errorf("%s: bound %d: holds %v, want %v (%s)", c.name, c.bound, why == "", c.ok, why)
			}
			if why != "" && !t144Numbers(why)[c.bound] {
				t.Errorf("%s: the failure does not name the bound %d: %s", c.name, c.bound, why)
			}
		}

		// The tool's bound, against this repository's decisions.
		if why := t144Check(int64(bound), t144Decisions(t)); why != "" {
			t.Error(why)
		}
	})
}

// t144Event is one go test -json event.
type t144Event struct {
	Action  string
	Package string
	Output  string `json:",omitempty"`
}

func t144Stream(t *testing.T, counts [][2]any) []byte {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, c := range counts {
		p, n := c[0].(string), c[1].(int)
		for _, e := range []t144Event{
			{Action: "start", Package: p},
			{Action: "output", Package: p, Output: "PASS\n"},
			{Action: "output", Package: p, Output: fmt.Sprintf("churn: %d files\n", n)},
			{Action: "pass", Package: p},
		} {
			if err := enc.Encode(e); err != nil {
				t.Fatal(err)
			}
		}
	}
	b.WriteString("go-test-exit 0\n")
	return b.Bytes()
}

const t144Process = "github.com/GermanDZ/software-factory/tools/process"

func TestAcceptanceT144ProcessLine(t *testing.T) {
	t.Parallel()
	t.Run("T-144 AC-2: make test-churn fails when tools/process's line reads more than 5,000 files, and tools/process's tests copy no whole checkout nor clone this repository with objects of their own", func(t *testing.T) {
		t.Parallel()

		// The tool, built and run as make test-churn runs it.
		bin := filepath.Join(t.TempDir(), "churn")
		if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
			t.Fatalf("go build ./tools/churn: %v\n%s", err, out)
		}
		run := func(counts [][2]any) (string, bool) {
			t.Helper()
			cmd := exec.Command(bin)
			cmd.Stdin = bytes.NewReader(t144Stream(t, counts))
			out, err := cmd.CombinedOutput()
			if err != nil {
				if _, exit := err.(*exec.ExitError); !exit {
					t.Fatalf("%s: %v", bin, err)
				}
			}
			return string(out), err == nil
		}
		// Well under the total bound, with tools/process alone one file
		// above 5,000: the run fails naming the package, its count and 5,000
		// at most as its bound.
		out, pass := run([][2]any{{t144Process, 5001}, {"github.com/GermanDZ/software-factory/internal/state", 10}})
		if pass {
			t.Errorf("tools/churn passes a run whose tools/process line reads 5001 files:\n%s", out)
		}
		named := false
		for _, l := range strings.Split(out, "\n") {
			ns := t144Numbers(l)
			if !strings.Contains(l, "tools/process") || !ns[5001] {
				continue
			}
			for n := range ns {
				if n > 0 && n <= 5000 {
					named = true
				}
			}
		}
		if !named {
			t.Errorf("tools/churn, given tools/process at 5001 files, prints no line naming the package with its count and a bound of at most 5000:\n%s", out)
		}
		// Low counts pass.
		if out, pass := run([][2]any{{t144Process, 100}, {"github.com/GermanDZ/software-factory/internal/state", 10}}); !pass {
			t.Errorf("tools/churn fails a run whose tools/process line reads 100 files:\n%s", out)
		}

		// tools/process's tests: no copy of every file of the checkout, and
		// a clone of this repository borrows its objects (--shared).
		dir := filepath.Join(t144Root, "tools", "process")
		files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			af, err := parser.ParseFile(fset, f, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			text := func(e ast.Node) string {
				return string(src[fset.Position(e.Pos()).Offset:fset.Position(e.End()).Offset])
			}
			ast.Inspect(af, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncDecl:
					if n.Name.Name == "checkoutCopy" {
						t.Errorf("%s: %s still declares checkoutCopy, a copy of the whole checkout per test", fset.Position(n.Pos()), filepath.Base(f))
					}
				case *ast.CallExpr:
					sel, ok := n.Fun.(*ast.SelectorExpr)
					if !ok || text(sel) != "gitfixture.Clone" || len(n.Args) < 2 {
						return true
					}
					from := text(n.Args[1])
					if !strings.Contains(from, "root") && from != "abs" {
						return true // a clone of a fixture the test made, not of this repository
					}
					shared := false
					for _, a := range n.Args[3:] {
						if strings.Contains(text(a), `"--shared"`) {
							shared = true
						}
					}
					if !shared {
						t.Errorf("%s: a clone of this repository (%s) with no --shared: it hardlinks or copies every object", fset.Position(n.Pos()), text(n))
					}
				}
				return true
			})
		}
	})
}
