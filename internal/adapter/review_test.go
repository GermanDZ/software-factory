package adapter

import (
	"strings"
	"testing"
)

func TestReview(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte("review: ./docs/review.md\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	if a.Review != "docs/review.md" {
		t.Errorf("review = %q, want docs/review.md cleaned", a.Review)
	}
	if a, err := Parse([]byte("forge: none\n"), "factory.yml"); err != nil || a.Review != "" {
		t.Errorf("unset review = %q, %v; want empty", a.Review, err)
	}
	for _, c := range []struct{ entry, rule string }{
		{"/etc/review.md", "is absolute"},
		{"../review.md", "holds .."},
		{"docs/../../r.md", "holds .."},
		{".", "inside the repository"},
		{" docs/r.md", "inside the repository"},
	} {
		_, err := Parse([]byte("review: \""+c.entry+"\"\n"), "factory.yml")
		if err == nil || !strings.Contains(err.Error(), c.rule) || !strings.Contains(err.Error(), "review") {
			t.Errorf("review %q: err = %v, want one naming review and %q", c.entry, err, c.rule)
		}
	}
}
