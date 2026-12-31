package state

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/quick"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// said is an issue whose comments are bodies, their ids 1, 2, 3 …
func said(n int, bodies ...string) Issue {
	is := Issue{Number: n}
	for i, b := range bodies {
		is.Comments = append(is.Comments, IssueComment{ID: int64(i + 1), Body: b})
	}
	return is
}

func TestDiscussionStates(t *testing.T) {
	t.Parallel()
	marked := func(form string, n int64) string { return "factory: " + form + "\n\nx\n\n" + ReplyMarker("T-1", n) }
	for _, c := range []struct {
		name   string
		bodies []string
		want   Name
		unread []int64
	}{
		{"no comment", nil, Settled, nil},
		{"a person's", []string{"why?"}, ReplyOwed, []int64{1}},
		{"answered by hand", []string{"why?", "Factory: Answer\nso"}, Settled, nil},
		{"asked back", []string{"why?", marked("question", 1)}, Asked, nil},
		{"proposed after a blank line", []string{"why?", "\n\nfactory: proposal\n\nx"}, Asked, nil},
		{"applied", []string{"do it", "factory: applied"}, Settled, nil},
		{"a comment made during the session stands above the reply", []string{"why?", "wait", marked("answer", 1)}, ReplyOwed, []int64{2}},
		{"a later round reads it", []string{"why?", "wait", marked("answer", 1), marked("answer", 2)}, Settled, nil},
		{"a reply to an older comment does not unread a newer", []string{"why?", "wait", marked("answer", 2), marked("answer", 1)}, Settled, nil},
		{"answered by hand after a marked reply", []string{"why?", "wait", marked("answer", 1), "factory: answer"}, Settled, nil},
		{"no form in a word that only starts like one", []string{"factory: answers are late"}, ReplyOwed, []int64{1}},
		{"the factory's markers alone", []string{CoveredMarker("T-1"), CoveredComment("T-1"), FiledComment("T-1"), ShippedComment("T-1", "https://forge.test/pr/8")}, Settled, nil},
		{"a marker with a person's words", []string{CoveredMarker("T-1") + "\nwhy?"}, ReplyOwed, []int64{1}},
		{"the factory's sentence with a person's after it", []string{FiledComment("T-1") + "\nwhy?"}, ReplyOwed, []int64{1}},
		{"a question on an issue no person commented", []string{"factory: question\n\nx?"}, Settled, nil},
		{"a marker quoted in a person's comment is no reply", []string{"why?", "> " + ReplyMarker("T-1", 9) + "\nthis"}, ReplyOwed, []int64{1, 2}},
	} {
		t.Run("T-149 AC-1: "+c.name, func(t *testing.T) {
			d := discussionOf("T-1", said(12, c.bodies...))
			var unread []int64
			for i := range c.bodies {
				if d.Unread(int64(i + 1)) {
					unread = append(unread, int64(i+1))
				}
			}
			if d.State != c.want || !slices.Equal(unread, c.unread) {
				t.Errorf("reads %s, unread %v, want %s, %v", d.State, unread, c.want, c.unread)
			}
		})
	}

	t.Run("T-149 AC-2: whatever was said, a reply marked with the newest comment leaves nothing owed, and one more comment owes a reply again", func(t *testing.T) {
		texts := []string{"why?", "factory: answer", "factory: question\n\nx", CoveredComment("T-1"), marked("answer", 1), marked("proposal", 3), "> factory: answer\nno"}
		round := func(seed int64, size uint8) bool {
			rnd := rand.New(rand.NewSource(seed))
			bodies := []string{"first"}
			for range int(size % 20) {
				bodies = append(bodies, texts[rnd.Intn(len(texts))])
			}
			d := discussionOf("T-1", said(12, bodies...))
			after := append(bodies, marked("answer", d.Newest))
			if got := discussionOf("T-1", said(12, after...)); got.State != Settled {
				return false
			}
			return discussionOf("T-1", said(12, append(after, "and?")...)).State == ReplyOwed
		}
		if err := quick.Check(round, nil); err != nil {
			t.Error(err)
		}
	})
}

func TestDiscussionLinks(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-1: an issue is the lowest open item's that names it, else the lowest done one's, else the first known id a trusted marker names", func(t *testing.T) {
		it := func(id, status string, issue int) items.Item {
			return items.Item{ID: id, Status: status, Issue: issue}
		}
		asked := 0
		e := &Engine{
			Adapter: &adapter.Adapter{Forge: "github", Discussions: true},
			Items: map[string]items.Item{"T-2": it("T-2", "done", 11), "T-9": it("T-9", "pending", 11), "T-10": it("T-10", "pending", 11),
				"T-3": it("T-3", "done", 12), "T-4": it("T-4", "done", 12), "T-5": it("T-5", "pending", 0)},
			Decisions: map[string]Decision{"D-1": {ID: "D-1", Title: "a call"}},
			LookupDiscussions: func() ([]Issue, error) {
				asked++
				return []Issue{said(15, "nobody's"), said(14, CoveredMarker("D-99"), CoveredMarker("D-1")+"\nwhy?"),
					said(13, CoveredMarker("T-5"), CoveredMarker("D-1")), said(12, CoveredMarker("T-5")), said(11, "why?")}, nil
			},
		}
		list, err := e.Discussions()
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range list {
			got = append(got, fmt.Sprintf("%d %s", d.Issue.Number, d.ID))
		}
		if want := []string{"11 T-9", "12 T-3", "13 T-5", "14 D-1"}; !slices.Equal(got, want) {
			t.Errorf("linked %q, want %q", got, want)
		}
		sub := &Engine{parent: e, Adapter: e.Adapter}
		if again, _ := sub.Discussions(); len(again) != 4 || asked != 1 {
			t.Errorf("a sub-engine read %d discussions after %d listings, want its parent's 4 from one", len(again), asked)
		}
	})
}

