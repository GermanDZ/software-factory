package claimtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
	"github.com/GermanDZ/software-factory/internal/items"
)

// verdictRepo is a claimed T-1 that reads built under judges: [tests]: a
// test on its branch names AC-1. It returns the clone and T-1's worktree.
func verdictRepo(t *testing.T) (w, wt string) {
	t.Helper()
	w, _ = claimRepo(t, "judges: [tests]\n", map[string]string{"T-1": claimItem("T-1", "Judge it", "pending", "feature")})
	if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "claim", "T-1"); code != 0 {
		t.Fatalf("factory claim T-1: exit %d\n%s%s", code, out, errs)
	}
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, wt, "a/one_test.go", "// T-1 AC-1: x\n", 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "work")
	if got := verdictState(t, w); !strings.Contains(got, "built") {
		t.Fatalf("the fixture's T-1 does not read built:\n%s", got)
	}
	return w, wt
}

func verdictState(t *testing.T, w string) string {
	t.Helper()
	out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "state", "T-1")
	if code != 0 {
		t.Fatalf("factory state T-1: exit %d\n%s%s", code, out, errs)
	}
	return out
}

// verdictAnswer writes T-1's answer at the default path and returns it.
func verdictAnswer(t *testing.T, wt string, answer any) string {
	t.Helper()
	b, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(wt, "docs/work-items/T-1/judgments/tests.answer.json")
	toolsWrite(t, wt, "docs/work-items/T-1/judgments/tests.answer.json", string(b), 0o644)
	return p
}

type verdictFinding = map[string]string

