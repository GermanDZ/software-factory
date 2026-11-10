package main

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
	files["docs/work-items/T-1.md"] = item("T-1", "pending")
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
		if len(got.ReadFirst) != 0 || strings.Contains(got.Brief, "## Read first") {
			t.Errorf("build with only a ship set: read_first %v", readFirstPaths(got))
		}
	})
}

func TestReadFirstSections(t *testing.T) {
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
