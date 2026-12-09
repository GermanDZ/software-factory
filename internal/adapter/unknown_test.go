package adapter

import (
	"slices"
	"testing"
)

func TestUnknownKeys(t *testing.T) {
	t.Parallel()
	t.Run("BUG-038 AC-3: unknown keys are named dotted with their line, inside structs, pointers and maps of structs, and never inside a field that reads its own node", func(t *testing.T) {
		t.Parallel()
		src := "test_glob: [x]\n" +
			"session:\n  retrys: 2\n  timeout: 1h\n" +
			"models:\n  build:\n    modle: opus\n" +
			"product:\n  dir: p\n  dirr: q\n" +
			"read_first:\n  build: [a.md]\n" +
			"budget:\n  daily_usd: 1\n" +
			"forge: none\n"
		a, err := Parse([]byte(src), "f.yml")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"test_glob (line 1)", "session.retrys (line 3)", "models.build.modle (line 7)", "product.dirr (line 10)"}
		if !slices.Equal(a.Unknown, want) {
			t.Errorf("Unknown = %q, want %q", a.Unknown, want)
		}
	})
	t.Run("BUG-038 AC-4: items_dir and decisions come back cleaned", func(t *testing.T) {
		t.Parallel()
		a, err := Parse([]byte("items_dir: ./docs/items/\ndecisions: docs/decisions/\n"), "f.yml")
		if err != nil {
			t.Fatal(err)
		}
		if a.ItemsDir != "docs/items" || a.Decisions != "docs/decisions" || a.Unknown != nil {
			t.Errorf("items_dir %q, decisions %q, unknown %q", a.ItemsDir, a.Decisions, a.Unknown)
		}
	})
	t.Run("BUG-038 AC-4: decisions: . stays the repository's root, as before the cleaning", func(t *testing.T) {
		t.Parallel()
		a, err := Parse([]byte("decisions: ./\n"), "f.yml")
		if err != nil {
			t.Fatal(err)
		}
		if a.Decisions != "." {
			t.Errorf("decisions %q, want .", a.Decisions)
		}
	})
	t.Run("BUG-038 AC-3: a YAML merge key is not an unknown key", func(t *testing.T) {
		t.Parallel()
		a, err := Parse([]byte("x-common: &c {model: opus}\nmodels:\n  build:\n    <<: *c\n    effort: high\n"), "f.yml")
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"x-common (line 1)"}; !slices.Equal(a.Unknown, want) {
			t.Errorf("Unknown = %q, want %q", a.Unknown, want)
		}
		if a.Models["build"].Model != "opus" {
			t.Errorf("the merge key was not read: %+v", a.Models)
		}
	})
}
