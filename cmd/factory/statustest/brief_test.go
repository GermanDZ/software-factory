package statustest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// briefJSON is what factory --json brief prints, as far as T-020 reads it.
type briefJSON struct {
	Brief string `json:"brief"`
	Bytes int    `json:"bytes"`
	Parts []struct {
		Name  string `json:"name"`
		Bytes int    `json:"bytes"`
	} `json:"parts"`
	ReadFirst []struct {
		Path  string `json:"path"`
		Bytes *int64 `json:"bytes"`
		Note  string `json:"note"`
	} `json:"read_first"`
}

func TestBriefSizes(t *testing.T) {
	t.Parallel()
	t.Run("T-020 AC-2: factory brief <ID> --json reports the size in bytes of each part of the brief (the step, the item, the plan, each cited decision, the list of files to read first) and of each file that list names", func(t *testing.T) {
		const (
			itemText = "---\nid: T-1\ntitle: sized\nstatus: pending\nkind: feature\npriority: high\nmilestone: M1\nacceptance:\n  - \"AC-1 it is sized\"\n---\n\n# T-1\n\nAfter T-2, as D-1 says; D-9 is cited but not written.\n"
			planText = "# T-1 plan\n\nKeep D-1.\n"
			decText  = "# D-1 — sizes are numbers\n\n**status**: accepted\n"
			rules    = "Read these rules.\nAll of them.\n"
		)
		dir := clone(t, map[string]string{
			"docs/work-items/T-1.md":      itemText,
			"docs/work-items/T-1/plan.md": planText,
			"docs/work-items/T-2.md":      item("T-2", "pending"),
			"docs/decisions/D-1.md":       decText,
			"docs/rules.md":               rules,
			"docs/views/a.md":             "a view\n",
		})
		tmp := t.TempDir()
		write(t, tmp, "factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n"+
			"decisions: docs/decisions\nread_first: [docs/rules.md, docs/views/, docs/missing.md]\ncommands:\n  test: go test ./...\n")
		cfg := filepath.Join(tmp, "factory.yml")

		var got briefJSON
		if err := json.Unmarshal([]byte(cliOK(t, dir, cfg, "--json", "brief", "T-1", "--step", "build")), &got); err != nil {
			t.Fatal(err)
		}
		if got.Bytes != len(got.Brief) || got.Bytes == 0 {
			t.Errorf("bytes %d, brief is %d bytes", got.Bytes, len(got.Brief))
		}

		// The parts tile the brief in order: each one is a slice of it.
		part := map[string]string{}
		off := 0
		for _, p := range got.Parts {
			if p.Bytes <= 0 || off+p.Bytes > len(got.Brief) {
				t.Fatalf("part %s: %d bytes at %d of %d", p.Name, p.Bytes, off, len(got.Brief))
			}
			part[p.Name] += got.Brief[off : off+p.Bytes] // the decisions heading and the Also cited line share a name
			off += p.Bytes
		}
		if off != len(got.Brief) {
			t.Errorf("the parts sum to %d bytes, the brief is %d", off, len(got.Brief))
		}
		for name, want := range map[string]string{
			"head":         "## Where the item stands",
			"step":         "## The step",
			"read_first":   "`docs/rules.md`",
			"commands":     "go test ./...",
			"item":         strings.TrimSpace(itemText),
			"plan":         strings.TrimSpace(planText),
			"items":        "T-2 (pending)",
			"decisions":    "## Decisions it cites",
			"decision D-1": strings.TrimSpace(decText),
		} {
			if name == "decisions" && !strings.Contains(part[name], "Also cited, not copied here: D-9") {
				t.Errorf("the decisions part lacks the Also cited line:\n%s", part[name])
			}
			s, ok := part[name]
			if !ok {
				t.Errorf("no part %q in %v", name, got.Parts)
				continue
			}
			if !strings.Contains(s, want) {
				t.Errorf("part %q lacks %q:\n%s", name, want, s)
			}
		}
		if strings.Contains(part["item"], planText) || strings.Contains(part["step"], "`docs/rules.md`") {
			t.Error("a part holds another part's text")
		}

		// Each file read first is sized at the item's ref; what is not a file is a note, not an error.
		if len(got.ReadFirst) != 3 {
			t.Fatalf("read_first %+v, want three paths", got.ReadFirst)
		}
		fi, err := os.Stat(filepath.Join(dir, "docs/rules.md"))
		if err != nil {
			t.Fatal(err)
		}
		if f := got.ReadFirst[0]; f.Path != "docs/rules.md" || f.Bytes == nil || *f.Bytes != fi.Size() {
			t.Errorf("docs/rules.md: %+v, want %d bytes", f, fi.Size())
		}
		for _, f := range got.ReadFirst[1:] {
			if f.Bytes != nil || !strings.Contains(f.Note, "not a file at") {
				t.Errorf("%s: bytes %v, note %q; want null and a note", f.Path, f.Bytes, f.Note)
			}
		}

		// The text output is the JSON's brief, byte for byte.
		if text := cliOK(t, dir, cfg, "brief", "T-1", "--step", "build"); text != got.Brief {
			t.Errorf("brief text differs from --json's brief")
		}
	})

	t.Run("a part the step does not read is absent, not zero", func(t *testing.T) {
		dir := clone(t, map[string]string{"docs/work-items/T-1.md": item("T-1", "pending")})
		tmp := t.TempDir()
		write(t, tmp, "factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n")
		var got briefJSON
		if err := json.Unmarshal([]byte(cliOK(t, dir, filepath.Join(tmp, "factory.yml"), "--json", "brief", "T-1")), &got); err != nil {
			t.Fatal(err)
		}
		readFirst := false
		for _, p := range got.Parts {
			readFirst = readFirst || p.Name == "read_first"
			if p.Name == "commands" || p.Name == "decisions" || p.Bytes == 0 {
				t.Errorf("part %+v, want it absent", p)
			}
		}
		// The step reads read_first, so the part is there and says it is empty (T-098).
		if !readFirst {
			t.Errorf("no read_first part in %+v", got.Parts)
		}
		if got.ReadFirst == nil || len(got.ReadFirst) != 0 {
			t.Errorf("read_first %v, want []", got.ReadFirst)
		}
	})
}
