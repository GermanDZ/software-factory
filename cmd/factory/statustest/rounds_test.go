package statustest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// roundsClone files T-7 on the base and pushes n rounds of the spec loop
// there: the item rewritten, then the spec judge's fail at its new blob,
// with one finding naming the round. It returns each round's blob.
func roundsClone(t *testing.T, n int) (string, []string) {
	t.Helper()
	dir := clone(t, map[string]string{"docs/work-items/T-7.md": item("T-7", "pending")})
	var shas []string
	for i := 1; i <= n; i++ {
		write(t, dir, "docs/work-items/T-7.md", item("T-7", "pending")+fmt.Sprintf("\nRevision %d.\n", i))
		sha := strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/work-items/T-7.md"))
		write(t, dir, "docs/work-items/T-7/judgments/spec.md", "---\njudge: spec\nverdict: fail\nsha: "+sha+"\n---\n\n## Findings\n\n"+
			fmt.Sprintf("- AC-1 names no output, round %d\n- AC-1 cannot be reached from outside, round %d\n", i, i))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", fmt.Sprintf("round %d", i))
		shas = append(shas, sha)
	}
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir, shas
}

func TestJudgeRoundsInStatus(t *testing.T) {
	t.Parallel()
	t.Run("T-055 AC-1: factory status and status --json read three spec fails as needs-owner with the rounds; two as unready", func(t *testing.T) {
		dir, _ := roundsClone(t, 2)
		if s := states(t, factory(t, dir, "--json", "status", "--all"))["T-7"]; s.State != "unready" || s.Next != "sf-revise-item" {
			t.Fatalf("two rounds: %+v", s)
		}

		dir, shas := roundsClone(t, 3)
		out := factory(t, dir, "--json", "status")
		s := states(t, out)["T-7"]
		if s.State != "needs-owner" || s.Next != "sf-judge-owner" {
			t.Fatalf("three rounds, --json: %+v", s)
		}
		type row struct {
			ID     string `json:"id"`
			Rounds []struct {
				Judge, Subject, Commit string
				Findings               []string
			} `json:"rounds"`
		}
		var rows []row
		if err := json.Unmarshal([]byte(out), &rows); err != nil {
			var one row
			if err := json.Unmarshal([]byte(out), &one); err != nil {
				t.Fatalf("status --json: %v\n%s", err, out)
			}
			rows = []row{one}
		}
		for _, r := range rows {
			if r.ID != "T-7" {
				continue
			}
			if len(r.Rounds) != 3 || r.Rounds[2].Subject != shas[2] || r.Rounds[0].Judge != "spec" || len(r.Rounds[1].Findings) != 2 {
				t.Fatalf("rounds in --json: %+v", r.Rounds)
			}
		}
		text := factory(t, dir, "status")
		line := ""
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(l, "T-7 ") {
				line = l
			}
		}
		if !strings.Contains(line, "needs-owner") || !strings.Contains(line, "sf-judge-owner") || !strings.Contains(text, "failed it in 3 rounds") {
			t.Fatalf("status:\n%s", text)
		}
		for _, sha := range shas {
			if !strings.Contains(text, sha[:7]) {
				t.Fatalf("status does not name round %s:\n%s", sha[:7], text)
			}
		}
	})
}

func TestJudgeRoundsInBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-055 AC-3: factory brief <ID> shows every round's findings under the round and the sha its verdict judged", func(t *testing.T) {
		dir, shas := roundsClone(t, 3)
		out := factory(t, dir, "brief", "T-7")
		if !strings.HasPrefix(out, "# sf-judge-owner T-7") {
			t.Fatalf("brief is not the owner judge's:\n%.400s", out)
		}
		at := strings.Index(out, "## The rounds")
		if at < 0 {
			t.Fatalf("no rounds part:\n%s", out)
		}
		for i, sha := range shas {
			head := fmt.Sprintf("### Round %d: the spec judge at %s", i+1, sha[:7])
			h := strings.Index(out[at:], head)
			if h < 0 {
				t.Fatalf("no heading %q:\n%s", head, out[at:])
			}
			body := out[at+h+len(head):]
			if next := strings.Index(body, "### Round"); next >= 0 {
				body = body[:next]
			}
			for _, f := range []string{fmt.Sprintf("- AC-1 names no output, round %d", i+1), fmt.Sprintf("- AC-1 cannot be reached from outside, round %d", i+1)} {
				if !strings.Contains(body, f) {
					t.Fatalf("round %d lacks %q:\n%s", i+1, f, body)
				}
			}
		}
	})
}

