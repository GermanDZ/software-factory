package process

import (
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// The development view's `Package dependencies` section lists, one table row
// per package of this module, the packages of this module its non-test files
// may import (T-134, D-224). These tests hold that list to `go list`'s
// `Imports` in both directions, so dependencies pointing one way is a test,
// not a review's eye.

const modulePath = "github.com/GermanDZ/software-factory"

// depRowRe reads a row of the allowed-imports table: the package in
// backticks, then the cell of its imports.
var depRowRe = regexp.MustCompile("^\\|\\s*`([^`]+)`\\s*\\|([^|]*)\\|")

var backticked = regexp.MustCompile("`([^`]+)`")

// depsSection cuts the development view at `## Package dependencies`, up to
// the next heading.
func depsSection(view string) (string, bool) {
	_, rest, ok := strings.Cut(view, "\n## Package dependencies\n")
	if !ok {
		return "", false
	}
	if i := strings.Index(rest, "\n#"); i >= 0 {
		rest = rest[:i]
	}
	return rest, true
}

// allowedImports parses the section's table: each package to the packages
// of this module it lists, `none` an empty list.
func allowedImports(view string) (map[string][]string, error) {
	sec, ok := depsSection(view)
	if !ok {
		return nil, fmt.Errorf("docs/architecture/development-view.md has no `## Package dependencies` section")
	}
	rows := map[string][]string{}
	for _, line := range strings.Split(sec, "\n") {
		m := depRowRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		if _, dup := rows[m[1]]; dup {
			return nil, fmt.Errorf("package dependencies: `%s` has two rows", m[1])
		}
		list := []string{}
		for _, im := range backticked.FindAllStringSubmatch(m[2], -1) {
			list = append(list, im[1])
		}
		if len(list) == 0 && strings.TrimSpace(m[2]) != "none" {
			return nil, fmt.Errorf("package dependencies: `%s`'s imports read %q: list them in backticks, or write none", m[1], strings.TrimSpace(m[2]))
		}
		rows[m[1]] = list
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("package dependencies: no `| `package` | imports |` row found")
	}
	return rows, nil
}

// moduleImports runs `go list` at the repository's root: each package of the
// module, relative to the module, to the packages of the module its non-test
// files import (`Imports` holds no test import).
func moduleImports(t *testing.T) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}}{{range .Imports}} {{.}}{{end}}", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	rel := func(p string) (string, bool) {
		if p == modulePath {
			return ".", true
		}
		r, ok := strings.CutPrefix(p, modulePath+"/")
		return r, ok
	}
	got := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		pkg, ok := rel(f[0])
		if !ok {
			continue
		}
		list := []string{}
		for _, im := range f[1:] {
			if r, ok := rel(im); ok {
				list = append(list, r)
			}
		}
		got[pkg] = list
	}
	if len(got) == 0 {
		t.Fatal("go list found no package of the module")
	}
	return got
}

// depProblems compares the view's list with the imports: an import the row
// does not list (a package with no row lists nothing), and a listed import
// no non-test file makes (a row for a package that does not exist makes
// none). Sorted, one line each.
func depProblems(allowed, actual map[string][]string) []string {
	var out []string
	for pkg, ims := range actual {
		ok := map[string]bool{}
		for _, a := range allowed[pkg] {
			ok[a] = true
		}
		for _, im := range ims {
			if !ok[im] {
				out = append(out, fmt.Sprintf("`%s` imports `%s`, which the development view's Package dependencies does not list for it", pkg, im))
			}
		}
	}
	for pkg, list := range allowed {
		ims, exists := actual[pkg]
		if !exists {
			out = append(out, fmt.Sprintf("the development view's Package dependencies has a row for `%s`, which is not a package of this module", pkg))
			continue
		}
		made := map[string]bool{}
		for _, im := range ims {
			made[im] = true
		}
		for _, a := range list {
			if !made[a] {
				out = append(out, fmt.Sprintf("the development view's Package dependencies lists `%s` importing `%s`, which no non-test file of it imports", pkg, a))
			}
		}
	}
	sort.Strings(out)
	return out
}

// inSection applies edit to the view's Package dependencies section alone:
// the package map above it has rows of the same shape.
func inSection(t *testing.T, view string, edit func(string) string) string {
	t.Helper()
	sec, ok := depsSection(view)
	if !ok {
		t.Fatal("the view has no Package dependencies section")
	}
	i := strings.Index(view, sec)
	return view[:i] + edit(sec) + view[i+len(sec):]
}

// withRow rewrites the section's row for pkg to list ims instead.
func withRow(t *testing.T, view, pkg string, ims []string) string {
	t.Helper()
	cell := "none"
	if len(ims) > 0 {
		q := make([]string, len(ims))
		for i, im := range ims {
			q[i] = "`" + im + "`"
		}
		cell = strings.Join(q, ", ")
	}
	found := false
	out := inSection(t, view, func(sec string) string {
		lines := strings.Split(sec, "\n")
		for i, l := range lines {
			if m := depRowRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil && m[1] == pkg {
				lines[i] = "| `" + pkg + "` | " + cell + " |"
				found = true
			}
		}
		return strings.Join(lines, "\n")
	})
	if !found {
		t.Fatalf("no row for `%s` in the view's Package dependencies", pkg)
	}
	return out
}

