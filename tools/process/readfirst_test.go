package process

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/steps"
)

// readFirstBytes is the size of one read_first entry in the working tree:
// the whole file, or the section path#heading names.
func readFirstBytes(t *testing.T, entry string) int {
	t.Helper()
	path, frag, isSection := strings.Cut(entry, "#")
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Errorf("read_first entry %s: %v", entry, err)
		return 0
	}
	if !isSection {
		return len(b)
	}
	sec, ok := brief.Heading(b, frag)
	if !ok {
		t.Errorf("read_first entry %s: no such heading in %s", entry, path)
	}
	return len(sec)
}

func TestReadFirstSets(t *testing.T) {
	t.Parallel()
	a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("T-021 AC-5: this repository's adapter declares its read_first by step, and the bytes its build brief names to read first are less than half of what the same brief named before the change", func(t *testing.T) {
		if _, ok := a.ReadFirst["build"]; !ok {
			t.Fatalf("read_first has no build set: %v", a.ReadFirst)
		}
		before := 0
		for _, f := range []string{"CLAUDE.md", "docs/process.md", "docs/architecture/README.md", "docs/gotchas.md"} {
			before += readFirstBytes(t, f)
		}
		after := 0
		for _, e := range a.ReadFirst.For("build") {
			after += readFirstBytes(t, e)
		}
		if after == 0 || 2*after >= before {
			t.Errorf("the build reads %d bytes first; before T-021 it read %d, and half is %d", after, before, before/2)
		}
		t.Logf("build read_first: %d bytes, before %d", after, before)
	})

	t.Run("every read_first entry resolves and every key is all or a step", func(t *testing.T) {
		all, err := steps.All()
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, s := range all {
			names = append(names, s.Step)
		}
		for key, entries := range a.ReadFirst {
			if key != "all" && !slices.Contains(names, key) {
				t.Errorf("read_first key %q is neither all nor a step (%v)", key, names)
			}
			for _, e := range entries {
				readFirstBytes(t, e)
			}
		}
	})
}

// The budget of docs/gotchas.md in a brief, in bytes (T-121, D-260): the
// largest a section read_first names may be, and the most of the file one
// step reads first, sections and whole-file entries together.
const (
	gotchasPath       = "docs/gotchas.md"
	gotchasSectionMax = 12000
	gotchasPlanMax    = 15000
	gotchasStepMax    = 24000
)

// gotchasEntry sizes a read_first entry of docs/gotchas.md in doc, as the
// brief cuts it; ok is false for an entry of another file.
func gotchasEntry(doc []byte, entry string) (size int, section, ok bool, err error) {
	file, frag, section := strings.Cut(entry, "#")
	if path.Clean(file) != gotchasPath {
		return 0, section, false, nil
	}
	if !section {
		return len(doc), false, true, nil
	}
	sec, found := brief.Heading(doc, frag)
	if !found {
		return 0, true, true, fmt.Errorf("read_first entry %s: no such heading", entry)
	}
	return len(sec), true, true, nil
}

