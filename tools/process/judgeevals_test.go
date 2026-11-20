package process

import (
	"os"
	"path/filepath"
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
