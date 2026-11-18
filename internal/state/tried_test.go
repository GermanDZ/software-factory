package state

import (
	"slices"
	"testing"
)

func TestTriedShipsAndMerges(t *testing.T) {
	t.Parallel()
	t.Run("T-037 AC-4: an item whose unmarked criteria are named and whose tests pass at its head reads shipped with its pull request open and done after the merge", func(t *testing.T) {
		const branch = "feat/T-7-tested"
		r := builtRepo(t)
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1", "AC-2 [tried]"))
		r.commit("mark AC-2")
		if s := r.state(r.forged("", nil), "T-7"); s.State != Built || len(s.Missing) != 0 || !slices.Equal(s.Tried, []string{"AC-2"}) {
			t.Fatalf("marked, AC-1 named: %+v", s)
		}
		judged := r.out("rev-parse", "HEAD")
		r.write(testsPath, testsVerdict("pass", judged))
		r.commit("docs(T-7): tests judged")
		r.write("docs/work-items/T-7.md", item("T-7", "done", "feature", "", "AC-1", "AC-2 [tried]"))
		r.commit("docs(T-7): done")
		r.git("push", "-q")
		code := r.out("rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
		body := "## Tests judge\n\n" + CoversHead(judged, code) + "\n"
		if s := r.state(r.forged("", map[string]PR{branch: {State: "OPEN", URL: "u9", Body: body}}), "T-7"); s.State != Shipped {
			t.Fatalf("open PR: %+v", s)
		}
		r.mergeToMain(branch)
		if s := r.state(r.forged("", map[string]PR{branch: {State: "MERGED", URL: "u9"}}), "T-7"); s.State != Done {
			t.Fatalf("merged: %+v", s)
		}
		// Unmarked, the same branch never reaches built.
		r2 := builtRepo(t)
		r2.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		r2.commit("AC-2 unmarked")
		if s := r2.state(r2.forged("", nil), "T-7"); s.State != Building {
			t.Fatalf("unmarked AC-2: %+v", s)
		}
	})
}
