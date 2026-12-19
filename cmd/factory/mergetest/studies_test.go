package mergetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// studyReport is a study's report on the base: F-1 to F-4, F-2 declined;
// a quoted template's F-8 inside a fence and a F-9 under Seen once are no
// findings.
const studyReport = "# Study 2026-12-01\n\n## What was walked\n\nSix walks.\n\n## Expectations\n\n| Journey | Persona | Expectation | Kind | Walks | Data | Last study |\n|---|---|---|---|---|---|---|\n| J-01 | owner | E-1 | outcome | met | ok | new |\n\n" +
	"## Findings\n\n### F-1: the roadmap hides blocked items\n\nImportant. \"Show blocked items (finding 2026-12-01/F-1)\"\n\n" +
	"### F-2: the dashboard is slow\n\nNit.\n\ndeclined: not ours to fix\n\n" +
	"### F-3: status reads wrong\n\n```markdown\n### F-8: a quoted template\n```\n\n" +
	"### F-4: nobody read this one\n\nNit.\n\n## Seen once\n\n### F-9: one walk only\n\n## Filed\n"

// withFindingItem is an item of the outcomes fixture naming a finding.
func withFindingItem(id, status, finding string) string {
	return strings.Replace(claimItem(id, "x", status, "feature"), "priority: high\n", "priority: high\nfinding: "+finding+"\n", 1)
}

// studyRepo is outRepo with product: and, on main, the report, T-15 (done
// and reworked by a fix) naming F-1, T-20 parked naming F-3, T-21 pending
// naming F-01 (F-1 by its whole number), then the extra files.
func studyRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	w, _ := outRepo(t, "product: {dir: docs/product}\n")
	files := map[string]string{
		"docs/product/studies/2026-12-01/report.md": studyReport,
		"docs/work-items/T-15.md":                   withFindingItem("T-15", "done", "2026-12-01/F-1"),
		"docs/work-items/T-20.md":                   withFindingItem("T-20", "parked", "2026-12-01/F-3"),
		"docs/work-items/T-21.md":                   withFindingItem("T-21", "pending", "2026-12-01/F-01"),
	}
	for p, b := range extra {
		files[p] = b
	}
	for p, b := range files {
		toolsWrite(t, w, p, b, 0o644)
	}
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "docs: the study and its items")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "fetch", "-q", "origin")
	return w
}

// outcomesOf runs log --outcomes offline and decodes its --json too.
func outcomesOf(t *testing.T, w string, args ...string) (string, map[string]any) {
	t.Helper()
	out, errs, code := shipRun(t, w, nil, append(append([]string{"--offline"}, args...), "log", "--outcomes")...)
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errs)
	}
	js, errs, code := shipRun(t, w, nil, append(append([]string{"--offline", "--json"}, args...), "log", "--outcomes")...)
	if code != 0 {
		t.Fatalf("--json exit %d:\n%s%s", code, js, errs)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(js), &v); err != nil {
		t.Fatalf("--json: %v\n%s", err, js)
	}
	return out, v
}

// studyLine is the row of the STUDY table for date, its fields.
func studyLine(t *testing.T, out, date string) string {
	t.Helper()
	if !strings.Contains(out, "\nSTUDY ") {
		t.Fatalf("no study section:\n%s", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) > 0 && f[0] == date {
			return strings.Join(f, " ")
		}
	}
	t.Fatalf("no row for %s:\n%s", date, out)
	return ""
}

