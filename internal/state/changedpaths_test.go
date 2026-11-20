package state

import (
	"reflect"
	"testing"
)

// TestChangedPaths is what the review rules are matched against (T-045):
// the branch's own changes, and those since a sha outside items_dir.
func TestChangedPaths(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write("a/x.go", "x\n")
	r.write("b/y.go", "y\n")
	r.commit("base")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", "feat/T-7-x")
	r.write("a/x.go", "x changed\n")
	r.write("docs/work-items/T-7.md", "item\n")
	r.commit("one")
	mid := r.out("rev-parse", "HEAD")
	r.write("b/y.go", "y changed\n")
	r.write("docs/work-items/T-7/plan.md", "plan\n")
	r.commit("two")
	// The base moves and is merged: nothing of it counts.
	r.git("switch", "-q", "main")
	r.write("c/z.go", "z\n")
	r.commit("base moves")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "feat/T-7-x")
	r.git("merge", "-q", "--no-edit", "origin/main")
	head := r.out("rev-parse", "HEAD")

	e := r.parsed("")
	got, err := e.ChangedPaths(head)
	if want := []string{"a/x.go", "b/y.go", "docs/work-items/T-7.md", "docs/work-items/T-7/plan.md"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ChangedPaths = %q, %v; want %q", got, err, want)
	}
	got, err = e.ChangedPathsSince(mid, head)
	if want := []string{"b/y.go"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ChangedPathsSince = %q, %v; want %q", got, err, want)
	}
	if got, err := e.ChangedPathsSince(head, head); err != nil || got != nil {
		t.Errorf("ChangedPathsSince(head) = %q, %v; want none", got, err)
	}
	if _, err := e.ChangedPaths("0000000000000000000000000000000000000001"); err == nil {
		t.Error("an unknown ref gave no error")
	}
}
