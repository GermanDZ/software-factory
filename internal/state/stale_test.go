package state

import (
	"errors"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

const (
	staleRef    = "feat/T-7-old"
	staleNote   = "stale branch " + staleRef
	uncheckNote = "its pull request was not checked"
)

// staleRepo files T-7 pending on the base, pushes staleRef, which claims
// it (in-progress) with code on it, and then has the base set T-7 to status:
// the branch forked before the base closed the item.
func staleRepo(t *testing.T, status string) *repo {
	t.Helper()
	r := newRepo(t)
	r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
	r.commit("docs(T-7): file")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", staleRef)
	r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
	r.write("x.go", "package x\n")
	r.commit("feat(T-7): start")
	r.git("push", "-q", "-u", "origin", staleRef)
	r.git("switch", "-q", "main")
	r.write("docs/work-items/T-7.md", item("T-7", status, "feature", "", "AC-1"))
	r.write("y.go", "package y\n")
	r.commit("docs(T-7): " + status)
	r.git("push", "-q", "origin", "main")
	return r
}

func TestStaleBranch(t *testing.T) {
	t.Parallel()
	const judges = "judges: [questions, tests]\n"

	t.Run("BUG-015 AC-1: with a forge and no pull request, a branch that forked before the base's done reads done, with a stale note naming it", func(t *testing.T) {
		r := staleRepo(t, "done")
		s := r.state(r.forged(judges, nil), "T-7")
		if s.State != Done || s.Next != "" || !hasNote(s, staleNote) || !hasNote(s, "1 commit behind origin/main") || hasNote(s, uncheckNote) {
			t.Fatalf("stale branch, base done: %+v", s)
		}
		if s.Branch != "" {
			t.Errorf("a stale branch still claims the item: %+v", s)
		}
	})

	t.Run("BUG-015 AC-2: a branch that forked before the base's parked reads parked, with the stale note, and next does not offer it", func(t *testing.T) {
		r := staleRepo(t, "parked")
		e := r.forged(judges, nil)
		s := r.state(e, "T-7")
		if s.State != Parked || s.Next != "" || s.Branch != "" || !hasNote(s, staleNote) {
			t.Fatalf("stale branch, base parked: %+v", s)
		}
		if n, err := e.NextReady(); err != nil || n != nil && n.ID == "T-7" {
			t.Errorf("next offers T-7: %+v %v", n, err)
		}
	})

	t.Run("BUG-015 AC-3: a branch cut after the base's parked that reopens the item, or a stale branch an open pull request carries, reads from the branch", func(t *testing.T) {
		r := staleRepo(t, "parked")
		r.git("push", "-q", "origin", "--delete", staleRef)
		r.git("branch", "-q", "-D", staleRef)
		r.git("switch", "-q", "-c", "feat/T-7-again", "main")
		r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
		r.write("z.go", "package z\n")
		r.commit("feat(T-7): reopen")
		r.git("push", "-q", "-u", "origin", "feat/T-7-again")
		s := r.state(r.forged(judges, nil), "T-7")
		if s.State != Building || s.Branch != "feat/T-7-again" || hasNote(s, "stale branch") {
			t.Fatalf("reopened on a fresh branch: %+v", s)
		}

		r = staleRepo(t, "done")
		s = r.state(r.forged(judges, map[string]PR{staleRef: {State: "OPEN", URL: "u1"}}), "T-7")
		if s.State == Done || s.Branch != staleRef || s.PR != "u1" || hasNote(s, "stale branch") {
			t.Fatalf("stale branch with an open pull request: %+v", s)
		}
	})

	t.Run("BUG-015 AC-4: with forge none, an unmerged branch that forked before the base's done reads done, with the stale note", func(t *testing.T) {
		r := staleRepo(t, "done")
		e := r.forged("forge: none\n"+judges, nil)
		e.LookupPR = nil
		s := r.state(e, "T-7")
		if s.State != Done || !hasNote(s, staleNote) || hasNote(s, uncheckNote) {
			t.Fatalf("forge none, stale branch: %+v", s)
		}
	})

	t.Run("BUG-015 AC-5: offline or with a failed lookup, the stale branch reads the base's done or parked, and the note says its pull request was not checked", func(t *testing.T) {
		r := staleRepo(t, "done")
		if s := r.state(r.parsed(judges), "T-7"); s.State != Done || !hasNote(s, staleNote) || !hasNote(s, uncheckNote) {
			t.Fatalf("offline: %+v", s)
		}
		// The lookup fails from New on, as gh does when the forge is down.
		a, err := adapter.Parse([]byte("items_dir: docs/work-items\nbase: origin/main\n"+judges), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		failing, err := New(r.dir, a, func(string) (*PR, error) { return nil, errors.New("gh: offline") })
		if err != nil {
			t.Fatal(err)
		}
		if s := r.state(failing, "T-7"); s.State != Done || !hasNote(s, staleNote) || !hasNote(s, uncheckNote) {
			t.Fatalf("failed lookup: %+v", s)
		}
		r = staleRepo(t, "parked")
		if s := r.state(r.parsed(judges), "T-7"); s.State != Parked || !hasNote(s, uncheckNote) {
			t.Fatalf("offline, parked: %+v", s)
		}
	})

	t.Run("BUG-015 AC-6: an item pending on the base with an old branch, or a branch cut after the base's last change to the item, reads from the branch", func(t *testing.T) {
		r := staleRepo(t, "pending")
		// The base moves on without touching T-7.
		r.write("w.go", "package w\n")
		r.commit("other work")
		r.git("push", "-q", "origin", "main")
		s := r.state(r.forged(judges, nil), "T-7")
		if s.State != Building || s.Next != "sf-build" || s.Branch != staleRef || hasNote(s, "stale branch") {
			t.Fatalf("pending on the base, old branch: %+v", s)
		}

		r = staleRepo(t, "done")
		r.git("switch", "-q", "-c", "feat/T-7-after", "main")
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
		r.write("z.go", "package z\n")
		r.commit("feat(T-7): reopen")
		r.git("push", "-q", "-u", "origin", "feat/T-7-after")
		r.git("push", "-q", "origin", "--delete", staleRef)
		r.git("branch", "-q", "-D", staleRef)
		s = r.state(r.forged(judges, nil), "T-7")
		if s.State != Building || s.Branch != "feat/T-7-after" || hasNote(s, "stale branch") {
			t.Fatalf("branch cut after the base's done: %+v", s)
		}
	})

	t.Run("a stale branch whose pull request merged or closed reads the base's done, not ready", func(t *testing.T) {
		for _, st := range []string{"MERGED", "CLOSED"} {
			r := staleRepo(t, "done")
			s := r.state(r.forged(judges, map[string]PR{staleRef: {State: st, URL: "u1"}}), "T-7")
			if s.State != Done || !hasNote(s, staleNote) {
				t.Errorf("%s pull request: %+v", st, s)
			}
		}
	})

	t.Run("a reopen branch cut after the close is read beside a stale branch with code", func(t *testing.T) {
		r := staleRepo(t, "done")
		r.git("switch", "-q", "-c", "feat/T-7-new", "main")
		r.write("docs/work-items/T-7.md", item("T-7", "in-progress", "feature", "", "AC-1"))
		r.commit("docs(T-7): reopen")
		r.git("push", "-q", "-u", "origin", "feat/T-7-new")
		s := r.state(r.forged(judges, nil), "T-7")
		if s.State != Claimed || s.Branch != "feat/T-7-new" || !hasNote(s, staleNote) {
			t.Fatalf("reopen beside a stale branch: %+v", s)
		}
	})

	t.Run("a later edit to the closed item on the base that keeps its status does not make a reopen branch stale", func(t *testing.T) {
		r := staleRepo(t, "done")
		r.git("switch", "-q", "-c", "feat/T-7-after", "main")
		r.write("docs/work-items/T-7.md", item("T-7", "pending", "feature", "", "AC-1"))
		r.write("z.go", "package z\n")
		r.commit("feat(T-7): reopen")
		r.git("push", "-q", "-u", "origin", "feat/T-7-after")
		r.git("switch", "-q", "main")
		r.write("docs/work-items/T-7.md", item("T-7", "done", "feature", "", "AC-1", "AC-2"))
		r.commit("docs(T-7): a note")
		r.git("push", "-q", "origin", "main")
		s := r.state(r.forged(judges, nil), "T-7")
		if s.Branch != "feat/T-7-after" || s.State == Done || hasNote(s, "stale branch feat/T-7-after") {
			t.Fatalf("reopen branch after a base edit: %+v", s)
		}
	})

	t.Run("an item that depends on a closed item with a stale branch is not blocked, and Ref reads the base", func(t *testing.T) {
		r := staleRepo(t, "done")
		r.write("docs/work-items/T-8.md", item("T-8", "pending", "feature", "T-7", "AC-1"))
		r.commit("docs(T-8): file")
		r.git("push", "-q", "origin", "main")
		e := r.forged(judges, nil)
		if s := r.state(e, "T-8"); s.State == Blocked || len(s.Waiting) > 0 {
			t.Fatalf("T-8 waits on a closed T-7: %+v", s)
		}
		if ref, name := e.Ref("T-7"); name != "" || ref != e.Adapter.Base {
			t.Errorf("Ref(T-7) = %q %q, want the base", ref, name)
		}
	})

	t.Run("a stale branch whose copy of the item does not parse leaves the item the base's", func(t *testing.T) {
		r := staleRepo(t, "done")
		r.git("switch", "-q", staleRef)
		r.write("docs/work-items/T-7.md", "---\nid: T-7\nstatus: [\n")
		r.commit("break T-7")
		r.git("push", "-q")
		r.git("switch", "-q", "main")
		if s := r.state(r.forged(judges, nil), "T-7"); s.State != Done || !hasNote(s, staleNote) {
			t.Fatalf("broken copy on a stale branch: %+v", s)
		}
	})
}
