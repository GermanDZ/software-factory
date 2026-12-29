package process

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The tagged releases whose test-set reports T-051 and T-116 keep (D-129,
// D-211).
const (
	evalTag     = "v0.2.0"
	evalTagV030 = "v0.3.0"
)

// evalReport is where the test-set report of the release tag is kept.
func evalReport(tag string) string { return "benchmarks/judge-eval/reports/" + tag + ".json" }

// evalReportDoc is the part of tools/judgeeval's report.json these checks read.
type evalReportDoc struct {
	Judge          string `json:"judge"`
	Set            string `json:"set"`
	Release        string `json:"release"`
	StepHash       string `json:"step_hash"`
	Recall         struct{ Flagged, Of int }
	WrongReason    int                       `json:"wrong_reason"`
	NamedNotFailed int                       `json:"named_not_failed"`
	FalseFlags     struct{ Flagged, Of int } `json:"false_flags"`
	Cases          []struct {
		Name string `json:"name"`
	} `json:"cases"`
}

func parseEvalReport(data []byte, tag string) (evalReportDoc, error) {
	var r evalReportDoc
	if data == nil {
		return r, fmt.Errorf("%s: missing", evalReport(tag))
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("%s: %v", evalReport(tag), err)
	}
	return r, nil
}

// evalReportFieldProblems is AC-1: the report exists and names the tests
// judge, the test set and the tag.
func evalReportFieldProblems(data []byte, tag string) []string {
	r, err := parseEvalReport(data, tag)
	if err != nil {
		return []string{err.Error()}
	}
	var out []string
	for _, f := range []struct{ name, got, want string }{
		{"judge", r.Judge, "tests"},
		{"set", r.Set, "test"},
		{"release", r.Release, tag},
	} {
		if f.got != f.want {
			out = append(out, fmt.Sprintf("%s: %s is %q, want %q", evalReport(tag), f.name, f.got, f.want))
		}
	}
	return out
}

// evalReportCaseProblems is AC-2: the report's cases are the tag's test set,
// no more and no fewer.
func evalReportCaseProblems(data []byte, tag string, cases []string) []string {
	r, err := parseEvalReport(data, tag)
	if err != nil {
		return []string{err.Error()}
	}
	in := map[string]bool{}
	for _, c := range r.Cases {
		in[c.Name] = true
	}
	want := map[string]bool{}
	var out []string
	for _, c := range cases {
		want[c] = true
		if !in[c] {
			out = append(out, fmt.Sprintf("%s: case %s of the set is not in cases", evalReport(tag), c))
		}
	}
	for _, c := range r.Cases {
		if !want[c.Name] {
			out = append(out, fmt.Sprintf("%s: case %s is not in the set", evalReport(tag), c.Name))
		}
	}
	sort.Strings(out)
	return out
}

// evalLandscapeProblems is AC-3: docs/landscape.md's "Judge calibration" row
// carries the tag, the step_hash and the four counts in D-129's sentence. The
// row holds one sentence per release, so only the tag's own is read.
func evalLandscapeProblems(data, landscape []byte, tag string) []string {
	r, err := parseEvalReport(data, tag)
	if err != nil {
		return []string{err.Error()}
	}
	var row string
	for _, l := range strings.Split(string(landscape), "\n") {
		if strings.HasPrefix(l, "| Judge calibration |") {
			row = l
			break
		}
	}
	if row == "" {
		return []string{"docs/landscape.md: no \"| Judge calibration |\" row"}
	}
	_, sentence, ok := strings.Cut(row, "`"+tag+"` test set")
	if !ok {
		return []string{fmt.Sprintf("docs/landscape.md: the Judge calibration row lacks \"`%s` test set\"", tag)}
	}
	sentence, _, _ = strings.Cut(sentence, "` test set")
	var out []string
	for _, want := range []string{
		"step `" + r.StepHash + "`",
		fmt.Sprintf("recall %d/%d", r.Recall.Flagged, r.Recall.Of),
		fmt.Sprintf("false flags %d/%d", r.FalseFlags.Flagged, r.FalseFlags.Of),
		fmt.Sprintf("flagged, wrong reason %d", r.WrongReason),
		fmt.Sprintf("named, not failed %d", r.NamedNotFailed),
	} {
		if !containsWord(sentence, want) {
			out = append(out, fmt.Sprintf("docs/landscape.md: the Judge calibration row's `%s` sentence lacks %q", tag, want))
		}
	}
	return out
}

// containsWord is strings.Contains with no digit right after the match, so
// "recall 2/3" is not found in "recall 2/30".
func containsWord(s, sub string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], sub)
		if j < 0 {
			return false
		}
		end := i + j + len(sub)
		if end == len(s) || s[end] < '0' || s[end] > '9' {
			return true
		}
		i += j + 1
	}
}

