package outcome

import (
	"strings"
	"testing"
)

func TestMergeIDs(t *testing.T) {
	t.Parallel()
	t.Run("T-049 AC-2: a subject names an item by an id standing as a whole segment, in order; a decision's judge branch names D-1, which the report then finds no item file for", func(t *testing.T) {
		for _, c := range []struct{ subject, want string }{
			{"Merge pull request #12 from GermanDZ/feat/T-049-factory-log", "T-049"},
			{"Merge pull request #3 from x/docs/D-1-judge", "D-1"},
			{"fix(c): repair (T-2) after BUG-4", "T-2 BUG-4"},
			{"fix(c): x (ST-1)", "ST-1"},
			{"chore: xT-1 and T-1a and UTF-8", "UTF-8"},
			{"chore: restart the outage", ""},
			{"T-1 T-2", "T-1 T-2"},
		} {
			if got := strings.Join(IDs(c.subject), " "); got != c.want {
				t.Errorf("IDs(%q) = %q, want %q", c.subject, got, c.want)
			}
		}
	})
}

func TestMergeValue(t *testing.T) {
	t.Parallel()
	t.Run("T-049 AC-1: VERIFIED joins the ways with + and reads none for none", func(t *testing.T) {
		if got := Value(Merge{Verified: []string{}}); got != "none" {
			t.Errorf("no ways: %q, want none", got)
		}
		if got := Value(Merge{Verified: []string{"gate", "tests", "smoke", "verify"}}); got != "gate+tests+smoke+verify" {
			t.Errorf("every way: %q", got)
		}
	})
}

func TestSumVerified(t *testing.T) {
	t.Parallel()
	t.Run("T-049 AC-3: each value counts its merges and its reworked ones, by merges descending then value; a merge with no item is never reworked", func(t *testing.T) {
		id := "T-1"
		got := SumVerified([]Merge{
			{Verified: []string{}, Reworked: true}, // no item: never counted
			{Item: &id, Verified: []string{}, Reworked: true},
			{Item: &id, Verified: []string{}},
			{Item: &id, Verified: []string{"tests"}, Reworked: true},
			{Item: &id, Verified: []string{"gate", "tests"}},
		})
		want := []VerifiedTotal{{"none", 3, 1}, {"gate+tests", 1, 0}, {"tests", 1, 1}}
		if len(got) != len(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("line %d: %+v, want %+v", i, got[i], want[i])
			}
		}
		if empty := SumVerified(nil); empty == nil || len(empty) != 0 {
			t.Errorf("no merges: %#v, want an empty slice", empty)
		}
	})
}
