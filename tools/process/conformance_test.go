// Package process holds this repository's own conformance test: the rules
// docs/process.md says tests enforce (D-004). It is not part of the engine.
package process

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

const root = "../.."

// Every item parses, its id matches its file, and its fields are in range.
func TestWorkItemsAreWellFormed(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(root, "docs/work-items")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fileRe := regexp.MustCompile(`^([A-Z]+-\d+)\.md$`)
	kinds := map[string]bool{"feature": true, "bug": true, "chore": true}
	statuses := map[string]bool{"pending": true, "in-progress": true, "done": true, "parked": true}
	priorities := map[string]bool{}
	for _, p := range items.Priorities {
		priorities[p] = true
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !fileRe.MatchString(e.Name()) {
			continue
		}
		n++
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		it, err := items.Parse(b)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		want := fileRe.FindStringSubmatch(e.Name())[1]
		if it.ID != want {
			t.Errorf("%s: id is %q", e.Name(), it.ID)
		}
		if it.Title == "" || !kinds[it.Kind] || !statuses[it.Status] || !priorities[it.Priority] || !strings.HasPrefix(it.Milestone, "M") {
			t.Errorf("%s: title, kind, status, priority or milestone out of range: %+v", e.Name(), it)
		}
		if len(it.Criteria()) != len(it.Acceptance) {
			t.Errorf("%s: an acceptance line does not start with AC-n", e.Name())
		}
		if len(it.Acceptance) == 0 && it.Kind != "chore" {
			t.Errorf("%s: a %s needs criteria", e.Name(), it.Kind)
		}
	}
	if n == 0 {
		t.Fatal("no work items found")
	}
}

// Every AC-n of a done item is named, with the item's id, in the declaration
// of a test: a t.Run or a Test function, not a comment (docs/process.md §2).
// A criterion marked [tried] is a person's to accept, not a test's (T-037).
func TestDoneItemsCriteriaAreNamedByTests(t *testing.T) {
	t.Parallel()
	for _, e := range unnamedCriteria(t, root) {
		t.Error(e)
	}
}

// unnamedCriteria checks the done items under dir/docs/work-items against
// the test declarations under dir, and says what is not named.
func unnamedCriteria(t *testing.T, dir string) []string {
	t.Helper()
	its, broken, err := items.Load(filepath.Join(dir, "docs/work-items"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, err := range broken {
		out = append(out, err.Error()) // TestWorkItemsAreWellFormed names it too
	}
	decls := testDeclarations(t, dir)
	ids := make([]string, 0, len(its))
	for id := range its {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		it := its[id]
		if it.Status != "done" {
			continue
		}
		for _, ac := range it.Untried() {
			re := regexp.MustCompile(regexp.QuoteMeta(id+" "+ac) + `([^0-9]|$)`)
			found := false
			for _, d := range decls {
				if re.MatchString(d) {
					found = true
					break
				}
			}
			if !found {
				out = append(out, id+" is done but no test declaration names \""+id+" "+ac+"\"")
			}
		}
	}
	return out
}

func TestTriedCriteria(t *testing.T) {
	t.Parallel()
	t.Run("T-037 AC-1: a criterion marked [tried] needs no test name, an unmarked one still does", func(t *testing.T) {
		if got := unnamedCriteria(t, "testdata/tried"); len(got) != 1 || !strings.Contains(got[0], `"T-2 AC-2"`) {
			t.Fatalf("want only T-2 AC-2 unnamed (T-1's AC-2 is marked [tried]), got %q", got)
		}
	})
}

// testDeclarations collects every t.Run and Test function line in the
// repository's _test.go files.
func testDeclarations(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	declRe := regexp.MustCompile(`^\s*(t\.Run\(|func Test)`)
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// bin/ and dist/ are skipped at the root only, as .gitignore's /bin/
		// and /dist/ are: an item's test under docs/work-items/<ID>/bin/
		// names its criteria (T-063's does).
		top := filepath.Dir(path) == filepath.Clean(dir)
		if d.IsDir() && (d.Name() == ".git" || top && (d.Name() == "bin" || d.Name() == "dist") || (d.Name() == "testdata" && path != dir)) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if declRe.MatchString(sc.Text()) {
				out = append(out, sc.Text())
			}
		}
		return sc.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Every decision is D-NNN.md with the heading and a status line.
func TestDecisionsAreWellFormed(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(root, "docs/decisions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	statusRe := regexp.MustCompile(`(?m)^\*\*status\*\*: (proposed|accepted|superseded)$`)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".md")
		if !regexp.MustCompile(`^D-\d{3}$`).MatchString(id) {
			t.Errorf("%s: not D-NNN.md", e.Name())
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), "# "+id+" — ") {
			t.Errorf("%s: heading is not %q", e.Name(), "# "+id+" — …")
		}
		if !statusRe.Match(b) {
			t.Errorf("%s: no **status**: proposed|accepted|superseded line", e.Name())
		}
	}
}
