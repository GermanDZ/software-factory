package state

import (
	"testing"
)

const (
	decPath    = "docs/decisions/D-1.md"
	decVerdict = "docs/decisions/judgments/D-1.md"
	decYml     = "decisions: docs/decisions\n"
)

func decision(id, status string) string {
	return "# " + id + " — A call a session made\n\n**Date**: 2026-11-14\n\n**status**: " + status + "\n\n**Accepted by**: nobody yet.\n\n**Context**: why.\n"
}

func ownerVerdict(v, sha string, findings ...string) string {
	s := "---\njudge: owner\nverdict: " + v + "\nsha: " + sha + "\n---\n\n## Reasons\n\n"
	for _, f := range findings {
		s += "- " + f + "\n"
	}
	return s
}

// decRepo files a proposed D-1 and a ready T-7 on the base.
func decRepo(t *testing.T) *repo {
	r := newRepo(t)
	r.write(decPath, decision("D-1", "proposed"))
	r.write(specItem, item("T-7", "pending", "feature", "", "AC-1"))
	r.commit("file")
	r.git("push", "-q", "origin", "main")
	return r
}

// rows are the decision rows All lists.
func decisionRowsOf(t *testing.T, e *Engine) map[string]State {
	t.Helper()
	all, err := e.All(false)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]State{}
	for _, s := range all {
		if s.ID[:2] == "D-" {
			out[s.ID] = s
		}
	}
	return out
}

