package process

import (
	"encoding/json"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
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
		id, problems := pilotFiled(t, root)
		for _, p := range problems {
			t.Error(p)
		}
		if id == "" {
			t.FailNow()
		}

		// The real binary lists it, at a remote-tracking ref of this commit.
		tmp := t.TempDir()
		bin := testbin.Factory(t)
		clone := filepath.Join(tmp, "clone")
		abs, err := filepath.Abs(root)
		if err != nil {
			t.Fatal(err)
		}
		gitfixture.Clone(t, abs, clone, "--shared", "--no-checkout")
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
			if r.ID == id {
				listed = true
			}
		}
		if !listed {
			t.Errorf("factory status --json lists no %s", id)
		}
	})
}

func TestPilotFiledReadsTheFilingCommit(t *testing.T) {
	t.Parallel()
	t.Run("BUG-016 AC-1: the pilot as its docs(T-038) commit filed it passes, though later commits claim it, add a dependency and retitle it", func(t *testing.T) {
		dir := pilotRepo(t, pilotItem("pending", pilotTitle, "[T-038]"), nil)
		pilotCommit(t, dir, "docs(T-057): claim", pilotItem("in-progress", pilotTitle, "[T-038]"))
		pilotCommit(t, dir, "docs(T-057): depends on T-058", pilotItem("in-progress", pilotTitle, "[T-038, T-058]"))
		pilotCommit(t, dir, "docs(T-057): retitle", pilotItem("in-progress", retitled, "[T-038, T-058]"))
		id, problems := pilotFiled(t, dir)
		if id != "T-057" || len(problems) != 0 {
			t.Errorf("pilotFiled = %q, %v; want T-057 and no problem", id, problems)
		}
	})

	t.Run("BUG-016 AC-2: a docs(T-038) commit that files the pilot in-progress, without `factory run` in its title or with another file fails and names what is wrong", func(t *testing.T) {
		for _, c := range []struct {
			name  string
			item  string
			extra map[string]string
			want  []string
		}{
			{"in-progress", pilotItem("in-progress", pilotTitle, "[T-038]"), nil, []string{`status "in-progress"`, "want pending"}},
			{"no factory run", pilotItem("pending", strings.ReplaceAll(pilotTitle, "`factory run`", "the runner"), "[T-038]"), nil, []string{"title as filed lacks \"`factory run`\""}},
			{"another file", pilotItem("pending", pilotTitle, "[T-038]"), map[string]string{"docs/notes.md": "x\n"}, []string{"docs/notes.md", "want the item file alone"}},
			{"two dependencies", pilotItem("pending", pilotTitle, "[T-038, T-058]"), nil, []string{"depends on [T-038 T-058]"}},
		} {
			dir := pilotRepo(t, c.item, c.extra)
			// A later commit that puts it right changes nothing: the filed
			// version is what T-038 AC-2 holds.
			pilotCommit(t, dir, "docs(T-057): fix", pilotItem("pending", pilotTitle, "[T-038]"))
			_, problems := pilotFiled(t, dir)
			if len(problems) == 0 {
				t.Errorf("%s: pilotFiled finds no problem", c.name)
				continue
			}
			wantProblems(t, problems, c.want, nil)
		}
	})

	t.Run("BUG-016 AC-2: no docs(T-038) commit filing an item, or two, fails and says so", func(t *testing.T) {
		dir := pilotRepo(t, pilotItem("pending", pilotTitle, "[T-038]"), nil)
		writeFiles(t, dir, map[string]string{"docs/work-items/T-059.md": pilotItem("pending", pilotTitle, "[T-038]")})
		mustGit(t, dir, "add", "-A")
		mustGit(t, dir, "commit", "-q", "-m", "docs(T-038): file another")
		if id, problems := pilotFiled(t, dir); id != "" {
			t.Errorf("pilotFiled = %q, %v; want no pilot", id, problems)
		} else {
			wantProblems(t, problems, []string{"docs(T-038) commits add 2 item files"}, nil)
		}

		empty := t.TempDir()
		writeFiles(t, empty, map[string]string{"docs/work-items/T-038.md": "---\nid: T-038\n---\n"})
		gitfixture.Init(t, empty, "-b", "main")
		mustGit(t, empty, "add", "-A")
		mustGit(t, empty, "commit", "-q", "-m", "docs(T-038): file work item")
		if id, problems := pilotFiled(t, empty); id != "" {
			t.Errorf("pilotFiled = %q, %v; want no pilot", id, problems)
		} else {
			wantProblems(t, problems, []string{"docs(T-038) commits add 0 item files"}, nil)
		}
	})

	t.Run("BUG-016 AC-3: this repository's pilot passes, and still passes on a clone with one more commit that claims or does T-057, retitles it and adds T-058", func(t *testing.T) {
		if id, problems := pilotFiled(t, root); id != "T-057" || len(problems) != 0 {
			t.Fatalf("pilotFiled(this repository) = %q, %v; want T-057 and no problem", id, problems)
		}
		abs, err := filepath.Abs(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, status := range []string{"in-progress", "done"} {
			clone := filepath.Join(t.TempDir(), "clone")
			// Borrowed objects and no checkout (T-144): the commit below is
			// HEAD's tree with T-057's file edited, from an index read off
			// HEAD, so no file of this repository is copied.
			gitfixture.Clone(t, abs, clone, "--shared", "--no-checkout")
			mustGit(t, clone, "read-tree", "HEAD")
			// The extra commit is built from the file as T-038 filed it, which
			// never changes, so T-057's own later edits cannot break this test.
			sha, rel, problem := pilotFiling(t, clone)
			if problem != "" || rel != "docs/work-items/T-057.md" {
				t.Fatalf("pilotFiling(clone) = %s, %q", rel, problem)
			}
			b := []byte(mustGit(t, clone, "show", sha+":"+rel))
			set := map[string]string{
				"status":     status,
				"title":      "bugbunny-sim is adopted with `factory adopt` and its T-008 is merged by `factory run` there",
				"depends_on": "[T-038, T-058]",
			}
			lines := strings.Split(string(b), "\n")
			for i, l := range lines {
				if l == "acceptance:" {
					break
				}
				if k, _, ok := strings.Cut(l, ": "); ok && set[k] != "" {
					lines[i] = k + ": " + set[k]
					delete(set, k)
				}
			}
			if len(set) != 0 {
				t.Fatalf("T-057 as filed has no %v:\n%s", set, b)
			}
			s := strings.Join(lines, "\n")
			pilotCommit(t, clone, "docs(T-057): "+status, s)
			if id, problems := pilotFiled(t, clone); id != "T-057" || len(problems) != 0 {
				t.Errorf("%s: pilotFiled(clone) = %q, %v; want T-057 and no problem", status, id, problems)
			}
		}
	})
}

const (
	pilotTitle = "bugbunny-sim is adopted with `factory adopt` and one GPX import item is merged by `factory run` there"
	retitled   = "bugbunny-sim is adopted with `factory adopt` and its T-008 is merged by `factory run` there"
)

// pilotItem is a pilot item file with AC-1 to AC-16.
func pilotItem(status, title, deps string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: T-057\ntitle: %s\nstatus: %s\nkind: chore\npriority: high\nmilestone: M2\ndepends_on: %s\nacceptance:\n", title, status, deps)
	for n := 1; n <= 16; n++ {
		fmt.Fprintf(&b, "  - \"AC-%d something\"\n", n)
	}
	b.WriteString("---\n\n# T-057\n")
	return b.String()
}

// pilotRepo makes a repository where docs(T-038) commits file T-038, then
// add the pilot with extra beside it.
func pilotRepo(t *testing.T, item string, extra map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"docs/work-items/T-038.md": "---\nid: T-038\n---\n"})
	gitfixture.Init(t, dir, "-b", "main")
	mustGit(t, dir, "add", "-A")
	mustGit(t, dir, "commit", "-q", "-m", "docs(T-038): file work item")
	files := map[string]string{"docs/work-items/T-057.md": item}
	for p, c := range extra {
		files[p] = c
	}
	writeFiles(t, dir, files)
	mustGit(t, dir, "add", "-A")
	mustGit(t, dir, "commit", "-q", "-m", "docs(T-038): file T-057, the bugbunny-sim adoption pilot")
	return dir
}

