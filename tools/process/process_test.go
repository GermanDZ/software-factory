package process

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// section returns the "## <n>. …" section of docs/process.md, whitespace
// folded to single spaces.
func section(t *testing.T, n string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "docs/process.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?ms)^## ` + regexp.QuoteMeta(n) + `\. .*?(^## |\z)`).Find(b)
	if m == nil {
		t.Fatalf("docs/process.md has no section %s", n)
	}
	return strings.Join(strings.Fields(string(m)), " ")
}

func TestProcessDoc(t *testing.T) {
	t.Parallel()
	t.Run("BUG-005 AC-2: process.md §8 says that before the build what a session learns goes into the item's plan, and the build moves it to gotchas.md", func(t *testing.T) {
		s := section(t, "8")
		for _, want := range []string{
			"Before the build, a session writes what it learned into the item's plan",
			"`## For the build session`",
			"the build session moves it to [`gotchas.md`](gotchas.md)",
			"`state.hasWork`",
		} {
			if !strings.Contains(s, want) {
				t.Errorf("§8 lacks %q:\n%s", want, s)
			}
		}
	})

	t.Run("T-022 AC-4: check.yml runs only on workflow_dispatch, and process.md §5 and §9 name factory/gate posted by factory pr from factory gate's record", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(root, ".github/workflows/check.yml"))
		if err != nil {
			t.Fatal(err)
		}
		var wf struct {
			On yaml.Node `yaml:"on"`
		}
		if err := yaml.Unmarshal(b, &wf); err != nil {
			t.Fatalf("check.yml: %v", err)
		}
		var triggers []string
		switch wf.On.Kind {
		case yaml.ScalarNode:
			triggers = []string{wf.On.Value}
		case yaml.SequenceNode:
			for _, n := range wf.On.Content {
				triggers = append(triggers, n.Value)
			}
		case yaml.MappingNode:
			for i := 0; i < len(wf.On.Content); i += 2 {
				triggers = append(triggers, wf.On.Content[i].Value)
			}
		}
		if len(triggers) != 1 || triggers[0] != "workflow_dispatch" {
			t.Errorf("check.yml runs on %v, want only workflow_dispatch", triggers)
		}
		for _, n := range []string{"5", "9"} {
			s := section(t, n)
			for _, want := range []string{"`factory/gate`", "`factory pr`", "`factory gate`"} {
				if !strings.Contains(s, want) {
					t.Errorf("§%s lacks %s:\n%s", n, want, s)
				}
			}
		}
	})
}
