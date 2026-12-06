package dashboard

import (
	"encoding/json"
	"html"
	"strings"
	"testing"
)

func TestDashboardAsk(t *testing.T) {
	t.Parallel()
	t.Run("T-091 AC-3: each person entry of the view's queue carries doing, options, recommendation and blocked from its verdict, and the page shows the four under the row", func(t *testing.T) {
		t.Parallel()
		_, dir := dashRepo(t)
		write(t, dir, "docs/decisions/D-3.md", strings.ReplaceAll(dashDecision, "D-1", "D-3"))
		sha := strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/decisions/D-3.md"))
		write(t, dir, "docs/decisions/judgments/D-3.md", "---\njudge: owner\nverdict: person\nsha: "+sha+"\n---\n\n## Reasons\n\n- It deploys.\n\n"+
			"## Doing\n\nwiring the deploy of the site\n\n## Options\n\n- deploy now\n- wait for Monday's freeze to end\n\n"+
			"## Recommendation\n\nwait for Monday's freeze to end\nso the release stays clean\n\n## Blocked\n\nT-12's release <b>notes</b>\n\n## Read\n\n- docs/decisions/D-3.md\n")
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "D-3 person")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		h := dashServer(t, dir).Handler()
		code, body := get(t, h, "/api/state")
		if code != 200 {
			t.Fatalf("/api/state: %d %s", code, body)
		}
		var v struct {
			Queue []map[string]any `json:"queue"`
		}
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		seen := map[string]bool{}
		for _, q := range v.Queue {
			if q["kind"] != "person" {
				continue
			}
			id, _ := q["id"].(string)
			seen[id] = true
			switch id {
			case "D-3":
				opts, _ := q["options"].([]any)
				if q["doing"] != "wiring the deploy of the site" || len(opts) != 2 || opts[1] != "wait for Monday's freeze to end" ||
					q["recommendation"] != "wait for Monday's freeze to end\nso the release stays clean" || q["blocked"] != "T-12's release <b>notes</b>" {
					t.Errorf("D-3's entry does not carry its verdict's four sections: %v", q)
				}
			case "D-1":
				for _, k := range []string{"doing", "options", "recommendation", "blocked"} {
					if _, has := q[k]; has {
						t.Errorf("D-1's verdict has no %s section, yet its entry carries %v", k, q[k])
					}
				}
			}
		}
		if !seen["D-3"] || !seen["D-1"] {
			t.Fatalf("the queue lacks D-1 or D-3 as person entries: %s", body)
		}

		_, page := get(t, h, "/")
		i := strings.Index(page, "The person's queue")
		if i < 0 {
			t.Fatalf("no queue on the page:\n%s", page)
		}
		queue := page[i:]
		queue = queue[:strings.Index(queue, "</table>")]
		var row3, row1 string
		for _, r := range strings.Split(queue, "<tr>") {
			if strings.HasPrefix(r, "<td>D-3</td>") {
				row3 = r
			}
			if strings.HasPrefix(r, "<td>D-1</td>") {
				row1 = r
			}
		}
		for _, want := range []string{"Doing", "wiring the deploy of the site", "Options", "<li>deploy now</li>", "<li>" + html.EscapeString("wait for Monday's freeze to end") + "</li>",
			"Pick", "so the release stays clean", "Blocks", html.EscapeString("T-12's release <b>notes</b>")} {
			if !strings.Contains(row3, want) {
				t.Errorf("D-3's queue row lacks %q:\n%s", want, row3)
			}
		}
		if row1 == "" || strings.Contains(row1, "Pick") || strings.Contains(row1, "Blocks") || strings.Contains(row1, "Doing") {
			t.Errorf("D-1's row, whose verdict has no sections, shows them or is missing:\n%s", row1)
		}
	})
}
