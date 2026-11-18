package process

import (
	"os"
	"path/filepath"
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
