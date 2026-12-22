package mergetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// The helpers here are prefixed out*; they reuse toolsGit, toolsWrite,
// toolsPathDir, claimGit, claimItem and shipRun.

// outFakeGH answers `gh api graphql` with $GH_PRS, fails when
// $GH_FAIL is set, logs each call's first three words to $GH_LOG, and fails on anything else
// so a report never passes on an empty answer.
const outFakeGH = `#!/bin/sh
echo "$1 $2 $3" >> "$GH_LOG"
if [ -n "$GH_FAIL" ]; then echo "gh: not logged in" >&2; exit 4; fi
case "$*" in
  "api graphql --paginate "*) cat "$GH_PRS"; exit 0 ;;
esac
echo "fake gh: unknown call: $*" >&2
exit 1
`

// outRepo is a clone of a bare origin whose main holds: the adapter (with
// extra appended), a filing merge adding T-1 and T-15 as pending, T-1's
// branch (a fix naming it, a tests verdict reading "Pass", then done)
// merged with --no-ff, T-15's branch (a failing tests verdict, then done)
// merged with --no-ff, then on main a fix naming T-15, a feat
// naming T-1 and a fix naming ST-1. It returns the clone and the merge
// commits by name: file, T-1, T-15, and the fix naming T-15.
func outRepo(t *testing.T, extra string) (string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	origin, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	toolsGit(t, w, "config", "user.email", "t@example.com")
	toolsGit(t, w, "config", "user.name", "t")
	toolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+extra, 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "init")
	commit := func(msg string, files map[string]string) {
		for p, b := range files {
			toolsWrite(t, w, p, b, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", msg)
	}
	merge := func(branch string) string {
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge pull request from x/"+branch, branch)
		return claimGit(w, "rev-parse", "HEAD")
	}
	item := func(id, status string) string { return claimItem(id, "x", status, "feature") }
	m := map[string]string{}

	toolsGit(t, w, "checkout", "-q", "-b", "docs/T-1-file")
	commit("docs(T-1): file", map[string]string{"docs/work-items/T-1.md": item("T-1", "pending"), "docs/work-items/T-15.md": item("T-15", "pending")})
	m["file"] = merge("docs/T-1-file")

	toolsGit(t, w, "checkout", "-q", "-b", "feat/T-1-a")
	commit("feat(a): a (T-1)", map[string]string{"a.go": "package a\n"})
	commit("fix(a): z (T-1)", map[string]string{"a.go": "package a // fixed\n"})
	commit("docs(T-1): tests judged", map[string]string{"docs/work-items/T-1/judgments/tests.md": "---\njudge: tests\nverdict: \" Pass \"\nsha: 0000000\n---\n"})
	commit("docs(T-1): done", map[string]string{"docs/work-items/T-1.md": item("T-1", "done")})
	m["T-1"] = merge("feat/T-1-a")

	toolsGit(t, w, "checkout", "-q", "-b", "feat/T-15-b")
	commit("feat(b): b (T-15)", map[string]string{"b.go": "package b\n"})
	commit("docs(T-15): tests judged", map[string]string{"docs/work-items/T-15/judgments/tests.md": "---\njudge: tests\nverdict: fail\nsha: 0000000\n---\n\n- a finding\n"})
	commit("docs(T-15): done", map[string]string{"docs/work-items/T-15.md": item("T-15", "done")})
	m["T-15"] = merge("feat/T-15-b")

	commit("fix(b): y (T-15)", map[string]string{"b.go": "package b // fixed\n"})
	m["fix"] = claimGit(w, "rev-parse", "HEAD")
	commit("feat(a): more (T-1)", map[string]string{"a.go": "package a // more\n"})
	commit("fix(c): w (ST-1)", map[string]string{"c.go": "package c\n"})
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "fetch", "-q", "origin")
	return w, m
}

