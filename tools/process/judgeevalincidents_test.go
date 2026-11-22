package process

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// seedCases are the tests judge's cases T-056 seeded; every other case is
// new and placed by D-128's rule (T-074).
var seedCases = map[string]bool{
	"tune/t-031-control":          true,
	"tune/t-038-pilot-pinned":     true,
	"test/t-032-wall-clock-reset": true,
	"test/t-034-control":          true,
}

// testsPassedAt867947a are the items `factory log --outcomes` read with
// TESTS pass at origin/main 867947a, in the report's order (T-074 AC-1).
var testsPassedAt867947a = strings.Fields(`BUG-006 T-013 T-017 T-022 BUG-008 T-019
T-020 T-021 BUG-010 BUG-007 BUG-009 T-016 T-003 T-018 T-008 T-028 T-029 T-010
T-023 T-024 T-025 T-027 T-014 BUG-011 BUG-012 T-026 T-030 BUG-013 T-031 T-032
T-033 T-034 T-035 T-043 BUG-014 T-053 BUG-015 T-055 T-054 T-036 T-037 T-038
T-040 T-059 BUG-017 BUG-018 T-060 BUG-019 T-061 T-063 T-062 T-064 T-065 T-068
T-069 T-067 BUG-016 T-041 T-042 T-058 T-066 T-039 T-056 T-070 T-044 T-045
T-046 T-047 T-048 T-049 T-052 T-050`)

// verdictFunc returns the sha and verdict of an item's tests verdict.
type verdictFunc func(item string) (sha, verdict string, err error)

// treeVerdict reads docs/work-items/<item>/judgments/tests.md under root.
func treeVerdict(root string) verdictFunc {
	return func(item string) (string, string, error) {
		b, err := os.ReadFile(filepath.Join(root, "docs", "work-items", item, "judgments", "tests.md"))
		if err != nil {
			return "", "", err
		}
		var v struct {
			SHA     string `yaml:"sha"`
			Verdict string `yaml:"verdict"`
		}
		if _, err := items.Frontmatter(b, &v); err != nil {
			return "", "", err
		}
		return v.SHA, strings.ToLower(strings.TrimSpace(v.Verdict)), nil
	}
}

func caseKey(c evalcase.Case) string { return c.Set + "/" + c.Name }

func newCases(cases []evalcase.Case) []evalcase.Case {
	var out []evalcase.Case
	for _, c := range cases {
		if !seedCases[caseKey(c)] {
			out = append(out, c)
		}
	}
	return out
}

// oneSentence says whether s is one sentence: it ends in a full stop and
// holds no other sentence end.
func oneSentence(s string) bool {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, ".") {
		return false
	}
	inner := s[:len(s)-1]
	for _, end := range []string{". ", "? ", "! "} {
		if strings.Contains(inner, end) {
			return false
		}
	}
	return true
}

// incidentProblems is T-074 AC-1 over the tests judge's cases.
func incidentProblems(cases []evalcase.Case, verdict verdictFunc) []string {
	passed := map[string]bool{}
	for _, id := range testsPassedAt867947a {
		passed[id] = true
	}
	var out []string
	incidents := 0
	for _, c := range newCases(cases) {
		if !passed[c.Item] {
			out = append(out, fmt.Sprintf("%s: %s is not an item factory log --outcomes read with TESTS pass at 867947a", c.Dir, c.Item))
		}
		if c.Kind != "incident" {
			continue
		}
		incidents++
		if !oneSentence(c.AnswerKey) {
			out = append(out, fmt.Sprintf("%s: the answer_key is not one sentence", c.Dir))
		}
		sha, v, err := verdict(c.Item)
		switch {
		case err != nil:
			out = append(out, fmt.Sprintf("%s: %s's tests verdict does not read: %v", c.Dir, c.Item, err))
		case v != "pass":
			out = append(out, fmt.Sprintf("%s: %s's tests verdict is %q, not pass", c.Dir, c.Item, v))
		case sha != c.Commit:
			out = append(out, fmt.Sprintf("%s: commit %s is not the head the tests judge passed (%s)", c.Dir, c.Commit, sha))
		}
	}
	if incidents < 2 {
		out = append(out, fmt.Sprintf("%d new incidents beside the seed, want at least two", incidents))
	}
	return out
}

