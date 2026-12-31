package brief

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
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

func TestDiscussionBody(t *testing.T) {
	t.Parallel()
	t.Run("T-154 AC-2: the body of an issue its title links stands once, marked comment 0 and unread, in a thread too long for a brief, and is not counted among those left out", func(t *testing.T) {
		t.Parallel()
		is := state.Issue{Number: 12, Title: "T-1: why?", Author: "pat", Body: "Was it the heron?"}
		for i := range int64(9) {
			is.Comments = append(is.Comments, state.IssueComment{ID: i + 1, Author: "pat", Body: strings.Repeat("x", 12000)})
		}
		e := &state.Engine{Adapter: &adapter.Adapter{Forge: "github", Discussions: true}, Items: map[string]items.Item{"T-1": {ID: "T-1"}}}
		part := func() string {
			var b strings.Builder
			discussion(&b, "docs/work-items", e.Linked([]state.Issue{is})[0], "Edit nothing.")
			return b.String()
		}
		s := part()
		if strings.Count(s, is.Body) != 1 || !strings.Contains(s, "by pat, the text below is comment 0, unread\n") || strings.Contains(s, "--- comment 0 ") {
			t.Errorf("the body is not there once, marked:\n%.300s", s)
		}
		if kept := strings.Count(s, "--- comment "); !strings.Contains(s, fmt.Sprintf("--- %d older comments left out, %d of them unread", 9-kept, 9-kept)) {
			t.Errorf("%d comments kept, and the count of the others is not of comments alone", kept)
		}
		is.Comments = []state.IssueComment{{ID: 1, Body: "factory: answer\n\nNo.\n\n" + state.ReplyMarker("T-1", 0)}}
		if s := part(); !strings.Contains(s, "comment 0\n") || strings.Contains(s, "comment 0, unread") {
			t.Errorf("an answered body reads as unread:\n%.300s", s)
		}
	})
}
