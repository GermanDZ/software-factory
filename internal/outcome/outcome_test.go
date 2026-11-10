package outcome

import "testing"

func TestReworks(t *testing.T) {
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