// outPRs is the fake forge's answer: the filing pull request (#1), T-1's
// (#2: 3.5 hours, none of its commits after it opened) and T-15's (#3: 12
// hours, one of its two commits after it opened).
func outPRs(m map[string]string) string {
	// One object per pull request, as gh's --jq prints them.
	return `{"number":1,"url":"u/1","createdAt":"2026-01-01T08:00:00Z","mergedAt":"2026-01-01T09:00:00Z","mergeCommit":{"oid":"` + m["file"] + `"},"headRefOid":"h1","commits":[{"committedDate":"2026-01-01T07:00:00Z"}]}
{"number":2,"url":"u/2","createdAt":"2026-01-01T10:00:00Z","mergedAt":"2026-01-01T13:30:00Z","mergeCommit":{"oid":"` + m["T-1"] + `"},"headRefOid":"h2","commits":[{"committedDate":"2026-01-01T09:00:00Z"},{"committedDate":"2026-01-01T09:30:00Z"},{"committedDate":"2026-01-01T09:45:00Z"}]}
{"number":3,"url":"u/3","createdAt":"2026-01-02T00:00:00Z","mergedAt":"2026-01-02T12:00:00Z","mergeCommit":{"oid":"` + m["T-15"] + `"},"headRefOid":"h3","commits":[{"committedDate":"2026-01-01T23:00:00Z"},{"committedDate":"2026-01-02T03:00:00Z"}]}
`
}

// outGH puts outFakeGH first on PATH, answering with prs; it returns the
// environment and the fake's log.
func outGH(t *testing.T, prs string, extra ...string) (env []string, logFile string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": outFakeGH})
	s := t.TempDir()
	logFile = filepath.Join(s, "log")
	toolsWrite(t, s, "prs.json", prs, 0o644)
	env = []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_PRS=" + filepath.Join(s, "prs.json")}
	return append(env, extra...), logFile
}

// outNote is the note under the item rows, as the report prints it.
const outNote = "merged as opened passes over commits that change only work item files, and merges, one with conflicts resolved by hand included; reworked counts only fix commits that name the item: a floor."

// outRows are the report's rows as fields, by item, after checking the
// header, the two totals lines and the note; "(totals)" holds the
// totals lines as written.
func outRows(t *testing.T, out string) map[string][]string {
	t.Helper()
	// The item block ends at the first blank line; the merge table is
	// below it (T-049).
	out, _, _ = strings.Cut(out, "\n\n")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 4 || strings.Join(strings.Fields(lines[0]), " ") != "ITEM PR HOURS AFTER WORK TESTS REWORKED" {
		t.Fatalf("no header:\n%s", out)
	}
	if last := lines[len(lines)-1]; last != outNote {
		t.Fatalf("last line %q, want the note:\n%s", last, out)
	}
	totals := lines[len(lines)-3 : len(lines)-1]
	if !strings.HasPrefix(totals[0], "merged as opened  ") || !strings.HasPrefix(totals[1], "reworked  ") {
		t.Fatalf("no totals lines above the note:\n%s", out)
	}
	rows := map[string][]string{"(totals)": totals}
	var order []string
	for _, l := range lines[1 : len(lines)-3] {
		f := strings.Fields(l)
		rows[f[0]] = f
		order = append(order, f[0])
	}
	rows["(order)"] = order
	return rows
}

// outJSON is log --outcomes --json as a script reads it.
type outJSON struct {
	Rows []struct {
		ID          string   `json:"id"`
		Merge       string   `json:"merge"`
		PR          *int     `json:"pr"`
		Hours       *float64 `json:"hours"`
		After       *int     `json:"commits_after_opening"`
		TestsPassed bool     `json:"tests_passed"`
		Reworked    []struct {
			SHA     string `json:"sha"`
			Subject string `json:"subject"`
		} `json:"reworked"`
	} `json:"rows"`
	Totals struct {
		MergedAsOpened *outSplit `json:"merged_as_opened"`
		Reworked       outSplit  `json:"reworked"`
	} `json:"totals"`
	Note string `json:"note"`
}

type outCount struct {
	N  int `json:"n"`
	Of int `json:"of"`
}

type outSplit struct {
	All         outCount `json:"all"`
	TestsPassed outCount `json:"tests_passed"`
	NotPassed   outCount `json:"not_passed"`
}

