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

// beforeT064 is the commit T-064's branch started from: git merge-base of
// its first build commit and origin/main.
const beforeT064 = "f3d1ced2819b37795f66d4c2a858c6af676be3f8"

// t064Done is the commit that made T-064 done, or "" before it is; once
// done, the checks read that commit, so a later item's moves are its own.
func t064Done(t *testing.T) string {
	t.Helper()
	if done := gitLines(t, "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-064.md"); len(done) == 1 {
		return done[0]
	}
	return ""
}

func TestNoTestIsLostToInProcess(t *testing.T) {
	t.Parallel()
	t.Run("T-064 AC-4: go test -list names every top-level test the branch's start named, every literal t.Run name it declared is still declared, and every <ID> AC-n its test files named is still found by git grep", func(t *testing.T) {
		before := namesAt(t, beforeT064)
		if len(before) < 200 {
			t.Fatalf("read %d names at %s, too few to be the suite", len(before), beforeT064)
		}
		done := t064Done(t)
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

		cmd := exec.Command("git", "grep", "-hoE", `[A-Z]+-[0-9]+ AC-[0-9]+`, beforeT064, "--", "*_test.go")
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git grep at %s: %v", beforeT064, err)
		}
		seen := map[string]bool{}
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			seen[strings.TrimPrefix(l, beforeT064+":")] = true
		}
		if len(seen) < 200 {
			t.Fatalf("read %d criteria at %s, too few to be the suite", len(seen), beforeT064)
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

	t.Run("T-064 AC-4: go test -count=1 -v reports at least as many --- PASS lines, subtests included, as at the branch's start", func(t *testing.T) {
		// Two full runs of the suite: make test would take twice as long,
		// against the item's point, so they run when asked
		// (T064_PASS_COUNT=1, as the ship does) and once T-064 is done they
		// are history, not this tree's business.
		if os.Getenv("T064_PASS_COUNT") != "1" {
			t.Skip("set T064_PASS_COUNT=1 to run the suite at the branch's start and here and count the passes")
		}
		base := filepath.Join(t.TempDir(), "base")
		if out, err := exec.Command("git", "-C", root, "worktree", "add", "-q", "--detach", base, beforeT064).CombinedOutput(); err != nil {
			t.Fatalf("git worktree add: %v\n%s", err, out)
		}
		t.Cleanup(func() { exec.Command("git", "-C", root, "worktree", "remove", "--force", base).Run() })
		was, now := passes(t, base), passes(t, root)
		t.Logf("--- PASS lines: %d at %s, %d here", was, beforeT064, now)
		if now < was {
			t.Errorf("go test -v reports %d --- PASS lines, %d at %s", now, was, beforeT064)
		}
	})
}

var passLine = regexp.MustCompile(`(?m)^\s*--- PASS: `)

// passes counts the --- PASS lines go test -count=1 -v prints in dir for
// every package but this one, which would run itself again.
func passes(t *testing.T, dir string) int {
	t.Helper()
	list := exec.Command("go", "list", "./...")
	list.Dir = dir
	out, err := list.Output()
	if err != nil {
		t.Fatalf("go list in %s: %v", dir, err)
	}
	var pkgs []string
	for _, p := range strings.Fields(string(out)) {
		if p != module+"/tools/process" {
			pkgs = append(pkgs, p)
		}
	}
	cmd := exec.Command("go", append([]string{"test", "-count=1", "-v"}, pkgs...)...)
	cmd.Dir = dir
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test -v in %s: %v\n%s", dir, err, b[max(0, len(b)-4000):])
	}
	return len(passLine.FindAll(b, -1))
}
