package statustest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// auditTitles are the titles of auditRepo's judged decisions, by id. None
// holds a verdict word, so a verdict printed anywhere is seen.
var auditTitles = map[string]string{
	"D-1": "Gates are tests",
	"D-2": "The base is main",
	"D-3": "Deploys wait for a human",
}

// auditRepo is a clone whose base holds four decisions, each proposed
// first with Context, Decision, Consequences, Origin and Supersedes
// paragraphs (D-3 with no Context), then judged in the owner's place: D-1
// accept, its judge editing its status, adding an Accepted by line and
// rewriting its Decision in the verdict's commit; D-2 Supersede (case
// kept), its Decision edited on the base after the verdict; D-3 person.
// D-4 is accepted by the owner and has no verdict. Each judgment's body
// holds words no decision holds.
func auditRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	run := func(when string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if args[0] == "init" || args[0] == "clone" {
			cmd.Dir = root
		}
		cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+when, "GIT_AUTHOR_DATE="+when,
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(when, msg string) {
		t.Helper()
		run(when, "add", "-A")
		run(when, "commit", "-qm", msg)
	}
	dec := func(id, title, status, accepted, context, decision string) string {
		s := "# " + id + " — " + title + "\n\n**Date**: 2026-11-01\n\n**status**: " + status + "\n\n"
		if accepted != "" {
			s += "**Accepted by**: " + accepted + "\n\n"
		}
		s += "**Origin**: origin-" + id + " words.\n\n"
		if context != "" {
			s += "**Context**: " + context + "\n\n"
		}
		return s + "**Decision**:\n\n" + decision + "\n\n**Consequences**: consequence-" + id + " words.\n\n**Supersedes**: supersedes-" + id + " words.\n"
	}
	first := func(id string) string {
		return "1. first-" + id + " decision words.\n2. second-" + id + " point words."
	}
	const start = "2026-11-01T10:00:00+01:00"
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	write(".claude/factory.yml", "forge: none\ndecisions: docs/decisions\njudges: [owner]\ntest_globs: [\"*_test.go\"]\n")
	write("docs/decisions/D-1.md", dec("D-1", auditTitles["D-1"], "proposed", "", "why-D-1 context words.", first("D-1")))
	write("docs/decisions/D-2.md", dec("D-2", auditTitles["D-2"], "proposed", "", "why-D-2 context words.", first("D-2")))
	write("docs/decisions/D-3.md", dec("D-3", auditTitles["D-3"], "proposed", "", "", first("D-3")))
	write("docs/decisions/D-4.md", dec("D-4", "The owner chose this", "accepted", "", "why-D-4 context words.", first("D-4")))
	commit(start, "init")
	verdict := func(id, v, when string, edit func()) {
		t.Helper()
		blob := run(when, "hash-object", "docs/decisions/"+id+".md")
		if edit != nil {
			edit()
		}
		write("docs/decisions/judgments/"+id+".md", "---\njudge: owner\nverdict: "+v+"\nsha: "+blob+"\n---\n\n## Reasons\n\n- judgereason-"+id+" words\n\n## Read\n\n- docs/decisions/"+id+".md\n")
		commit(when, "docs("+id+"): owner verdict")
	}
	verdict("D-1", "accept", "2026-11-10T09:00:00+01:00", func() {
		write("docs/decisions/D-1.md", dec("D-1", auditTitles["D-1"], "accepted",
			"owner judge, 2026-11-10, verdict docs/decisions/judgments/D-1.md",
			"why-D-1 context words.", "1. EDITED-D-1 decision words.\n2. second-D-1 point words."))
	})
	verdict("D-2", "Supersede", "2026-11-19T23:30:00+01:00", nil)
	verdict("D-3", "person", "2026-11-25T08:00:00+01:00", nil)
	write("docs/decisions/D-2.md", dec("D-2", auditTitles["D-2"], "superseded", "", "why-D-2 context words.", "1. LATER-D-2 decision words."))
	commit("2026-11-26T08:00:00+01:00", "docs(D-2): later edit")
	run("2026-11-26T08:00:00+01:00", "push", "-q", "origin", "main")
	return dir
}

// auditIn runs factory offline on repo from the directory cwd.
func auditIn(t *testing.T, cwd, repo string, args ...string) (string, string, int) {
	t.Helper()
	return factorytest.Run(t.Context(), cwd, nil, append([]string{"--repo", repo, "--offline"}, args...)...)
}

