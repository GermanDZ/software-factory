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

// depCellRe is a cell of imports other than none: backticked names, one
// comma and space between each two.
var depCellRe = regexp.MustCompile("^`[^`]+`(, `[^`]+`)*$")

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
		cell := strings.TrimSpace(m[2])
		list := []string{}
		if cell != "none" {
			if !depCellRe.MatchString(cell) {
				return nil, fmt.Errorf("package dependencies: `%s`'s imports read %q: list them in backticks, separated by commas, or write none", m[1], cell)
			}
			for _, im := range backticked.FindAllStringSubmatch(cell, -1) {
				list = append(list, im[1])
			}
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

// synthView is a view with a package map row of the same shape as a
// dependency row, so the parser is held to its own section.
const synthView = "# Development view\n\n## Package map\n\n| Package | Holds |\n|---|---|\n| `internal/adapter` | `internal/gitcat` |\n\n" +
	"## Package dependencies\n\nProse.\n\n| Package | Imports of this module |\n|---|---|\n" +
	"| `internal/state` | `internal/adapter`, `internal/items` |\n| `internal/items` | `internal/gitcat` |\n| `internal/gitcat` | none |\n| `internal/adapter` | none |\n\n" +
	"### Commands\n\n| `internal/tools` | `internal/state` |\n"

// synthActual is what go list would say for synthView's packages.
func synthActual() map[string][]string {
	return map[string][]string{
		"internal/state":   {"internal/adapter", "internal/items"},
		"internal/items":   {"internal/gitcat"},
		"internal/gitcat":  {},
		"internal/adapter": {},
	}
}

func TestPackageDependencies(t *testing.T) {
	t.Parallel()
	view := readDoc(t, "docs/architecture/development-view.md")
	actual := moduleImports(t)
	onTree := func(t *testing.T) {
		t.Helper()
		allowed, err := allowedImports(view)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range depProblems(allowed, actual) {
			t.Error(p)
		}
	}
	synth := func(t *testing.T, view string, actual map[string][]string) []string {
		t.Helper()
		allowed, err := allowedImports(view)
		if err != nil {
			t.Fatal(err)
		}
		return depProblems(allowed, actual)
	}
	unlisted := func(pkg, im string) string {
		return "`" + pkg + "` imports `" + im + "`, which the development view's Package dependencies does not list for it"
	}

	t.Run("T-134 AC-1: a package importing a package of this module its row does not list fails, naming both", func(t *testing.T) {
		onTree(t)
		if got := synth(t, synthView, synthActual()); len(got) != 0 {
			t.Fatalf("the synthetic view and imports agree, got %q", got)
		}
		// The row is read from its own section: the package map's `internal/adapter`
		// row and the later section's `internal/tools` row list nothing.
		allowed, err := allowedImports(synthView)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := allowed["internal/tools"]; ok || len(allowed["internal/adapter"]) != 0 {
			t.Errorf("rows read outside the section: %q", allowed)
		}

		// An import turned round (state importing tools) is unlisted.
		turned := synthActual()
		turned["internal/state"] = append(turned["internal/state"], "internal/tools")
		if got, want := synth(t, synthView, turned), []string{unlisted("internal/state", "internal/tools")}; !slices.Equal(got, want) {
			t.Errorf("state importing tools: got %q, want %q", got, want)
		}

		// A row that drops an import the code makes reads as that import unlisted.
		dropped := strings.Replace(synthView, "| `internal/state` | `internal/adapter`, `internal/items` |", "| `internal/state` | `internal/adapter` |", 1)
		if got, want := synth(t, dropped, synthActual()), []string{unlisted("internal/state", "internal/items")}; !slices.Equal(got, want) {
			t.Errorf("a row without items: got %q, want %q", got, want)
		}

		// A package with no row lists nothing: each of its imports is named.
		norow := synthActual()
		norow["internal/product"] = []string{"internal/items", "internal/gitcat"}
		want := []string{unlisted("internal/product", "internal/gitcat"), unlisted("internal/product", "internal/items")}
		if got := synth(t, synthView, norow); !slices.Equal(got, want) {
			t.Errorf("a package with no row: got %q, want %q", got, want)
		}
	})

	t.Run("T-134 AC-2: a row listing an import no non-test file makes fails, naming the pair", func(t *testing.T) {
		onTree(t)

		// adapter imports nothing; a row that lists gitcat is stale.
		wide := strings.Replace(synthView, "| `internal/adapter` | none |", "| `internal/adapter` | `internal/gitcat` |", 1)
		want := []string{"the development view's Package dependencies lists `internal/adapter` importing `internal/gitcat`, which no non-test file of it imports"}
		if got := synth(t, wide, synthActual()); !slices.Equal(got, want) {
			t.Errorf("adapter listing gitcat: got %q, want %q", got, want)
		}

		// A removed import leaves its listing stale.
		removed := synthActual()
		removed["internal/items"] = []string{}
		want = []string{"the development view's Package dependencies lists `internal/items` importing `internal/gitcat`, which no non-test file of it imports"}
		if got := synth(t, synthView, removed); !slices.Equal(got, want) {
			t.Errorf("items no longer importing gitcat: got %q, want %q", got, want)
		}

		// A row for a package that does not exist is named.
		ghost := strings.Replace(synthView, "| `internal/adapter` | none |", "| `internal/adapter` | none |\n| `internal/ghost` | none |", 1)
		want = []string{"the development view's Package dependencies has a row for `internal/ghost`, which is not a package of this module"}
		if got := synth(t, ghost, synthActual()); !slices.Equal(got, want) {
			t.Errorf("a row for a missing package: got %q, want %q", got, want)
		}
	})

	t.Run("T-134 AC-2: a row that is not a list in backticks or none is refused", func(t *testing.T) {
		for _, cell := range []string{"nothing", "`internal/adapter`, internal/items", "`internal/adapter` and `internal/items`", ""} {
			bad := strings.Replace(synthView, "| `internal/state` | `internal/adapter`, `internal/items` |", "| `internal/state` | "+cell+" |", 1)
			if _, err := allowedImports(bad); err == nil || !strings.Contains(err.Error(), "`internal/state`") {
				t.Errorf("a cell reading %q: got %v, want an error naming `internal/state`", cell, err)
			}
		}
	})
}
