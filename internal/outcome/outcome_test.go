package outcome

import "testing"

func ip(n int) *int { return &n }

func TestReworks(t *testing.T) {
	t.Parallel()
	t.Run("T-019 AC-2: a fix subject reworks the item it names as a whole segment; T-1 is not reworked by a fix naming T-15", func(t *testing.T) {
		for _, c := range []struct {
			subject string
			want    bool
		}{
			{"fix(state): x (T-1)", true},
			{"fix: T-1", true},
			{"fix(T-1)!: x", true},
			{"fix!: drop it, T-1", true},
			{"fix(state): x (T-15)", false},
			{"fix(state): x (ST-1)", false},
			{"fix(state): x (T-1a)", false},
			{"feat(state): x (T-1)", false},
			{"docs(T-1): done", false},
			{"Merge pull request #3 from x/fix/T-1-y", false},
			{"fixup! fix: T-1", false},
			{"fix(state): nothing named", false},
		} {
			if got := Reworks(c.subject, "T-1"); got != c.want {
				t.Errorf("Reworks(%q, T-1) = %v, want %v", c.subject, got, c.want)
			}
		}
	})
}

func TestSum(t *testing.T) {
	t.Parallel()
	t.Run("T-019 AC-3: merged as opened counts rows with a pull request and none after it, over rows with one; reworked counts over all rows; each split by the tests verdict", func(t *testing.T) {
		fix := []Fix{{SHA: "a", Subject: "fix: T-3"}}
		rows := []Row{
			{ID: "T-1", PR: ip(1), After: ip(2), Work: ip(0), TestsPassed: true},
			{ID: "T-2", PR: ip(2), After: ip(2), Work: ip(1), TestsPassed: true, Reworked: fix},
			{ID: "T-3", PR: ip(3), After: ip(0), Work: ip(0), Reworked: fix},
			{ID: "T-4", Reworked: fix}, // no pull request read: only in reworked
		}
		got := Sum(rows)
		if got.MergedAsOpened == nil || *got.MergedAsOpened != (Split{All: Count{2, 3}, TestsPassed: Count{1, 2}, NotPassed: Count{1, 1}}) {
			t.Errorf("merged as opened %+v", got.MergedAsOpened)
		}
		if got.Reworked != (Split{All: Count{3, 4}, TestsPassed: Count{1, 2}, NotPassed: Count{2, 2}}) {
			t.Errorf("reworked %+v", got.Reworked)
		}
		if none := Sum([]Row{{ID: "T-4"}}); none.MergedAsOpened != nil || none.Reworked.All != (Count{0, 1}) {
			t.Errorf("rows with no pull request: %+v, want merged as opened nil and reworked 0/1", none)
		}
		if empty := Sum(nil); empty.MergedAsOpened != nil || empty.Reworked != (Split{}) {
			t.Errorf("no rows: %+v", empty)
		}
	})
}
