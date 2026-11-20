package process

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

// T-038: bugbunny-sim is the first `factory adopt` target (D-084), and the
// pilot item a person runs there is filed here.
func TestBugbunnySimIsTheFirstAdoptTarget(t *testing.T) {
	t.Parallel()
	t.Run("T-038 AC-1: docs/vision.md's Repositories running on the factory row reads this one, then kaze-webapp, studiolo and bugbunny-sim and cites D-084", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(root, "docs/vision.md"))
		if err != nil {
			t.Fatal(err)
		}
		var row string
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "| Repositories running on the factory |") {
				if row != "" {
					t.Fatal("docs/vision.md has two Repositories running on the factory rows")
				}
				row = l
			}
		}
		if row == "" {
			t.Fatal("docs/vision.md has no Repositories running on the factory row")
		}
		cells := strings.Split(row, "|")
		if len(cells) < 4 {
			t.Fatalf("the row has no target cell: %q", row)
		}
		target := strings.TrimSpace(cells[2])
		if !strings.HasPrefix(target, "this one, then kaze-webapp, studiolo and bugbunny-sim") {
			t.Errorf("the row's target reads %q", target)
		}
		if !strings.Contains(row, "D-084") {
			t.Errorf("the row cites no D-084: %q", row)
		}
	})

	t.Run("T-038 AC-2: the pilot item for bugbunny-sim is filed by a docs(T-038) commit, pending, a chore of M2 depending on T-038 with AC-1 to AC-16, and factory status --json lists it with no parse error", func(t *testing.T) {
		dir := filepath.Join(root, "docs/work-items")
		all, bad, err := items.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		var pilots []items.Item
		for _, it := range all {
			if slices.Equal(it.DependsOn, []string{"T-038"}) && strings.Contains(it.Title, "bugbunny-sim") {
				pilots = append(pilots, it)
			}
		}
		if len(pilots) != 1 {
			t.Fatalf("%d items depend on T-038 alone and name bugbunny-sim; want 1 (broken files: %v)", len(pilots), bad)
		}
		p := pilots[0]
		if p.Status != "pending" || p.Kind != "chore" || p.Milestone != "M2" {
			t.Errorf("%s reads status %q, kind %q, milestone %q; want pending, chore, M2", p.ID, p.Status, p.Kind, p.Milestone)
		}
		for _, want := range []string{"bugbunny-sim", "adopted with `factory adopt`", "GPX import item", "`factory run`", "merged"} {
			if !strings.Contains(p.Title, want) {
				t.Errorf("%s's title lacks %q: %q", p.ID, want, p.Title)
			}
		}
		var wantAC []string
		for n := 1; n <= 16; n++ {
			wantAC = append(wantAC, fmt.Sprintf("AC-%d", n))
		}
		if got := p.Criteria(); !slices.Equal(got, wantAC) {
			t.Errorf("%s's criteria are %v; want AC-1 to AC-16", p.ID, got)
		}

		// The file was added by a docs(T-038) commit that adds nothing else.
		rel := "docs/work-items/" + p.ID + ".md"
		added := git(t, "log", "--diff-filter=A", "--format=%H %s", "--", rel)
		lines := strings.Split(strings.TrimSpace(added), "\n")
		if len(lines) != 1 || lines[0] == "" {
			t.Fatalf("%s was added by %d commits: %q", rel, len(lines), added)
		}
		sha, subject, _ := strings.Cut(lines[0], " ")
		if !strings.HasPrefix(subject, "docs(T-038)") {
			t.Errorf("%s was added by %q; want a docs(T-038) commit", rel, subject)
		}
		if files := strings.Fields(git(t, "show", "--format=", "--name-only", sha)); !slices.Equal(files, []string{rel}) {
			t.Errorf("the commit that adds %s changes %v; want the item file alone", rel, files)
		}

		// The real binary lists it, at a remote-tracking ref of this commit.
		tmp := t.TempDir()
		bin := filepath.Join(tmp, "factory")
		build := exec.Command("go", "build", "-o", bin, "./cmd/factory")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		clone := filepath.Join(tmp, "clone")
		abs, err := filepath.Abs(root)
		if err != nil {
			t.Fatal(err)
		}
		git(t, "clone", "--quiet", "--no-checkout", abs, clone)
		head := strings.TrimSpace(git(t, "rev-parse", "HEAD"))
		git(t, "-C", clone, "update-ref", "refs/remotes/origin/t038-status", head)
		st := exec.Command(bin, "--offline", "--json", "--repo", clone, "status", "--base", "origin/t038-status")
		st.Stderr = os.Stderr
		out, err := st.Output()
		if err != nil {
			t.Fatalf("factory status: %v\n%s", err, out)
		}
		var rows []struct {
			ID    string   `json:"id"`
			Notes []string `json:"notes"`
		}
		if err := json.Unmarshal(out, &rows); err != nil {
			t.Fatalf("factory status --json: %v\n%s", err, out)
		}
		listed := false
		for _, r := range rows {
			for _, n := range r.Notes {
				if strings.Contains(n, "does not parse") {
					t.Errorf("factory status reports %s: %s", r.ID, n)
				}
			}
			if r.ID == p.ID {
				listed = true
			}
		}
		if !listed {
			t.Errorf("factory status --json lists no %s", p.ID)
		}
	})
}

// git runs git in this checkout, or where -C says, and returns its output.
func git(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}
