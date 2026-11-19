package state

import "testing"

// TestOverlayBlobs: the overlay skips a branch only when every item its name
// carries is the base's blob, and reads only <items_dir>/<ID>.md (D-106).
func TestOverlayBlobs(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	for _, id := range []string{"T-1", "T-2", "T-3"} {
		r.write("docs/work-items/"+id+".md", item(id, "pending", "feature", "", "AC-1"))
	}
	r.commit("items")
	r.git("push", "-q", "origin", "main")

	// T-1 is the base's on this branch; T-2, which the name carries too, is not.
	r.git("switch", "-q", "-c", "feat/T-1-a/T-2-b", "main")
	r.write("docs/work-items/T-2.md", item("T-2", "in-progress", "feature", "", "AC-1"))
	r.commit("claim T-2")
	r.git("push", "-q", "-u", "origin", "feat/T-1-a/T-2-b")
	// T-3's branch holds a T-3.md inside the item's directory only.
	r.git("switch", "-q", "-c", "feat/T-3-deep", "main")
	r.write("docs/work-items/T-3/T-3.md", item("T-3", "parked", "feature", "", "AC-1"))
	r.commit("a deeper file")
	r.git("push", "-q", "-u", "origin", "feat/T-3-deep")
	r.git("switch", "-q", "main")

	e := r.engine(nil)
	t.Run("a branch is read when one of the items its name carries differs from the base's", func(t *testing.T) {
		if got := e.Items["T-2"].Status; got != "in-progress" {
			t.Errorf("T-2 status %q, want the branch's in-progress", got)
		}
		if got := e.Items["T-1"].Status; got != "pending" {
			t.Errorf("T-1 status %q, want the base's pending", got)
		}
	})
	t.Run("an <ID>.md under the item's directory is not the item", func(t *testing.T) {
		if got := e.Items["T-3"].Status; got != "pending" {
			t.Errorf("T-3 status %q, want the base's pending", got)
		}
		if s := r.state(e, "T-3"); s.State == Parked {
			t.Errorf("T-3 reads parked from docs/work-items/T-3/T-3.md")
		}
	})
}
