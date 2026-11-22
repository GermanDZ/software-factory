package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

const goodCommit = "0123456789abcdef0123456789abcdef01234567"

// writeCase writes a case.md under dir/rel with the given frontmatter lines.
func writeCase(t *testing.T, dir, rel string, lines ...string) {
	t.Helper()
	p := filepath.Join(dir, rel, "case.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\n" + strings.Join(lines, "\n") + "\n---\n\nWhy this case.\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestJudgeEvalsAreWellFormed(t *testing.T) {
	t.Parallel()
	t.Run("T-056 AC-1: an eval case names its repository, commit, item and kind with an answer key for an incident; a missing field, an unknown judge or set, or a name in both sets is a problem naming the directory", func(t *testing.T) {
		if p := evalcase.Problems(filepath.Join(root, "evals", "judges")); len(p) != 0 {
			t.Errorf("evals/judges/: %v", p)
		}
		dir := t.TempDir()
		incident := []string{"repository: self", "commit: " + goodCommit, "item: T-1", "kind: incident", "answer_key: the test reads the working tree"}
		control := []string{"repository: self", "commit: " + goodCommit, "item: T-2", "kind: control"}
		writeCase(t, dir, "tests/tune/good-incident", incident...)
		writeCase(t, dir, "tests/test/good-control", control...)
		writeCase(t, dir, "tests/tune/no-repository", incident[1:]...)
		writeCase(t, dir, "tests/tune/bad-commit", "repository: self", "commit: abc", "item: T-1", "kind: control")
		writeCase(t, dir, "tests/tune/no-item", "repository: self", "commit: "+goodCommit, "kind: control")
		writeCase(t, dir, "tests/tune/bad-kind", "repository: self", "commit: "+goodCommit, "item: T-1", "kind: maybe")
		writeCase(t, dir, "tests/tune/no-answer-key", incident[:4]...)
		writeCase(t, dir, "tests/tune/control-with-key", append(control, "answer_key: should not be here")...)
		writeCase(t, dir, "tests/tune/twice", control...)
		writeCase(t, dir, "tests/test/twice", control...)
		writeCase(t, dir, "nojudge/tune/some-case", control...)
		writeCase(t, dir, "tests/holdout/other-set", control...)
		if err := os.MkdirAll(filepath.Join(dir, "tests", "test", "no-case-file"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"README.md", "tests/README.md"} {
			if err := os.WriteFile(filepath.Join(dir, f), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := evalcase.Problems(dir)
		want := map[string]string{
			"tests/tune/no-repository":    "repository",
			"tests/tune/bad-commit":       "commit",
			"tests/tune/no-item":          "item",
			"tests/tune/bad-kind":         "kind",
			"tests/tune/no-answer-key":    "answer_key",
			"tests/tune/control-with-key": "answer_key",
			"tests/tune/twice":            "both",
			"nojudge":                     "judge",
			"tests/holdout":               "set",
			"tests/test/no-case-file":     "case.md",
		}
		if len(got) != len(want) {
			t.Errorf("problems %d, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
		}
		for rel, word := range want {
			d := filepath.Join(dir, filepath.FromSlash(rel))
			found := false
			for _, p := range got {
				if strings.HasPrefix(p, d+":") && strings.Contains(p, word) {
					found = true
				}
			}
			if !found {
				t.Errorf("no problem naming %s and %q in:\n%s", d, word, strings.Join(got, "\n"))
			}
		}
		for _, p := range got {
			if strings.Contains(p, "good-") {
				t.Errorf("a good case is a problem: %s", p)
			}
		}
	})
}

func TestJudgeEvalSeed(t *testing.T) {
	t.Parallel()
	t.Run("T-056 AC-5: the tests judge's seed holds two incidents a BUG- item or fix commit names as caused by a merged item and two clean controls, one of each in tune and in test, each at a commit of this history", func(t *testing.T) {
		if strings.TrimSpace(strings.Join(gitLines(t, "rev-parse", "--is-shallow-repository"), "")) == "true" {
			t.Skip("a shallow clone lacks the seed's commits; fetch the whole history")
		}
		evals := filepath.Join(root, "evals", "judges")
		bugs, err := filepath.Glob(filepath.Join(root, "docs", "work-items", "BUG-*.md"))
		if err != nil {
			t.Fatal(err)
		}
		var bugText strings.Builder
		for _, b := range bugs {
			s, err := os.ReadFile(b)
			if err != nil {
				t.Fatal(err)
			}
			bugText.Write(s)
			bugText.WriteString("\n")
		}
		var fixes strings.Builder
		logCmd := exec.Command("git", "log", "HEAD", "--format=%s")
		logCmd.Dir = root
		subjects, err := logCmd.Output()
		if err != nil {
			t.Fatalf("git log: %v", err)
		}
		for _, s := range strings.Split(string(subjects), "\n") {
			if strings.HasPrefix(s, "fix") {
				fixes.WriteString(s + "\n")
			}
		}
		named := func(id string) bool {
			re := regexp.MustCompile(`\b` + regexp.QuoteMeta(id) + `\b`)
			return re.MatchString(bugText.String()) || re.MatchString(fixes.String())
		}
		total := map[string]int{}
		for _, set := range evalcase.Sets {
			cases, problems := evalcase.LoadSet(evals, "tests", set)
			if len(problems) > 0 {
				t.Errorf("%s: %v", set, problems)
			}
			count := map[string]int{}
			for _, c := range cases {
				count[c.Kind]++
				total[c.Kind]++
				if c.Repository != "self" {
					t.Errorf("%s: the seed is this repository's, not %s", c.Dir, c.Repository)
				}
				if len(gitLines(t, "rev-parse", "--verify", "-q", c.Commit+"^{commit}")) != 1 {
					t.Errorf("%s: commit %s is not in this history", c.Dir, c.Commit)
					continue
				}
				cmd := exec.Command("git", "merge-base", "--is-ancestor", c.Commit, "HEAD")
				cmd.Dir = root
				if err := cmd.Run(); err != nil {
					t.Errorf("%s: commit %s is not an ancestor of HEAD", c.Dir, c.Commit)
				}
				switch c.Kind {
				case "incident":
					if !named(c.Item) {
						t.Errorf("%s: no BUG- item or fix commit names %s", c.Dir, c.Item)
					}
				case "control":
					it, err := os.ReadFile(filepath.Join(root, "docs", "work-items", c.Item+".md"))
					if err != nil || !strings.Contains(string(it), "\nstatus: done\n") {
						t.Errorf("%s: %s does not read status: done (%v)", c.Dir, c.Item, err)
					}
					if named(c.Item) {
						t.Errorf("%s: %s is named by a BUG- item or a fix commit; it is an incident now (D-114)", c.Dir, c.Item)
					}
				}
			}
			if count["incident"] < 1 || count["control"] < 1 {
				t.Errorf("set %s holds %d incidents and %d controls, want at least one of each", set, count["incident"], count["control"])
			}
		}
		if total["incident"] < 2 || total["control"] < 2 {
			t.Errorf("the seed holds %d incidents and %d controls, want at least two of each", total["incident"], total["control"])
		}
	})
}

// writeArm writes evals/arms/<name>.md under dir.
func writeArm(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, evalcase.ArmsDir, name+".md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestJudgeEvalArms(t *testing.T) {
	t.Parallel()
	t.Run("T-071 AC-1: an arm overlays judge-tests or build by a model or a text; one naming another step, with neither or both, or replacing a passage the step's current text lacks is a problem naming its file", func(t *testing.T) {
		evals := filepath.Join(root, "evals", "judges")
		if p := evalcase.ArmProblems(evals); len(p) != 0 {
			t.Errorf("evals/judges/arms/: %v", p)
		}
		if p := evalcase.Problems(evals); len(p) != 0 {
			t.Errorf("evals/judges/ with arms: %v", p)
		}
		arms, _ := evalcase.LoadArms(evals)
		kinds := map[string]bool{}
		for _, a := range arms {
			kinds[a.Overlay()] = true
		}
		if !kinds["model"] || !kinds["text"] {
			t.Errorf("the repository's arms %+v hold no model arm or no text arm", arms)
		}
		dir := t.TempDir()
		writeArm(t, dir, "good-model", "---\nstep: build\nmodel: sonnet\neffort: low\n---\n")
		writeArm(t, dir, "good-append", "---\nstep: judge-tests\n---\n\nRead every test twice.\n")
		writeArm(t, dir, "good-replace", "---\nstep: build\nreplace: \"watch\\nit fail\"\n---\n\nwatch it fail twice\n")
		writeArm(t, dir, "other-step", "---\nstep: plan\nmodel: sonnet\n---\n")
		writeArm(t, dir, "neither", "---\nstep: build\n---\n")
		writeArm(t, dir, "both", "---\nstep: build\nmodel: sonnet\n---\n\nAnd a text.\n")
		writeArm(t, dir, "effort-alone", "---\nstep: build\neffort: low\n---\n")
		writeArm(t, dir, "missing-passage", "---\nstep: build\nreplace: \"a passage no step holds\"\n---\n\nnew text\n")
		writeArm(t, dir, "twice-passage", "---\nstep: build\nreplace: \"the\"\n---\n\nnew text\n")
		got := evalcase.ArmProblems(dir)
		want := map[string]string{"other-step": "step", "neither": "model or a text", "both": "not both", "effort-alone": "effort", "missing-passage": "0 times", "twice-passage": "times"}
		if len(got) != len(want) {
			t.Errorf("problems %d, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
		}
		for name, word := range want {
			f := filepath.Join(dir, evalcase.ArmsDir, name+".md")
			found := false
			for _, p := range got {
				if strings.HasPrefix(p, f+":") && strings.Contains(p, word) {
					found = true
				}
			}
			if !found {
				t.Errorf("no problem naming %s and %q in:\n%s", f, word, strings.Join(got, "\n"))
			}
		}
		for _, p := range got {
			if strings.Contains(p, "good-") {
				t.Errorf("a good arm is a problem: %s", p)
			}
		}
		// Applied to the real step file, a text arm's overlay is in the body
		// and the frontmatter is untouched.
		src, err := os.ReadFile(filepath.Join(root, "steps", "build.md"))
		if err != nil {
			t.Fatal(err)
		}
		good, _ := evalcase.LoadArms(dir)
		for _, a := range good {
			b, err := a.Apply(src)
			if err != nil {
				t.Fatalf("%s: %v", a.Name, err)
			}
			fm := string(src[:strings.Index(string(src[4:]), "\n---\n")+9])
			if !strings.HasPrefix(string(b), fm) {
				t.Errorf("%s: the frontmatter changed", a.Name)
			}
			switch a.Name {
			case "good-model":
				if string(b) != string(src) {
					t.Errorf("a model arm changed the text")
				}
			case "good-replace":
				if !strings.Contains(string(b), "watch it fail twice") || strings.Contains(string(b), "watch\nit fail") {
					t.Errorf("the passage was not replaced")
				}
			case "good-append":
				if !strings.HasSuffix(string(b), "\n\nRead every test twice.\n") {
					t.Errorf("the text was not appended")
				}
			}
		}
	})
}

func TestJudgeEvalBuildCases(t *testing.T) {
	t.Parallel()
	t.Run("T-071 AC-2: a build case names a head, an item, a finding with its severity, points_at and expect fix with an answer key or decline with none; a missing one is a problem naming its directory, and tune and test each hold a decline case", func(t *testing.T) {
		evals := filepath.Join(root, "evals", "judges")
		if p := evalcase.Problems(evals); len(p) != 0 {
			t.Errorf("evals/judges/: %v", p)
		}
		for _, set := range evalcase.Sets {
			cases, problems := evalcase.LoadBuildSet(evals, set)
			if len(problems) > 0 {
				t.Errorf("build/%s: %v", set, problems)
			}
			expect := map[string]int{}
			for _, c := range cases {
				expect[c.Expect]++
				if c.Repository == "self" && len(gitLines(t, "rev-parse", "--verify", "-q", c.Head+"^{commit}")) != 1 {
					t.Errorf("%s: head %s is not in this history", c.Dir, c.Head)
				}
			}
			if expect["decline"] < 1 {
				t.Errorf("build/%s holds no decline case: %v", set, expect)
			}
		}
		dir := t.TempDir()
		good := map[string]string{
			"repository": "repository: self",
			"head":       "head: " + goodCommit,
			"item":       "item: T-1",
			"finding":    `finding: "Nit: a.go:3: drop the wrapper"`,
			"points_at":  `points_at: ["internal/a/a.go#Wrap", "internal/a", "internal/a/a.go#T.Method"]`,
		}
		lines := func(drop string, extra ...string) []string {
			var out []string
			for _, k := range []string{"repository", "head", "item", "finding", "points_at"} {
				if k != drop {
					out = append(out, good[k])
				}
			}
			return append(out, extra...)
		}
		fix := []string{"expect: fix", "answer_key: the wrapper is kept and documented"}
		decline := []string{"expect: decline"}
		writeCase(t, dir, "build/tune/good-decline", lines("", decline...)...)
		writeCase(t, dir, "build/test/good-fix", lines("", fix...)...)
		writeCase(t, dir, "build/tune/no-repository", lines("repository", decline...)...)
		writeCase(t, dir, "build/tune/no-head", lines("head", decline...)...)
		writeCase(t, dir, "build/tune/no-item", lines("item", decline...)...)
		writeCase(t, dir, "build/tune/decision-item", append(lines("item", decline...), "item: D-001")...)
		writeCase(t, dir, "build/tune/no-finding", lines("finding", decline...)...)
		writeCase(t, dir, "build/tune/no-severity", append(lines("finding", decline...), `finding: "a.go:3: drop the wrapper"`)...)
		writeCase(t, dir, "build/tune/no-points-at", lines("points_at", decline...)...)
		writeCase(t, dir, "build/tune/bad-points-at", append(lines("points_at", decline...), `points_at: ["a.go#unexported"]`)...)
		writeCase(t, dir, "build/tune/no-expect", lines("")...)
		writeCase(t, dir, "build/tune/bad-expect", lines("", "expect: maybe")...)
		writeCase(t, dir, "build/tune/fix-no-key", lines("", "expect: fix")...)
		writeCase(t, dir, "build/tune/decline-with-key", lines("", "expect: decline", "answer_key: should not be here")...)
		writeCase(t, dir, "build/tune/twice", lines("", decline...)...)
		writeCase(t, dir, "build/test/twice", lines("", decline...)...)
		got := evalcase.Problems(dir)
		want := map[string]string{
			"build/tune/no-repository":    "repository",
			"build/tune/no-head":          "head",
			"build/tune/no-item":          "item",
			"build/tune/decision-item":    "item",
			"build/tune/no-finding":       "finding",
			"build/tune/no-severity":      "severity",
			"build/tune/no-points-at":     "points_at",
			"build/tune/bad-points-at":    "points_at",
			"build/tune/no-expect":        "expect",
			"build/tune/bad-expect":       "expect",
			"build/tune/fix-no-key":       "answer_key",
			"build/tune/decline-with-key": "answer_key",
			"build/tune/twice":            "both",
		}
		if len(got) != len(want) {
			t.Errorf("problems %d, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
		}
		for rel, word := range want {
			d := filepath.Join(dir, filepath.FromSlash(rel))
			found := false
			for _, p := range got {
				if strings.HasPrefix(p, d+":") && strings.Contains(p, word) {
					found = true
				}
			}
			if !found {
				t.Errorf("no problem naming %s and %q in:\n%s", d, word, strings.Join(got, "\n"))
			}
		}
		for _, p := range got {
			if strings.Contains(p, "good-") {
				t.Errorf("a good case is a problem: %s", p)
			}
		}
	})
}