func TestGitHubDiscussions(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-3: an issue with more comments than the listing holds is read whole, a stranger's text is dropped, and an id the listing lacks comes from the comment's link", func(t *testing.T) {
		dir := t.TempDir()
		const gh = `#!/bin/sh
case "$*" in
*graphql*'states: OPEN'*) cat <<'J'
{"data":{"repository":{"issues":{"pageInfo":{"hasNextPage":true,"endCursor":"a"},"nodes":[
 {"number":11,"title":"zorble","body":"zorble","url":"u11","author":null,"authorAssociation":"NONE","comments":{"totalCount":2,"nodes":[
  {"databaseId":null,"author":null,"authorAssociation":"OWNER","body":"mine","createdAt":"2026-12-30T10:00:00Z","url":"https://forge.test/11#issuecomment-5000000001"},
  {"databaseId":7,"author":{"login":"x"},"authorAssociation":"CONTRIBUTOR","body":"zorble","createdAt":"2026-12-30T10:00:00Z","url":""}]}}]}}}}
{"data":{"repository":{"issues":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[
 {"number":12,"title":"t","body":"b","url":"u12","author":{"login":"pat"},"authorAssociation":"MEMBER","comments":{"totalCount":101,"nodes":[]}}]}}}}
J
;;
*issues/12/comments*) echo '[{"id":1,"user":{"login":"pat"},"author_association":"MEMBER","body":"old","created_at":"2026-12-30T09:00:00Z"}][{"id":2,"user":{"login":"x"},"author_association":"NONE","body":"zorble"}]' ;;
*) echo "unexpected $*" >&2; exit 1 ;;
esac
`
		if err := testbin.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0o755); err != nil {
			t.Fatal(err)
		}
		list, err := GitHubDiscussions(dir, []string{"PATH=" + dir + ":/usr/bin:/bin"})()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(fmt.Sprintf("%+v", list), "zorble") {
			t.Errorf("a stranger's words were kept: %+v", list)
		}
		if len(list) != 2 || len(list[0].Comments) != 1 || list[0].Comments[0].ID != 5000000001 || list[0].Comments[0].Author != "ghost" {
			t.Fatalf("read %+v, want #11 with its owner's comment, 5000000001", list)
		}
		if cs := list[1].Comments; len(cs) != 1 || cs[0].ID != 1 || cs[0].At.IsZero() || list[1].Author != "pat" {
			t.Errorf("read %+v, want #12's one trusted comment, from the whole thread", list[1])
		}
	})
}

func TestLinkedByABodysMarker(t *testing.T) {
	t.Parallel()
	e := &Engine{Adapter: &adapter.Adapter{ItemsDir: "docs/work-items"}, Items: map[string]items.Item{"T-1": {ID: "T-1", Issue: 3}, "T-2": {ID: "T-2"}}}
	list := e.Linked([]Issue{
		{Number: 5, Body: "Opened for it.\n\n" + CoveredMarker("T-2"), Closed: true},
		{Number: 3, Body: CoveredMarker("T-2")},                                                         // the item's issue: wins
		{Number: 4, Body: CoveredMarker("T-9"), Comments: []IssueComment{{Body: CoveredMarker("T-1")}}}, // an id nobody knows
		{Number: 6, Body: "no marker"},
	})
	var got []string
	for _, d := range list {
		got = append(got, fmt.Sprint(d.Issue.Number, d.ID, d.Issue.Closed))
	}
	if want := []string{"3T-1false", "4T-1false", "5T-2true"}; !slices.Equal(got, want) {
		t.Errorf("linked %q, want %q", got, want)
	}
}

func TestBoardKey(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"": "",
		"From the board:\n\nhi\n\n" + BoardMarker("cm_1-a"): "cm_1-a",
		BoardMarker("one") + "\n" + BoardMarker("two"):      "two",
		"&lt;!-- factory:board one -->":                     "",
	} {
		if got := BoardKey(text); got != want {
			t.Errorf("BoardKey(%q) = %q, want %q", text, got, want)
		}
	}
	if ReplyForm("From the board:\n\nfactory: answer") != "" || ownComment(BoardMarker("k")) {
		t.Error("a relayed comment does not read as a person's")
	}
}