// tagCases lists the case directories of the tests judge's test set at the
// tag, read from git, never from the checkout.
func tagCases(t *testing.T, tag string) []string {
	t.Helper()
	ref := "refs/tags/" + tag
	if err := exec.Command("git", "-C", root, "rev-parse", "--verify", "-q", ref+"^{commit}").Run(); err != nil {
		t.Fatalf("tag %s: not in this clone (%v)", tag, err)
	}
	out, err := exec.Command("git", "-C", root, "ls-tree", "-d", "--name-only", ref+":evals/judges/tests/test/").Output()
	if err != nil {
		t.Fatalf("tag %s: evals/judges/tests/test/: %v", tag, err)
	}
	cases := strings.Fields(string(out))
	if len(cases) == 0 {
		t.Fatalf("tag %s: evals/judges/tests/test/ holds no case", tag)
	}
	return cases
}

func readOrNil(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

const evalFixture = `{"judge":"tests","set":"test","release":"v0.2.0","step_hash":"abc123def456",
"recall":{"flagged":2,"of":3},"wrong_reason":0,"named_not_failed":1,"false_flags":{"flagged":1,"of":3},
"cases":[{"name":"a"},{"name":"b"}]}`

func TestJudgeEvalReport(t *testing.T) {
	t.Parallel()
	report := readOrNil(t, evalReport(evalTag))

	t.Run("T-051 AC-1: benchmarks/judge-eval/reports/v0.2.0.json is the tests judge's test-set report stamped v0.2.0; a missing file or another judge, set or release is a problem", func(t *testing.T) {
		if p := evalReportFieldProblems(report, evalTag); len(p) != 0 {
			t.Errorf("%v", p)
		}
		bad := func(from, to string) []byte { return []byte(strings.Replace(evalFixture, from, to, 1)) }
		for name, c := range map[string]struct {
			data []byte
			want string
		}{
			"missing":    {nil, "missing"},
			"not json":   {[]byte("{"), evalReport(evalTag)},
			"judge":      {bad(`"judge":"tests"`, `"judge":"spec"`), "judge"},
			"set":        {bad(`"set":"test"`, `"set":"tune"`), "set"},
			"release":    {bad(`"release":"v0.2.0"`, `"release":"v0.2.0-dirty"`), "release"},
			"no release": {bad(`"release":"v0.2.0",`, ``), "release"},
		} {
			p := evalReportFieldProblems(c.data, evalTag)
			if len(p) != 1 || !strings.Contains(p[0], c.want) {
				t.Errorf("%s: problems %v, want one naming %q", name, p, c.want)
			}
		}
		if p := evalReportFieldProblems([]byte(evalFixture), evalTag); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
	})

	t.Run("T-051 AC-2: the report's cases are every case under evals/judges/tests/test/ at the tag v0.2.0; a case missing from the report or one not in the set is a problem", func(t *testing.T) {
		if p := evalReportCaseProblems(report, evalTag, tagCases(t, evalTag)); len(p) != 0 {
			t.Errorf("%v", p)
		}
		if p := evalReportCaseProblems([]byte(evalFixture), evalTag, []string{"a", "b"}); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		if p := evalReportCaseProblems([]byte(evalFixture), evalTag, []string{"a", "b", "c"}); len(p) != 1 || !strings.Contains(p[0], "case c of the set") {
			t.Errorf("dropped case: problems %v, want one naming c", p)
		}
		if p := evalReportCaseProblems([]byte(evalFixture), evalTag, []string{"a"}); len(p) != 1 || !strings.Contains(p[0], "case b is not in the set") {
			t.Errorf("extra case: problems %v, want one naming b", p)
		}
		if p := evalReportCaseProblems(nil, evalTag, []string{"a"}); len(p) != 1 || !strings.Contains(p[0], "missing") {
			t.Errorf("missing report: problems %v", p)
		}
	})

	t.Run("T-051 AC-3: docs/landscape.md's Judge calibration row holds the report's recall, false flags, flagged wrong reason and named not failed, the tag and the step_hash; each one absent is a problem", func(t *testing.T) {
		if p := evalLandscapeProblems(report, readOrNil(t, "docs/landscape.md"), evalTag); len(p) != 0 {
			t.Errorf("%v", p)
		}
		row := "| Judge calibration | x | `v0.2.0` test set (`benchmarks/judge-eval/reports/v0.2.0.json`, step `abc123def456`): recall 2/3, false flags 1/3, flagged, wrong reason 0, named, not failed 1 | behind |"
		doc := func(r string) []byte { return []byte("# L\n\n| A | B | C | D |\n" + r + "\n") }
		if p := evalLandscapeProblems([]byte(evalFixture), doc(row), evalTag); len(p) != 0 {
			t.Errorf("good fixture: %v", p)
		}
		for name, c := range map[string]struct{ from, to, want string }{
			"recall":       {"recall 2/3", "recall 3/3", "recall 2/3"},
			"recall of":    {"recall 2/3", "recall 2/30", "recall 2/3"},
			"false flags":  {"false flags 1/3", "false flags 0/3", "false flags 1/3"},
			"wrong reason": {"wrong reason 0", "wrong reason 1", "wrong reason 0"},
			"named":        {"not failed 1", "not failed 2", "not failed 1"},
			"tag":          {"`v0.2.0` test set", "`v0.1.0` test set", "v0.2.0"},
			"hash":         {"step `abc123def456`", "step `000000000000`", "abc123def456"},
		} {
			p := evalLandscapeProblems([]byte(evalFixture), doc(strings.Replace(row, c.from, c.to, 1)), evalTag)
			if len(p) != 1 || !strings.Contains(p[0], c.want) {
				t.Errorf("%s: problems %v, want one naming %q", name, p, c.want)
			}
		}
		if p := evalLandscapeProblems([]byte(evalFixture), doc("| Other | x |"), evalTag); len(p) != 1 || !strings.Contains(p[0], "no ") {
			t.Errorf("no row: problems %v", p)
		}
	})
}

func TestJudgeEvalReportV030(t *testing.T) {
	t.Parallel()
	report := readOrNil(t, evalReport(evalTagV030))

	t.Run("T-116 AC-2: benchmarks/judge-eval/reports/v0.3.0.json is the tests judge's test-set report stamped v0.3.0, and its cases are every case under evals/judges/tests/test/ at that tag, no more and no fewer", func(t *testing.T) {
		if p := evalReportFieldProblems(report, evalTagV030); len(p) != 0 {
			t.Errorf("%v", p)
		}
		cases := tagCases(t, evalTagV030)
		if p := evalReportCaseProblems(report, evalTagV030, cases); len(p) != 0 {
			t.Errorf("%v", p)
		}
		// Another release's report, or one short of a case, is a problem.
		if p := evalReportFieldProblems(readOrNil(t, evalReport(evalTag)), evalTagV030); len(p) != 1 || !strings.Contains(p[0], "release") {
			t.Errorf("v0.2.0's report read as v0.3.0's: problems %v, want one naming release", p)
		}
		if p := evalReportCaseProblems(report, evalTagV030, append([]string{"t-000-not-run"}, cases...)); len(p) != 1 || !strings.Contains(p[0], "t-000-not-run") {
			t.Errorf("a case not run: problems %v, want one naming it", p)
		}
		if p := evalReportCaseProblems(report, evalTagV030, cases[1:]); len(p) != 1 || !strings.Contains(p[0], cases[0]) {
			t.Errorf("a case not in the set: problems %v, want one naming %s", p, cases[0])
		}
	})

	// D-129 §3: the landscape row carries each release's counts.
	t.Run("docs/landscape.md's Judge calibration row holds the v0.3.0 report's sentence, read apart from another release's", func(t *testing.T) {
		if p := evalLandscapeProblems(report, readOrNil(t, "docs/landscape.md"), evalTagV030); len(p) != 0 {
			t.Errorf("%v", p)
		}
		sentence := func(tag, recall string) string {
			return "`" + tag + "` test set (step `abc123def456`): recall " + recall + ", false flags 1/3, flagged, wrong reason 0, named, not failed 1"
		}
		row := []byte("| Judge calibration | x | " + sentence("v0.2.0", "2/3") + "; " + sentence("v0.3.0", "3/3") + " | behind |\n")
		if p := evalLandscapeProblems([]byte(evalFixture), row, "v0.2.0"); len(p) != 0 {
			t.Errorf("v0.2.0's own sentence: %v", p)
		}
		if p := evalLandscapeProblems([]byte(evalFixture), row, "v0.3.0"); len(p) != 1 || !strings.Contains(p[0], "recall 2/3") {
			t.Errorf("a count only the other release's sentence holds: problems %v, want one naming recall 2/3", p)
		}
	})
}
