package items

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

const good = "---\nid: T-3\ntitle: t\nstatus: pending\nkind: chore\npriority: low\nmilestone: M1\n---\n\n# T-3\n"

// itemsWrite writes body to dir/name, making dir.
func itemsWrite(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// itemsGit runs git in dir and fails the test on error.
func itemsGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// itemsRepo is a clone of a bare origin, as state_test.go's newRepo makes,
// so refs are read as in a real clone.
func itemsRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	work, origin := filepath.Join(root, "work"), filepath.Join(root, "origin.git")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, work)
	itemsGit(t, work, "config", "user.email", "t@example.com")
	itemsGit(t, work, "config", "user.name", "t")
	return work
}

func TestParse(t *testing.T) {
	t.Parallel()
	t.Run("T-001 AC-2: an item with no frontmatter, or with frontmatter not closed, is rejected naming the file", func(t *testing.T) {
		bad := map[string]string{
			"T-1": "# T-1\n\nno frontmatter here\n",
			"T-2": "---\nid: T-2\ntitle: t\n\n# T-2\n",
		}
		want := map[string]string{"T-1": "no frontmatter", "T-2": "frontmatter not closed"}

		// Parse itself refuses both.
		for id, body := range bad {
			if _, err := Parse([]byte(body)); err == nil || !strings.Contains(err.Error(), want[id]) {
				t.Errorf("Parse(%s) err = %v, want %q", id, err, want[id])
			}
		}

		// Load, from a directory: each bad file is in Broken with its file
		// name, and the good one is loaded beside them.
		dir := t.TempDir()
		for id, body := range bad {
			itemsWrite(t, dir, id+".md", body)
		}
		itemsWrite(t, dir, "T-3.md", good)
		got, broken, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		check := func(how string, got map[string]Item, broken Broken, file func(id string) string) {
			t.Helper()
			if len(broken) != 2 {
				t.Errorf("%s: broken = %v, want T-1 and T-2", how, broken)
			}
			for id := range bad {
				e := broken[id]
				if e == nil || !strings.Contains(e.Error(), file(id)) || !strings.Contains(e.Error(), want[id]) {
					t.Errorf("%s: %s err = %v, want one naming %s and saying %q", how, id, e, file(id), want[id])
				}
				if _, ok := got[id]; ok {
					t.Errorf("%s: %s was loaded as an item", how, id)
				}
			}
			if got["T-3"].Status != "pending" {
				t.Errorf("%s: the good item beside them = %+v", how, got["T-3"])
			}
		}
		check("Load", got, broken, func(id string) string { return id + ".md" })

		// LoadRef, from a ref: the error names the file's path in the tree.
		work := itemsRepo(t)
		for id, body := range bad {
			itemsWrite(t, filepath.Join(work, "docs/work-items"), id+".md", body)
		}
		itemsWrite(t, filepath.Join(work, "docs/work-items"), "T-3.md", good)
		itemsGit(t, work, "add", "-A")
		itemsGit(t, work, "commit", "-qm", "items")
		got, broken, err = LoadRef(work, "HEAD", "docs/work-items")
		if err != nil {
			t.Fatal(err)
		}
		check("LoadRef", got, broken, func(id string) string { return "docs/work-items/" + id + ".md" })
	})

	t.Run("frontmatter with CRLF line ends parses", func(t *testing.T) {
		it, err := Parse([]byte(strings.ReplaceAll(good, "\n", "\r\n")))
		if err != nil || it.ID != "T-3" || it.Milestone != "M1" {
			t.Errorf("item %+v, err %v", it, err)
		}
	})
}

func TestCriteria(t *testing.T) {
	t.Parallel()
	t.Run("an acceptance line without AC-n is ignored, and AC-10 is not AC-1", func(t *testing.T) {
		it := Item{Acceptance: []string{
			"AC-1 the first",
			"  AC-10 indented, two digits",
			"no id at all",
			"see AC-3 in the middle",
			"AC-x not a number",
			"AC-2: with a colon",
		}}
		if got, want := it.Criteria(), []string{"AC-1", "AC-10", "AC-2"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Criteria() = %v, want %v", got, want)
		}
		if got := (Item{}).Criteria(); got != nil {
			t.Errorf("no acceptance gives %v", got)
		}
	})
}

