package statustest

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStatusReportsVerdictFields(t *testing.T) {
	t.Parallel()
	t.Run("T-039 AC-4: factory --json status --all names each current verdict's step_hash, release, model and effort, absent where the file has none, and lists no stale verdict", func(t *testing.T) {
		dir := clone(t, map[string]string{
			"docs/work-items/T-1.md": item("T-1", "pending"),
			"docs/work-items/T-2.md": item("T-2", "pending"),
			"docs/work-items/T-3.md": item("T-3", "pending"),
		})
		blob := func(id string) string {
			return strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/work-items/"+id+".md"))
		}
		spec := func(sha, extra string) string {
			return "---\njudge: spec\nverdict: pass\nsha: " + sha + "\n" + extra + "---\n\n| Point | Holds |\n|---|---|\n"
		}
		write(t, dir, "docs/work-items/T-1/judgments/spec.md", spec(blob("T-1"), "step_hash: 0123456789ab\nrelease: v1.2.3\nmodel: opus\neffort: medium\n"))
		write(t, dir, "docs/work-items/T-2/judgments/spec.md", spec(blob("T-2"), ""))
		write(t, dir, "docs/work-items/T-3/judgments/spec.md", spec(blob("T-1"), "step_hash: 0123456789ab\n")) // T-1's blob: stale for T-3
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "spec judged")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		stdout, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), t.TempDir()), "--repo", dir, "--offline", "--json", "status", "--all")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, stderr)
		}
		var rows []struct {
			ID       string
			Verdicts []map[string]string
		}
		if err := json.Unmarshal([]byte(stdout), &rows); err != nil {
			t.Fatalf("%v\n%s", err, stdout)
		}
		byID := map[string][]map[string]string{}
		for _, r := range rows {
			byID[r.ID] = r.Verdicts
		}
		want := map[string]map[string]string{
			"T-1": {"judge": "spec", "verdict": "pass", "sha": blob("T-1"), "step_hash": "0123456789ab", "release": "v1.2.3", "model": "opus", "effort": "medium"},
			"T-2": {"judge": "spec", "verdict": "pass", "sha": blob("T-2")},
		}
		for id, w := range want {
			v := byID[id]
			if len(v) != 1 || len(v[0]) != len(w) {
				t.Errorf("%s: verdicts %v, want one with exactly %v", id, v, w)
				continue
			}
			for k, x := range w {
				if v[0][k] != x {
					t.Errorf("%s: %s %q, want %q", id, k, v[0][k], x)
				}
			}
		}
		if v := byID["T-3"]; v != nil {
			t.Errorf("T-3's stale verdict is listed: %v", v)
		}
		if !strings.Contains(stdout, `"id": "T-3"`) {
			t.Errorf("no T-3 row:\n%s", stdout)
		}
	})
}
