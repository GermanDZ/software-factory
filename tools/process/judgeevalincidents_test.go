package process

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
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

// testsPlacedAt867947a are the cases T-074 placed by D-128, read against
// testsPassedAt867947a; every case after them is read against
// testsPassedAt4e0b30f8 and placed by D-212's continued alternation (T-117).
var testsPlacedAt867947a = map[string]bool{
	"test/t-003-file-takes-help":    true,
	"tune/t-013-pr-ignores-verdict": true,
	"test/t-014-tools-output-race":  true,
	"test/t-053-control":            true,
	"tune/t-063-control":            true,
	"test/t-065-control":            true,
}

// testsPassedAt4e0b30f8 are the items `factory log --outcomes` read with
// TESTS pass at origin/main 4e0b30f8, in the report's order (T-117 AC-1).
var testsPassedAt4e0b30f8 = strings.Fields(`BUG-006 T-013 T-017 T-022 BUG-008 T-019 T-020 T-021 BUG-010 BUG-007 BUG-009 T-016
T-003 T-018 T-008 T-028 T-029 T-010 T-023 T-024 T-025 T-027 T-014 BUG-011
BUG-012 T-026 T-030 BUG-013 T-031 T-032 T-033 T-034 T-035 T-043 BUG-014 T-053
BUG-015 T-055 T-054 T-036 T-037 T-038 T-040 T-059 BUG-017 BUG-018 T-060 BUG-019
T-061 T-063 T-062 T-064 T-065 T-068 T-069 T-067 BUG-016 T-041 T-042 T-058
T-066 T-039 T-056 T-070 T-044 T-045 T-046 T-047 T-048 T-049 T-052 T-050
T-074 T-051 T-071 T-073 BUG-020 BUG-021 T-076 BUG-022 T-077 T-078 T-079 T-080
T-081 T-082 T-083 BUG-023 BUG-024 T-084 T-085 BUG-025 T-087 T-086 T-088 BUG-026
T-089 T-090 T-091 T-092 BUG-027 BUG-030 BUG-028 BUG-029 BUG-031 T-096 T-097 T-099
T-100 T-101 T-102 T-109 T-103 T-104 T-105 T-106 BUG-032 T-110 BUG-035 T-132
BUG-036 BUG-037 BUG-038 BUG-039 BUG-040 BUG-041 BUG-044 T-124 BUG-042 BUG-043 T-107 T-108
T-114 T-122 BUG-033 T-133 BUG-034 T-112 BUG-046 T-140 T-141 T-113 BUG-045`)

// casePin is the pin a case's item is read at and the items read with TESTS
// pass there (D-212 §1, §3).
type casePin struct {
	sha    string
	passed map[string]bool
}

func pinOf(ids []string, sha string) casePin {
	p := casePin{sha: sha, passed: map[string]bool{}}
	for _, id := range ids {
		p.passed[id] = true
	}
	return p
}

var (
	pin867947a  = pinOf(testsPassedAt867947a, "867947a")
	pin4e0b30f8 = pinOf(testsPassedAt4e0b30f8, "4e0b30f8")
)

// pinFor is the pin each case is read at: T-074's placed cases at 867947a,
// every case added after them at 4e0b30f8.
func pinFor(c evalcase.Case) casePin {
	if testsPlacedAt867947a[caseKey(c)] {
		return pin867947a
	}
	return pin4e0b30f8
}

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

