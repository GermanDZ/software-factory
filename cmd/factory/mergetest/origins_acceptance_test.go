package mergetest

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The helpers here are prefixed orig*; they reuse outRepo, studyRepo,
// outcomesOf, withFindingItem, claimItem, claimRepo, toolsGit, toolsWrite
// and shipRun. Written before T-131's build, from its item and plan alone.

// origItem is a fixture item naming an issue, a finding, both or neither
// (issue 0 and finding "" for none).
func origItem(id, status string, issue int, finding string) string {
	extra := ""
	if issue != 0 {
		extra += "issue: " + strconv.Itoa(issue) + "\n"
	}
	if finding != "" {
		extra += "finding: " + finding + "\n"
	}
	return strings.Replace(claimItem(id, "x", status, "feature"), "priority: high\n", "priority: high\n"+extra, 1)
}

// origRepo is outRepo (T-1 and T-15 merged done) with, in one commit on
// main: T-1 given issue 7 after its merge (the base's copy counts), T-15
// naming issue 8 and a finding (counts once, as a finding), T-16 and T-18
// done naming an issue, T-17 done naming a finding, T-19 done naming
// neither, and T-21 pending, T-22 parked and T-23 in-progress naming an
// issue or a finding (not done: not listed, not counted). The outcomes list
// six items: 3 issue, 2 finding, 1 neither.
func origRepo(t *testing.T) string {
	t.Helper()
	w, _ := outRepo(t, "")
	files := map[string]string{
		"docs/work-items/T-1.md":  origItem("T-1", "done", 7, ""),
		"docs/work-items/T-15.md": origItem("T-15", "done", 8, "2026-12-01/F-1"),
		"docs/work-items/T-16.md": origItem("T-16", "done", 10, ""),
		"docs/work-items/T-17.md": origItem("T-17", "done", 0, "2026-12-01/F-2"),
		"docs/work-items/T-18.md": origItem("T-18", "done", 11, ""),
		"docs/work-items/T-19.md": origItem("T-19", "done", 0, ""),
		"docs/work-items/T-21.md": origItem("T-21", "pending", 9, ""),
		"docs/work-items/T-22.md": origItem("T-22", "parked", 0, "2026-12-01/F-3"),
		"docs/work-items/T-23.md": origItem("T-23", "in-progress", 12, "2026-12-01/F-4"),
	}
	for p, b := range files {
		toolsWrite(t, w, p, b, 0o644)
	}
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "docs: origins of the items")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "fetch", "-q", "origin")
	return w
}

// origEmptyRepo is a base holding no done item: one pending item naming an
// issue.
func origEmptyRepo(t *testing.T) string {
	t.Helper()
	w, _ := claimRepo(t, "", map[string]string{"T-1": origItem("T-1", "pending", 3, "")})
	toolsGit(t, w, "fetch", "-q", "origin")
	return w
}

var (
	origIssueRe   = regexp.MustCompile(`(?i)\b(\d+) issues?\b`)
	origFindingRe = regexp.MustCompile(`(?i)\b(\d+) (?:study )?findings?\b`)
	origNeitherRe = regexp.MustCompile(`(?i)\b(\d+) neither\b`)
)

// origLastLine is the output's last non-empty line.
func origLastLine(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n \t"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// origCounts reads the three counts from the outcomes' last line, failing
// when any is not there.
func origCounts(t *testing.T, out string) (issue, finding, neither int) {
	t.Helper()
	last := origLastLine(out)
	get := func(re *regexp.Regexp, name string) int {
		m := re.FindAllStringSubmatch(last, -1)
		if len(m) != 1 {
			t.Fatalf("last line %q gives %d counts of %s, want one:\n%s", last, len(m), name, out)
		}
		n, _ := strconv.Atoi(m[0][1])
		return n
	}
	return get(origIssueRe, "issue"), get(origFindingRe, "finding"), get(origNeitherRe, "neither")
}

// origRowCount is the number of items the outcomes list, from --json.
func origRowCount(t *testing.T, v map[string]any) int {
	t.Helper()
	rows, ok := v["rows"].([]any)
	if !ok {
		t.Fatalf("--json has no rows list: %v", v["rows"])
	}
	return len(rows)
}

// origJSON checks v's origins: an object with exactly issue, finding and
// neither, three integers, equal to want.
func origJSON(t *testing.T, v map[string]any, want [3]int) {
	t.Helper()
	raw, present := v["origins"]
	if !present {
		t.Fatalf("--json has no origins key: %v", v)
	}
	o, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("origins %v (%T), want an object", raw, raw)
	}
	if len(o) != 3 {
		t.Errorf("origins %v, want exactly issue, finding, neither", o)
	}
	for i, k := range []string{"issue", "finding", "neither"} {
		n, ok := o[k].(float64)
		if !ok || n != float64(int(n)) {
			t.Errorf("origins.%s = %v (%T), want an integer", k, o[k], o[k])
			continue
		}
		if int(n) != want[i] {
			t.Errorf("origins.%s = %v, want %d (%v)", k, n, want[i], o)
		}
	}
}

