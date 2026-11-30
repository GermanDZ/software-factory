package tools

import (
	"strings"
	"testing"
)

func TestRetick(t *testing.T) {
	t.Parallel()
	t.Run("T-087 AC-4: retick takes the box whose whole label reads it, not a longer label elsewhere, and leaves a long fence's checkboxes alone", func(t *testing.T) {
		t.Parallel()
		body := "## Test plan\n\n- [x] Low risk paths covered\n- [x] the page loads\n\n" +
			"````markdown\n```\n```\n- [ ] Low risk — in a fence\n````\n\n" +
			"## Risk classification\n\n- [ ] **Low risk** — additive\n- [x] **High risk**\n"
		out, found := retick(body, "Low risk", "R-1", "m.md")
		if !found {
			t.Fatalf("no box found:\n%s", out)
		}
		for _, want := range []string{"- [x] Low risk paths covered\n- [x] the page loads", "- [ ] Low risk — in a fence", "- [x] **Low risk** — additive\n- [ ] **High risk**\n\nRe-ticked by the merge judge (`m.md`): R-1"} {
			if !strings.Contains(out, want) {
				t.Errorf("the body lacks %q:\n%s", want, out)
			}
		}
	})
}
