package brief

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// review is this repository's review file, the seeds' source (T-136).
const review = "docs/review.md"

// readReview reads review from the repository's root. Each target logs
// "seed <what>" for what it takes from it, which tools/process reads.
func readReview(f *testing.F) []byte {
	f.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", review))
	if err != nil {
		f.Fatal(err)
	}
	return b
}

// FuzzParseRules reads any text as a review file (T-136): ParseRules never
// panics, and every rule it keeps has an id, a paths: and a from: line, and
// globs MatchGlob can read; no more entries come back, kept or skipped,
// than the text has lines starting "###", indented or not.
func FuzzParseRules(f *testing.F) {
	f.Add(readReview(f))
	f.Logf("seed %s", review)
	f.Add([]byte("### R-1 x\npaths: a/**\nfrom: T-1\n"))
	f.Add([]byte("```\n### R-1 x\n```\n### r-2\npaths: [\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		rules, skipped := ParseRules(b)
		n := 0
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimLeft(l, " "), "###") {
				n++
			}
		}
		if len(rules)+len(skipped) > n {
			t.Errorf("%d rules and %d skipped from %d level-3 headings", len(rules), len(skipped), n)
		}
		for _, r := range rules {
			if r.ID == "" || len(r.Paths) == 0 || len(r.From) == 0 {
				t.Errorf("rule kept with no id, paths or from: %+v", r)
			}
			for _, g := range r.Paths {
				for _, seg := range strings.Split(g, "/") {
					if _, err := path.Match(seg, ""); err != nil {
						t.Errorf("rule %s kept with bad glob %q", r.ID, g)
					}
				}
			}
		}
	})
}

// literal says whether p holds none of path.Match's special characters and
// no "/" at either end, so it names one path as written.
func literal(p string) bool {
	return !strings.ContainsAny(p, `*?[\`) && strings.Trim(p, "/") == p
}

// FuzzMatchGlob matches any glob against any path (T-136): MatchGlob never
// panics, "**" matches every path, and a literal glob matches itself.
func FuzzMatchGlob(f *testing.F) {
	rules, _ := ParseRules(readReview(f))
	if len(rules) == 0 {
		f.Fatalf("%s holds no rule", review)
	}
	for _, r := range rules {
		for _, g := range r.Paths {
			f.Add(g, strings.ReplaceAll(strings.ReplaceAll(g, "**", "a/b"), "*", "x"))
			f.Logf("seed glob:%s", g)
		}
	}
	f.Add("**", "")
	f.Add("a//b", "a//b")
	f.Add("[", "[")
	f.Fuzz(func(t *testing.T, pattern, name string) {
		MatchGlob(pattern, name)
		if !MatchGlob("**", name) {
			t.Errorf("** does not match %q", name)
		}
		if literal(pattern) && !MatchGlob(pattern, pattern) {
			t.Errorf("literal glob %q does not match itself", pattern)
		}
	})
}