// gotchasSectionProblems names each section of doc that rf names, for any
// step, and that is over the section budget.
func gotchasSectionProblems(rf adapter.ReadList, doc []byte) []string {
	var out []string
	for _, entries := range rf {
		for _, e := range entries {
			n, section, ok, err := gotchasEntry(doc, e)
			switch {
			case err != nil:
				out = append(out, err.Error())
			case ok && section && n > gotchasSectionMax:
				out = append(out, fmt.Sprintf("%s is %d bytes, over %d: move entries to a section no read_first entry names, and say so in the section's first line (D-260)", e, n, gotchasSectionMax))
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// gotchasStepProblems names each of stepNames whose brief reads more of doc
// first than its budget. An entry listed twice counts once, as in the brief.
func gotchasStepProblems(rf adapter.ReadList, stepNames []string, doc []byte) []string {
	var out []string
	for _, step := range stepNames {
		limit := gotchasStepMax
		if step == "plan" {
			limit = gotchasPlanMax
		}
		total := 0
		for _, e := range rf.For(step) {
			n, _, _, err := gotchasEntry(doc, e)
			if err != nil {
				out = append(out, step+": "+err.Error())
			}
			total += n
		}
		if total > limit {
			out = append(out, fmt.Sprintf("%s reads %d bytes of %s first, over %d (D-260)", step, total, gotchasPath, limit))
		}
	}
	return out
}

// gotchasOf is a gotchas file of the given sections, each exactly n bytes as
// the brief cuts it.
func gotchasOf(sizes map[string]int) []byte {
	b := []byte("# Gotchas\n\n")
	for _, name := range slices.Sorted(maps.Keys(sizes)) {
		head := "## " + name + "\n\n- "
		b = append(b, head+strings.Repeat("x", sizes[name]-len(head))+"\n\n"...)
	}
	return b
}

func TestGotchasBudget(t *testing.T) {
	t.Parallel()
	a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
	if err != nil {
		t.Fatal(err)
	}
	doc := []byte(readDoc(t, gotchasPath))
	all, err := steps.All()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range all {
		names = append(names, s.Step)
	}
	const one, two = gotchasPath + "#one", gotchasPath + "#two"
	// want holds each problem to the texts it must contain, in order.
	want := func(t *testing.T, got []string, texts ...string) {
		t.Helper()
		if len(got) != len(texts) {
			t.Fatalf("got %d problems, want %d: %q", len(got), len(texts), got)
		}
		for i, w := range texts {
			if !strings.Contains(got[i], w) {
				t.Errorf("problem %d is %q, want it to name %q", i, got[i], w)
			}
		}
	}

	t.Run("T-121 AC-1: a section of docs/gotchas.md that read_first names is at most 12,000 bytes", func(t *testing.T) {
		for _, p := range gotchasSectionProblems(a.ReadFirst, doc) {
			t.Error(p)
		}
		at := gotchasOf(map[string]int{"One": 12000, "Two": 12001})
		want(t, gotchasSectionProblems(adapter.ReadList{"build": {one}}, at))
		want(t, gotchasSectionProblems(adapter.ReadList{"build": {one, two}, "ship": {two}}, at), two+" is 12001 bytes")
		want(t, gotchasSectionProblems(adapter.ReadList{"all": {two}}, at), two+" is 12001 bytes")
		want(t, gotchasSectionProblems(adapter.ReadList{"build": {gotchasPath + "#gone"}}, at), "#gone: no such heading")
		want(t, gotchasSectionProblems(adapter.ReadList{"build": {"docs/process.md#two"}}, at))
	})

	t.Run("T-121 AC-2: the docs/gotchas.md sections one step reads first total at most 15,000 bytes for plan and 24,000 for any other step", func(t *testing.T) {
		for _, p := range gotchasStepProblems(a.ReadFirst, names, doc) {
			t.Error(p)
		}
		fixture := []string{"plan", "build"}
		read := func(rf adapter.ReadList, oneSize, twoSize int) []string {
			return gotchasStepProblems(rf, fixture, gotchasOf(map[string]int{"One": oneSize, "Two": twoSize}))
		}
		// all's entries count toward every step's total, beside its own.
		split := adapter.ReadList{"all": {one}, "plan": {two}, "build": {two}}
		want(t, read(split, 7000, 8000))
		want(t, read(split, 7000, 8001), "plan reads 15001 bytes")
		want(t, read(split, 12000, 12000), "plan reads 24000 bytes")
		want(t, read(split, 12000, 12001), "plan reads 24001 bytes", "build reads 24001 bytes")
		// A whole-file entry counts the whole file.
		whole := adapter.ReadList{"build": {gotchasPath}}
		want(t, read(whole, 11000, 11000))
		want(t, read(whole, 12000, 12000), "build reads")
		// An entry both lists name is in the brief once.
		want(t, read(adapter.ReadList{"all": {one}, "plan": {one}}, 9000, 100))
	})

	t.Run("each section docs/gotchas.md points a reader to exists", func(t *testing.T) {
		refs := regexp.MustCompile("`"+regexp.QuoteMeta(gotchasPath)+"#([^`]+)`").FindAllSubmatch(doc, -1)
		if len(refs) == 0 {
			t.Fatal("no section says where its moved entries went")
		}
		for _, m := range refs {
			if _, ok := brief.Heading(doc, string(m[1])); !ok {
				t.Errorf("%s points to #%s, which is no section of it", gotchasPath, m[1])
			}
		}
	})
}