func TestPackageDependencies(t *testing.T) {
	t.Parallel()
	view := readDoc(t, "docs/architecture/development-view.md")
	actual := moduleImports(t)

	t.Run("T-134 AC-1: a package importing a package of this module its row does not list fails, naming both", func(t *testing.T) {
		allowed, err := allowedImports(view)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range depProblems(allowed, actual) {
			t.Error(p)
		}

		// A row that drops one import the code makes reads as that import unlisted.
		const pkg, dropped = "internal/state", "internal/items"
		var kept []string
		found := false
		for _, a := range allowed[pkg] {
			if a == dropped {
				found = true
				continue
			}
			kept = append(kept, a)
		}
		if !found {
			t.Fatalf("the view's row for `%s` does not list `%s`, which go list says it imports", pkg, dropped)
		}
		short, err := allowedImports(withRow(t, view, pkg, kept))
		if err != nil {
			t.Fatal(err)
		}
		want := "`internal/state` imports `internal/items`, which the development view's Package dependencies does not list for it"
		if got := depProblems(short, actual); !slices.Equal(got, []string{want}) {
			t.Errorf("a row without `%s`: got %q, want %q", dropped, got, want)
		}

		// An import turned round (state importing tools) is unlisted.
		turned := map[string][]string{}
		for k, v := range actual {
			turned[k] = v
		}
		turned[pkg] = append(append([]string{}, actual[pkg]...), "internal/tools")
		want = "`internal/state` imports `internal/tools`, which the development view's Package dependencies does not list for it"
		if got := depProblems(allowed, turned); !slices.Equal(got, []string{want}) {
			t.Errorf("state importing tools: got %q, want %q", got, want)
		}

		// A package with no row lists nothing: each of its imports is named.
		delete(allowed, "internal/product")
		got := depProblems(allowed, actual)
		if len(got) != len(actual["internal/product"]) || len(got) == 0 {
			t.Errorf("internal/product with no row: got %q, want one line per import of %q", got, actual["internal/product"])
		}
		for _, l := range got {
			if !strings.HasPrefix(l, "`internal/product` imports `") {
				t.Errorf("internal/product with no row: %q does not name the package and its import", l)
			}
		}
	})

	t.Run("T-134 AC-2: a row listing an import no non-test file makes fails, naming the pair", func(t *testing.T) {
		allowed, err := allowedImports(view)
		if err != nil {
			t.Fatal(err)
		}
		if p := depProblems(allowed, actual); len(p) > 0 {
			t.Errorf("the view and go list disagree on this tree: %q", p)
		}

		// adapter imports nothing of the module; a row that lists gitcat is stale.
		wide, err := allowedImports(withRow(t, view, "internal/adapter", []string{"internal/gitcat"}))
		if err != nil {
			t.Fatal(err)
		}
		want := "the development view's Package dependencies lists `internal/adapter` importing `internal/gitcat`, which no non-test file of it imports"
		if got := depProblems(wide, actual); !slices.Equal(got, []string{want}) {
			t.Errorf("adapter listing gitcat: got %q, want %q", got, want)
		}

		// steps' tests import state; Imports holds no test import, so listing it is stale too.
		if len(actual["steps"]) != 0 {
			t.Fatalf("go list says steps imports %q; this case wants it importing nothing of the module", actual["steps"])
		}
		testOnly, err := allowedImports(withRow(t, view, "steps", []string{"internal/state"}))
		if err != nil {
			t.Fatal(err)
		}
		want = "the development view's Package dependencies lists `steps` importing `internal/state`, which no non-test file of it imports"
		if got := depProblems(testOnly, actual); !slices.Equal(got, []string{want}) {
			t.Errorf("steps listing its test import: got %q, want %q", got, want)
		}

		// A row for a package that does not exist is named.
		ghost := inSection(t, view, func(sec string) string {
			return strings.Replace(sec, "\n| `steps` |", "\n| `internal/ghost` | none |\n| `steps` |", 1)
		})
		gh, err := allowedImports(ghost)
		if err != nil {
			t.Fatal(err)
		}
		want = "the development view's Package dependencies has a row for `internal/ghost`, which is not a package of this module"
		if got := depProblems(gh, actual); !slices.Equal(got, []string{want}) {
			t.Errorf("a row for a missing package: got %q, want %q", got, want)
		}
	})

	t.Run("T-134 AC-2: a row that is not a list in backticks or none is refused", func(t *testing.T) {
		bad := inSection(t, view, func(sec string) string {
			return strings.Replace(sec, "\n| `steps` | none |", "\n| `steps` | nothing |", 1)
		})
		if bad == view {
			t.Fatal("the view has no `| `steps` | none |` row")
		}
		if _, err := allowedImports(bad); err == nil || !strings.Contains(err.Error(), "`steps`") {
			t.Errorf("a row reading nothing: got %v, want an error naming `steps`", err)
		}
	})
}
