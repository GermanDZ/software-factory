package state

import (
	"slices"
	"testing"
)

// queueIDs are the ids Queue lists, in its order.
func queueIDs(t *testing.T, e *Engine) []string {
	t.Helper()
	q, err := e.Queue()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range q {
		ids = append(ids, s.ID)
	}
	return ids
}

func prioItem(id, prio string) string {
	return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: pending\nkind: feature\npriority: " + prio + "\ndepends_on: []\nacceptance:\n  - \"AC-1 something\"\n---\n\n# " + id + "\n"
}

func TestQueue(t *testing.T) {
	t.Parallel()
	t.Run("T-132 AC-3: the queue lists proposed decisions, then under merge self the shipped items, then the ready items in the adapter's order, and NextReady is its first row", func(t *testing.T) {
		// T-7 is shipped on feat/T-7-tested with an open pull request, its
		// file still in progress (a done one is not a candidate, as before).
		r := builtRepo(t)
		r.write(testsPath, testsVerdict("pass", r.out("rev-parse", "HEAD")))
		r.commit("docs(T-7): tests judged")
		r.git("push", "-q")
		code := r.out("rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
		body := "## Tests judge\n\n" + CoversHead(code, code) + "\n"
		prs := map[string]PR{"feat/T-7-tested": {State: "OPEN", URL: "u9", Body: body}}
		r.git("switch", "-q", "main")
		r.write("docs/decisions/D-1.md", decision("D-1", "proposed"))
		r.write("docs/decisions/D-2.md", decision("D-2", "proposed"))
		r.write("docs/work-items/T-20.md", prioItem("T-20", "low"))
		r.write("docs/work-items/T-21.md", prioItem("T-21", "high"))
		r.write("docs/work-items/T-3.md", prioItem("T-3", "low"))
		r.commit("file")
		r.git("push", "-q", "origin", "main")
		const yml = "decisions: docs/decisions\njudges: [owner, questions, tests]\nforge: github\norder: [priority, id]\n"

		self := r.forged(yml+"merge: self\n", prs)
		if got, want := queueIDs(t, self), []string{"D-1", "D-2", "T-7", "T-21", "T-3", "T-20"}; !slices.Equal(got, want) {
			t.Fatalf("merge self: queue %v, want %v", got, want)
		}
		if n, err := self.NextReady(); err != nil || n == nil || n.ID != "D-1" {
			t.Fatalf("merge self: next %+v, %v", n, err)
		}
		owner := r.forged(yml+"merge: owner\n", prs)
		if got, want := queueIDs(t, owner), []string{"D-1", "D-2", "T-21", "T-3", "T-20"}; !slices.Equal(got, want) {
			t.Fatalf("merge owner: queue %v, want %v", got, want)
		}

		// With no decisions proposed, NextReady follows the queue down.
		r.write("docs/decisions/D-1.md", decision("D-1", "accepted"))
		r.write("docs/decisions/D-2.md", decision("D-2", "accepted"))
		r.commit("accept")
		r.git("push", "-q", "origin", "main")
		self = r.forged(yml+"merge: self\n", prs)
		if n, _ := self.NextReady(); n == nil || n.ID != "T-7" {
			t.Fatalf("merge self, decided: next %+v", n)
		}
		owner = r.forged(yml+"merge: owner\n", prs)
		if n, _ := owner.NextReady(); n == nil || n.ID != "T-21" {
			t.Fatalf("merge owner, decided: next %+v", n)
		}
		// Parking the queue's first ready item makes the next one first.
		r.write("docs/work-items/T-21.md", "---\nid: T-21\ntitle: T-21 title\nstatus: parked\nkind: feature\npriority: high\ndepends_on: []\nacceptance:\n  - \"AC-1 something\"\n---\n\n# T-21\n")
		r.commit("park")
		r.git("push", "-q", "origin", "main")
		owner = r.forged(yml+"merge: owner\n", prs)
		q := queueIDs(t, owner)
		if n, _ := owner.NextReady(); n == nil || len(q) == 0 || n.ID != q[0] || n.ID != "T-3" {
			t.Fatalf("after park: next %+v, queue %v", n, q)
		}
	})
}
