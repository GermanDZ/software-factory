package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

func TestClaimBranch(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kind, title, want string }{
		{"feature", "Add a Thing, now!", "feat/T-7-add-a-thing-now"},
		{"bug", "  --Ünïcode ćhars--  ", "fix/T-7-n-code-hars"},
		{"chore", "!!!", "chore/T-7"},
		// Cut at 40, then the hyphen the cut leaves is trimmed.
		{"feature", strings.Repeat("a", 39) + " b c", "feat/T-7-" + strings.Repeat("a", 39)},
		{"feature", strings.Repeat("ab", 30), "feat/T-7-" + strings.Repeat("ab", 20)},
	} {
		got, err := ClaimBranch(items.Item{ID: "T-7", Kind: c.kind, Title: c.title})
		if err != nil || got != c.want {
			t.Errorf("ClaimBranch(%s, %q) = %q, %v; want %q", c.kind, c.title, got, err, c.want)
		}
		if !safe.MatchString(got) {
			t.Errorf("%q is not a safe value", got)
		}
	}
	if _, err := ClaimBranch(items.Item{ID: "T-7", Kind: "spike"}); err == nil || !strings.Contains(err.Error(), "feature (feat/)") {
		t.Errorf("an unknown kind: %v", err)
	}
}

func TestSetStatus(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, in, want string }{
		{"the line changes, nothing else", "---\nid: T-7\nstatus: pending # note\nkind: feature\n---\n\nstatus: pending\n", "---\nid: T-7\nstatus: in-progress\nkind: feature\n---\n\nstatus: pending\n"},
		{"CRLF is kept", "---\r\nid: T-7\r\nstatus: pending\r\n---\r\n", "---\r\nid: T-7\r\nstatus: in-progress\r\n---\r\n"},
		{"no status line gets one", "---\nid: T-7\n---\nbody\n", "---\nid: T-7\nstatus: in-progress\n---\nbody\n"},
		{"already set is no change", "---\nid: T-7\nstatus: in-progress\n---\n", ""},
	} {
		p := filepath.Join(t.TempDir(), "T-7.md")
		if err := os.WriteFile(p, []byte(c.in), 0o644); err != nil {
			t.Fatal(err)
		}
		changed, err := setStatus(p, "in-progress")
		b, _ := os.ReadFile(p)
		switch {
		case err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want == "" && (changed || string(b) != c.in):
			t.Errorf("%s: changed %v, file %q", c.name, changed, b)
		case c.want != "" && (!changed || string(b) != c.want):
			t.Errorf("%s: changed %v, file %q, want %q", c.name, changed, b, c.want)
		}
	}
	p := filepath.Join(t.TempDir(), "T-7.md")
	os.WriteFile(p, []byte("no frontmatter\n"), 0o644)
	if _, err := setStatus(p, "in-progress"); err == nil {
		t.Error("a file with no frontmatter was set")
	}
}