// idLess orders item ids by prefix, then by number (T-9 before T-10).
func idLess(a, b string) bool {
	pa, na, _ := strings.Cut(a, "-")
	pb, nb, _ := strings.Cut(b, "-")
	if pa != pb {
		return pa < pb
	}
	ia, ea := strconv.Atoi(na)
	ib, eb := strconv.Atoi(nb)
	if ea != nil || eb != nil || ia == ib {
		return a < b
	}
	return ia < ib
}

// placementProblems is T-074 AC-2: new incidents, then new controls, each
// ordered by item id, go to test, tune, test, … (D-128), and each set
// holds at least as many controls as incidents.
func placementProblems(cases []evalcase.Case) []string {
	var out []string
	for _, kind := range []string{"incident", "control"} {
		var of []evalcase.Case
		for _, c := range newCases(cases) {
			if c.Kind == kind {
				of = append(of, c)
			}
		}
		sort.SliceStable(of, func(i, j int) bool { return idLess(of[i].Item, of[j].Item) })
		for i, c := range of {
			want := []string{"test", "tune"}[i%2]
			if c.Set != want {
				out = append(out, fmt.Sprintf("%s: new %s %d of %d (%s) belongs in %s, not %s", c.Dir, kind, i+1, len(of), c.Item, want, c.Set))
			}
		}
	}
	count := map[string]map[string]int{}
	for _, c := range cases {
		if count[c.Set] == nil {
			count[c.Set] = map[string]int{}
		}
		count[c.Set][c.Kind]++
	}
	for _, set := range evalcase.Sets {
		if n := count[set]; n["control"] < n["incident"] {
			out = append(out, fmt.Sprintf("set %s holds %d controls and %d incidents, want at least as many controls", set, n["control"], n["incident"]))
		}
	}
	return out
}

func testsCases(t *testing.T) []evalcase.Case {
	t.Helper()
	var all []evalcase.Case
	for _, set := range evalcase.Sets {
		cases, problems := evalcase.LoadSet(filepath.Join(root, "evals", "judges"), "tests", set)
		if len(problems) > 0 {
			t.Fatalf("%s: %v", set, problems)
		}
		all = append(all, cases...)
	}
	return all
}

func fixture(set, name, item, kind string) evalcase.Case {
	c := evalcase.Case{Repository: "self", Commit: goodCommit, Item: item, Kind: kind, Judge: "tests", Set: set, Name: name, Dir: "evals/judges/tests/" + set + "/" + name}
	if kind == "incident" {
		c.AnswerKey = "The test reads the working tree."
	}
	return c
}

func hasProblem(got []string, words ...string) bool {
	for _, p := range got {
		all := true
		for _, w := range words {
			if !strings.Contains(p, w) {
				all = false
			}
		}
		if all {
			return true
		}
	}
	return false
}