// pilotCommit commits item as T-057's file in dir.
func pilotCommit(t *testing.T, dir, msg, item string) {
	t.Helper()
	writeFiles(t, dir, map[string]string{"docs/work-items/T-057.md": item})
	mustGit(t, dir, "add", "docs/work-items/T-057.md")
	mustGit(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
}

// pilotFiled finds the pilot item for bugbunny-sim in the repository at dir
// as the docs(T-038) commit that filed it wrote it (BUG-016): the one
// docs(T-038) commit that adds an item file other than T-038's. It returns
// the pilot's id, empty when no such commit is found, and every way that
// filed version falls short of T-038 AC-2. The item's later states belong to
// its own sessions, so the file as it reads now is never read.
func pilotFiled(t *testing.T, dir string) (string, []string) {
	t.Helper()
	sha, rel, problem := pilotFiling(t, dir)
	if problem != "" {
		return "", []string{problem}
	}
	var problems []string
	if files := strings.Fields(mustGit(t, dir, "show", "--format=", "--name-only", sha)); !slices.Equal(files, []string{rel}) {
		problems = append(problems, fmt.Sprintf("the docs(T-038) commit %.7s that adds %s changes %v; want the item file alone", sha, rel, files))
	}
	p, err := items.Parse([]byte(mustGit(t, dir, "show", sha+":"+rel)))
	if err != nil {
		return "", append(problems, fmt.Sprintf("%s at %.7s does not parse: %v", rel, sha, err))
	}
	if p.Status != "pending" || p.Kind != "chore" || p.Milestone != "M2" {
		problems = append(problems, fmt.Sprintf("%s as filed reads status %q, kind %q, milestone %q; want pending, chore, M2", p.ID, p.Status, p.Kind, p.Milestone))
	}
	if !slices.Equal(p.DependsOn, []string{"T-038"}) {
		problems = append(problems, fmt.Sprintf("%s as filed depends on %v; want [T-038]", p.ID, p.DependsOn))
	}
	for _, want := range []string{"bugbunny-sim", "adopted with `factory adopt`", "GPX import item", "`factory run`", "merged"} {
		if !strings.Contains(p.Title, want) {
			problems = append(problems, fmt.Sprintf("%s's title as filed lacks %q: %q", p.ID, want, p.Title))
		}
	}
	var wantAC []string
	for n := 1; n <= 16; n++ {
		wantAC = append(wantAC, fmt.Sprintf("AC-%d", n))
	}
	if got := p.Criteria(); !slices.Equal(got, wantAC) {
		problems = append(problems, fmt.Sprintf("%s's criteria as filed are %v; want AC-1 to AC-16", p.ID, got))
	}
	if want := strings.TrimSuffix(path.Base(rel), ".md"); p.ID != want {
		problems = append(problems, fmt.Sprintf("%s as filed reads id %q; want %s", rel, p.ID, want))
	}
	return p.ID, problems
}

// pilotFiling finds the one docs(T-038) commit on HEAD in dir that adds an
// item file other than T-038's, and that file; problem says why when there
// is not exactly one.
func pilotFiling(t *testing.T, dir string) (sha, rel, problem string) {
	t.Helper()
	type filing struct{ sha, rel string }
	var found []filing
	for _, l := range strings.Split(strings.TrimSpace(mustGit(t, dir, "log", "--no-merges", "--format=%H %s", "HEAD")), "\n") {
		sha, subject, _ := strings.Cut(l, " ")
		if !strings.HasPrefix(subject, "docs(T-038):") {
			continue
		}
		for _, f := range strings.Fields(mustGit(t, dir, "show", "--format=", "--name-only", "--diff-filter=A", sha)) {
			if path.Dir(f) == "docs/work-items" && strings.HasSuffix(f, ".md") && f != "docs/work-items/T-038.md" {
				found = append(found, filing{sha, f})
			}
		}
	}
	if len(found) != 1 {
		return "", "", fmt.Sprintf("docs(T-038) commits add %d item files other than T-038's (%v); want 1", len(found), found)
	}
	return found[0].sha, found[0].rel, ""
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
