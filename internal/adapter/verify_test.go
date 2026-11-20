package adapter

import (
	"strings"
	"testing"
)

func TestVerify(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte("verify: ./.claude/skills/verify/\n"), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	if a.Verify != ".claude/skills/verify" {
		t.Errorf("verify = %q, want .claude/skills/verify cleaned", a.Verify)
	}
	if a, err := Parse([]byte("forge: none\n"), "factory.yml"); err != nil || a.Verify != "" {
		t.Errorf("unset verify = %q, %v; want empty", a.Verify, err)
	}
	for _, c := range []struct{ entry, rule string }{
		{"/etc/review.md", "is absolute"},
		{"../review.md", "holds .."},
		{"docs/../../r.md", "holds .."},
		{".", "inside the repository"},
		{" docs/r.md", "inside the repository"},
	} {
		_, err := Parse([]byte("verify: \""+c.entry+"\"\n"), "factory.yml")
		if err == nil || !strings.Contains(err.Error(), c.rule) || !strings.Contains(err.Error(), "verify") {
			t.Errorf("verify %q: err = %v, want one naming verify and %q", c.entry, err, c.rule)
		}
	}
}
