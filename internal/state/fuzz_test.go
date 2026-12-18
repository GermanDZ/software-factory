package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

// FuzzVerdictFindings reads any text as a verdict file, as Engine.Verdict
// does, and as a verdict's body (T-136): Findings never panics, returns no
// more findings than the body has lines, and each is a trimmed, non-empty
// part of one line. The seeds are every verdict this repository holds;
// each logs "seed <path>", which tools/process reads.
func FuzzVerdictFindings(f *testing.F) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "docs/work-items/*/judgments/*.md"))
	if err != nil || len(paths) == 0 {
		f.Fatalf("no verdict file: %v", err)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
		f.Logf("seed %s", strings.TrimPrefix(filepath.ToSlash(p), "../../"))
	}
	f.Add([]byte("---\njudge: tests\nverdict: fail\n---\n- Important: x\n* \n-  \n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		check := func(body string) {
			got := Verdict{Body: body}.Findings()
			lines := strings.Split(body, "\n")
			if len(got) > len(lines) {
				t.Errorf("%d findings from %d lines", len(got), len(lines))
			}
			for _, x := range got {
				if x == "" || x != strings.TrimSpace(x) || strings.Contains(x, "\n") || !strings.Contains(body, x) {
					t.Errorf("finding %q is not a trimmed part of one line of the body", x)
				}
			}
		}
		check(string(b))
		var v Verdict
		if body, err := items.Frontmatter(b, &v); err == nil {
			check(string(body))
		}
	})
}
