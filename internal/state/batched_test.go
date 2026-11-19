package state

import "testing"

// T-062: branch tips come from one for-each-ref, but a name two refs share
// is resolved by git, as git rev-parse resolved every branch before.
func TestBranchNamesGitWouldReadAsAnotherRef(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
	r.commit("items")
	old := r.out("rev-parse", "HEAD")
	r.write("x.txt", "x\n")
	r.commit("more")
	r.git("push", "-q", "origin", "main")
	// T-1's branch holds work the base lacks; a tag of the same name points
	// at a commit the base holds, and git reads the name as the tag.
	r.git("switch", "-q", "-c", "feat/T-1-thing")
	r.write("docs/work-items/T-1.md", item("T-1", "in-progress", "feature", "", "AC-1"))
	r.write("code.go", "package x\n")
	r.commit("work")
	r.git("switch", "-q", "main")
	r.git("tag", "feat/T-1-thing", old)

	e := r.engine(nil)
	if !e.merged("feat/T-1-thing") {
		t.Errorf("merged read the branch, not the tag git rev-parse reads the name as")
	}
	if got := r.state(e, "T-1").State; got != Ready {
		t.Errorf("T-1: %s, want ready, as git rev-parse read the name before T-062", got)
	}
	// With no tag, the branch's own tip claims T-1.
	r.git("tag", "-d", "feat/T-1-thing")
	if got := r.state(r.engine(nil), "T-1").State; got == Ready {
		t.Errorf("T-1 reads ready with only its branch")
	}
}
