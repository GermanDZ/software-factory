package brief

import (
	"fmt"
	"strings"
	"testing"
)

func TestEarlierPartCaps(t *testing.T) {
	t.Parallel()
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

func TestEarlierPartLeavesTheBaseOut(t *testing.T) {
	t.Parallel()
	t.Run("Not checked lines an earlier stage merged to the base are not this branch's; a verdict sha naming no commit gives the range from the base", func(t *testing.T) {
		_, dir := testsFixture(t)
		run(t, dir, "git", "switch", "-q", "main")
		write(t, dir, "docs/work-items/T-7/ship-notes.md", "## Not checked\n\n- Nit: a.go:1: stage one's line\n")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "stage 1 shipped")
		run(t, dir, "git", "push", "-q", "origin", "main")
		run(t, dir, "git", "switch", "-q", "feat/T-7-seventh")
		run(t, dir, "git", "merge", "-q", "--no-edit", "main")
		write(t, dir, "docs/work-items/T-7/ship-notes.md", "## Not checked\n\n- Nit: a.go:1: stage one's line\n- Nit: b.go:2: stage two's line\n")
		write(t, dir, "docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: pass\nsha: 0123456789abcdef0123456789abcdef01234567\n---\n\n- no findings\n")
		run(t, dir, "git", "add", "-A")
		run(t, dir, "git", "commit", "-qm", "notes")
		b, err := Build(engine(t, dir), "T-7", "judge-tests")
		if err != nil {
			t.Fatal(err)
		}
		at, end := strings.Index(b.Text, "## Earlier rounds"), strings.Index(b.Text, "## The step")
		part := b.Text[at:end]
		if !strings.Contains(part, "stage two's line") || strings.Contains(part, "stage one's line") {
			t.Errorf("the base's Not checked lines are shown, or the branch's are not:\n%s", part)
		}
		if strings.Contains(part, "0123456..HEAD") || !strings.Contains(part, "origin/main..HEAD") || strings.Contains(part, "- no findings") {
			t.Errorf("a sha naming no commit is used for the range, or no findings is a finding:\n%s", part)
		}
	})
}
