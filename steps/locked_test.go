package steps

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestARunnerBriefRunsNoForgeCommand(t *testing.T) {
	t.Run("T-041 AC-4: every step's runner text names no git push, gh, factory claim, factory gate or factory pr for the session to run, says the runner pushes where it used to push, and the skill keeps the push", func(t *testing.T) {
		bad := regexp.MustCompile("git push|(?m)^\\s*gh |`gh |factory claim|factory gate|factory pr\\b")
		for _, forge := range []string{"github", "none"} {
			for _, merge := range []string{"self", "owner"} {
				c := Ctx{ID: "T-7", Base: "origin/main", Items: "docs/work-items", Decisions: "docs/decisions", BaseBranch: "main",
					Cmd: func(n string) string { return "`make " + n + "`" }, Merge: "", Forge: forge, MergeBy: merge, Input: "brief.md", Runner: true}
				for _, name := range []string{"plan", "build", "ship", "judge-spec", "revise-item", "judge-questions", "judge-tests", "judge-owner", "judge-merge", "merge", "item", "retro", "study", "inception"} {
					st, err := Get(name)
					if err != nil {
						t.Fatal(err)
					}
					text, err := st.Render(c)
					if err != nil {
						t.Fatalf("%s: %v", name, err)
					}
					if m := bad.FindString(text); m != "" && !(name == "inception" && m == "factory gate") { // inception describes the adapter the gate tool reads
						t.Errorf("%s (forge %s, merge %s) tells the session %q:\n%s", name, forge, merge, m, text)
					}
					if slicesHas([]string{"plan", "revise-item", "judge-spec", "judge-questions", "judge-tests", "judge-owner", "judge-merge", "item", "retro", "study", "inception"}, name) && !strings.Contains(text, "the runner push") {
						t.Errorf("%s does not say the runner pushes", name)
					}
				}
			}
		}
		for _, name := range []string{"sf-item", "sf-ship", "sf-plan", "sf-judge-owner"} {
			b, err := os.ReadFile("../skills/" + name + "/SKILL.md")
			if err != nil {
				t.Fatal(err)
			}
			if !regexp.MustCompile("git push|and push|factory pr").Match(b) {
				t.Errorf("the %s skill no longer names the push", name)
			}
		}
	})
}

func slicesHas(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