func TestOwnerJudgeDecisions(t *testing.T) {
	t.Parallel()
	t.Run("T-031 AC-1: a proposed decision with no verdict is listed proposed, next sf-judge-owner, before any ready item", func(t *testing.T) {
		r := decRepo(t)
		e := r.parsed(decYml)
		rows := decisionRowsOf(t, e)
		if s := rows["D-1"]; s.State != Proposed || s.Next != "sf-judge-owner" || s.Title != "A call a session made" {
			t.Fatalf("D-1: %+v", rows)
		}
		all, _ := e.All(false)
		if all[0].ID != "D-1" {
			t.Fatalf("decisions do not come first: %+v", all)
		}
		if n, err := e.NextReady(); err != nil || n == nil || n.ID != "D-1" {
			t.Fatalf("next: %+v, %v", n, err)
		}
		// An unrelated branch named after the id is not its judge branch.
		r.git("switch", "-q", "-c", "feat/D-1-other")
		r.write("x.txt", "x\n")
		r.commit("other")
		r.git("push", "-q", "-u", "origin", "feat/D-1-other")
		r.git("switch", "-q", "main")
		if s := r.state(r.parsed(decYml), "D-1"); s.State != Proposed || s.Branch != "" {
			t.Fatalf("with feat/D-1-other: %+v", s)
		}
	})

	t.Run("T-031 AC-2: an accept verdict at the decision's blob on the base drops the decision from the lists", func(t *testing.T) {
		r := decRepo(t)
		r.onBase(decVerdict, ownerVerdict("accept", r.out("hash-object", decPath), "the call stands"))
		e := r.parsed(decYml)
		if rows := decisionRowsOf(t, e); len(rows) != 0 {
			t.Fatalf("rows: %+v", rows)
		}
		if n, _ := e.NextReady(); n != nil && n.ID == "D-1" {
			t.Fatalf("next: %+v", n)
		}
		if s := r.state(e, "D-1"); s.State != Decided || s.Next != "" {
			t.Fatalf("state: %+v", s)
		}
		// A verdict no owner judge writes, or a sha too short, counts as none.
		for _, body := range []string{ownerVerdict("pass", r.out("hash-object", decPath)), ownerVerdict("accept", "abc"), "---\nverdict: [x\n---\n"} {
			r.onBase(decVerdict, body)
			if s := r.state(r.parsed(decYml), "D-1"); s.State != Proposed || s.Next != "sf-judge-owner" {
				t.Fatalf("verdict %q: %+v", body, s)
			}
		}
	})

	t.Run("T-031 AC-3: a still-proposed decision edited after its verdict is listed again", func(t *testing.T) {
		r := decRepo(t)
		r.onBase(decVerdict, ownerVerdict("accept", r.out("hash-object", decPath)))
		r.onBase(decPath, decision("D-1", "proposed")+"\nA later paragraph.\n")
		s := decisionRowsOf(t, r.parsed(decYml))["D-1"]
		if s.State != Proposed || s.Next != "sf-judge-owner" || !hasNote(s, "stale") {
			t.Fatalf("D-1: %+v", s)
		}
	})

	t.Run("T-031 AC-14: an accepted decision whose verdict pins its earlier blob is not listed", func(t *testing.T) {
		r := decRepo(t)
		old := r.out("hash-object", decPath)
		r.write(decPath, decision("D-1", "accepted"))
		r.onBase(decVerdict, ownerVerdict("accept", old))
		e := r.parsed(decYml)
		if rows := decisionRowsOf(t, e); len(rows) != 0 {
			t.Fatalf("rows: %+v", rows)
		}
		if n, _ := e.NextReady(); n == nil || n.ID != "T-7" {
			t.Fatalf("next: %+v", n)
		}
	})

	t.Run("T-031 AC-4: a superseded decision and the accepted one that supersedes it are not listed, and the reasons show in its state", func(t *testing.T) {
		r := decRepo(t)
		old := r.out("hash-object", decPath)
		r.write(decPath, decision("D-1", "superseded"))
		r.write("docs/decisions/D-2.md", "# D-2 — The better call\n\n**status**: accepted\n\n**Accepted by**: owner judge, 2026-11-14, verdict docs/decisions/judgments/D-1.md\n\n**Supersedes**: D-1\n")
		r.onBase(decVerdict, ownerVerdict("supersede", old, "D-1 rests on a rule D-9 retired", "D-2 changes point 3"))
		e := r.parsed(decYml)
		if rows := decisionRowsOf(t, e); len(rows) != 0 {
			t.Fatalf("rows: %+v", rows)
		}
		s := r.state(e, "D-1")
		if s.State != Decided || !hasNote(s, `"supersede"`) || !hasNote(s, "D-1 rests on a rule D-9 retired") || !hasNote(s, "D-2 changes point 3") {
			t.Fatalf("D-1: %+v", s)
		}
		if s := r.state(e, "D-2"); s.State != Decided || s.Next != "" {
			t.Fatalf("D-2: %+v", s)
		}
	})

	t.Run("T-031 AC-15: with decisions unset or naming one file no decision is listed", func(t *testing.T) {
		r := decRepo(t)
		for _, yml := range []string{"", "decisions: docs/decisions.md\n"} {
			e := r.parsed(yml)
			if rows := decisionRowsOf(t, e); len(rows) != 0 {
				t.Fatalf("%q: rows %+v", yml, rows)
			}
			if n, _ := e.NextReady(); n == nil || n.ID != "T-7" {
				t.Fatalf("%q: next %+v", yml, n)
			}
			if _, err := e.Of("D-1"); err == nil {
				t.Fatalf("%q: D-1 read as a decision", yml)
			}
		}
	})

	t.Run("T-031 AC-13: a verdict pushed on docs/D-NNN-judge reads judged, next merge, and is not next", func(t *testing.T) {
		r := decRepo(t)
		sha := r.out("hash-object", decPath)
		r.git("switch", "-q", "-c", "docs/D-1-judge")
		r.write(decPath, decision("D-1", "accepted"))
		r.write(decVerdict, ownerVerdict("accept", sha, "the call stands"))
		r.commit("docs(D-1): owner judged")
		r.git("push", "-q", "-u", "origin", "docs/D-1-judge")
		r.git("switch", "-q", "main")
		e := r.parsed(decYml)
		s := decisionRowsOf(t, e)["D-1"]
		if s.State != Judged || s.Next != "merge" || s.Branch != "docs/D-1-judge" || !hasNote(s, "the call stands") {
			t.Fatalf("D-1: %+v", s)
		}
		if n, _ := e.NextReady(); n == nil || n.ID != "T-7" {
			t.Fatalf("next: %+v", n)
		}
		// A closed pull request releases the branch.
		e.LookupPR = func(b string) (*PR, error) {
			if b == "docs/D-1-judge" {
				return &PR{State: "CLOSED", URL: "u"}, nil
			}
			return nil, nil
		}
		if s := r.state(e, "D-1"); s.State != Proposed || s.Branch != "" {
			t.Fatalf("closed: %+v", s)
		}
		// A stale verdict on the branch counts as none.
		r.onBase(decPath, decision("D-1", "proposed")+"\nEdited.\n")
		if s := r.state(r.parsed(decYml), "D-1"); s.State != Proposed || !hasNote(s, "stale") {
			t.Fatalf("stale on branch: %+v", s)
		}
	})

	t.Run("T-031 AC-12: an adapter whose judges omit owner lists no decision and keeps needs-owner for the owner", func(t *testing.T) {
		r := decRepo(t)
		r.onBase(planPath, openPlan)
		r.onBase(judgedPath, verdict("owner", r.out("hash-object", planPath)))
		e := r.parsed(decYml + "judges: [questions, spec, tests]\n")
		if rows := decisionRowsOf(t, e); len(rows) != 0 {
			t.Fatalf("rows: %+v", rows)
		}
		if s := r.state(e, "D-1"); s.State != Proposed || s.Next != "" || !hasNote(s, "runs no owner judge") {
			t.Fatalf("D-1: %+v", s)
		}
		if s := r.state(e, "T-7"); s.State != NeedsOwner || s.Next != "owner" {
			t.Fatalf("T-7: %+v", s)
		}
		if n, _ := e.NextReady(); n != nil {
			t.Fatalf("next: %+v", n)
		}
	})
}
