package process

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// section returns the "## <n>. …" section of docs/process.md, whitespace
// folded to single spaces.
func section(t *testing.T, n string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "docs/process.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?ms)^## ` + regexp.QuoteMeta(n) + `\. .*?(^## |\z)`).Find(b)
	if m == nil {
		t.Fatalf("docs/process.md has no section %s", n)
	}
	return strings.Join(strings.Fields(string(m)), " ")
}

func TestProcessDoc(t *testing.T) {
	t.Run("BUG-005 AC-2: process.md §8 says that before the build what a session learns goes into the item's plan, and the build moves it to gotchas.md", func(t *testing.T) {
		s := section(t, "8")
		for _, want := range []string{
			"Before the build, a session writes what it learned into the item's plan",
			"`## For the build session`",
			"the build session moves it to [`gotchas.md`](gotchas.md)",
			"`state.hasWork`",
		} {
			if !strings.Contains(s, want) {
				t.Errorf("§8 lacks %q:\n%s", want, s)
			}
		}
	})
}
