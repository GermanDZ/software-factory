package statustest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// readFirstBrief runs factory --json brief on a temp clone whose adapter ends
// with readFirst, and returns the decoded output.
func readFirstBrief(t *testing.T, files map[string]string, readFirst, step string) briefJSON {
	t.Helper()
	if _, ok := files["docs/work-items/T-1.md"]; !ok {
		files["docs/work-items/T-1.md"] = item("T-1", "pending")
	}
	dir := clone(t, files)
	tmp := t.TempDir()
	write(t, tmp, "factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n"+readFirst)
	var got briefJSON
	if err := json.Unmarshal([]byte(cliOK(t, dir, filepath.Join(tmp, "factory.yml"), "--json", "brief", "T-1", "--step", step)), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func readFirstPaths(b briefJSON) []string {
	var out []string
	for _, f := range b.ReadFirst {
		out = append(out, f.Path)
	}
	return out
}

// readFirstTiles checks that the parts tile the brief and returns each part's text by name.
func readFirstTiles(t *testing.T, b briefJSON) map[string]string {
	t.Helper()
	part := map[string]string{}
	off := 0
	for _, p := range b.Parts {
		if p.Bytes <= 0 || off+p.Bytes > len(b.Brief) {
			t.Fatalf("part %s: %d bytes at %d of %d", p.Name, p.Bytes, off, len(b.Brief))
		}
		part[p.Name] += b.Brief[off : off+p.Bytes]
		off += p.Bytes
	}
	if off != len(b.Brief) || b.Bytes != len(b.Brief) {
		t.Errorf("the parts sum to %d bytes, bytes says %d, the brief is %d", off, b.Bytes, len(b.Brief))
	}
	return part
}

func TestReadFirstByStep(t *testing.T) {
	t.Parallel()
	files := func() map[string]string {
		return map[string]string{"docs/a.md": "a\n", "docs/b.md": "b\n", "docs/s.md": "s\n"}
	}
	t.Run("T-021 AC-1: an adapter whose read_first is a map by step, with an all key, makes factory brief list for a step the all entries and that step's entries only; a plain list still means every step", func(t *testing.T) {
		byStep := "read_first:\n  all: [docs/a.md]\n  build: [docs/b.md, docs/a.md]\n  ship: [docs/s.md]\n  nostep: [docs/s.md]\n"
		for step, want := range map[string][]string{
			"build": {"docs/a.md", "docs/b.md"},
			"ship":  {"docs/a.md", "docs/s.md"},
			"plan":  {"docs/a.md"},
		} {
			got := readFirstBrief(t, files(), byStep, step)
			if p := readFirstPaths(got); !slices.Equal(p, want) {
				t.Errorf("--step %s read_first %v, want %v", step, p, want)
			}
			part := readFirstTiles(t, got)
			for _, f := range []string{"docs/a.md", "docs/b.md", "docs/s.md"} {
				if listed := strings.Contains(part["read_first"], "`"+f+"`"); listed != slices.Contains(want, f) {
					t.Errorf("--step %s: %s listed %v in:\n%s", step, f, listed, part["read_first"])
				}
			}
		}

		list := "read_first: [docs/a.md, docs/b.md, docs/s.md]\n"
		for _, step := range []string{"build", "ship"} {
			got := readFirstBrief(t, files(), list, step)
			if p := readFirstPaths(got); !slices.Equal(p, []string{"docs/a.md", "docs/b.md", "docs/s.md"}) {
				t.Errorf("list adapter, --step %s: read_first %v, want every entry", step, p)
			}
		}

		// A map without all names only the step's own entries.
		got := readFirstBrief(t, files(), "read_first:\n  ship: [docs/s.md]\n", "build")
		if len(got.ReadFirst) != 0 || !strings.Contains(got.Brief, "\n## Read first\n\nThe adapter, the item and its plan name no file to read first.\n") {
			t.Errorf("build with only a ship set: read_first %v, want none and the brief to say so (T-098)", readFirstPaths(got))
		}
	})
}

func TestReadFirstSections(t *testing.T) {
	t.Parallel()
	const doc = "# Doc\n\nintro text\n\n## A\n\na text\n\n```sh\n# not a heading\nafter the comment\n```\n\n### A.1\n\na1 text\n\n## 2. Two, words\n\ntwo text\n\n## B\n\nb text\n"
	t.Run("T-021 AC-2: a read_first entry of the form path#heading makes the brief name that section of the file and no other part of it, and an entry whose file or heading does not exist is shown in the brief as missing instead of failing the brief", func(t *testing.T) {
		rf := "read_first:\n  - docs/whole.md\n  - docs/doc.md#A\n  - docs/doc.md#2-two-words\n  - docs/doc.md#Nope\n  - docs/gone.md#A\n"
		got := readFirstBrief(t, map[string]string{"docs/doc.md": doc, "docs/whole.md": "whole\n"}, rf, "build")
		part := readFirstTiles(t, got)

		a, ok := part["section docs/doc.md#A"]
		if !ok {
			t.Fatalf("no part for docs/doc.md#A in %v", got.Parts)
		}
		for _, want := range []string{"## A", "a text", "# not a heading", "after the comment", "### A.1", "a1 text"} {
			if !strings.Contains(a, want) {
				t.Errorf("section A lacks %q:\n%s", want, a)
			}
		}
		for _, not := range []string{"intro text", "two text", "b text"} {
			if strings.Contains(a, not) {
				t.Errorf("section A holds %q:\n%s", not, a)
			}
		}
		two := part["section docs/doc.md#2-two-words"]
		if !strings.Contains(two, "## 2. Two, words") || !strings.Contains(two, "two text") || strings.Contains(two, "b text") || strings.Contains(two, "a text") {
			t.Errorf("section by slug:\n%s", two)
		}
		if strings.Contains(got.Brief, "b text") || strings.Contains(got.Brief, "intro text") {
			t.Error("the brief holds parts of docs/doc.md no entry names")
		}
		// The section is fenced: its headings are not the brief's.
		if strings.Contains(got.Brief, "\n## A\n") && !strings.Contains(a, "````markdown") {
			t.Errorf("section A is not fenced:\n%s", a)
		}

		bytes := map[string]*int64{}
		notes := map[string]string{}
		for _, f := range got.ReadFirst {
			bytes[f.Path], notes[f.Path] = f.Bytes, f.Note
		}
		if b := bytes["docs/doc.md#A"]; b == nil || *b != int64(len("## A\n\na text\n\n```sh\n# not a heading\nafter the comment\n```\n\n### A.1\n\na1 text")) {
			t.Errorf("docs/doc.md#A bytes %v, want the section's length", b)
		}
		if b := bytes["docs/whole.md"]; b == nil || *b != int64(len("whole\n")) {
			t.Errorf("docs/whole.md bytes %v", b)
		}
		if strings.Contains(got.Brief, "whole\n````") {
			t.Error("a whole file is copied; it should only be listed")
		}
		for _, e := range []string{"docs/doc.md#Nope", "docs/gone.md#A"} {
			if bytes[e] != nil || !strings.Contains(notes[e], "missing") {
				t.Errorf("%s: bytes %v note %q, want null and missing", e, bytes[e], notes[e])
			}
			if !strings.Contains(part["read_first"], "`"+e+"` (missing") {
				t.Errorf("%s is not shown as missing:\n%s", e, part["read_first"])
			}
		}
	})
}

const readsDoc = "# Doc\n\n## A\n\na text\n\n## B\n\nb text\n\n## C\n\nc text\n"

// readsItem is an item of kind with extra frontmatter lines.
func readsItem(kind, extra string) string {
	return "---\nid: T-1\ntitle: reads\nstatus: pending\nkind: " + kind + "\npriority: medium\nmilestone: M1\n" + extra + "acceptance:\n  - \"AC-1 something\"\n---\n\n# T-1\n"
}

func TestReadsByItem(t *testing.T) {
	t.Parallel()
	t.Run("T-021 AC-4: an item's reads frontmatter, a list of the same entries, is added to the brief of every step of that item, so a bug or a chore that skips the plan still has its own set", func(t *testing.T) {
		rf := "read_first:\n  all: [docs/doc.md#A]\n"
		for _, c := range []struct{ kind, step string }{{"bug", "build"}, {"bug", "ship"}, {"chore", "judge-tests"}, {"feature", "plan"}} {
			got := readFirstBrief(t, map[string]string{
				"docs/doc.md":            readsDoc,
				"docs/work-items/T-1.md": readsItem(c.kind, "reads: [docs/doc.md#B, docs/doc.md#A]\n"),
			}, rf, c.step)
			if p := readFirstPaths(got); !slices.Equal(p, []string{"docs/doc.md#A", "docs/doc.md#B"}) {
				t.Errorf("%s --step %s: read_first %v, want the adapter's then the item's, each once", c.kind, c.step, p)
			}
			part := readFirstTiles(t, got)
			if !strings.Contains(part["section docs/doc.md#B"], "b text") || strings.Contains(got.Brief, "c text") {
				t.Errorf("%s --step %s: section B not inlined, or C is:\n%s", c.kind, c.step, got.Brief)
			}
		}
		// With no read_first in the adapter, the item's reads still make the list.
		got := readFirstBrief(t, map[string]string{
			"docs/doc.md":            readsDoc,
			"docs/work-items/T-1.md": readsItem("bug", "reads: [docs/doc.md#C]\n"),
		}, "", "build")
		if p := readFirstPaths(got); !slices.Equal(p, []string{"docs/doc.md#C"}) || !strings.Contains(got.Brief, "c text") {
			t.Errorf("no adapter read_first: read_first %v", p)
		}
	})
}

func TestReadsByPlan(t *testing.T) {
	t.Parallel()
	const plan = "# T-1 plan\n\n## Stages\n\nStage 1.\n\n## Read first\n\n- `docs/doc.md#C`: the third part\n- docs/doc.md#B\n\n## Later\n\n- `docs/doc.md#A`\n"
	t.Run("T-021 AC-3: a plan's Read first section, a list of path#heading entries the plan session chose for this item, is added to the brief of every later step of that item, and the rendered plan step tells the session to write it", func(t *testing.T) {
		files := func() map[string]string {
			return map[string]string{
				"docs/doc.md":                 readsDoc,
				"docs/work-items/T-1.md":      readsItem("feature", "reads: [docs/doc.md#B]\n"),
				"docs/work-items/T-1/plan.md": plan,
			}
		}
		for _, step := range []string{"build", "judge-tests", "judge-questions", "ship"} {
			got := readFirstBrief(t, files(), "", step)
			if p := readFirstPaths(got); !slices.Equal(p, []string{"docs/doc.md#B", "docs/doc.md#C"}) {
				t.Errorf("--step %s: read_first %v, want the item's then the plan's, each once, and nothing from other sections", step, p)
			}
			if part := readFirstTiles(t, got); !strings.Contains(part["section docs/doc.md#C"], "c text") {
				t.Errorf("--step %s: the plan's section C is not inlined", step)
			}
		}
		got := readFirstBrief(t, files(), "", "plan")
		if p := readFirstPaths(got); !slices.Equal(p, []string{"docs/doc.md#B"}) {
			t.Errorf("--step plan: read_first %v, want the item's only", p)
		}
		part := readFirstTiles(t, got)
		if !strings.Contains(part["step"], "`## Read first`") || !strings.Contains(part["step"], "path#heading") {
			t.Errorf("the plan step does not tell the session to write ## Read first:\n%s", part["step"])
		}
	})
}
