package adapter

import (
	"strings"
	"testing"
)

// TestRefsResolve: a base is resolved from the listing by git's rules in
// their order, so a tag or local branch named origin/<branch> shadows the
// remote-tracking ref and is refused, as git rev-parse makes it (D-010 §5,
// T-086).
func TestRefsResolve(t *testing.T) {
	t.Parallel()
	line := func(name, typ, symref string) string {
		return strings.Join([]string{name, "1111111111111111111111111111111111111111", typ, symref, "", ""}, "\t")
	}
	plain := ParseRefs(strings.Join([]string{
		line("refs/remotes/origin/HEAD", "commit", "refs/remotes/origin/trunk"),
		line("refs/remotes/origin/trunk", "commit", ""),
		line("refs/remotes/origin/main", "commit", ""),
		line("refs/heads/main", "commit", ""),
	}, "\n"))
	if got := plain.DefaultBranch(); got != "trunk" {
		t.Errorf("default branch %q, want trunk", got)
	}
	for base, want := range map[string]string{"origin/main": "refs/remotes/origin/main", "refs/remotes/origin/trunk": "refs/remotes/origin/trunk"} {
		if got, err := plain.RemoteRef("", base); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", base, got, err, want)
		}
	}
	for _, shadow := range []string{"refs/tags/origin/main", "refs/heads/origin/main"} {
		r := ParseRefs(strings.Join([]string{line("refs/remotes/origin/main", "commit", ""), line(shadow, "commit", "")}, "\n"))
		if _, err := r.RemoteRef("", "origin/main"); err == nil || !strings.Contains(err.Error(), "not a remote-tracking branch") {
			t.Errorf("shadowed by %s: %v, want refused", shadow, err)
		}
	}
	if _, err := plain.RemoteRef("", "--output=x"); err == nil {
		t.Error("a base starting with - is not refused")
	}
	if empty := ParseRefs(""); empty.DefaultBranch() != "main" {
		t.Error("no origin/HEAD: want main")
	}
}
