package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// triedItem is T-1 with AC-2 marked as tried by a person (T-037).
const triedItem = "---\nid: T-1\ntitle: \"Ship it\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 one works\"\n  - \"AC-2 [tried] drive it and say it feels right\"\n---\n\n# T-1\n"

// triedOnBranch makes the branch's T-1 the marked one and names AC-1 only.
var triedOnBranch = map[string]string{
	"docs/work-items/T-1.md": triedItem,
	"a/one_test.go":          "# T-1 AC-1: x\nexit 0\n",
}

func TestTried(t *testing.T) {
	t.Run("T-037 AC-1: an item whose only unnamed criterion is marked [tried] reads built, and the same item unmarked reads building", func(t *testing.T) {
		for _, c := range []struct {
			item, want string
		}{
			{triedItem, "built"},
			{strings.Replace(triedItem, " [tried]", "", 1), "building"},
		} {
			w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", map[string]string{"docs/work-items/T-1.md": c.item, "a/one_test.go": "# T-1 AC-1: x\nexit 0\n"})
			out, errs, code := shipRun(t, w, nil, "--offline", "--json", "state", "T-1")
			var s struct {
				State   string   `json:"state"`
				Missing []string `json:"missing"`
				Tried   []string `json:"tried"`
			}
			if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
				t.Fatalf("state exited %d:\n%s%s", code, out, errs)
			}
			if s.State != c.want {
				t.Errorf("T-1 reads %q, want %q: %s", s.State, c.want, out)
			}
			if c.want == "built" && (len(s.Missing) != 0 || len(s.Tried) != 1 || s.Tried[0] != "AC-2") {
				t.Errorf("missing %v tried %v, want none and [AC-2]", s.Missing, s.Tried)
			}
		}
	})

	t.Run("T-037 AC-2: factory evidence prints a marked criterion as waiting for a try, outside the exit code", func(t *testing.T) {
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", triedOnBranch)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("evidence exited %d with every other row passing, want 0:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"| AC-1 one works | `a/one_test.go:1` | pass |", "| AC-2 [tried] drive it and say it feels right | none | waiting for a try | waiting for a try |"} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		// A failing unmarked row still fails the table.
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", map[string]string{"docs/work-items/T-1.md": triedItem, "a/one_test.go": "# T-1 AC-1: x\nexit 1\n"})
		if out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1"); code != 1 || !strings.Contains(out, "waiting for a try") {
			t.Errorf("evidence with AC-1 failing exited %d, want 1:\n%s%s", code, out, errs)
		}
	})

	t.Run("T-037 AC-3: factory pr carries the waiting row and opens the pull request ready when everything else is green", func(t *testing.T) {
		w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{"docs/work-items/T-1.md": triedItem})
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || strings.Contains(calls, "--draft") {
			t.Errorf("want a ready pull request, gh got:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "| AC-2 [tried] drive it and say it feels right | none | waiting for a try |") {
			t.Errorf("the body lacks the waiting row:\n%s", body)
		}
	})
}

func TestTriedBrief(t *testing.T) {
	t.Run("T-037 AC-4: the tests judge's brief lists a marked criterion as left to a person and not among the criteria to refute", func(t *testing.T) {
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", triedOnBranch)
		out, errs, code := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "judge-tests")
		if code != 0 {
			t.Fatalf("brief exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "- Left to a person's try, not to refute: AC-2\n") || strings.Contains(out, "Criteria no test names yet") {
			t.Errorf("the brief does not leave AC-2 to a person:\n%s", out[:min(len(out), 1500)])
		}
		if !strings.Contains(out, "For each AC-n of the item not marked `[tried]`, try to refute it") {
			t.Errorf("the step does not keep marked criteria out of the refutation")
		}
		// The build's brief does not carry the line: it is the judges'.
		if out, _, _ := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "build"); strings.Contains(out, "Left to a person's try") {
			t.Errorf("the build brief lists the marked criterion")
		}
	})
}
