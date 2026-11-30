package prtest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// kazeNotes are ship notes filled from kaze-webapp's template shape,
// ticking High risk, with a fenced example and a comment that are not the
// risk boxes, and a second section with a checkbox of its own.
const kazeNotes = "## Summary\n\nAdds a page.\n\n```\n- [x] **Low risk** (an example, not a box)\n```\n\n## Risk classification\n\n<!-- Tick exactly one.\n- [ ] **Low risk** -->\n- [ ] **Low risk** — additive, no migration\n- [x] **High risk** — any of the following:\n  - a migration\n  - auth\n\n## Staging checks\n\n- [ ] the page loads\n"

func TestMergeJudgeReticks(t *testing.T) {
	t.Parallel()
	pr := func(t *testing.T, m *factorytest.MergeJudge) string {
		t.Helper()
		if out, errs, code := shipRun(t, m.W, m.Env, "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr T-1 exited %d:\n%s%s", code, out, errs)
		}
		return shipRead(t, m.Body)
	}
	t.Run("T-087 AC-4: under a current merge verdict factory pr ticks the verdict's box alone in the risk section, with one line naming the judge's reason, and the same body on a second run", func(t *testing.T) {
		t.Parallel()
		m := factorytest.NewMergeJudge(t, true, "")
		m.Commit(t, "docs/work-items/T-1/ship-notes.md", kazeNotes)
		m.Verdict(t, "merge", "Low risk", "R-1 Additive: it only adds a page")
		body := pr(t, m)
		for _, want := range []string{
			"- [x] **Low risk** — additive, no migration\n- [ ] **High risk** — any of the following:\n  - a migration\n  - auth\n\nRe-ticked by the merge judge (`docs/work-items/T-1/judgments/merge.md`): R-1 Additive: it only adds a page\n",
			"- [x] **Low risk** (an example, not a box)",
			"<!-- Tick exactly one.\n- [ ] **Low risk** -->",
			"- [ ] the page loads",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
		if n := strings.Count(body, "Re-ticked by the merge judge"); n != 1 {
			t.Errorf("the re-tick line is there %d times:\n%s", n, body)
		}
		if n := strings.Count(body, "## Risk classification"); n != 1 {
			t.Errorf("## Risk classification is there %d times:\n%s", n, body)
		}
		if again := pr(t, m); again != body {
			t.Errorf("a second run changed the body:\n%s\n---\n%s", body, again)
		}
	})

	t.Run("T-087 AC-4: a hold, no verdict, a box no checkbox reads, or no rubric leave the notes' tick", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, verdict, box string
			rubric             bool
			line               string
		}{
			{"no verdict", "", "", true, ""},
			{"hold", "hold", "High risk", true, ""},
			{"no rubric", "merge", "Low risk", false, ""},
			{"unknown box", "merge", "Medium risk", true, "- The merge judge's box \"Medium risk\": no checkbox in the body reads it"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				m := factorytest.NewMergeJudge(t, c.rubric, "")
				m.Commit(t, "docs/work-items/T-1/ship-notes.md", kazeNotes)
				if c.verdict != "" {
					m.Verdict(t, c.verdict, c.box, "R-2")
				}
				body := pr(t, m)
				if !strings.Contains(body, "- [ ] **Low risk** — additive, no migration\n- [x] **High risk**") || strings.Contains(body, "Re-ticked") {
					t.Errorf("the notes' tick changed:\n%s", body)
				}
				if c.line != "" && !strings.Contains(body, c.line) {
					t.Errorf("Not checked lacks %q:\n%s", c.line, body)
				}
			})
		}
	})
}
