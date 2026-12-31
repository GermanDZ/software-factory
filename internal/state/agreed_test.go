package state

import (
	"strings"
	"testing"
)

func TestAgreedBranchClaimsNothing(t *testing.T) {
	t.Parallel()
	b := AgreedBranch("T-10", 57)
	if carries(b, "T-10") || carries(b, "T-1") {
		t.Errorf("%s claims an item", b)
	}
	if m := agreedBranchRe.FindStringSubmatch(b); m == nil || m[1] != "T-10" || m[2] != "57" {
		t.Errorf("%s reads as %q", b, m)
	}
}

func TestAgreedRecord(t *testing.T) {
	t.Parallel()
	const dir = "docs/work-items/T-7/"
	r := claimedRepo(t)
	push := func(files map[string]string) *Engine {
		t.Helper()
		for p, b := range files {
			r.write(p, b)
		}
		r.commit("more")
		r.git("push", "-q", "origin", "HEAD")
		return r.engine(nil)
	}
	read := func(e *Engine) State {
		t.Helper()
		s, err := e.Of("T-7")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	work := push(map[string]string{"main.go": "package main\n"})
	if s := read(work); hasNoteWith(s, "agreed.md") {
		t.Fatalf("with no record the notes are %q", s.Notes)
	}
	s := read(push(map[string]string{dir + "agreed.md": "---\nissue: 7\nbuild: owed\n---\n\nOn paper.\n"}))
	if s.State != Building || !hasNoteWith(s, "issue #7") || !hasNoteWith(s, dir+"agreed.md") {
		t.Errorf("with a build owed it reads %s, notes %q", s.State, s.Notes)
	}
	s = read(push(map[string]string{dir + "agreed.md": "---\nissue: [\n---\n"}))
	if !hasNoteWith(s, "does not parse") || strings.Contains(strings.Join(s.Notes, "\n"), "is not built yet") {
		t.Errorf("a record that does not parse: notes %q", s.Notes)
	}
}
