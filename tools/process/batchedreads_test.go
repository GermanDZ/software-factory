package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// beforeT062 is origin/main before T-062 batched the engine's git reads.
const beforeT062 = "6937635f03dae62baf40839bdeed89396d5c57b1"

// t062Done is the commit that made T-062 done, or "" before it is; once it
// is done the check reads that commit, as t061Done does for T-061.
func t062Done(t *testing.T) string {
	t.Helper()
	if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-062.md"); len(done) == 1 {
		return done[0]
	}
	return ""
}

func TestNoTestIsLostToBatchedReads(t *testing.T) {
	t.Parallel()
	t.Run("T-062 AC-2: go test -list names every top-level test origin/main named before T-062, every literal t.Run name is still declared, and git grep still finds every <ID> AC-n its test files named", func(t *testing.T) {
		before := namesAt(t, beforeT062)
		if len(before) < 700 {
			t.Fatalf("read %d names at %s, too few to be the suite", len(before), beforeT062)
		}
		done := t062Done(t)
		now := namesAt(t, done)
		tops := now
		if done == "" {
			tops = listed(t)
		}
		var lost []string
		for n := range before {
			_, name, _ := strings.Cut(n, ": ")
			if topLevel.MatchString(name) && !tops[n] || !topLevel.MatchString(name) && !now[n] {
				lost = append(lost, n)
			}
		}
		sort.Strings(lost)
		for _, n := range lost {
			t.Errorf("lost: %s", n)
		}
		if len(now) < len(before) {
			t.Errorf("%d test names declared now, %d before", len(now), len(before))
		}

		cmd := exec.Command("git", "grep", "-hoE", `[A-Z]+-[0-9]+ AC-[0-9]+`, beforeT062, "--", "*_test.go")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git grep at %s: %v", beforeT062, err)
		}
		seen := map[string]bool{}
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			seen[strings.TrimPrefix(l, beforeT062+":")] = true
		}
		if len(seen) < 200 {
			t.Fatalf("read %d criteria at %s, too few to be the suite", len(seen), beforeT062)
		}
		for c := range seen {
			id, ac, _ := strings.Cut(c, " ")
			args := []string{"grep", "-qE", state.CriterionPattern(id, ac)}
			if done != "" {
				args = append(args, done)
			}
			grep := exec.Command("git", append(args, "--", "*_test.go")...)
			grep.Dir = root
			if err := grep.Run(); err != nil {
				t.Errorf("no test file names %s: %v", c, err)
			}
		}
	})
}

func TestViewsNameTheBatchedReads(t *testing.T) {
	t.Parallel()
	t.Run("T-062 AC-3: the development and process views name internal/gitcat, and every Go file the architecture docs cite exists", func(t *testing.T) {
		for _, v := range []string{"docs/architecture/development-view.md", "docs/architecture/process-view.md"} {
			if !strings.Contains(readDoc(t, v), "internal/gitcat") {
				t.Errorf("%s does not name internal/gitcat", v)
			}
		}
		cite := regexp.MustCompile(`(?:cmd|internal|tools|steps)/[A-Za-z0-9_/.-]*\.go\b`)
		docs, _ := filepath.Glob(filepath.Join(root, "docs/architecture/*.md"))
		more, _ := filepath.Glob(filepath.Join(root, "docs/architecture/scenarios/*.md"))
		n := 0
		for _, d := range append(docs, more...) {
			b, err := os.ReadFile(d)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range cite.FindAllString(string(b), -1) {
				n++
				if _, err := os.Stat(filepath.Join(root, p)); err != nil {
					rel, _ := filepath.Rel(root, d)
					t.Errorf("%s cites %s, which does not exist", rel, p)
				}
			}
		}
		if n < 50 {
			t.Errorf("the architecture docs cite %d Go files, too few to be the views", n)
		}
	})
}
