package state

import (
	"strings"
	"testing"
)

// Two files for one id: no read takes either, and Tip moves when either
// changes (D-208 §3).
func TestItemPathDuplicate(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
	r.write("docs/work-items/T-1-x.md", item("T-1", "pending", "feature", "", "AC-1"))
	r.commit("two files")
	r.git("push", "-q", "origin", "main")
	e := r.engine(nil)
	p := e.ItemPath(e.Adapter.Base, "T-1")
	if strings.HasSuffix(p, "T-1.md") || strings.HasSuffix(p, "T-1-x.md") {
		t.Errorf("ItemPath picked %s", p)
	}
	if _, ok := e.Show(e.Adapter.Base, p); ok {
		t.Errorf("ItemPath %s reads a file", p)
	}
	if _, ok := e.ItemFile(e.Adapter.Base, "T-1"); ok {
		t.Errorf("ItemFile picked one of two files")
	}
	before := e.Tip("T-1")
	r.git("rm", "-q", "docs/work-items/T-1-x.md")
	r.commit("one file")
	r.git("push", "-q", "origin", "main")
	e = r.engine(nil)
	if after := e.Tip("T-1"); after == before || before == "" {
		t.Errorf("Tip did not move when the second file went: %q then %q", before, after)
	}
	if p, ok := e.ItemFile(e.Adapter.Base, "T-1"); !ok || p != "docs/work-items/T-1.md" {
		t.Errorf("ItemFile = %q, %v after the fix", p, ok)
	}
}
