package adapter

import (
	"slices"
	"strings"
	"testing"
)

func TestBookkeeping(t *testing.T) {
	t.Parallel()

	t.Run("each refused entry is named with the rule it breaks, against the defaulted items_dir", func(t *testing.T) {
		for _, c := range []struct{ yaml, entry, rule string }{
			{`bookkeeping: [""]`, `""`, "names the whole repository"},
			{`bookkeeping: [.]`, `"."`, "names the whole repository"},
			{`bookkeeping: [./]`, `"./"`, "names the whole repository"},
			{`bookkeeping: [/etc/x]`, `"/etc/x"`, "is absolute"},
			{`bookkeeping: [" docs/progress.md"]`, `" docs/progress.md"`, "has spaces around it"},
			{`bookkeeping: ["docs/progress.md "]`, `"docs/progress.md "`, "has spaces around it"},
			{`bookkeeping: [../x]`, `"../x"`, "holds .."},
			{`bookkeeping: [docs/../../x]`, `"docs/../../x"`, "holds .."},
			{`bookkeeping: [a/../b]`, `"a/../b"`, "holds .."},
			{`bookkeeping: [docs/work-items]`, `"docs/work-items"`, "lies under items_dir docs/work-items"},
			{`bookkeeping: [docs/work-items/x]`, `"docs/work-items/x"`, "lies under items_dir docs/work-items"},
			{"items_dir: items/\nbookkeeping: [items/T-1/x.md]", `"items/T-1/x.md"`, "lies under items_dir items"},
		} {
			_, err := Parse([]byte(c.yaml+"\n"), "factory.yml")
			if err == nil {
				t.Errorf("%s was not refused", c.yaml)
				continue
			}
			for _, want := range []string{"factory.yml", "bookkeeping entry " + c.entry, c.rule} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s: the error %q lacks %q", c.yaml, err, want)
				}
			}
		}
	})

	t.Run("a sibling of items_dir that shares its prefix is kept, cleaned", func(t *testing.T) {
		a, err := Parse([]byte("bookkeeping: [docs/work-items-old, ./docs/progress.md, gen/]\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"docs/work-items-old", "docs/progress.md", "gen"}; !slices.Equal(a.Bookkeeping, want) {
			t.Fatalf("bookkeeping is %q, want %q", a.Bookkeeping, want)
		}
	})

	t.Run("WorkPathspec excludes items_dir and each entry literally; with none it is the items_dir pathspec alone", func(t *testing.T) {
		a, err := Parse([]byte("commands: {}\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if got, want := a.WorkPathspec(), []string{"--", ".", ":(exclude)docs/work-items"}; !slices.Equal(got, want) {
			t.Fatalf("with no bookkeeping, WorkPathspec is %q, want %q", got, want)
		}
		a, err = Parse([]byte("bookkeeping: [docs/progress.md, \"gen/*\"]\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if got, want := a.WorkPathspec(), []string{"--", ".", ":(exclude)docs/work-items", ":(exclude,literal)docs/progress.md", ":(exclude,literal)gen/*"}; !slices.Equal(got, want) {
			t.Fatalf("WorkPathspec is %q, want %q", got, want)
		}
	})

	t.Run("an adapter built in code with raw entries reads them cleaned", func(t *testing.T) {
		a := &Adapter{Bookkeeping: []string{"gen/", "./docs/progress.md"}}
		a.Defaults()
		if !a.Bookkept("gen/x") || !a.Bookkept("docs/progress.md") {
			t.Errorf("raw entries %q do not cover their paths", a.Bookkeeping)
		}
		if got, want := a.WorkPathspec(), []string{"--", ".", ":(exclude)docs/work-items", ":(exclude,literal)gen", ":(exclude,literal)docs/progress.md"}; !slices.Equal(got, want) {
			t.Errorf("WorkPathspec is %q, want %q", got, want)
		}
	})

	t.Run("Bookkept says whether a path is an entry or under one", func(t *testing.T) {
		a, err := Parse([]byte("bookkeeping: [docs/progress.md, gen]\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		for p, want := range map[string]bool{"docs/progress.md": true, "gen/a/b": true, "gen": true, "generated/x": false, "docs/progress.md.bak": false, "docs/x": false} {
			if got := a.Bookkept(p); got != want {
				t.Errorf("Bookkept(%q) is %v, want %v", p, got, want)
			}
		}
	})
}
