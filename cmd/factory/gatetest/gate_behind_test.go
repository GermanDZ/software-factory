package gatetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestGateBehind(t *testing.T) {
	t.Parallel()
	t.Run("T-024 AC-2: status and status --json show how many base commits an open pull request's gate record has not seen, and nothing at the base's tip, with no record, or with a sha that names no commit", func(t *testing.T) {
		w, body := reviewRepo(t, "")
		env, _ := reviewGH(t, body, nil)
		wt := filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")

		// read is T-1's status row and its gate_behind in --json (-1 when absent).
		read := func(t *testing.T) (row string, behind int) {
			t.Helper()
			out, errs, code := shipRun(t, w, env, "status")
			if code != 0 {
				t.Fatalf("factory status exited %d:\n%s%s", code, out, errs)
			}
			for _, l := range strings.Split(out, "\n") {
				if strings.HasPrefix(l, "T-1") {
					row = l
				}
			}
			if !strings.Contains(row, "shipped") {
				t.Fatalf("the fixture's T-1 does not read shipped:\n%s", out)
			}
			js, errs, code := shipRun(t, w, env, "--json", "status")
			if code != 0 {
				t.Fatalf("factory --json status exited %d:\n%s%s", code, js, errs)
			}
			// One item prints as an object, several as a list.
			var list []map[string]any
			if strings.HasPrefix(strings.TrimSpace(js), "{") {
				list = append(list, nil)
				err := json.Unmarshal([]byte(js), &list[0])
				if err != nil {
					t.Fatalf("status --json: %v\n%s", err, js)
				}
			} else if err := json.Unmarshal([]byte(js), &list); err != nil {
				t.Fatalf("status --json: %v\n%s", err, js)
			}
			behind = -1
			for _, s := range list {
				if s["id"] == "T-1" {
					if n, ok := s["gate_behind"]; ok {
						behind = int(n.(float64))
					}
				}
			}
			return row, behind
		}
		none := func(t *testing.T, what string) {
			t.Helper()
			if row, behind := read(t); strings.Contains(row, "gate ran") || behind != -1 {
				t.Errorf("%s: want no gate detail, got row %q and gate_behind %d", what, row, behind)
			}
		}

		none(t, "the gate ran at the base's tip")

		// Two commits on the base, which merge cleanly.
		for _, f := range []string{"b/one.txt", "b/two.txt"} {
			toolsWrite(t, w, f, f+"\n", 0o644)
			toolsGit(t, w, "add", "-A")
			toolsGit(t, w, "commit", "-qm", "base moves "+f)
		}
		toolsGit(t, w, "push", "-q", "origin", "main")
		if row, behind := read(t); !strings.Contains(row, "gate ran 2 commits behind origin/main") || behind != 2 {
			t.Errorf("two base commits since the gate: row %q, gate_behind %d; want the detail and 2", row, behind)
		}

		// One more is counted, and singular.
		gate := filepath.Join(wt, "docs/work-items/T-1/gate.md")
		rec, err := os.ReadFile(gate)
		if err != nil {
			t.Fatal(err)
		}
		toolsGit(t, w, "reset", "-q", "--hard", "HEAD~1")
		toolsGit(t, w, "push", "-q", "-f", "origin", "main")
		if row, behind := read(t); !strings.Contains(row, "gate ran 1 commit behind origin/main") || behind != 1 {
			t.Errorf("one base commit since the gate: row %q, gate_behind %d", row, behind)
		}

		// A sha that names no commit: nothing.
		bad := regexp.MustCompile(`(?m)^sha: \S+$`).ReplaceAll(rec, []byte("sha: 0123456789abcdef0123456789abcdef01234567"))
		if string(bad) == string(rec) {
			t.Fatalf("gate.md has no sha line:\n%s", rec)
		}
		toolsWrite(t, wt, "docs/work-items/T-1/gate.md", string(bad), 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): a gate record naming no commit")
		none(t, "a sha that names no commit")

		// No gate record: nothing.
		toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/gate.md")
		toolsGit(t, wt, "commit", "-qm", "docs(T-1): no gate record")
		none(t, "no gate record")
	})
}