func TestOutcomesStudies(t *testing.T) {
	t.Parallel()
	want := map[string]float64{"findings": 4, "taken": 2, "declined": 1, "neither": 1, "items": 3, "done": 1, "parked": 1, "reworked": 1}
	jsonStudy := func(t *testing.T, v map[string]any) map[string]any {
		t.Helper()
		ss, _ := v["studies"].([]any)
		if len(ss) != 1 {
			t.Fatalf("studies %v, want one", v["studies"])
		}
		s, _ := ss[0].(map[string]any)
		if s["date"] != "2026-12-01" || s["report"] != "docs/product/studies/2026-12-01/report.md" {
			t.Errorf("study %v", s)
		}
		for k, n := range want {
			if s[k] != n {
				t.Errorf("study %s = %v, want %v (%v)", k, s[k], n, s)
			}
		}
		return s
	}

	t.Run("T-081 AC-3: log --outcomes prints, per study report on the base, its date, findings, taken, declined, neither, and of the items taken how many are done, parked and reworked; --json carries the same counts", func(t *testing.T) {
		w := studyRepo(t, nil)
		out, v := outcomesOf(t, w)
		if got := studyLine(t, out, "2026-12-01"); got != "2026-12-01 4 2 1 1 3 1 1 1" {
			t.Errorf("study row %q, want 2026-12-01 4 2 1 1 3 1 1 1:\n%s", got, out)
		}
		if got := strings.Join(strings.Fields(studyLine(t, out, "STUDY")), " "); got != "STUDY FINDINGS TAKEN DECLINED NEITHER ITEMS DONE PARKED REWORKED" {
			t.Errorf("header:\n%s", out)
		}
		if strings.Contains(out, "finding ") {
			t.Errorf("a stray line with every item on the base naming a report's finding:\n%s", out)
		}
		jsonStudy(t, v)
		if _, ok := v["stray_findings"]; ok {
			t.Errorf("stray_findings with none: %v", v["stray_findings"])
		}

		// A finding filed and also marked declined is taken; a second
		// report counts on its own row, by date.
		w = studyRepo(t, map[string]string{
			"docs/product/studies/2026-12-01/report.md": strings.Replace(studyReport, "### F-1: the roadmap hides blocked items\n", "### F-1: the roadmap hides blocked items\n\n- declined: changed my mind\n", 1),
			"docs/product/studies/2026-11-02/report.md": "## Findings\n\n### F-1: one\n\n### F-2: two\n\nDeclined: no\n",
			"docs/product/studies/notadate/report.md":   "## Findings\n\n### F-1: one\n",
		})
		out, _ = outcomesOf(t, w)
		if got := studyLine(t, out, "2026-12-01"); got != "2026-12-01 4 2 1 1 3 1 1 1" {
			t.Errorf("study row %q, want taken to win over declined:\n%s", got, out)
		}
		if got := studyLine(t, out, "2026-11-02"); got != "2026-11-02 2 0 1 1 0 0 0 0" {
			t.Errorf("second study row %q:\n%s", got, out)
		}
		if strings.Index(out, "\n2026-11-02 ") > strings.Index(out, "\n2026-12-01 ") || strings.Contains(out, "notadate") {
			t.Errorf("studies not by date, or a directory that is no date read:\n%s", out)
		}
	})

	t.Run("T-081 AC-4: an item only on an unmerged filing branch, and a base item whose finding names a study or an F-n no report on the base holds, each print a line of their own and count for no study", func(t *testing.T) {
		w := studyRepo(t, map[string]string{
			"docs/work-items/T-22.md": withFindingItem("T-22", "pending", "2026-12-09/F-1"),
			"docs/work-items/T-23.md": withFindingItem("T-23", "done", "2026-12-01/F-7"),
		})
		// A filing branch, pushed and not merged, naming F-4.
		toolsGit(t, w, "checkout", "-q", "-b", "docs/T-9-file")
		toolsWrite(t, w, "docs/work-items/T-9.md", withFindingItem("T-9", "pending", "2026-12-01/F-4"), 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "docs(T-9): file")
		toolsGit(t, w, "push", "-q", "-u", "origin", "docs/T-9-file")
		// A branch claiming T-21 with the base's finding: no stray.
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "checkout", "-q", "-b", "feat/T-21-x")
		toolsWrite(t, w, "docs/work-items/T-21.md", withFindingItem("T-21", "in-progress", "2026-12-01/F-01"), 0o644)
		toolsGit(t, w, "commit", "-qam", "docs(T-21): claim")
		toolsGit(t, w, "push", "-q", "-u", "origin", "feat/T-21-x")
		// A report only on the study's branch is not on the base.
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "checkout", "-q", "-b", "docs/study-2026-12-09")
		toolsWrite(t, w, "docs/product/studies/2026-12-09/report.md", "## Findings\n\n### F-1: one\n", 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "docs: study")
		toolsGit(t, w, "push", "-q", "-u", "origin", "docs/study-2026-12-09")
		toolsGit(t, w, "checkout", "-q", "main")

		out, v := outcomesOf(t, w)
		if got := studyLine(t, out, "2026-12-01"); got != "2026-12-01 4 2 1 1 3 1 1 1" {
			t.Errorf("study row %q, want AC-3's counts, F-4 still neither:\n%s", got, out)
		}
		if strings.Contains(out, "\n2026-12-09 ") {
			t.Errorf("a report only on a branch is a study:\n%s", out)
		}
		lines := []string{
			"finding 2026-12-09/F-1: T-22 names no finding of the base's reports",
			"finding 2026-12-01/F-7: T-23 names no finding of the base's reports",
			"finding 2026-12-01/F-4: T-9 not on the base",
		}
		for _, l := range lines {
			if !strings.Contains(out, "\n"+l+"\n") {
				t.Errorf("no line %q:\n%s", l, out)
			}
		}
		if strings.Contains(out, "T-21 ") || strings.Count(out, "\nfinding ") != 3 {
			t.Errorf("stray lines other than the three:\n%s", out)
		}
		jsonStudy(t, v)
		strays, _ := v["stray_findings"].([]any)
		got := map[string]string{}
		for _, s := range strays {
			m, _ := s.(map[string]any)
			got[m["item"].(string)] = m["finding"].(string) + " " + m["reason"].(string)
		}
		for id, s := range map[string]string{"T-22": "2026-12-09/F-1 names no finding of the base's reports", "T-23": "2026-12-01/F-7 names no finding of the base's reports", "T-9": "2026-12-01/F-4 not on the base"} {
			if got[id] != s {
				t.Errorf("stray_findings[%s] = %q, want %q (%v)", id, got[id], s, strays)
			}
		}
		if len(got) != 3 {
			t.Errorf("stray_findings %v, want three", strays)
		}
	})

	t.Run("T-081 AC-5: with no study report on the base, log --outcomes prints no study section and the rest is what it prints with no product, and --json has no studies or stray_findings key", func(t *testing.T) {
		w, _ := outRepo(t, "product: {dir: docs/product}\n")
		// Items naming findings, a report only on a branch, and no
		// studies directory on the base.
		toolsWrite(t, w, "docs/work-items/T-21.md", withFindingItem("T-21", "pending", "2026-12-01/F-1"), 0o644)
		toolsWrite(t, w, "docs/product/personas/owner.md", "---\nid: owner\nname: Owner\n---\n", 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "docs: an item naming a finding")
		toolsGit(t, w, "push", "-q", "origin", "main")
		toolsGit(t, w, "checkout", "-q", "-b", "docs/study-2026-12-01")
		toolsWrite(t, w, "docs/product/studies/2026-12-01/report.md", studyReport, 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "docs: study")
		toolsGit(t, w, "push", "-q", "-u", "origin", "docs/study-2026-12-01")
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "fetch", "-q", "origin")

		bare := filepath.Join(t.TempDir(), "factory.yml")
		if err := os.WriteFile(bare, []byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		withProduct := filepath.Join(t.TempDir(), "factory.yml")
		b, err := os.ReadFile(filepath.Join(w, adapter.DefaultPath))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(withProduct, b, 0o644); err != nil {
			t.Fatal(err)
		}
		for name, args := range map[string][]string{"product, no report on the base": nil, "no product": {"--config", bare}} {
			out, v := outcomesOf(t, w, args...)
			if strings.Contains(out, "STUDY") || strings.Contains(out, "finding ") {
				t.Errorf("%s: a study section or a stray line:\n%s", name, out)
			}
			// T-131's origins line ends every outcomes report; the rest
			// ends where it did.
			rest, _, cut := strings.Cut(out, "\n\norigins: ")
			if !cut {
				t.Errorf("%s: no origins line last:\n%s", name, out)
			}
			if !strings.Contains(out, "\nMERGE ") || !strings.HasSuffix(rest+"\n", "reworked\n") {
				t.Errorf("%s: the rest of the output is not what it was:\n%s", name, out)
			}
			for _, k := range []string{"studies", "stray_findings"} {
				if _, ok := v[k]; ok {
					t.Errorf("%s: --json has %q: %v", name, k, v[k])
				}
			}
		}
		with, _ := outcomesOf(t, w, "--config", withProduct)
		without, _ := outcomesOf(t, w, "--config", bare)
		if with != without {
			t.Errorf("product: with no report changes the output:\n%s\nwithout:\n%s", with, without)
		}
	})
}