func outLogged(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOutcomes(t *testing.T) {
	t.Parallel()
	t.Run("T-019 AC-1: factory log --outcomes lists each merged item with the hours from opening to merge and the commits after opening, from the forge; the filing pull request is no row", func(t *testing.T) {
		w, m := outRepo(t, "")
		env, logFile := outGH(t, outPRs(m))
		out, errs, code := shipRun(t, w, env, "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		rows := outRows(t, out)
		if got := strings.Join(rows["(order)"], " "); got != "T-1 T-15" {
			t.Fatalf("rows %q, want T-1 T-15 (no row for the filing pull request):\n%s", got, out)
		}
		if got := strings.Join(rows["T-1"], " "); got != "T-1 #2 3.5 0 0 pass -" {
			t.Errorf("T-1 row %q, want T-1 #2 3.5 0 0 pass -", got)
		}
		if got := strings.Join(rows["T-15"][:6], " "); got != "T-15 #3 12.0 1 1 -" {
			t.Errorf("T-15 row %q, want T-15 #3 12.0 1 1 -", got)
		}
		if calls := outLogged(t, logFile); calls != "api graphql --paginate\n" {
			t.Errorf("gh calls %q, want one paginated call", calls)
		}
	})

	t.Run("T-019 AC-1: offline, with forge none, or when gh fails, the pull request columns are dashes, rework is still read and the command exits 0", func(t *testing.T) {
		check := func(t *testing.T, w string, m map[string]string, env []string, args ...string) string {
			t.Helper()
			out, errs, code := shipRun(t, w, env, args...)
			if code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out, errs)
			}
			rows := outRows(t, out)
			if got := strings.Join(rows["T-1"], " "); got != "T-1 - - - - pass -" {
				t.Errorf("T-1 row %q, want T-1 - - - - pass -", got)
			}
			if got := strings.Join(rows["T-15"][:7], " "); got != "T-15 - - - - - "+m["fix"][:7] {
				t.Errorf("T-15 row %q, want dashes and the fix %s", got, m["fix"][:7])
			}
			return errs
		}
		t.Run("offline", func(t *testing.T) {
			w, m := outRepo(t, "")
			env, logFile := outGH(t, outPRs(m))
			check(t, w, m, env, "--offline", "log", "--outcomes")
			if calls := outLogged(t, logFile); calls != "" {
				t.Errorf("offline ran gh: %q", calls)
			}
		})
		t.Run("forge none", func(t *testing.T) {
			w, m := outRepo(t, "forge: none\n")
			env, logFile := outGH(t, outPRs(m))
			check(t, w, m, env, "log", "--outcomes")
			if calls := outLogged(t, logFile); calls != "" {
				t.Errorf("forge none ran gh: %q", calls)
			}
		})
		t.Run("gh fails", func(t *testing.T) {
			w, m := outRepo(t, "")
			env, _ := outGH(t, outPRs(m), "GH_FAIL=1")
			if errs := check(t, w, m, env, "log", "--outcomes"); !strings.Contains(errs, "factory: pull requests not read:") {
				t.Errorf("stderr %q, want the note that pull requests were not read", errs)
			}
		})
	})

	t.Run("T-019 AC-2: an item is reworked by a later fix commit on the base naming it, and the row names that commit; T-1 is not reworked by a fix naming T-15, nor by its own fix before the merge", func(t *testing.T) {
		w, m := outRepo(t, "")
		env, _ := outGH(t, outPRs(m))
		out, errs, code := shipRun(t, w, env, "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		rows := outRows(t, out)
		if got := strings.Join(rows["T-15"][6:], " "); got != m["fix"][:7]+" fix(b): y (T-15)" {
			t.Errorf("T-15 reworked %q, want %s fix(b): y (T-15)", got, m["fix"][:7])
		}
		if got := rows["T-1"][len(rows["T-1"])-1]; got != "-" {
			t.Errorf("T-1 reworked %q, want -: neither its own pre-merge fix, T-15's, a feat naming it nor ST-1's counts", got)
		}
	})

	t.Run("T-019 AC-3: the totals show merged as opened and reworked over merged items, each split by whether the merged branch held a passing tests verdict; offline merged as opened is a dash", func(t *testing.T) {
		w, m := outRepo(t, "")
		env, _ := outGH(t, outPRs(m))
		out, errs, code := shipRun(t, w, env, "log", "--outcomes")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		want := []string{
			"merged as opened  1/2  (tests passed 1/1, not passed 0/1)",
			"reworked  1/2  (tests passed 0/1, not passed 1/1)",
		}
		if got := outRows(t, out)["(totals)"]; strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("totals:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		out, errs, code = shipRun(t, w, env, "--offline", "log", "--outcomes")
		if code != 0 {
			t.Fatalf("offline exit %d:\n%s%s", code, out, errs)
		}
		want[0] = "merged as opened  -"
		if got := outRows(t, out)["(totals)"]; strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("offline totals:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})

	t.Run("T-019 AC-4: factory log --outcomes --json prints the same rows and totals, the global --json is the same, and no done item prints an empty rows list", func(t *testing.T) {
		w, m := outRepo(t, "")
		env, _ := outGH(t, outPRs(m))
		out, errs, code := shipRun(t, w, env, "log", "--outcomes", "--json")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		if g, _, _ := shipRun(t, w, env, "--json", "log", "--outcomes"); g != out {
			t.Errorf("factory --json log --outcomes differs from log --outcomes --json:\n%s\n%s", g, out)
		}
		var got outJSON
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		if len(got.Rows) != 2 || got.Rows[0].ID != "T-1" || got.Rows[1].ID != "T-15" {
			t.Fatalf("rows %+v, want T-1 then T-15", got.Rows)
		}
		t1, t15 := got.Rows[0], got.Rows[1]
		if t1.PR == nil || *t1.PR != 2 || t1.Hours == nil || *t1.Hours != 3.5 || t1.After == nil || *t1.After != 0 || !t1.TestsPassed || len(t1.Reworked) != 0 || t1.Merge != m["T-1"] {
			t.Errorf("T-1 row %+v, want #2, 3.5 hours, 0 after, passed, not reworked, merge %s", t1, m["T-1"])
		}
		if t15.PR == nil || *t15.PR != 3 || t15.After == nil || *t15.After != 1 || t15.TestsPassed || len(t15.Reworked) != 1 || t15.Reworked[0].SHA != m["fix"] || t15.Reworked[0].Subject != "fix(b): y (T-15)" {
			t.Errorf("T-15 row %+v, want #3, 1 after, not passed, reworked by %s", t15, m["fix"])
		}
		mao, rw := got.Totals.MergedAsOpened, got.Totals.Reworked
		if mao == nil || *mao != (outSplit{All: outCount{1, 2}, TestsPassed: outCount{1, 1}, NotPassed: outCount{0, 1}}) {
			t.Errorf("merged_as_opened %+v, want the table's 1/2 (1/1, 0/1)", mao)
		}
		if rw != (outSplit{All: outCount{1, 2}, TestsPassed: outCount{0, 1}, NotPassed: outCount{1, 1}}) {
			t.Errorf("reworked %+v, want the table's 1/2 (0/1, 1/1)", rw)
		}
		if got.Note != outNote {
			t.Errorf("note %q", got.Note)
		}

		empty, _ := claimRepo(t, "", map[string]string{"T-9": claimItem("T-9", "x", "pending", "feature")})
		out, errs, code = shipRun(t, empty, env, "--offline", "log", "--outcomes", "--json")
		if code != 0 {
			t.Fatalf("no done items: exit %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, `"rows": []`) || !strings.Contains(out, `"merged_as_opened": null`) {
			t.Errorf("no done items printed:\n%s\nwant \"rows\": [] and merged_as_opened null", out)
		}
	})

	t.Run("log --outcomes with --raw is a usage error", func(t *testing.T) {
		w, m := outRepo(t, "")
		env, _ := outGH(t, outPRs(m))
		for _, args := range [][]string{{"log", "--outcomes", "--raw"}, {"log", "--outcomes", "--raw", "--json"}} {
			if out, errs, code := shipRun(t, w, env, args...); code == 0 || !strings.Contains(errs, "usage:") {
				t.Errorf("%v: exit %d, stderr %q, stdout %q; want a usage error", args, code, errs, out)
			}
		}
	})
}
