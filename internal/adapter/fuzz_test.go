package adapter

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// FuzzParse reads any text as an adapter (T-136): Parse never panics, and
// an adapter it returns with no error has the judges, forge and merge it
// knows (BUG-038), and paths for review, merge_rubric, verify, product's
// dir, checks and bookkeeping that are relative and hold no "..". The
// seeds are this repository's adapter and examples; each logs
// "seed <path>", which tools/process reads.
func FuzzParse(f *testing.F) {
	for _, glob := range []string{".claude/factory.yml", "examples/*.yml"} {
		paths, err := filepath.Glob(filepath.Join("..", "..", glob))
		if err != nil || len(paths) == 0 {
			f.Fatalf("no file matches %s: %v", glob, err)
		}
		for _, p := range paths {
			b, err := os.ReadFile(p)
			if err != nil {
				f.Fatal(err)
			}
			f.Add(b)
			f.Logf("seed %s", strings.TrimPrefix(filepath.ToSlash(p), "../../"))
		}
	}
	f.Add([]byte("judges: [spec, nope]\n"))
	f.Add([]byte("review: ../x\nchecks: ['*']\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := Parse(b, "fuzz.yml")
		if err != nil {
			return
		}
		for _, j := range a.Judges {
			if !slices.Contains(KnownJudges, j) {
				t.Errorf("judge %q kept", j)
			}
		}
		if a.Forge != "github" && a.Forge != "none" {
			t.Errorf("forge %q kept", a.Forge)
		}
		if a.Merge != "self" && a.Merge != "owner" {
			t.Errorf("merge %q kept", a.Merge)
		}
		ps := []string{a.Review, a.MergeRubric, a.Verify}
		if a.Product != nil {
			ps = append(ps, a.Product.Dir)
		}
		ps = append(append(ps, a.Checks...), a.Bookkeeping...)
		for _, p := range ps {
			if p != "" && (path.IsAbs(p) || filepath.IsAbs(p) || slices.Contains(strings.Split(p, "/"), "..")) {
				t.Errorf("path %q kept: absolute or reaching past the repository", p)
			}
		}
	})
}
