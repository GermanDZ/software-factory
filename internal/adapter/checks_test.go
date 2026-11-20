package adapter

import (
	"slices"
	"strings"
	"testing"
)

func TestChecks(t *testing.T) {
	t.Parallel()

	t.Run("each refused checks entry is named with the rule it breaks", func(t *testing.T) {
		for _, c := range []struct{ yaml, entry, rule string }{
			{`checks: [""]`, `""`, "names the whole repository"},
			{`checks: [.]`, `"."`, "names the whole repository"},
			{`checks: [/etc/x]`, `"/etc/x"`, "is absolute"},
			{`checks: [" Makefile"]`, `" Makefile"`, "has spaces around it"},
			{`checks: [../x]`, `"../x"`, "holds .."},
			{`checks: [docs/../../x]`, `"docs/../../x"`, "holds .."},
			{`checks: [":(top)x"]`, `":(top)x"`, "pathspec magic"},
			{`checks: ["./:(exclude)foo"]`, `"./:(exclude)foo"`, "pathspec magic"},
			{`checks: ["*"]`, `"*"`, "matches the whole repository"},
			{`checks: ["*/x.go"]`, `"*/x.go"`, "matches the whole repository"},
			{`checks: ["**/judge-*.md"]`, `"**/judge-*.md"`, "holds **"},
			{`checks: ["steps/[a.md"]`, `"steps/[a.md"`, "is not a glob"},
		} {
			_, err := Parse([]byte(c.yaml+"\n"), "factory.yml")
			if err == nil {
				t.Errorf("%s was not refused", c.yaml)
				continue
			}
			for _, want := range []string{"factory.yml", "checks entry " + c.entry, c.rule} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s: the error %q lacks %q", c.yaml, err, want)
				}
			}
		}
	})

	t.Run("good entries are kept cleaned, a glob and items_dir included, and read as glob pathspecs", func(t *testing.T) {
		a, err := Parse([]byte("checks: [Makefile, tools/process/, \"steps/judge-*.md\", ./.claude/factory.yml, docs/work-items/x]\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"Makefile", "tools/process", "steps/judge-*.md", ".claude/factory.yml", "docs/work-items/x"}
		if !slices.Equal(a.Checks, want) {
			t.Fatalf("checks are %q, want %q", a.Checks, want)
		}
		spec := []string{"--", ":(glob)Makefile", ":(glob)tools/process", ":(glob)steps/judge-*.md", ":(glob).claude/factory.yml", ":(glob)docs/work-items/x"}
		if got := a.ChecksPathspec(); !slices.Equal(got, spec) {
			t.Fatalf("ChecksPathspec is %q, want %q", got, spec)
		}
	})

	t.Run("no checks give no pathspec", func(t *testing.T) {
		a, err := Parse([]byte("commands: {}\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if a.Checks != nil || a.ChecksPathspec() != nil {
			t.Fatalf("checks %q, pathspec %q: want none", a.Checks, a.ChecksPathspec())
		}
	})
}