// incidentProblems is T-074 AC-1 over the tests judge's cases, each case's
// item read against the pin pin gives it (D-212 §1, §3).
func incidentProblems(cases []evalcase.Case, verdict verdictFunc, pin func(evalcase.Case) casePin) []string {
	var out []string
	incidents := 0
	for _, c := range newCases(cases) {
		if p := pin(c); !p.passed[c.Item] {
			out = append(out, fmt.Sprintf("%s: %s is not an item factory log --outcomes read with TESTS pass at %s", c.Dir, c.Item, p.sha))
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

// placementProblems is T-074 AC-2 and T-117 AC-2: new incidents, then new
// controls, each ordered by item id, go to test, tune, test, … (D-128);
// the cases added after T-074's placed ones continue that alternation per
// kind from where T-074's left off (D-212 §2); and each set holds at least
// as many controls as incidents.
func placementProblems(cases []evalcase.Case) []string {
	var out []string
	for _, kind := range []string{"incident", "control"} {
		placed := 0
		for _, batch := range []bool{true, false} {
			var of []evalcase.Case
			for _, c := range newCases(cases) {
				if c.Kind == kind && testsPlacedAt867947a[caseKey(c)] == batch {
					of = append(of, c)
				}
			}
			sort.SliceStable(of, func(i, j int) bool { return idLess(of[i].Item, of[j].Item) })
			for i, c := range of {
				want := []string{"test", "tune"}[(placed+i)%2]
				if c.Set != want {
					out = append(out, fmt.Sprintf("%s: new %s %d of %d (%s) belongs in %s, not %s", c.Dir, kind, placed+i+1, placed+len(of), c.Item, want, c.Set))
				}
			}
			placed += len(of)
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

// bodyFunc returns the body of a case's case.md, below its frontmatter.
type bodyFunc func(c evalcase.Case) (string, error)

// treeBody reads the body from the case's directory.
func treeBody(c evalcase.Case) (string, error) {
	b, err := os.ReadFile(filepath.Join(c.Dir, "case.md"))
	if err != nil {
		return "", err
	}
	rest, err := items.Frontmatter(b, &struct{}{})
	return string(rest), err
}

var (
	bugItemLine     = regexp.MustCompile(`(?m)^BUG item: BUG-(\d+)[ \t]*$`)
	pullRequestLine = regexp.MustCompile(`(?m)^Pull request: #\d+[ \t]*$`)
)

// addedCases are the cases after T-074's placed ones (T-117, D-212).
func addedCases(cases []evalcase.Case) []evalcase.Case {
	var out []evalcase.Case
	for _, c := range newCases(cases) {
		if !testsPlacedAt867947a[caseKey(c)] {
			out = append(out, c)
		}
	}
	return out
}

// addedProblems is T-117 AC-2's body lines: an added incident's body names
// a BUG item from BUG-020 to BUG-046 on a line `BUG item: BUG-NNN`, an
// added control's names its pull request on a line `Pull request: #NNN`.
func addedProblems(cases []evalcase.Case, body bodyFunc) []string {
	var out []string
	for _, c := range addedCases(cases) {
		b, err := body(c)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: the body does not read: %v", c.Dir, err))
			continue
		}
		switch c.Kind {
		case "incident":
			m := bugItemLine.FindStringSubmatch(b)
			if m == nil {
				out = append(out, fmt.Sprintf("%s: the body has no line BUG item: BUG-NNN", c.Dir))
				break
			}
			if n, _ := strconv.Atoi(m[1]); n < 20 || n > 46 {
				out = append(out, fmt.Sprintf("%s: BUG item BUG-%s is not one from BUG-020 to BUG-046", c.Dir, m[1]))
			}
		case "control":
			if !pullRequestLine.MatchString(b) {
				out = append(out, fmt.Sprintf("%s: the body has no line Pull request: #NNN", c.Dir))
			}
		}
	}
	return out
}

// firstParentMerges are HEAD's first-parent merges, oldest first, each
// its sha and subject.
var firstParentMerges = sync.OnceValues(func() ([][2]string, error) {
	cmd := exec.Command("git", "log", "--first-parent", "--merges", "--reverse", "--format=%H %s", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log --first-parent: %v", err)
	}
	var ms [][2]string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		sha, subject, _ := strings.Cut(l, " ")
		ms = append(ms, [2]string{sha, subject})
	}
	return ms, nil
})

var mergePRRe = regexp.MustCompile(`^Merge pull request #(\d+) `)

// mergedBy is the number of the pull request whose merge brought commit
// into HEAD's first-parent history: the oldest first-parent merge that
// descends from commit.
func mergedBy(commit string) (string, error) {
	ms, err := firstParentMerges()
	if err != nil {
		return "", err
	}
	cmd := exec.Command("git", "rev-list", "--ancestry-path", "--merges", commit+"..HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-list: %v", err)
	}
	after := map[string]bool{}
	for _, sha := range strings.Fields(string(out)) {
		after[sha] = true
	}
	for _, m := range ms {
		if !after[m[0]] {
			continue
		}
		if pr := mergePRRe.FindStringSubmatch(m[1]); pr != nil {
			return pr[1], nil
		}
		return "", fmt.Errorf("the merge that brought %s in is %q, not a pull request's", commit[:8], m[1])
	}
	return "", fmt.Errorf("no first-parent merge brought %s into HEAD", commit[:8])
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
	at867947a := func(evalcase.Case) casePin { return pin867947a }

	t.Run("T-074 AC-1: at least two new kind: incident cases, each with a one-sentence answer_key, whose item factory log --outcomes read with TESTS pass at 867947a and whose commit is the head the tests judge passed", func(t *testing.T) {
		if got := len(testsPassedAt867947a); got != 72 {
			t.Fatalf("the pinned list holds %d ids, want the 72 the report read", got)
		}
		if p := incidentProblems(testsCases(t), treeVerdict(root), pinFor); len(p) != 0 {
			t.Errorf("evals/judges/tests:\n%s", strings.Join(p, "\n"))
		}
		good := append(append([]evalcase.Case{}, seed...),
			fixture("test", "a", "T-003", "incident"), fixture("tune", "b", "T-013", "incident"))
		if p := incidentProblems(good, passAt, at867947a); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		one := append(append([]evalcase.Case{}, seed...), fixture("test", "a", "T-003", "incident"))
		if p := incidentProblems(one, passAt, at867947a); !hasProblem(p, "1 new incidents", "at least two") {
			t.Errorf("one new incident: %v", p)
		}
		if p := incidentProblems(seed, passAt, at867947a); !hasProblem(p, "0 new incidents") {
			t.Errorf("seed alone: %v", p)
		}
		outside := append(append([]evalcase.Case{}, good...), fixture("test", "c", "T-004", "incident"))
		if p := incidentProblems(outside, passAt, at867947a); !hasProblem(p, "tests/test/c:", "T-004", "TESTS pass") {
			t.Errorf("an item outside the list: %v", p)
		}
		ctl := append(append([]evalcase.Case{}, good...), fixture("test", "d", "T-071", "control"))
		if p := incidentProblems(ctl, passAt, at867947a); !hasProblem(p, "tests/test/d:", "T-071") {
			t.Errorf("a control outside the list: %v", p)
		}
		twoKeys := append([]evalcase.Case{}, good...)
		twoKeys[4].AnswerKey = "The test reads the tree. It also sleeps."
		if p := incidentProblems(twoKeys, passAt, at867947a); !hasProblem(p, "tests/test/a:", "one sentence") {
			t.Errorf("a two-sentence key: %v", p)
		}
		otherHead := func(string) (string, string, error) { return strings.Repeat("f", 40), "pass", nil }
		if p := incidentProblems(good, otherHead, at867947a); !hasProblem(p, "tests/test/a:", "not the head the tests judge passed") {
			t.Errorf("a commit other than the verdict's: %v", p)
		}
		failed := func(string) (string, string, error) { return goodCommit, "fail", nil }
		if p := incidentProblems(good, failed, at867947a); !hasProblem(p, "tests/tune/b:", "not pass") {
			t.Errorf("a failed verdict: %v", p)
		}
		missing := func(string) (string, string, error) { return "", "", os.ErrNotExist }
		if p := incidentProblems(good, missing, at867947a); !hasProblem(p, "tests/test/a:", "does not read") {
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

	// The cases T-074 placed, as fixtures under their real names.
	placed := []evalcase.Case{
		fixture("test", "t-003-file-takes-help", "T-003", "incident"),
		fixture("tune", "t-013-pr-ignores-verdict", "T-013", "incident"),
		fixture("test", "t-014-tools-output-race", "T-014", "incident"),
		fixture("test", "t-053-control", "T-053", "control"),
		fixture("tune", "t-063-control", "T-063", "control"),
		fixture("test", "t-065-control", "T-065", "control"),
	}

	t.Run("T-117 AC-1: every BUG item from BUG-020 to BUG-046 is an added kind: incident case traced to an item read with TESTS pass at 4e0b30f8, or is listed in T-117's Notes with its reason; each added incident has a control and each set holds at least as many controls as incidents", func(t *testing.T) {
		if got := len(testsPassedAt4e0b30f8); got != 143 {
			t.Fatalf("the pinned list holds %d ids, want the 143 the report read at 4e0b30f8", got)
		}
		cases := testsCases(t)
		var p []string
		p = append(p, incidentProblems(cases, treeVerdict(root), pinFor)...)
		p = append(p, placementProblems(cases)...)
		p = append(p, addedProblems(cases, treeBody)...)
		if len(p) != 0 {
			t.Errorf("evals/judges/tests:\n%s", strings.Join(p, "\n"))
		}
		item, err := os.ReadFile(filepath.Join(root, "docs", "work-items", "T-117.md"))
		if err != nil {
			t.Fatal(err)
		}
		_, notes, _ := strings.Cut(string(item), "\n## Notes\n")
		cased := map[string]string{}
		items := map[string]string{}
		incidents, controls := 0, 0
		for _, c := range cases {
			if prev, ok := items[c.Item]; ok {
				t.Errorf("%s: %s is already the case %s", c.Dir, c.Item, prev)
			}
			items[c.Item] = c.Dir
		}
		for _, c := range addedCases(cases) {
			if c.Kind == "control" {
				controls++
				continue
			}
			incidents++
			b, err := treeBody(c)
			if err != nil {
				t.Fatal(err)
			}
			if m := bugItemLine.FindStringSubmatch(b); m != nil {
				bug := "BUG-" + m[1]
				if prev, ok := cased[bug]; ok {
					t.Errorf("%s: %s is already traced by %s", c.Dir, bug, prev)
				}
				cased[bug] = c.Dir
			}
		}
		for n := 20; n <= 46; n++ {
			bug := fmt.Sprintf("BUG-%03d", n)
			if _, err := os.Stat(filepath.Join(root, "docs", "work-items", bug+".md")); err != nil {
				t.Errorf("%s: %v", bug, err)
			}
			listed := regexp.MustCompile(`(?m)^- ` + bug + `: no case, \S`).MatchString(notes)
			switch _, ok := cased[bug]; {
			case ok && listed:
				t.Errorf("%s is a case and also listed in T-117's Notes as no case", bug)
			case !ok && !listed:
				t.Errorf("%s is neither an added incident's BUG item nor listed in T-117's Notes as \"- %s: no case, <reason>\"", bug, bug)
			}
		}
		for _, c := range addedCases(cases) {
			b, err := treeBody(c)
			if err != nil {
				t.Fatal(err)
			}
			want, err := mergedBy(c.Commit)
			if err != nil {
				t.Errorf("%s: %v", c.Dir, err)
				continue
			}
			if !regexp.MustCompile(`(?m)^Pull request: #` + want + `[ \t]*$`).MatchString(b) {
				t.Errorf("%s: the body does not name #%s, the pull request whose merge brought %s into HEAD's first-parent history", c.Dir, want, c.Commit[:8])
			}
		}
		if incidents == 0 || controls < incidents {
			t.Errorf("%d added incidents and %d added controls, want at least one control per incident", incidents, controls)
		}
	})

	t.Run("T-117 AC-2: an added incident without a line BUG item: BUG-NNN in the range, with a commit other than its tests verdict's sha, an added control without a line Pull request: #NNN or whose item TESTS did not pass at 4e0b30f8, and a case placed against the continued alternation are each a problem naming the case", func(t *testing.T) {
		good := append(append(append([]evalcase.Case{}, seed...), placed...),
			fixture("tune", "n1", "BUG-011", "incident"), fixture("test", "n2", "T-041", "incident"),
			fixture("tune", "m1", "T-049", "control"), fixture("test", "m2", "T-051", "control"))
		bodies := map[string]string{
			"n1": "Why.\n\nBUG item: BUG-021\n", "n2": "BUG item: BUG-033\n",
			"m1": "Pull request: #192\n", "m2": "Why.\nPull request: #198\n",
		}
		with := func(name, b string) bodyFunc {
			return func(c evalcase.Case) (string, error) {
				if c.Name == name {
					return b, nil
				}
				if b, ok := bodies[c.Name]; ok {
					return b, nil
				}
				return "", os.ErrNotExist
			}
		}
		body := with("", "")
		if p := append(append(placementProblems(good), addedProblems(good, body)...), incidentProblems(good, passAt, pinFor)...); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		for _, bad := range []struct{ name, body, want string }{
			{"n1", "Why.\n", "no line BUG item"},
			{"n1", "Traced. BUG item: BUG-021\n", "no line BUG item"},
			{"n1", "BUG item: BUG-019\n", "BUG-019 is not one from BUG-020 to BUG-046"},
			{"n2", "BUG item: BUG-047\n", "BUG-047 is not one from BUG-020 to BUG-046"},
			{"m1", "Why.\n", "no line Pull request"},
			{"m2", "Pull request: 198\n", "no line Pull request"},
		} {
			if p := addedProblems(good, with(bad.name, bad.body)); !hasProblem(p, "/"+bad.name+":", bad.want) {
				t.Errorf("%s with body %q: %v", bad.name, bad.body, p)
			}
		}
		if p := addedProblems(append(append([]evalcase.Case{}, seed...), placed...), body); len(p) != 0 {
			t.Errorf("T-074's placed cases need no body lines: %v", p)
		}
		otherHead := func(string) (string, string, error) { return strings.Repeat("f", 40), "pass", nil }
		if p := incidentProblems(good, otherHead, pinFor); !hasProblem(p, "tests/tune/n1:", "not the head the tests judge passed") {
			t.Errorf("an added incident's commit other than its verdict's: %v", p)
		}
		outside := append(append([]evalcase.Case{}, good...), fixture("tune", "m3", "T-012", "control"))
		if p := incidentProblems(outside, passAt, pinFor); !hasProblem(p, "tests/tune/m3:", "T-012", "TESTS pass at 4e0b30f8") {
			t.Errorf("an added control whose item TESTS did not pass at 4e0b30f8: %v", p)
		}
		later := append(append([]evalcase.Case{}, good...), fixture("tune", "m4", "T-071", "control"))
		if p := incidentProblems(later, passAt, pinFor); hasProblem(p, "tests/tune/m4:") {
			t.Errorf("an added control read at 4e0b30f8, not 867947a: %v", p)
		}
		for _, mv := range []struct {
			i       int
			set     string
			belongs string
		}{{10, "test", "belongs in tune"}, {11, "tune", "belongs in test"}, {12, "test", "belongs in tune"}, {13, "tune", "belongs in test"}} {
			moved := append([]evalcase.Case{}, good...)
			c := moved[mv.i]
			moved[mv.i].Set, moved[mv.i].Dir = mv.set, "evals/judges/tests/"+mv.set+"/"+c.Name
			if p := placementProblems(moved); !hasProblem(p, "tests/"+mv.set+"/"+c.Name+":", mv.belongs) {
				t.Errorf("%s moved to %s: %v", c.Name, mv.set, p)
			}
		}
		movedPlaced := append([]evalcase.Case{}, good...)
		movedPlaced[5].Set, movedPlaced[5].Dir = "test", "evals/judges/tests/test/t-013-pr-ignores-verdict"
		if p := placementProblems(movedPlaced); !hasProblem(p, "tests/test/t-013-pr-ignores-verdict:", "belongs in tune") {
			t.Errorf("a placed case moved: %v", p)
		}
	})

	t.Run("T-117 AC-3: evals/judges/README.md states the continued placement rule and the two body lines, and its Candidates paragraph lists none of T-066, T-068 and T-069 that is a case", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(root, "evals", "judges", "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		readme := string(b)
		for _, want := range []string{"D-212", "continue", "`BUG item: BUG-NNN`", "`Pull request: #NNN`", "4e0b30f8"} {
			if !strings.Contains(readme, want) {
				t.Errorf("README.md does not say %q", want)
			}
		}
		cases := testsCases(t)
		if want := fmt.Sprintf("%d cases", len(cases)); !strings.Contains(readme, want) {
			t.Errorf("README.md does not state the tests judge's count, %q", want)
		}
		var candidates string
		for _, para := range strings.Split(readme, "\n\n") {
			if strings.HasPrefix(para, "Candidates") {
				candidates = para
			}
		}
		if candidates == "" {
			t.Fatal("README.md has no Candidates paragraph")
		}
		cased := map[string]bool{}
		for _, c := range cases {
			cased[c.Item] = true
		}
		for _, id := range []string{"T-066", "T-068", "T-069"} {
			if regexp.MustCompile(`\b`+id+`\b`).MatchString(candidates) && cased[id] {
				t.Errorf("the Candidates paragraph lists %s, which is a case", id)
			}
		}
	})
}
