package process

import (
	"os/exec"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// beforeT067 is origin/main before T-067 changed the overlay and the
// T-062 test's helper.
const beforeT067 = "2047821aed43656ef697146446d5f6f33a1be19f"

// t067Done is the commit that made T-067 done, or "" before it is; once it
// is, the check reads that commit, so a later item's moves are its own.
func t067Done(t *testing.T) string {
	t.Helper()
	if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-067.md"); len(done) == 1 {
		return done[0]
	}
	return ""
}

func TestNoTestIsLostToTheOverlay(t *testing.T) {
	t.Parallel()
	t.Run("T-067 AC-4: go test -list names every top-level test origin/main named before T-067, and git grep still finds every <ID> AC-n a test file named there", func(t *testing.T) {
		before := namesAt(t, beforeT067)
		done := t067Done(t)
		tops := namesAt(t, done)
		if done == "" {
			tops = listed(t)
		}
		var lost []string
		for n := range before {
			if _, name, _ := strings.Cut(n, ": "); topLevel.MatchString(name) && !tops[n] {
				lost = append(lost, n)
			}
		}
		if len(before) < 200 {
			t.Fatalf("read %d names at %s, too few to be the suite", len(before), beforeT067)
		}
		sort.Strings(lost)
		for _, n := range lost {
			t.Errorf("lost: %s", n)
		}

		cmd := exec.Command("git", "grep", "-hoE", `[A-Z]+-[0-9]+ AC-[0-9]+`, beforeT067, "--", "*_test.go")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git grep at %s: %v", beforeT067, err)
		}
		seen := map[string]bool{}
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			seen[strings.TrimPrefix(l, beforeT067+":")] = true
		}
		if !seen["T-062 AC-1"] {
			t.Fatalf("T-062 AC-1 not among the %d criteria read at %s", len(seen), beforeT067)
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
