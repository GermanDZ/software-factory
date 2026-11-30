package adapter

import (
	"strings"
	"testing"
)

func TestMergeRubric(t *testing.T) {
	t.Parallel()
	t.Run("T-087 AC-1: merge_rubric is taken under merge self and refused where no merge judge runs", func(t *testing.T) {
		t.Parallel()
		a, err := Parse([]byte("merge: self\nmerge_rubric: ./docs/merge-rubric.md\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if a.MergeRubric != "docs/merge-rubric.md" || !a.MergeJudged() {
			t.Errorf("merge_rubric = %q, judged %v; want docs/merge-rubric.md cleaned and judged", a.MergeRubric, a.MergeJudged())
		}
		if a, err := Parse([]byte("merge: self\n"), "factory.yml"); err != nil || a.MergeRubric != "" || a.MergeJudged() {
			t.Errorf("unset merge_rubric = %q, %v, judged %v; want empty and not judged", a.MergeRubric, err, a.MergeJudged())
		}
		for _, c := range []struct{ yml, rule string }{
			{"merge: owner\nmerge_rubric: r.md\n", "needs merge: self"},
			{"merge_rubric: r.md\n", "needs merge: self"},
			{"merge: self\nforge: none\nmerge_rubric: r.md\n", "needs a forge"},
			{"merge: self\nmerge_rubric: /etc/r.md\n", "is absolute"},
			{"merge: self\nmerge_rubric: ../r.md\n", "holds .."},
			{"merge: self\nmerge_rubric: docs/../../r.md\n", "holds .."},
			{"merge: self\nmerge_rubric: .\n", "inside the repository"},
			{"merge: self\nmerge_rubric: \" r.md\"\n", "inside the repository"},
		} {
			_, err := Parse([]byte(c.yml), "factory.yml")
			if err == nil || !strings.Contains(err.Error(), c.rule) || !strings.Contains(err.Error(), "merge_rubric") {
				t.Errorf("%q: err = %v, want one naming merge_rubric and %q", c.yml, err, c.rule)
			}
		}
	})
}
