package brief

import (
	"fmt"
	"strings"
	"testing"
)

func TestEarlierPartCaps(t *testing.T) {
	t.Run("the earlier part shows the last five rounds, ten findings each, and names the rest", func(t *testing.T) {
		_, dir := testsFixture(t)
		for n := 1; n <= 6; n++ {
			if n > 1 {
				write(t, dir, "x.go", fmt.Sprintf("package x\n\nfunc X() int { return %d }\n", n))
				run(t, dir, "git", "rm", "-q", "docs/work-items/T-7/judgments/tests.md")
				run(t, dir, "git", "add", "-A")
				run(t, dir, "git", "commit", "-qm", "fix")
			}
			var fs []string
			for i := 1; i <= 12; i++ {
				fs = append(fs, fmt.Sprintf("Important: x.go:%d: round %d finding %d", i, n, i))
			}
			judge(t, dir, "fail", strings.Join(fs, "\n- "))
		}
		e := engine(t, dir)
		b, err := Build(e, "T-7", "judge-tests")
		if err != nil {
			t.Fatal(err)
		}
		part := ""
		off := 0
		for _, p := range b.Parts {
			if p.Name == "earlier" {
				part = b.Text[off : off+p.Bytes]
			}
			off += p.Bytes
		}
		if !strings.HasPrefix(part, "\n## Earlier rounds") {
			t.Fatalf("no earlier part:\n%s", b.Text)
		}
		if strings.Contains(part, "Round 1:") || !strings.Contains(part, "1 older round not shown") || !strings.Contains(part, "### Round 2:") || !strings.Contains(part, "### Round 6:") {
			t.Errorf("not the last five rounds:\n%s", part)
		}
		if !strings.Contains(part, "round 6 finding 10\n") || strings.Contains(part, "round 6 finding 11") || !strings.Contains(part, "2 more in that file at") {
			t.Errorf("findings not capped at ten:\n%s", part)
		}
	})
}
