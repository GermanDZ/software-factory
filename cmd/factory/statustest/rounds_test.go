package statustest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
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