func TestOutcomesOriginsAcceptance(t *testing.T) {
	t.Parallel()

	t.Run("T-131 AC-1: factory log --outcomes ends with a line giving, of the items the outcomes list (every item the base holds done), how many name an issue, how many a study finding and how many neither; an item naming both counts once, as a finding, so the three counts sum to the items listed", func(t *testing.T) {
		t.Parallel()
		t.Run("done items of each origin, one naming both, items not done left out", func(t *testing.T) {
			t.Parallel()
			w := origRepo(t)
			out, v := outcomesOf(t, w)
			i, f, n := origCounts(t, out)
			if i != 3 || f != 2 || n != 1 {
				t.Errorf("counts %d issue, %d finding, %d neither; want 3, 2, 1 (T-15 naming both is a finding; T-21, T-22, T-23 are not done):\n%s", i, f, n, out)
			}
			if rows := origRowCount(t, v); i+f+n != rows {
				t.Errorf("counts sum to %d, the outcomes list %d items:\n%s", i+f+n, rows, out)
			}
		})
		t.Run("still the last line after the study section", func(t *testing.T) {
			t.Parallel()
			// T-1 names neither; T-15 (done) names 2026-12-01/F-1; T-20
			// parked and T-21 pending are not counted.
			w := studyRepo(t, nil)
			out, v := outcomesOf(t, w)
			if !strings.Contains(out, "\nSTUDY ") {
				t.Fatalf("fixture prints no study section:\n%s", out)
			}
			i, f, n := origCounts(t, out)
			if i != 0 || f != 1 || n != 1 {
				t.Errorf("counts %d issue, %d finding, %d neither; want 0, 1, 1:\n%s", i, f, n, out)
			}
			if rows := origRowCount(t, v); i+f+n != rows {
				t.Errorf("counts sum to %d, the outcomes list %d items:\n%s", i+f+n, rows, out)
			}
		})
		t.Run("no done item: the line is there with zeros", func(t *testing.T) {
			t.Parallel()
			w := origEmptyRepo(t)
			out, _ := outcomesOf(t, w)
			i, f, n := origCounts(t, out)
			if i != 0 || f != 0 || n != 0 {
				t.Errorf("counts %d issue, %d finding, %d neither; want 0, 0, 0 (the pending item is not listed):\n%s", i, f, n, out)
			}
		})
	})

	t.Run("T-131 AC-2: factory log --outcomes --json carries the same counts as origins: {issue, finding, neither}, three integers with those names", func(t *testing.T) {
		t.Parallel()
		subJSON := func(t *testing.T, w string) map[string]any {
			t.Helper()
			out, errs, code := shipRun(t, w, nil, "--offline", "log", "--outcomes", "--json")
			if code != 0 {
				t.Fatalf("log --outcomes --json exit %d:\n%s%s", code, out, errs)
			}
			var v map[string]any
			if err := json.Unmarshal([]byte(out), &v); err != nil {
				t.Fatalf("log --outcomes --json: %v\n%s", err, out)
			}
			return v
		}
		t.Run("the same counts as the line", func(t *testing.T) {
			t.Parallel()
			w := origRepo(t)
			_, global := outcomesOf(t, w)
			origJSON(t, global, [3]int{3, 2, 1})
			origJSON(t, subJSON(t, w), [3]int{3, 2, 1})
		})
		t.Run("with a study section", func(t *testing.T) {
			t.Parallel()
			w := studyRepo(t, nil)
			origJSON(t, subJSON(t, w), [3]int{0, 1, 1})
		})
		t.Run("no done item: present with zeros, not dropped", func(t *testing.T) {
			t.Parallel()
			w := origEmptyRepo(t)
			_, global := outcomesOf(t, w)
			origJSON(t, global, [3]int{0, 0, 0})
			origJSON(t, subJSON(t, w), [3]int{0, 0, 0})
		})
	})
}
