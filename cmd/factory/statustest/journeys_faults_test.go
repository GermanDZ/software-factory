package statustest

import (
	"strings"
	"testing"
)

// journeysWith is journeysBase with J-01 replaced by body, J-01's file
// renamed to name when name is not empty, and the extra files given.
func journeysWith(name, body string, extra map[string]string) map[string]string {
	files := journeysBase()
	if body != "" {
		delete(files, "docs/product/journeys/J-01.md")
		if name == "" {
			name = "J-01.md"
		}
		files["docs/product/journeys/"+name] = body
	}
	for p, b := range extra {
		files[p] = b
	}
	return files
}

func TestJourneysFaults(t *testing.T) {
	t.Parallel()
	rep := func(old, new string) string { return strings.Replace(journeysJ01, old, new, 1) }
	noExp := "---\nid: J-01\ntitle: t\npersonas: [owner]\nseed: s\n---\nbody\n"

	t.Run("T-077 AC-3: factory journeys exits non-zero, naming the file and the fault, for each malformed journey or persona", func(t *testing.T) {
		for _, c := range []struct {
			what  string
			files map[string]string
			path  string
			fault string
		}{
			{"a journey whose id is not its file name", journeysWith("J-02.md", journeysJ01, nil), "docs/product/journeys/J-02.md", "id"},
			{"a journey that names a persona with no file", journeysWith("", rep("personas: [owner]", "personas: [owner, ghost]"), nil), "docs/product/journeys/J-01.md", "ghost"},
			{"a journey with no persona", journeysWith("", rep("personas: [owner]\n", ""), nil), "docs/product/journeys/J-01.md", "no persona"},
			{"a journey whose id is not J-<n>", journeysWith("walk.md", rep("id: J-01", "id: walk"), nil), "docs/product/journeys/walk.md", "J-<n>"},
			{"a journey with no expectation", journeysWith("", noExp, nil), "docs/product/journeys/J-01.md", "no expectation"},
			{"an empty expectations list", journeysWith("", strings.Replace(noExp, "seed: s\n", "seed: s\nexpectations: []\n", 1), nil), "docs/product/journeys/J-01.md", "no expectation"},
			{"an expectation with no kind", journeysWith("", rep("E-2 [experience] The owner", "E-2 The owner"), nil), "docs/product/journeys/J-01.md", "E-2 The owner"},
			{"an expectation of another kind", journeysWith("", rep("[experience]", "[feeling]"), nil), "docs/product/journeys/J-01.md", "[feeling]"},
			{"an expectation not starting E-n", journeysWith("", rep("E-2 [experience]", "AC-2 [experience]"), nil), "docs/product/journeys/J-01.md", "AC-2"},
			{"an expectation id repeated", journeysWith("", rep("E-2 [experience]", "E-1 [experience]"), nil), "docs/product/journeys/J-01.md", "E-1"},
			{"a journey that names a persona twice", journeysWith("", rep("personas: [owner]", "personas: [owner, owner]"), nil), "docs/product/journeys/J-01.md", "owner"},
			{"an expectation id repeated with a leading zero", journeysWith("", rep("E-2 [experience]", "E-01 [experience]"), nil), "docs/product/journeys/J-01.md", "E-01"},
			{"two journeys with one number", journeysWith("", "", map[string]string{"docs/product/journeys/J-1.md": rep("id: J-01", "id: J-1")}), "docs/product/journeys/J-1.md", "J-01"},
			{"a persona with no name", journeysWith("", "", map[string]string{"docs/product/personas/admin.md": "---\nid: admin\n---\n"}), "docs/product/personas/admin.md", "name"},
			{"a persona whose id is not its file name", journeysWith("", "", map[string]string{"docs/product/personas/admin.md": "---\nid: administrator\nname: A\n---\n"}), "docs/product/personas/admin.md", "id"},
			{"a journey whose frontmatter does not parse", journeysWith("", "---\nid: [J-01\n---\n", nil), "docs/product/journeys/J-01.md", "parse"},
		} {
			dir, cfg := journeysRepo(t, c.files, "")
			out, errs, code := cliRun(t, dir, cfg, "journeys")
			if code == 0 || !strings.Contains(errs, c.path) || !strings.Contains(errs, c.fault) {
				t.Errorf("%s: exit %d, stderr %q, stdout %q; want non-zero, naming %s and %q", c.what, code, errs, out, c.path, c.fault)
			}
		}
	})

	t.Run("T-077 AC-3: E-1 and E-10 are distinct expectation ids", func(t *testing.T) {
		dir, cfg := journeysRepo(t, journeysWith("", rep("E-2 [experience]", "E-10 [experience]"), nil), "")
		_, rows := cliTable(t, cliOK(t, dir, cfg, "journeys"))
		if len(rows) != 2 || rows[0][2] != "2" {
			t.Errorf("rows %q, want J-01 with 2 expectations", rows)
		}
	})

	t.Run("a product.dir missing at the base is said on stderr, and lists none", func(t *testing.T) {
		dir, _ := cliRepo(t, journeysBase())
		out, errs, code := cliRun(t, dir, rulesConfig(t, "product: {dir: docs/prodcut}\n"), "journeys")
		if code != 0 || !strings.Contains(errs, "docs/prodcut") || !strings.Contains(out, "total: 0 walks") {
			t.Errorf("exit %d, stderr %q, stdout %q; want 0, a note naming docs/prodcut and no walks", code, errs, out)
		}
		if _, errs, _ := cliRun(t, dir, rulesConfig(t, journeysProduct), "journeys"); errs != "" {
			t.Errorf("stderr %q with the directory there, want none", errs)
		}
	})

	t.Run("T-077 AC-3: every fault is printed at once, each naming its file", func(t *testing.T) {
		files := journeysWith("", rep("personas: [owner]", "personas: [ghost]"), map[string]string{
			"docs/product/journeys/J-02.md": strings.Replace(noExp, "id: J-01", "id: J-02", 1),
		})
		dir, cfg := journeysRepo(t, files, "")
		_, errs, code := cliRun(t, dir, cfg, "journeys")
		if code == 0 || !strings.Contains(errs, "J-01.md") || !strings.Contains(errs, "J-02.md") {
			t.Errorf("exit %d, stderr %q; want both files named", code, errs)
		}
	})
}
