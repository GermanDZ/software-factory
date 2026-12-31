package dashboard

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"
)

func TestDashboardDiscussions(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-4: a question on an item's issue is in the person's queue with its link and age, and no discussion row is an item", func(t *testing.T) {
		_, dir := dashRepo(t)
		s := dashServer(t, dir)
		var fail error
		engine := s.Engine
		s.Engine = func() (*state.Engine, error) {
			e, err := engine()
			if err != nil {
				return nil, err
			}
			e.Adapter.Forge, e.Adapter.Discussions = "github", true
			at := time.Now().Add(-49 * time.Hour)
			e.LookupDiscussions = func() ([]state.Issue, error) {
				return []state.Issue{
					{Number: 12, URL: "https://forge.test/12", Comments: []state.IssueComment{{ID: 1, Body: state.CoveredMarker("T-1") + "\nwhy?", At: at}, {ID: 2, Body: "factory: question\n\nx?", At: at}}},
					{Number: 13, Comments: []state.IssueComment{{ID: 3, Body: state.CoveredMarker("T-2") + "\nwhy?", At: at}}},
				}, fail
			}
			return e, nil
		}
		h := s.Handler()
		v := apiState(t, h)
		var ids []string
		for _, it := range v.Items {
			ids = append(ids, it.ID)
		}
		slices.Sort(ids)
		if !slices.Equal(ids, slices.Compact(slices.Clone(ids))) || !slices.Contains(ids, "T-1") {
			t.Errorf("the items are %q, want each id once", ids)
		}
		i := slices.IndexFunc(v.Queue, func(q Queued) bool { return q.Kind == "discussion" })
		if i < 0 || v.Queue[i].ID != "T-1" || v.Queue[i].Issue != 12 || v.Queue[i].WaitingSince == nil {
			t.Fatalf("the queue is %+v, want T-1's question on #12", v.Queue)
		}
		_, page := get(t, h, "/")
		for _, w := range []string{`<a href="https://forge.test/12">issue #12</a>`, `<td class="age">2d</td>`} {
			if !strings.Contains(page, w) {
				t.Errorf("the page lacks %s", w)
			}
		}
		if strings.Contains(page, "issue #13") {
			t.Error("the page's queue names #13, whose reply is the factory's to write")
		}
		fail = errors.New("HTTP 403")
		if _, page = get(t, h, "/"); !strings.Contains(page, "discussions not read: HTTP 403") {
			t.Error("the page does not say the discussions were not read")
		}
	})
}
