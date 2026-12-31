package brief

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

func TestDiscussionBounds(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-2: a thread longer than a brief carries drops its oldest comments, says how many, and keeps the newest and the file's numbers", func(t *testing.T) {
		t.Parallel()
		is := state.Issue{Number: 12, Title: "t", Author: "pat", Body: "the issue"}
		for i := range int64(9) {
			is.Comments = append(is.Comments, state.IssueComment{ID: i + 1, Author: "pat", Body: strings.Repeat("é", 30) + strings.Repeat("`", 5) + strings.Repeat("x", 12000)})
		}
		is.Comments[8].Body = "the newest" + strings.Repeat("é", 30000)
		var b strings.Builder
		discussion(&b, "docs/work-items", state.Discussion{ID: "T-1", Issue: is, Newest: 9}, "Edit nothing.")
		s := b.String()
		for _, w := range []string{"the issue", "the newest", "more bytes left out", "older comments left out", `{"issue":12,"read":9,`, "`docs/work-items/T-1/discuss.json`"} {
			if !strings.Contains(s, w) {
				t.Errorf("the part lacks %q", w)
			}
		}
		if strings.Contains(s, "--- comment 1 by") || !strings.Contains(s, "--- comment 8 by") || len(s) > maxDiscussion+4000 || strings.ContainsRune(s, '�') {
			t.Errorf("the part is %d bytes and does not drop the oldest alone", len(s))
		}
		if !strings.Contains(s, "``````markdown") {
			t.Error("the thread's backticks can close its fence")
		}
	})
}
