package process

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// The architecture views (docs/architecture/) are where a session starts
// before it plans or builds (docs/process.md §4). These tests catch the drift
// a reader can't see: a package, state, step or field the views never name, a
// test a scenario quotes that does not exist, a link that leads nowhere. They
// don't prove the prose is right; keeping it right is the "docs go with the
// change" rule (docs/process.md §8).

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func named(doc, name string) bool { return strings.Contains(doc, "`"+name+"`") }

func TestDevelopmentViewNamesEveryPackage(t *testing.T) {
	t.Parallel()
	t.Run("T-015 AC-1: every Go package is in the development view's package map", func(t *testing.T) {
		// The package map alone: Package dependencies names every package too (T-134).
		_, view, ok := strings.Cut(readDoc(t, "docs/architecture/development-view.md"), "\n## Package map\n")
		if !ok {
			t.Fatal("docs/architecture/development-view.md has no `## Package map` section")
		}
		if i := strings.Index(view, "\n## "); i >= 0 {
			view = view[:i]
		}
		pkgs := map[string]bool{}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && p != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "bin" || d.Name() == "dist" || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			// A directory with its own go.mod or .git (a nested module or a clone, such as a
			// benchmark's) is not part of this module; `go ./...` skips it too.
			if d.IsDir() && p != root {
				for _, marker := range []string{"go.mod", ".git"} {
					if _, err := os.Stat(filepath.Join(p, marker)); err == nil {
						return filepath.SkipDir
					}
				}
			}
			if !d.IsDir() && strings.HasSuffix(p, ".go") {
				rel, _ := filepath.Rel(root, filepath.Dir(p))
				pkgs[filepath.ToSlash(rel)] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(pkgs) == 0 {
			t.Fatal("no packages found")
		}
		var missing []string
		for p := range pkgs {
			if !named(view, p) {
				missing = append(missing, p)
			}
		}
		sort.Strings(missing)
		for _, p := range missing {
			t.Errorf("package %s is not in docs/architecture/development-view.md (add it to the package map)", p)
		}
	})
}

// yamlFields lists the yaml names of a struct's fields.
func yamlFields(v any) []string {
	var out []string
	typ := reflect.TypeOf(v)
	for i := range typ.NumField() {
		tag := strings.Split(typ.Field(i).Tag.Get("yaml"), ",")[0]
		if tag != "" && tag != "-" {
			out = append(out, tag)
		}
	}
	return out
}

func TestLogicalViewNamesTheModel(t *testing.T) {
	t.Parallel()
	t.Run("T-015 AC-2: every state, step, skill, adapter field and work-item field is in the logical view", func(t *testing.T) {
		view := readDoc(t, "docs/architecture/logical-view.md")
		check := func(kind, name string) {
			if !named(view, name) {
				t.Errorf("%s %s is not in docs/architecture/logical-view.md", kind, name)
			}
		}
		for _, n := range state.Names() {
			check("state", string(n))
		}
		all, err := steps.All()
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range all {
			check("step", st.Step)
			check("skill", st.Skill)
		}
		for _, f := range yamlFields(steps.Step{}) {
			check("step field", f)
		}
		for _, f := range yamlFields(adapter.Adapter{}) {
			check("adapter field", f)
		}
		for _, f := range yamlFields(adapter.Session{}) {
			check("adapter session field", f)
		}
		for _, f := range yamlFields(items.Item{}) {
			check("work-item field", f)
		}
	})
}

// A scenario cites a test as: - `file_test.go` `TestFunc` "t.Run name"
var citedTest = regexp.MustCompile("(?m)^- `([^`]+_test\\.go)` `(Test\\w+)`(?: \"(.*)\")?\\s*$")

func TestScenariosQuoteRealTests(t *testing.T) {
	t.Parallel()
	t.Run("T-015 AC-3: every test a scenario quotes exists in the file it names", func(t *testing.T) {
		cites, problems := citationProblems(root, scenarioDocs(t, root))
		if cites == 0 {
			t.Fatal("the scenarios quote no tests")
		}
		for _, p := range problems {
			t.Error(p)
		}
	})
}

// mdLink captures a link's path (empty for a link to a heading of its own
// file) and its fragment.
var mdLink = regexp.MustCompile(`\]\(([^)#\s]*)(?:#([^)\s]*))?\)`)

func TestDocLinksResolve(t *testing.T) {
	t.Parallel()
	t.Run("T-015 AC-4: links from the architecture views and the docs lead to files that exist", func(t *testing.T) {
		var files []string
		scenarios, err := scenarioFiles(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range scenarios {
			files = append(files, filepath.Join(root, f))
		}
		for _, g := range []string{"docs/architecture/*.md", "docs/*.md", "CLAUDE.md", "README.md"} {
			m, err := filepath.Glob(filepath.Join(root, g))
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, m...)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range mdLink.FindAllStringSubmatch(string(b), -1) {
				target := m[1]
				if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				if _, err := os.Stat(filepath.Join(filepath.Dir(f), target)); err != nil {
					rel, _ := filepath.Rel(root, f)
					t.Errorf("%s links to %s, which does not exist", rel, target)
				}
			}
		}
	})
}
