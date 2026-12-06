package state

import (
	"reflect"
	"testing"
)

func TestOwnerCalls(t *testing.T) {
	t.Parallel()
	t.Run("a verdict on the judge branch wins over the base's, a non-owner file is skipped, and a same-day tie goes to the higher id", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/decisions/D-1.md", decision("D-1", "proposed"))
		r.write("docs/decisions/D-2.md", decision("D-2", "accepted"))
		r.write("docs/decisions/D-3.md", decision("D-3", "accepted"))
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("accept", "x", "on the base"))
		r.write("docs/decisions/judgments/D-2.md", ownerVerdict("Accept ", "x"))
		r.write("docs/decisions/judgments/D-3.md", "---\njudge: spec\nverdict: pass\n---\n")
		r.commit("decisions")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "docs/D-1-judge")
		r.write("docs/decisions/judgments/D-1.md", ownerVerdict("supersede", "y", "on the branch"))
		r.commit("judge D-1")
		r.git("push", "-q", "-u", "origin", "docs/D-1-judge")
		r.git("switch", "-q", "main")
		e := r.parsed(decYml)
		calls := e.OwnerCalls()
		var got [][]string
		for _, c := range calls {
			got = append(got, []string{c.ID, c.Verdict, c.Ref, c.Title})
			if c.Date == "" || c.When == nil {
				t.Errorf("%s is undated", c.ID)
			}
		}
		want := [][]string{
			{"D-2", "Accept", "refs/remotes/origin/main", "A call a session made"},
			{"D-1", "supersede", "origin/docs/D-1-judge", "A call a session made"},
		}
		if calls[0].When.Equal(*calls[1].When) {
			// same second: the higher id first
		} else {
			want[0], want[1] = want[1], want[0]
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("OwnerCalls = %v, want %v", got, want)
		}
	})
	t.Run("since keeps the calls after the date, exclusive, and the undated ones", func(t *testing.T) {
		t.Parallel()
		list := []OwnerCall{{ID: "D-3", Date: "2026-11-25"}, {ID: "D-2", Date: "2026-11-20"}, {ID: "D-1"}}
		var ids []string
		for _, c := range OwnerCallsSince(list, "2026-11-20") {
			ids = append(ids, c.ID)
		}
		if !reflect.DeepEqual(ids, []string{"D-3", "D-1"}) {
			t.Fatalf("since 2026-11-20 kept %v", ids)
		}
		if got := OwnerCallsSince(nil, "2026-11-20"); got == nil || len(got) != 0 {
			t.Fatalf("since on none = %#v, want an empty list", got)
		}
		for _, bad := range []string{"", "2026-1-2", "2026-02-30", "x"} {
			if ParseSince(bad) == nil {
				t.Errorf("ParseSince(%q) accepted", bad)
			}
		}
	})
}