// auditOrder is the ids in the order the output names their titles, each
// title's line index; it fails the test when a title is printed twice.
func auditOrder(t *testing.T, out string) []string {
	t.Helper()
	var ids []string
	for _, l := range strings.Split(out, "\n") {
		for id, title := range auditTitles {
			if strings.Contains(l, title) {
				if !strings.Contains(l, id) {
					t.Errorf("the line with %s's title does not name %s: %q", id, id, l)
				}
				ids = append(ids, id)
			}
		}
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("%s's title is printed more than once:\n%s", id, out)
		}
		seen[id] = true
	}
	return ids
}

// auditDecisionLines is the output without its sheet line, whose path
// differs between runs.
func auditDecisionLines(out string) string {
	var keep []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "sheet ") {
			continue
		}
		keep = append(keep, l)
	}
	return strings.Join(keep, "\n")
}

// auditSheetLines reads a sheet's lines, the last newline dropped.
func auditSheetLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the sheet: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

var auditSeedLine = regexp.MustCompile(`^seed (\d+)$`)

func auditFirstLine(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(l) != "" {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

func TestDecisionsAudit(t *testing.T) {
	t.Parallel()
	repo := auditRepo(t)

	t.Run("T-118 AC-1: factory decisions --audit <n> prints seed <k>, then n judged decisions as proposed (id, title, Context, Decision), never the status, Accepted by or the verdict", func(t *testing.T) {
		t.Parallel()
		out, stderr, code := auditIn(t, t.TempDir(), repo, "decisions", "--audit", "3", "--seed", "1", "--out", filepath.Join(t.TempDir(), "s.tsv"))
		if code != 0 {
			t.Fatalf("--audit 3 --seed 1: exit %d\nstdout:\n%s\nstderr:\n%s", code, out, stderr)
		}
		if got := auditFirstLine(out); got != "seed 1" {
			t.Errorf("first line %q, want \"seed 1\":\n%s", got, out)
		}
		if ids := auditOrder(t, out); len(ids) != 3 {
			t.Errorf("printed %v, want D-1, D-2 and D-3 each once:\n%s", ids, out)
		}
		for _, want := range []string{
			"why-D-1 context words.", "first-D-1 decision words.", "second-D-1 point words.",
			"why-D-2 context words.", "first-D-2 decision words.", "second-D-2 point words.",
			"first-D-3 decision words.", "second-D-3 point words.",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("the decisions as proposed lack %q:\n%s", want, out)
			}
		}
		low := strings.ToLower(auditDecisionLines(out)) // the sheet's path holds the test's name
		for _, never := range []string{
			"edited-d-1", "later-d-2", // the judge's and the base's later edits
			"status", "proposed", "accepted", "superseded", "accepted by", "owner judge,",
			"origin-", "consequence-", "supersedes-", "judgments/",
			"judgereason-", "accept", "supersede", "person", "judge=",
			"owner chose", "why-d-4", "first-d-4", // D-4 has no owner verdict
		} {
			if strings.Contains(low, never) {
				t.Errorf("--audit printed %q:\n%s", never, out)
			}
		}
	})

	t.Run("T-118 AC-2: --seed <k> prints the same decisions in the same order on every run; with no --seed one is picked and printed", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()
		a, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", "7", "--out", filepath.Join(tmp, "a.tsv"))
		if code != 0 {
			t.Fatalf("--seed 7: exit %d\n%s\n%s", code, a, se)
		}
		b, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", "7", "--out", filepath.Join(tmp, "b.tsv"))
		if code != 0 {
			t.Fatalf("--seed 7 again: exit %d\n%s\n%s", code, b, se)
		}
		if auditFirstLine(a) != "seed 7" {
			t.Errorf("first line %q, want \"seed 7\"", auditFirstLine(a))
		}
		if auditDecisionLines(a) != auditDecisionLines(b) {
			t.Errorf("two runs with --seed 7 differ:\n%s\n----\n%s", a, b)
		}
		if oa, ob := auditOrder(t, a), auditOrder(t, b); len(oa) != 3 || strings.Join(oa, ",") != strings.Join(ob, ",") {
			t.Errorf("orders %v and %v, want the same three", oa, ob)
		}
		// A sample smaller than the population is the same too.
		c1, _, _ := auditIn(t, tmp, repo, "decisions", "--audit", "2", "--seed", "42", "--out", filepath.Join(tmp, "c1.tsv"))
		c2, _, _ := auditIn(t, tmp, repo, "decisions", "--audit", "2", "--seed", "42", "--out", filepath.Join(tmp, "c2.tsv"))
		if o1, o2 := auditOrder(t, c1), auditOrder(t, c2); len(o1) != 2 || strings.Join(o1, ",") != strings.Join(o2, ",") {
			t.Errorf("--audit 2 --seed 42 sampled %v then %v, want the same two", o1, o2)
		}

		r, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "3", "--out", filepath.Join(tmp, "r.tsv"))
		if code != 0 {
			t.Fatalf("no --seed: exit %d\n%s\n%s", code, r, se)
		}
		m := auditSeedLine.FindStringSubmatch(auditFirstLine(r))
		if m == nil {
			t.Fatalf("no --seed: first line %q is not seed <k>:\n%s", auditFirstLine(r), r)
		}
		again, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", m[1], "--out", filepath.Join(tmp, "again.tsv"))
		if code != 0 {
			t.Fatalf("--seed %s: exit %d\n%s\n%s", m[1], code, again, se)
		}
		if auditDecisionLines(r) != auditDecisionLines(again) {
			t.Errorf("the printed seed %s does not give the same sample:\n%s\n----\n%s", m[1], r, again)
		}
	})

	t.Run("T-118 AC-3: --out <path> writes the sheet, one <id>\\t line per sampled decision, and prints the path; with no --out it writes audit-sheet.tsv in the current directory", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()
		sheet := filepath.Join(tmp, "labels.tsv")
		out, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", "3", "--out", sheet)
		if code != 0 {
			t.Fatalf("--out: exit %d\n%s\n%s", code, out, se)
		}
		if !strings.Contains(out, sheet) {
			t.Errorf("the output does not name %s:\n%s", sheet, out)
		}
		order := auditOrder(t, out)
		lines := auditSheetLines(t, sheet)
		if len(lines) != len(order) || len(order) != 3 {
			t.Fatalf("sheet lines %q, printed order %v: want one line per sampled decision", lines, order)
		}
		for i, id := range order {
			if lines[i] != id+"\t" {
				t.Errorf("sheet line %d is %q, want %q", i+1, lines[i], id+"\t")
			}
		}
		// Fewer than the population: only the sampled ones.
		two := filepath.Join(tmp, "two.tsv")
		out2, _, _ := auditIn(t, tmp, repo, "decisions", "--audit", "2", "--seed", "3", "--out", two)
		o2 := auditOrder(t, out2)
		if l2 := auditSheetLines(t, two); len(o2) != 2 || len(l2) != 2 || l2[0] != o2[0]+"\t" || l2[1] != o2[1]+"\t" {
			t.Errorf("--audit 2: sheet %q, printed %v", l2, o2)
		}

		// No --out: audit-sheet.tsv in the directory the command runs in.
		cwd := t.TempDir()
		out, se, code = auditIn(t, cwd, repo, "decisions", "--audit", "3", "--seed", "3")
		if code != 0 {
			t.Fatalf("no --out: exit %d\n%s\n%s", code, out, se)
		}
		def := filepath.Join(cwd, "audit-sheet.tsv")
		if dl := auditSheetLines(t, def); strings.Join(dl, "\n") != strings.Join(lines, "\n") {
			t.Errorf("the default sheet holds %q, want %q", dl, lines)
		}
		if !strings.Contains(out, "audit-sheet.tsv") {
			t.Errorf("no --out: the output does not name the sheet:\n%s", out)
		}

		// A sheet already there holds the owner's labels: refused, kept.
		labelled := []byte("D-1\taccept\nD-2\tperson\n")
		if err := os.WriteFile(sheet, labelled, 0o644); err != nil {
			t.Fatal(err)
		}
		out, se, code = auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", "3", "--out", sheet)
		if code == 0 {
			t.Errorf("--out on an existing sheet exited 0:\n%s", out)
		}
		if !strings.Contains(se, sheet) {
			t.Errorf("the refusal does not name %s:\n%s", sheet, se)
		}
		if b, _ := os.ReadFile(sheet); string(b) != string(labelled) {
			t.Errorf("the existing sheet was changed to %q", b)
		}
	})

	t.Run("T-118 AC-6: with fewer judged decisions than n, --audit samples all of them and prints sampled <m> of <n> asked", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()
		out, se, code := auditIn(t, tmp, repo, "decisions", "--audit", "5", "--seed", "1", "--out", filepath.Join(tmp, "s.tsv"))
		if code != 0 {
			t.Fatalf("--audit 5: exit %d\n%s\n%s", code, out, se)
		}
		if !regexp.MustCompile(`(?m)^sampled 3 of 5 asked$`).MatchString(out) {
			t.Errorf("--audit 5 over 3 judged does not print \"sampled 3 of 5 asked\":\n%s", out)
		}
		if ids := auditOrder(t, out); len(ids) != 3 {
			t.Errorf("--audit 5 printed %v, want all three judged", ids)
		}
		if l := auditSheetLines(t, filepath.Join(tmp, "s.tsv")); len(l) != 3 {
			t.Errorf("--audit 5: sheet %q, want three lines", l)
		}
		// Exactly the population: no such line.
		out, se, code = auditIn(t, tmp, repo, "decisions", "--audit", "3", "--seed", "1", "--out", filepath.Join(tmp, "t.tsv"))
		if code != 0 || strings.Contains(out, "sampled") {
			t.Errorf("--audit 3 over 3 judged: exit %d, want no sampled line:\n%s\n%s", code, out, se)
		}
		// n must be at least one.
		if out, _, code := auditIn(t, tmp, repo, "decisions", "--audit", "0", "--out", filepath.Join(tmp, "z.tsv")); code == 0 {
			t.Errorf("--audit 0 exited 0:\n%s", out)
		}
	})
}

