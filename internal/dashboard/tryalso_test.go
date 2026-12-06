package dashboard

import (
	"net/http"
	"strings"
	"testing"
)

func TestDashboardTryAlso(t *testing.T) {
	t.Parallel()
	t.Run("a try another item's record closes through also is closed to the dashboard and to factory evidence", func(t *testing.T) {
		t.Parallel()
		_, dir, _ := tryRepo(t)
		write(t, dir, "docs/work-items/T-6.md", strings.ReplaceAll(strings.ReplaceAll(tryItem, "T-5", "T-6"), "AC-2 [tried] drive it", "AC-2 [tried] steer it"))
		write(t, dir, "docs/work-items/T-6/tried/AC-2.md", "---\nverdict: accepted\nby: p\ndate: 2026-12-06\nalso: [T-5/AC-2]\n---\n\nit feels right\n")
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "T-6 done and tried")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		st, ev := tryState(t, dir)
		if strings.Contains(st, "try:") {
			t.Errorf("T-6's record with also left a try row:\n%s", st)
		}
		if !strings.Contains(ev, "accepted by a person") || strings.Contains(ev, "waiting for a try") {
			t.Errorf("T-5's evidence does not read the try closed by T-6's record:\n%s", ev)
		}
		code, body := post(t, dashServer(t, dir).Handler(), "/items/T-5/tried/AC-2/accept", nil, nil)
		if code != http.StatusConflict || !strings.Contains(body, "docs/work-items/T-6/tried/AC-2.md") {
			t.Errorf("accepting a try T-6's record closes: %d %s, want 409 naming the record", code, body)
		}
	})
}