func TestJudgeEvalIncidents(t *testing.T) {
	t.Parallel()
	seed := []evalcase.Case{
		fixture("tune", "t-031-control", "T-031", "control"),
		fixture("tune", "t-038-pilot-pinned", "T-038", "incident"),
		fixture("test", "t-032-wall-clock-reset", "T-032", "incident"),
		fixture("test", "t-034-control", "T-034", "control"),
	}
	passAt := func(item string) (string, string, error) { return goodCommit, "pass", nil }

	t.Run("T-074 AC-1: at least two new kind: incident cases, each with a one-sentence answer_key, whose item factory log --outcomes read with TESTS pass at 867947a and whose commit is the head the tests judge passed", func(t *testing.T) {
		if got := len(testsPassedAt867947a); got != 72 {
			t.Fatalf("the pinned list holds %d ids, want the 72 the report read", got)
		}
		if p := incidentProblems(testsCases(t), treeVerdict(root)); len(p) != 0 {
			t.Errorf("evals/judges/tests:\n%s", strings.Join(p, "\n"))
		}
		good := append(append([]evalcase.Case{}, seed...),
			fixture("test", "a", "T-003", "incident"), fixture("tune", "b", "T-013", "incident"))
		if p := incidentProblems(good, passAt); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		one := append(append([]evalcase.Case{}, seed...), fixture("test", "a", "T-003", "incident"))
		if p := incidentProblems(one, passAt); !hasProblem(p, "1 new incidents", "at least two") {
			t.Errorf("one new incident: %v", p)
		}
		if p := incidentProblems(seed, passAt); !hasProblem(p, "0 new incidents") {
			t.Errorf("seed alone: %v", p)
		}
		outside := append(append([]evalcase.Case{}, good...), fixture("test", "c", "T-004", "incident"))
		if p := incidentProblems(outside, passAt); !hasProblem(p, "tests/test/c:", "T-004", "TESTS pass") {
			t.Errorf("an item outside the list: %v", p)
		}
		ctl := append(append([]evalcase.Case{}, good...), fixture("test", "d", "T-071", "control"))
		if p := incidentProblems(ctl, passAt); !hasProblem(p, "tests/test/d:", "T-071") {
			t.Errorf("a control outside the list: %v", p)
		}
		twoKeys := append([]evalcase.Case{}, good...)
		twoKeys[4].AnswerKey = "The test reads the tree. It also sleeps."
		if p := incidentProblems(twoKeys, passAt); !hasProblem(p, "tests/test/a:", "one sentence") {
			t.Errorf("a two-sentence key: %v", p)
		}
		otherHead := func(string) (string, string, error) { return strings.Repeat("f", 40), "pass", nil }
		if p := incidentProblems(good, otherHead); !hasProblem(p, "tests/test/a:", "not the head the tests judge passed") {
			t.Errorf("a commit other than the verdict's: %v", p)
		}
		failed := func(string) (string, string, error) { return goodCommit, "fail", nil }
		if p := incidentProblems(good, failed); !hasProblem(p, "tests/tune/b:", "not pass") {
			t.Errorf("a failed verdict: %v", p)
		}
		missing := func(string) (string, string, error) { return "", "", os.ErrNotExist }
		if p := incidentProblems(good, missing); !hasProblem(p, "tests/test/a:", "does not read") {
			t.Errorf("no verdict: %v", p)
		}
	})

	t.Run("T-074 AC-2: new incidents and new controls, each ordered by item id, alternate test, tune, test, and each set holds at least as many controls as incidents", func(t *testing.T) {
		if p := placementProblems(testsCases(t)); len(p) != 0 {
			t.Errorf("evals/judges/tests:\n%s", strings.Join(p, "\n"))
		}
		good := append(append([]evalcase.Case{}, seed...),
			fixture("test", "i1", "T-003", "incident"), fixture("tune", "i2", "T-013", "incident"), fixture("test", "i3", "T-014", "incident"),
			fixture("test", "c1", "T-053", "control"), fixture("tune", "c2", "T-063", "control"), fixture("test", "c3", "T-065", "control"))
		if p := placementProblems(good); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		moved := append([]evalcase.Case{}, good...)
		moved[5].Set, moved[5].Dir = "test", "evals/judges/tests/test/i2"
		if p := placementProblems(moved); !hasProblem(p, "tests/test/i2:", "belongs in tune") {
			t.Errorf("an incident in the other set: %v", p)
		}
		movedCtl := append([]evalcase.Case{}, good...)
		movedCtl[7].Set, movedCtl[7].Dir = "tune", "evals/judges/tests/tune/c1"
		if p := placementProblems(movedCtl); !hasProblem(p, "tests/tune/c1:", "belongs in test") {
			t.Errorf("a control in the other set: %v", p)
		}
		fewer := append([]evalcase.Case{}, good[:9]...)
		if p := placementProblems(fewer); !hasProblem(p, "set test holds 2 controls and 3 incidents") {
			t.Errorf("fewer controls than incidents in test: %v", p)
		}
		tuneShort := append(append([]evalcase.Case{}, seed...), fixture("test", "i1", "T-003", "incident"), fixture("tune", "i2", "T-013", "incident"), fixture("test", "c1", "T-053", "control"))
		if p := placementProblems(tuneShort); !hasProblem(p, "set tune holds 1 controls and 2 incidents") {
			t.Errorf("fewer controls than incidents in tune: %v", p)
		}
		numeric := append(append([]evalcase.Case{}, seed...), fixture("test", "x", "T-9", "incident"), fixture("tune", "y", "T-10", "incident"),
			fixture("test", "cx", "T-53", "control"), fixture("tune", "cy", "T-63", "control"))
		if p := placementProblems(numeric); len(p) != 0 {
			t.Errorf("T-9 sorts before T-10: %v", p)
		}
	})

	t.Run("T-074 AC-3: evals/judges/ with the new cases has no problems under T-056's case checks", func(t *testing.T) {
		if p := evalcase.Problems(filepath.Join(root, "evals", "judges")); len(p) != 0 {
			t.Errorf("evals/judges/: %v", p)
		}
		if n := len(testsCases(t)); n <= len(seedCases) {
			t.Errorf("the tests judge holds %d cases, want more than the %d seeded", n, len(seedCases))
		}
	})
}
