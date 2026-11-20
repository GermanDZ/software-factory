package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
)

// fromID is an id a rule's from: line may name: an item, a decision or a
// pull request.
var fromID = regexp.MustCompile(`^(T|BUG|D)-[0-9]+$|^#[0-9]+$`)

// TestThisRepositoryReviewRules: this repository's review file parses with
// nothing left out, every glob matches a tracked file, and every from: id
// is an item, a decision or a pull request (T-045, D-118 §8).
func TestThisRepositoryReviewRules(t *testing.T) {
	t.Parallel()
	a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Review != "docs/review.md" {
		t.Fatalf("this repository's review is %q, want docs/review.md", a.Review)
	}
	text, err := os.ReadFile(filepath.Join(root, a.Review))
	if err != nil {
		t.Fatal(err)
	}
	rules, skipped := brief.ParseRules(text)
	if len(skipped) > 0 {
		t.Errorf("entries left out: %q", skipped)
	}
	if len(rules) == 0 {
		t.Fatal("no rule parsed")
	}
	out, err := exec.Command("git", "-C", root, "ls-files").Output()
	if err != nil {
		t.Fatal(err)
	}
	tracked := strings.Split(strings.TrimSpace(string(out)), "\n")
	seen := map[string]bool{}
	for _, r := range rules {
		if seen[r.ID] {
			t.Errorf("%s is used twice", r.ID)
		}
		seen[r.ID] = true
		for _, g := range r.Paths {
			if !(brief.Rule{Paths: []string{g}}).Matches(tracked) {
				t.Errorf("%s: glob %q matches no tracked file", r.ID, g)
			}
		}
		for _, id := range r.From {
			switch {
			case !fromID.MatchString(id):
				t.Errorf("%s: from %q is not an item, decision or pull request id", r.ID, id)
			case strings.HasPrefix(id, "D-"):
				if _, err := os.Stat(filepath.Join(root, a.Decisions, id+".md")); err != nil {
					t.Errorf("%s: decision %s does not exist", r.ID, id)
				}
			case !strings.HasPrefix(id, "#"):
				if _, err := os.Stat(filepath.Join(root, a.ItemsDir, id+".md")); err != nil {
					t.Errorf("%s: item %s does not exist", r.ID, id)
				}
			}
		}
	}
}