func TestDecisionsAuditRead(t *testing.T) {
	t.Parallel()
	repo := auditRepo(t)
	sheetOf := func(t *testing.T, body string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "sheet.tsv")
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// D-1 agrees in another case, D-3 agrees in capitals, D-2 differs from
	// the judge's Supersede; D-4 has no verdict, D-9 no decision, one label
	// is blank, one unknown, and the empty line is no line.
	const mixed = "D-1\tAccept\nD-2\tperson\nD-3\tPERSON\nD-4\taccept\nD-9\taccept\nD-1\t\nD-2\tmaybe\n\n"
	lineRe := func(s string) *regexp.Regexp { return regexp.MustCompile(`(?m)^` + s + `$`) }

	t.Run("T-118 AC-4: --audit-read <sheet> prints agree <a>/<b> (<p>%) over the counted lines, labels and verdicts compared case-insensitively", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()
		out, se, code := auditIn(t, tmp, repo, "decisions", "--audit-read", sheetOf(t, mixed))
		if code != 0 {
			t.Fatalf("--audit-read: exit %d\n%s\n%s", code, out, se)
		}
		if !lineRe(`agree 2/3 \(67%\)`).MatchString(out) {
			t.Errorf("want \"agree 2/3 (67%%)\":\n%s", out)
		}
		// Supersede in the judge's case agrees with supersede; rounding down.
		out, _, code = auditIn(t, tmp, repo, "decisions", "--audit-read", sheetOf(t, "D-1\tsupersede\nD-2\tsupersede\nD-3\taccept\n"))
		if code != 0 || !lineRe(`agree 1/3 \(33%\)`).MatchString(out) {
			t.Errorf("exit %d, want \"agree 1/3 (33%%)\":\n%s", code, out)
		}
		// Every counted line agrees.
		out, _, code = auditIn(t, tmp, repo, "decisions", "--audit-read", sheetOf(t, "D-1\taccept\nD-2\tSUPERSEDE\nD-3\tperson\n"))
		if code != 0 || !lineRe(`agree 3/3 \(100%\)`).MatchString(out) {
			t.Errorf("exit %d, want \"agree 3/3 (100%%)\":\n%s", code, out)
		}
	})

	t.Run("T-118 AC-5: --audit-read prints one differ line per counted line that differs and skipped <s> for blank, unknown or unjudged lines, exit 0", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()
		out, se, code := auditIn(t, tmp, repo, "decisions", "--audit-read", sheetOf(t, mixed))
		if code != 0 {
			t.Fatalf("--audit-read: exit %d\n%s\n%s", code, out, se)
		}
		differ := regexp.MustCompile(`(?m)^differ .*$`).FindAllString(out, -1)
		if len(differ) != 1 || !regexp.MustCompile(`^differ D-2 owner=person judge=(?i:supersede)$`).MatchString(differ[0]) {
			t.Errorf("differ lines %q, want one \"differ D-2 owner=person judge=Supersede\":\n%s", differ, out)
		}
		if !lineRe(`skipped 4`).MatchString(out) {
			t.Errorf("want \"skipped 4\" (D-4, D-9, a blank label, an unknown one):\n%s", out)
		}

		// Nothing counted: no differ line, every line skipped, still exit 0.
		out, se, code = auditIn(t, tmp, repo, "decisions", "--audit-read", sheetOf(t, "D-1\t\nD-2\nD-3\t  \n"))
		if code != 0 {
			t.Fatalf("a sheet with no label: exit %d\n%s\n%s", code, out, se)
		}
		if strings.Contains(out, "differ") || !lineRe(`skipped 3`).MatchString(out) || !regexp.MustCompile(`(?m)^agree 0/0\b`).MatchString(out) {
			t.Errorf("a sheet with no label: want agree 0/0, no differ line, skipped 3:\n%s", out)
		}

		// A sheet that cannot be read is an error, not a report.
		out, _, code = auditIn(t, tmp, repo, "decisions", "--audit-read", filepath.Join(tmp, "missing.tsv"))
		if code == 0 || strings.Contains(out, "agree") {
			t.Errorf("a missing sheet: exit %d:\n%s", code, out)
		}
	})
}
