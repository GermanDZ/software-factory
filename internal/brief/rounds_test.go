package brief

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "-qm", msg)
}

// roundFindings are the findings of round n: two, so the brief must carry
// every one, not the last round's alone.
func roundFindings(n int) string {
	return fmt.Sprintf("- AC-1 names no output, round %d\n- AC-1 cannot be reached from outside, round %d\n", n, n)
}

// specRoundsFixture pushes n rounds of the spec loop on T-7 to the base:
// the item rewritten, then a spec fail at its new blob. It returns the blobs.
func specRoundsFixture(t *testing.T, n int) (string, []string) {
	t.Helper()
	dir := specFixture(t)
	var shas []string
	for i := 1; i <= n; i++ {
		write(t, dir, "docs/work-items/T-7.md", fmt.Sprintf("---\nid: T-7\ntitle: seventh\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-7\n\nRevision %d.\n", i))
		sha := gitOut(t, dir, "hash-object", "docs/work-items/T-7.md")
		write(t, dir, "docs/work-items/T-7/judgments/spec.md", "---\njudge: spec\nverdict: fail\nsha: "+sha+"\n---\n\n## Findings\n\n"+roundFindings(i))
		commitAll(t, dir, fmt.Sprintf("round %d", i))
		shas = append(shas, sha)
	}
	run(t, dir, "git", "push", "-q", "origin", "main")
	return dir, shas
}

// testsRoundsFixture claims and builds T-7 on a branch and commits n rounds
// of the tests loop: a fix deleting the verdict, then a fail at the new head.
func testsRoundsFixture(t *testing.T, n int) (string, []string) {
	t.Helper()
	dir := specFixture(t)
	run(t, dir, "git", "switch", "-q", "-c", "feat/T-7-x")
	write(t, dir, "docs/work-items/T-7.md", "---\nid: T-7\ntitle: seventh\nstatus: in-progress\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n\n# T-7\n")
	write(t, dir, "docs/work-items/T-7/plan.md", "# plan\n\n## Owner questions\n\nNone.\n")
	write(t, dir, "x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: x\", func(t *testing.T) {})\n}\n")
	var heads []string
	for i := 1; i <= n; i++ {
		write(t, dir, "x.go", fmt.Sprintf("package x\n\nfunc X() int { return %d }\n", i))
		_ = os.Remove(filepath.Join(dir, "docs/work-items/T-7/judgments/tests.md"))
		commitAll(t, dir, fmt.Sprintf("build round %d", i))
		head := gitOut(t, dir, "rev-parse", "HEAD")
		write(t, dir, "docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: fail\nsha: "+head+"\n---\n\n## Findings\n\n"+roundFindings(i))
		commitAll(t, dir, "docs(T-7): tests judged")
		heads = append(heads, head)
	}
	run(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-x")
	return dir, heads
}

func TestRoundsBrief(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		judge   string
		fixture func(*testing.T, int) (string, []string)
	}{{"spec", specRoundsFixture}, {"tests", testsRoundsFixture}} {
		t.Run("T-055 AC-3: the owner judge's brief for an item the "+c.judge+" judge failed three times shows every round's findings under its round and sha", func(t *testing.T) {
			dir, shas := c.fixture(t, 3)
			b, err := Build(engine(t, dir), "T-7", "")
			if err != nil {
				t.Fatal(err)
			}
			if b.State.State != state.NeedsOwner || b.Step.Skill != "sf-judge-owner" {
				t.Fatalf("state %s, step %s; want needs-owner, sf-judge-owner", b.State.State, b.Step.Skill)
			}
			at := strings.Index(b.Text, "## The rounds")
			if at < 0 {
				t.Fatalf("no rounds part:\n%s", b.Text)
			}
			rounds := b.Text[at:]
			if !strings.Contains(rounds, "The "+c.judge+" judge failed it in 3 rounds in a row") || strings.Contains(rounds, "### Stop ") {
				t.Fatalf("a judge's rounds are not worded for the judge:\n%s", rounds)
			}
			last := 0
			for i, sha := range shas {
				head := fmt.Sprintf("### Round %d: the %s judge at %s", i+1, c.judge, sha[:7])
				h := strings.Index(rounds, head)
				if h < last {
					t.Fatalf("round %d's heading %q missing or out of order:\n%s", i+1, head, rounds)
				}
				last = h
				for _, f := range []string{fmt.Sprintf("AC-1 names no output, round %d", i+1), fmt.Sprintf("AC-1 cannot be reached from outside, round %d", i+1)} {
					fi := strings.Index(rounds[h:], "- "+f)
					next := strings.Index(rounds[h+len(head):], "### Round")
					if fi < 0 || (next >= 0 && fi > next+len(head)) {
						t.Fatalf("round %d lacks %q under its heading:\n%s", i+1, f, rounds)
					}
				}
			}
			if !slices.ContainsFunc(b.Parts, func(p Part) bool { return p.Name == "rounds" }) {
				t.Fatalf("no rounds part measured: %v", b.Parts)
			}
		})
	}

	t.Run("T-055 AC-3: under the limit, the build's brief of a refuted item has no rounds part", func(t *testing.T) {
		dir, _ := testsRoundsFixture(t, 2)
		b, err := Build(engine(t, dir), "T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if b.State.State != state.Refuted || strings.Contains(b.Text, "## The rounds") {
			t.Fatalf("state %s; brief:\n%s", b.State.State, b.Text)
		}
	})
}
