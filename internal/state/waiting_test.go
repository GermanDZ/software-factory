package state

import (
	"testing"
	"testing/quick"
	"time"
)

func TestAge(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		since time.Time
		want  string
	}{
		{now, "<1d"},
		{now.Add(-23 * time.Hour), "<1d"},
		{now.Add(-24 * time.Hour), "1d"},
		{now.Add(-10*24*time.Hour - time.Hour), "10d"},
		{now.Add(time.Hour), "<1d"},
	} {
		if got := Age(c.since, now); got != c.want {
			t.Errorf("Age(%s) = %q, want %q", now.Sub(c.since), got, c.want)
		}
	}
}

// TestPersonLast: whatever the rows, the rows that wait on no person keep
// their order at the front, and the person's rows follow, dated ones
// oldest first, undated last, ties in their order.
func TestPersonLast(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := func(kinds []uint8, ages []uint8) bool {
		var in []State
		for i, k := range kinds {
			s := State{ID: string(rune('a' + i%26)), State: []Name{Done, Try, NeedsPerson, Ready}[k%4]}
			if waitsOnPerson(s) && i < len(ages) && ages[i]%5 != 0 {
				w := base.Add(time.Duration(ages[i]%7) * 24 * time.Hour)
				s.WaitingSince = &w
			}
			s.Title = string(rune(i))
			in = append(in, s)
		}
		out := personLast(in)
		if len(out) != len(in) {
			return false
		}
		var others []State
		for _, s := range in {
			if !waitsOnPerson(s) {
				others = append(others, s)
			}
		}
		for i, s := range others {
			if out[i].Title != s.Title {
				return false
			}
		}
		person := out[len(others):]
		for i := 1; i < len(person); i++ {
			a, b := person[i-1], person[i]
			if !waitsOnPerson(a) || !waitsOnPerson(b) {
				return false
			}
			switch {
			case a.WaitingSince == nil && b.WaitingSince != nil:
				return false
			case a.WaitingSince != nil && b.WaitingSince != nil && b.WaitingSince.Before(*a.WaitingSince):
				return false
			case (a.WaitingSince == nil && b.WaitingSince == nil || a.WaitingSince != nil && b.WaitingSince != nil && a.WaitingSince.Equal(*b.WaitingSince)) && a.Title > b.Title:
				return false
			}
		}
		return true
	}
	if err := quick.Check(f, nil); err != nil {
		t.Error(err)
	}
}