func TestVerdictTool(t *testing.T) {
	t.Parallel()

	t.Run("T-112 AC-1: factory verdict writes the tests verdict from the answer and commits it on the item's branch", func(t *testing.T) {
		t.Parallel()
		got := toolsList(t, bin, toolsRepo(t, "", "feat/T-2-x"), t.TempDir())
		if got["verdict"].Source != "built-in" {
			t.Errorf("factory tools --json lists verdict as %+v, want built-in", got["verdict"])
		}
		w, wt := verdictRepo(t)
		head := claimGit(wt, "rev-parse", "HEAD")
		answer := verdictAnswer(t, wt, map[string]any{
			"verdict": "fail",
			"body":    "## Criteria\n\n| Criterion | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |",
			"findings": []verdictFinding{
				{"severity": "Important", "text": "a/one_test.go:1: asserts nothing"},
				{"severity": "nit", "text": "a/one_test.go:1: the name\nis long"},
			},
		})
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1", "tests"); code != 0 {
			t.Fatalf("factory verdict T-1 tests: exit %d\n%s%s", code, out, errs)
		}
		raw := claimGit(wt, "show", "HEAD:docs/work-items/T-1/judgments/tests.md")
		var fm map[string]string
		body, err := items.Frontmatter([]byte(raw), &fm)
		if err != nil {
			t.Fatalf("the verdict's frontmatter does not parse: %v\n%s", err, raw)
		}
		for _, k := range []string{"judge", "verdict", "sha", "step_hash", "release", "model", "effort"} {
			if fm[k] == "" {
				t.Errorf("the verdict's frontmatter has no %s:\n%s", k, raw)
			}
		}
		if fm["judge"] != "tests" || fm["verdict"] != "fail" || fm["sha"] != head {
			t.Errorf("the verdict's frontmatter is %v, want judge tests, verdict fail, sha %s", fm, head)
		}
		// The four fields are what the judge's brief says it runs with.
		bout, berrs, bcode := factorytest.ShipRun(t, w, nil, "--offline", "--json", "brief", "T-1", "--step", "judge-tests")
		var br map[string]any
		if bcode != 0 || json.Unmarshal([]byte(bout), &br) != nil {
			t.Fatalf("factory --json brief T-1 --step judge-tests: exit %d\n%s%s", bcode, bout, berrs)
		}
		for _, k := range []string{"step_hash", "release", "model", "effort"} {
			if fm[k] != br[k] {
				t.Errorf("the verdict's %s is %q, the brief's %q", k, fm[k], br[k])
			}
		}
		criteria, findings, ok := strings.Cut(string(body), "## Findings\n")
		if !ok || !strings.Contains(criteria, "| AC-1 | a/one_test.go:1 |") {
			t.Errorf("the verdict has no body before ## Findings:\n%s", body)
		}
		want := "\n- Important: a/one_test.go:1: asserts nothing\n- Nit: a/one_test.go:1: the name is long"
		if strings.TrimSpace(findings) != strings.TrimSpace(want) {
			t.Errorf("the verdict's findings are\n%s\nwant\n%s", findings, want)
		}
		if s := claimGit(wt, "log", "-1", "--format=%s"); s != "docs(T-1): tests judged" {
			t.Errorf("the head commit is %q", s)
		}
		if p := claimGit(wt, "rev-parse", "HEAD^"); p != head {
			t.Errorf("the verdict's commit's parent is %s, want the sha it names, %s", p, head)
		}
		if files := claimGit(wt, "show", "--name-only", "--format=", "HEAD"); files != "docs/work-items/T-1/judgments/tests.md" {
			t.Errorf("the verdict's commit touches %q, want the verdict alone", files)
		}
		if _, err := os.Stat(answer); !os.IsNotExist(err) {
			t.Errorf("the answer is still there: %v", err)
		}
		if s := claimGit(wt, "status", "--porcelain", "--untracked-files=all"); s != "" {
			t.Errorf("the worktree is not clean after the verdict:\n%s", s)
		}
		if got := verdictState(t, w); !strings.Contains(got, "refuted") {
			t.Errorf("T-1 does not read refuted after a fail verdict:\n%s", got)
		}
	})

	t.Run("T-112 AC-2: each finding of the answer is one finding note under its severity's heading", func(t *testing.T) {
		t.Parallel()
		w, wt := verdictRepo(t)
		verdictAnswer(t, wt, map[string]any{
			"verdict": "fail",
			"body":    "| Criterion | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |",
			"findings": []verdictFinding{
				{"severity": "Important", "text": "IMP-MARK asserts nothing\nNit: but this is not a nit"},
				{"severity": "Nit", "text": "NIT-MARK the name\n- is not a finding of its own"},
				{"severity": "Pre-existing", "text": "PRE-MARK the base's test is slow"},
			},
		})
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1", "tests"); code != 0 {
			t.Fatalf("factory verdict T-1 tests: exit %d\n%s%s", code, out, errs)
		}
		out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "--json", "state", "T-1")
		if code != 0 {
			t.Fatalf("factory --json state T-1: exit %d\n%s%s", code, out, errs)
		}
		var st struct {
			State string   `json:"state"`
			Notes []string `json:"notes"`
		}
		if err := json.Unmarshal([]byte(out), &st); err != nil {
			t.Fatalf("factory --json state T-1: %v\n%s", err, out)
		}
		// The notes after each heading, up to the next heading.
		var under string
		got := map[string][]string{}
		for _, n := range st.Notes {
			switch {
			case strings.HasSuffix(n, "its Important findings:"):
				under = "important"
			case strings.HasPrefix(n, "its Nit and Pre-existing findings:"):
				under = "rest"
			case under != "":
				got[under] = append(got[under], n)
			}
		}
		want := map[string][]string{
			"important": {"Important: IMP-MARK asserts nothing Nit: but this is not a nit"},
			"rest":      {"Nit: NIT-MARK the name - is not a finding of its own", "Pre-existing: PRE-MARK the base's test is slow"},
		}
		if st.State != "refuted" || !reflect.DeepEqual(got, want) {
			t.Errorf("factory state T-1 reads %s with the findings %q under their headings, want refuted with %q; notes:\n%s", st.State, got, want, strings.Join(st.Notes, "\n"))
		}
	})

	faults := []struct {
		name   string
		answer map[string]any
		says   string
	}{
		{"no verdict", map[string]any{"body": "x", "findings": []verdictFinding{}}, "no verdict"},
		{"an unknown severity", map[string]any{"verdict": "fail", "findings": []verdictFinding{{"severity": "Minor", "text": "x"}}}, `"Minor"`},
		{"a body line starting - ", map[string]any{"verdict": "pass", "body": "intro\n- x"}, "body line 2"},
		{"a body line starting * after indentation", map[string]any{"verdict": "pass", "body": "intro\n\n  * y"}, "body line 3"},
	}
	for _, f := range faults {
		t.Run("T-112 AC-4: an answer with "+f.name+" is refused and nothing is written", func(t *testing.T) {
			t.Parallel()
			w, wt := verdictRepo(t)
			head := claimGit(wt, "rev-parse", "HEAD")
			answer := verdictAnswer(t, wt, f.answer)
			out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1", "tests")
			if code == 0 || !strings.Contains(errs, f.says) {
				t.Errorf("factory verdict exited %d, want non-zero naming %q:\n%s%s", code, f.says, out, errs)
			}
			if h := claimGit(wt, "rev-parse", "HEAD"); h != head {
				t.Errorf("the branch moved from %s to %s", head, h)
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/judgments/tests.md")); !os.IsNotExist(err) {
				t.Errorf("a refused answer left tests.md in the worktree: %v", err)
			}
			if claimGit(wt, "cat-file", "-e", "HEAD:docs/work-items/T-1/judgments/tests.md") != "" || claimGit(wt, "ls-tree", "-r", "--name-only", "HEAD", "docs/work-items/T-1/judgments") != "" {
				t.Error("a refused answer's verdict is at HEAD")
			}
			if _, err := os.Stat(answer); !os.IsNotExist(err) {
				t.Errorf("a refused answer is left untracked in the worktree: %v", err)
			}
			if got := verdictState(t, w); !strings.Contains(got, "built") {
				t.Errorf("T-1 does not read built after a refused answer:\n%s", got)
			}
		})
	}

	t.Run("T-112 AC-4: with no answer on a built item, factory verdict exits non-zero", func(t *testing.T) {
		t.Parallel()
		w, wt := verdictRepo(t)
		head := claimGit(wt, "rev-parse", "HEAD")
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1"); code == 0 || !strings.Contains(errs, "no answer") {
			t.Errorf("factory verdict T-1 with no answer exited %d:\n%s%s", code, out, errs)
		}
		if h := claimGit(wt, "rev-parse", "HEAD"); h != head {
			t.Errorf("the branch moved from %s to %s", head, h)
		}
	})

	t.Run("an answer the judge staged and did not commit is written as any other, and the verdict's commit leaves it out", func(t *testing.T) {
		t.Parallel()
		w, wt := verdictRepo(t)
		verdictAnswer(t, wt, map[string]any{"verdict": "pass", "body": "fine"})
		toolsGit(t, wt, "add", "-A")
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1"); code != 0 {
			t.Fatalf("factory verdict T-1 with a staged answer: exit %d\n%s%s", code, out, errs)
		}
		if files := claimGit(wt, "show", "--name-only", "--format=", "HEAD"); files != "docs/work-items/T-1/judgments/tests.md" {
			t.Errorf("the verdict's commit touches %q, want the verdict alone", files)
		}
		if st := claimGit(wt, "status", "--porcelain"); st != "" {
			t.Errorf("the worktree is not clean after the verdict:\n%s", st)
		}
	})

	t.Run("the verdict's commit runs no hook a session could have planted", func(t *testing.T) {
		t.Parallel()
		w, wt := verdictRepo(t)
		hooks := filepath.Join(claimGit(wt, "rev-parse", "--path-format=absolute", "--git-common-dir"), "hooks")
		marker := filepath.Join(t.TempDir(), "ran")
		for _, h := range []string{"pre-commit", "commit-msg", "post-commit"} {
			toolsWrite(t, hooks, h, "#!/bin/sh\necho "+h+" >> '"+marker+"'\nexit 1\n", 0o755)
		}
		verdictAnswer(t, wt, map[string]any{"verdict": "pass", "body": "fine"})
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1"); code != 0 {
			t.Fatalf("factory verdict T-1 under planted hooks: exit %d\n%s%s", code, out, errs)
		}
		if b, err := os.ReadFile(marker); err == nil {
			t.Errorf("the verdict's commit ran hooks: %s", b)
		}
	})

	t.Run("a judge other than tests is refused", func(t *testing.T) {
		t.Parallel()
		w, _ := verdictRepo(t)
		if out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "verdict", "T-1", "spec"); code == 0 || !strings.Contains(errs, "not yet") {
			t.Errorf("factory verdict T-1 spec exited %d:\n%s%s", code, out, errs)
		}
	})
}