// testsRoundsClone files T-7 on the base, claims and builds it on a pushed
// branch, and commits n rounds of the tests loop there: a fix that deletes
// the verdict, then the tests judge's fail at the new head. It returns the
// clone and each round's reviewed commit.
func testsRoundsClone(t *testing.T, n int) (string, []string) {
	t.Helper()
	dir := clone(t, map[string]string{"docs/work-items/T-7.md": item("T-7", "pending")})
	sh(t, dir, "git", "switch", "-q", "-c", "feat/T-7-x")
	write(t, dir, "docs/work-items/T-7.md", item("T-7", "in-progress"))
	write(t, dir, "docs/work-items/T-7/plan.md", "# plan\n\n## Owner questions\n\nNone.\n")
	write(t, dir, "x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: x\", func(t *testing.T) {})\n}\n")
	var heads []string
	for i := 1; i <= n; i++ {
		write(t, dir, "x.go", fmt.Sprintf("package x\n\nfunc X() int { return %d }\n", i))
		sh(t, dir, "git", "rm", "-q", "--ignore-unmatch", "docs/work-items/T-7/judgments/tests.md")
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", fmt.Sprintf("build round %d", i))
		head := strings.TrimSpace(sh(t, dir, "git", "rev-parse", "HEAD"))
		write(t, dir, "docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: fail\nsha: "+head+"\n---\n\n## Findings\n\n"+
			fmt.Sprintf("- Important: x_test.go:5: T-7 AC-1 asserts nothing, round %d\n", i))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "docs(T-7): tests judged")
		heads = append(heads, head)
	}
	sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-x")
	return dir, heads
}

// ownerAnswered commits the owner judge's answered verdict for the tests
// loop on T-7's branch, its sha the commit the last fail reviewed.
func ownerAnswered(t *testing.T, dir, sha string) {
	t.Helper()
	write(t, dir, "docs/work-items/T-7/judgments/owner.md", "---\njudge: owner\nverdict: answered\nsha: "+sha+"\n---\n\n## Reasons\n\n- the loop will not end with a fourth build\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "docs(T-7): owner judged")
}

func TestOwnerJudgeOptions(t *testing.T) {
	t.Parallel()
	t.Run("T-046 AC-1: factory brief <ID> --step judge-owner for an item the tests judge failed in 3 rounds names build again, re-plan, split with factory file, and park", func(t *testing.T) {
		dir, _ := testsRoundsClone(t, 3)
		s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]
		if s.State != "needs-owner" || s.Next != "sf-judge-owner" || !strings.Contains(strings.Join(s.Notes, "; "), "the tests judge failed it in 3 rounds") {
			t.Fatalf("state: %+v", s)
		}
		out := factory(t, dir, "brief", "T-7", "--step", "judge-owner")
		at := strings.Index(out, "### An item a judge failed `judge_rounds` times")
		if at < 0 {
			t.Fatalf("no rounds section in the owner judge's brief:\n%s", out)
		}
		section := out[at:]
		if end := strings.Index(section, "\n## "); end >= 0 {
			section = section[:end]
		}
		for _, want := range []string{
			"**Build again with notes**", "**Re-plan**", "**Split**", "**Park**",
			"`factory file`", "`status: parked`", "`## For the build session`",
			"judgments/tests.md", "sf-judge-tests", "`parked`",
		} {
			if !strings.Contains(section, want) {
				t.Errorf("the rounds section lacks %q:\n%s", want, section)
			}
		}
	})

	t.Run("T-046 AC-2: after an owner answered and status parked on the branch, factory state reads parked and factory next does not offer it", func(t *testing.T) {
		dir, heads := testsRoundsClone(t, 3)
		ownerAnswered(t, dir, heads[2])
		write(t, dir, "docs/work-items/T-7.md", item("T-7", "parked"))
		sh(t, dir, "git", "commit", "-qam", "docs(T-7): parked")
		sh(t, dir, "git", "push", "-q")
		if s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]; s.State != "parked" {
			t.Fatalf("state after the park: %+v", s)
		}
		out, stderr, code := factoryRun(t, dir, "next")
		if code == 0 || strings.Contains(out, "T-7") || !strings.Contains(stderr, "no item or decision is ready") {
			t.Fatalf("factory next offered the parked item (exit %d):\n%s\n%s", code, out, stderr)
		}
	})
}

// factoryRun runs factory offline on dir and returns its output and exit
// code, for a command that is meant to fail.
func factoryRun(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	return factorytest.Run(t.Context(), dir, nil, append([]string{"--repo", dir, "--offline"}, args...)...)
}