func TestSort(t *testing.T) {
	t.Parallel()
	ids := func(list []Item) []string {
		var out []string
		for _, it := range list {
			out = append(out, it.ID)
		}
		return out
	}
	t.Run("T-001 AC-3: milestone, then priority, then id by number with prefixes kept apart", func(t *testing.T) {
		list := []Item{
			{ID: "T-1", Milestone: "", Priority: "critical"},
			{ID: "T-2", Milestone: "Later", Priority: "critical"},
			{ID: "T-10", Milestone: "M1", Priority: "high"},
			{ID: "T-9", Milestone: "M1", Priority: "high"},
			{ID: "BUG-20", Milestone: "M1", Priority: "high"},
			{ID: "T-3", Milestone: "M1", Priority: "low"},
			{ID: "T-4", Milestone: "M1", Priority: "critical"},
			{ID: "T-5", Milestone: "M2", Priority: "critical"},
			{ID: "T-6", Milestone: "M10", Priority: "critical"},
			{ID: "T-7", Milestone: "M1", Priority: "medium"},
		}
		Sort(list, []string{"milestone", "priority", "id"})
		want := []string{"T-4", "BUG-20", "T-9", "T-10", "T-7", "T-3", "T-5", "T-6", "T-2", "T-1"}
		if got := ids(list); !reflect.DeepEqual(got, want) {
			t.Errorf("Sort = %v\n want %v", got, want)
		}
	})

	for _, c := range []struct {
		name  string
		order []string
		in    []Item
		want  []string
	}{
		{"milestone alone: M1 before M2 before M10 before Later before none", []string{"milestone"},
			[]Item{{ID: "A-1"}, {ID: "A-2", Milestone: "Later"}, {ID: "A-3", Milestone: "M10"}, {ID: "A-4", Milestone: "M2"}, {ID: "A-5", Milestone: "M1"}},
			[]string{"A-5", "A-4", "A-3", "A-2", "A-1"}},
		{"priority alone: critical, high, medium, low, then none", []string{"priority"},
			[]Item{{ID: "A-1"}, {ID: "A-2", Priority: "low"}, {ID: "A-3", Priority: "medium"}, {ID: "A-4", Priority: "high"}, {ID: "A-5", Priority: "critical"}},
			[]string{"A-5", "A-4", "A-3", "A-2", "A-1"}},
		{"id alone: by number, not by text, and BUG before T whatever the numbers", []string{"id"},
			[]Item{{ID: "T-10"}, {ID: "T-9"}, {ID: "T-100"}, {ID: "BUG-30"}, {ID: "BUG-4"}, {ID: "D-1"}},
			[]string{"BUG-4", "BUG-30", "D-1", "T-9", "T-10", "T-100"}},
		{"keys apply in the order given: id before milestone", []string{"id", "milestone"},
			[]Item{{ID: "T-2", Milestone: "M1"}, {ID: "T-1", Milestone: "M2"}},
			[]string{"T-1", "T-2"}},
		{"ties and unknown keys keep the input order", []string{"size"},
			[]Item{{ID: "T-3"}, {ID: "T-1"}, {ID: "T-2"}},
			[]string{"T-3", "T-1", "T-2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			Sort(c.in, c.order)
			if got := ids(c.in); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Sort(%v) = %v, want %v", c.order, got, c.want)
			}
		})
	}
}

func TestLoadRef(t *testing.T) {
	t.Parallel()
	t.Run("T-001 AC-4: LoadRef reads an item as the ref holds it while the working tree holds another version", func(t *testing.T) {
		work := itemsRepo(t)
		dir := filepath.Join(work, "docs/work-items")
		itemsWrite(t, dir, "T-3.md", good)
		itemsWrite(t, dir, "_TEMPLATE.md", "---\nid: T-0\n---\n")
		itemsGit(t, work, "add", "-A")
		itemsGit(t, work, "commit", "-qm", "T-3")
		itemsGit(t, work, "push", "-q", "origin", "main")

		// A local commit origin does not have, then an uncommitted edit and
		// an untracked item on top of it.
		itemsWrite(t, dir, "T-3.md", strings.Replace(good, "status: pending", "status: in-progress", 1))
		itemsGit(t, work, "commit", "-qam", "claim T-3 locally")
		itemsWrite(t, dir, "T-3.md", strings.Replace(good, "status: pending", "status: done", 1))
		itemsWrite(t, dir, "T-4.md", strings.ReplaceAll(good, "T-3", "T-4"))

		for ref, status := range map[string]string{"origin/main": "pending", "HEAD": "in-progress"} {
			got, broken, err := LoadRef(work, ref, "docs/work-items")
			if err != nil {
				t.Fatal(err)
			}
			if len(broken) != 0 || len(got) != 1 {
				t.Errorf("%s: items %v, broken %v; want T-3 only", ref, got, broken)
			}
			if it := got["T-3"]; it.Status != status || it.Title != "t" || it.Milestone != "M1" {
				t.Errorf("%s: T-3 = %+v, want status %s", ref, it, status)
			}
		}

		// The working tree's own copy, through Load, is the third version.
		got, _, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got["T-3"].Status != "done" || got["T-4"].ID != "T-4" {
			t.Errorf("Load of the working tree = %+v", got)
		}
	})

	t.Run("a ref git does not know is an error, not an empty list", func(t *testing.T) {
		work := itemsRepo(t)
		itemsWrite(t, work, "README.md", "x\n")
		itemsGit(t, work, "add", "-A")
		itemsGit(t, work, "commit", "-qm", "init")
		if _, _, err := LoadRef(work, "origin/nope", "docs/work-items"); err == nil {
			t.Error("an unknown ref loaded without error")
		}
		got, broken, err := LoadRef(work, "HEAD", "docs/work-items")
		if err != nil || len(got) != 0 || len(broken) != 0 {
			t.Errorf("a ref with no items dir: %v %v %v", got, broken, err)
		}
	})
}

func TestParseFinding(t *testing.T) {
	t.Parallel()
	with := func(f string) []byte {
		return []byte(strings.Replace(good, "milestone: M1\n", "milestone: M1\nfinding: "+f+"\n", 1))
	}
	for _, ok := range []string{"2026-12-01/F-3", "2026-12-01/F-10", "'2026-12-01/F-03'"} {
		it, err := Parse(with(ok))
		if err != nil {
			t.Errorf("finding %s: %v", ok, err)
		}
		if want := strings.Trim(ok, "'"); it.Finding != want {
			t.Errorf("finding %s read %q", ok, it.Finding)
		}
	}
	if it, err := Parse([]byte(good)); err != nil || it.Finding != "" {
		t.Errorf("no finding: %+v, %v", it, err)
	}
	for _, bad := range []string{"soon", "2026-12-01", "2026-12-01/F-", "2026-12-01/F-x", "F-3", "26-12-01/F-3", "2026-12-01/F-3/x", "' 2026-12-01/F-3'", "2026-12-01/E-3"} {
		_, err := Parse(with(bad))
		if err == nil || !strings.Contains(err.Error(), "finding") || !strings.Contains(err.Error(), "<date>/F-n") {
			t.Errorf("finding %s: error %v, want one naming finding and <date>/F-n", bad, err)
		}
	}
}
