package steps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fencedHeadings returns the "## " lines found inside fenced blocks of text.
func fencedHeadings(text string) map[string]bool {
	out := map[string]bool{}
	in := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			in = !in
			continue
		}
		if in && strings.HasPrefix(line, "## ") {
			out[strings.TrimSpace(line)] = true
		}
	}
	return out
}

func TestOwnerPersonAsk(t *testing.T) {
	t.Parallel()
	t.Run("T-091 AC-1: the owner judge step asks every person verdict, a decision's and an item's, for Doing, Options, Recommendation and Blocked beside Reasons in its verdict template", func(t *testing.T) {
		s, err := Get("sf-judge-owner")
		if err != nil {
			t.Fatal(err)
		}
		texts := map[string]string{}
		for name, c := range map[string]Ctx{
			"brief": {ID: "D-9", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions", Forge: "github", BaseBranch: "main",
				Cmd: func(n string) string { return "`make " + n + "`" }, Tool: func(n string, args ...string) string { return factoryTool(n, "D-9", args) }},
			"skill": SkillCtx,
		} {
			body, err := s.Render(c)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			texts[name] = body
		}
		file, err := os.ReadFile(filepath.Join("..", "skills", s.Skill, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		texts["skills/"+s.Skill+"/SKILL.md"] = string(file)
		for name, text := range texts {
			decision, item, ok := strings.Cut(text, "\n## An item\n")
			if !ok {
				t.Fatalf("the step's %s has no \"## An item\" section", name)
			}
			for half, part := range map[string]string{"decision": decision, "item": item} {
				got := fencedHeadings(part)
				for _, h := range []string{"## Reasons", "## Doing", "## Options", "## Recommendation", "## Blocked"} {
					if !got[h] {
						t.Errorf("the step's %s: the %s's verdict template lacks %q (found %v)", name, half, h, got)
					}
				}
			}
			for _, want := range []string{"what the work was doing", "one line each", "would pick", "stays blocked"} {
				if !strings.Contains(strings.Join(strings.Fields(text), " "), want) {
					t.Errorf("the step's %s does not say %q", name, want)
				}
			}
		}
	})
}
