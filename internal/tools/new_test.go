package tools

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/steps"
)

func TestNewTemplates(t *testing.T) {
	t.Parallel()
	t.Run("the plan template holds every section the plan step names", func(t *testing.T) {
		st, err := steps.Get("plan")
		if err != nil {
			t.Fatal(err)
		}
		tpl, err := templates.ReadFile("templates/plan.md")
		if err != nil {
			t.Fatal(err)
		}
		secs := regexp.MustCompile("`## ([^`]+)`").FindAllStringSubmatch(st.Body, -1)
		if len(secs) == 0 {
			t.Fatal("steps/plan.md names no `## …` section")
		}
		for _, m := range secs {
			if !strings.Contains(string(tpl), "\n## "+m[1]+"\n") {
				t.Errorf("steps/plan.md names ## %s; internal/tools/templates/plan.md lacks it", m[1])
			}
		}
	})

	t.Run("the built-in item template is this repository's _TEMPLATE.md", func(t *testing.T) {
		want, err := os.ReadFile("../../docs/work-items/_TEMPLATE.md")
		if err != nil {
			t.Fatal(err)
		}
		got, err := templates.ReadFile("templates/item.md")
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Error("internal/tools/templates/item.md differs from docs/work-items/_TEMPLATE.md; copy it over")
		}
	})
}
