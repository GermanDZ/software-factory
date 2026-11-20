package statustest

import (
	"strings"
	"testing"
)

// The verify skill an adapter names (T-048), through the binary on a
// fixture clone: the base holds .claude/skills/verify/SKILL.md, T-1's
// branch adds .claude/skills/other/SKILL.md, which the base lacks. Helpers
// are verify*.

const verifyPath = ".claude/skills/verify"

// verifyRepo is cliRepo with a verify skill on the base and one only on
// T-1's branch.
func verifyRepo(t *testing.T) string {
	t.Helper()
	dir, _ := cliRepo(t, map[string]string{
		verifyPath + "/SKILL.md": "---\nname: verify\n---\n\nBoot the app and drive it.\n",
	})
	sh(t, dir, "git", "switch", "-q", cliClaim)
	write(t, dir, ".claude/skills/other/SKILL.md", "---\nname: other\n---\n\nOnly on the branch.\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "work on T-1")
	sh(t, dir, "git", "push", "-q", "origin", cliClaim)
	sh(t, dir, "git", "switch", "-q", "main")
	return dir
}

// verifyParagraphs are the paragraphs of with that without lacks.
func verifyParagraphs(with, without string) []string {
	var out []string
	for _, p := range strings.Split(with, "\n\n") {
		if !strings.Contains(without, p) {
			out = append(out, p)
		}
	}
	return out
}

func TestVerifyBriefs(t *testing.T) {
	t.Parallel()
	dir := verifyRepo(t)
	declared := rulesConfig(t, "verify: "+verifyPath+"\n")
	none := rulesConfig(t, "")
	missing := rulesConfig(t, "verify: .claude/skills/other\n")

	t.Run("T-048 AC-1: the build's brief names the verify skill and says to run it before the last commit and write what it drove, what it saw and pass or fail under ## Verify in ship-notes", func(t *testing.T) {
		text, _, errs := rulesBrief(t, dir, declared, "build")
		if errs != "" {
			t.Errorf("stderr: %s", errs)
		}
		base, _, _ := rulesBrief(t, dir, none, "build")
		added := strings.Join(strings.Fields(strings.Join(verifyParagraphs(text, base), " ")), " ")
		for _, want := range []string{
			"`" + verifyPath + "/SKILL.md`",
			"Before your last commit",
			"`git show origin/main:" + verifyPath + "/SKILL.md`",
			"under `## Verify` in docs/work-items/T-1/ship-notes.md",
			"what it drove", "what it saw",
			"`result: pass` or `result: fail`",
		} {
			if !strings.Contains(added, want) {
				t.Errorf("the build's verify text lacks %q:\n%s", want, added)
			}
		}
	})

	t.Run("T-048 AC-2: the tests judge's brief names the same skill, asks for a verify row in the Criteria table, and makes a failing verify a finding unless the plan or item says why", func(t *testing.T) {
		text, _, errs := rulesBrief(t, dir, declared, "judge-tests")
		if errs != "" {
			t.Errorf("stderr: %s", errs)
		}
		base, _, _ := rulesBrief(t, dir, none, "judge-tests")
		added := strings.Join(strings.Fields(strings.Join(verifyParagraphs(text, base), " ")), " ")
		for _, want := range []string{
			"`" + verifyPath + "/SKILL.md`",
			"a `verify` row of the Criteria table",
			"`git show origin/main:" + verifyPath + "/SKILL.md`",
			"A failing verify is a finding unless the plan or the item says why it fails.",
			"docs/work-items/T-1/ship-notes.md",
		} {
			if !strings.Contains(added, want) {
				t.Errorf("the judge's verify text lacks %q:\n%s", want, added)
			}
		}
	})

	t.Run("T-048 AC-4: a verify: whose SKILL.md is not on the base prints one note naming the path and the brief names no verify skill", func(t *testing.T) {
		for _, step := range []string{"build", "judge-tests"} {
			text, _, errs := rulesBrief(t, dir, missing, step)
			var notes []string
			for _, l := range strings.Split(strings.TrimSpace(errs), "\n") {
				if strings.HasPrefix(l, "factory:") {
					notes = append(notes, l)
				}
			}
			if len(notes) != 1 || !strings.HasPrefix(notes[0], "factory: verify:") || !strings.Contains(notes[0], ".claude/skills/other/SKILL.md") {
				t.Errorf("--step %s: notes %q, want one factory: verify: note naming .claude/skills/other/SKILL.md", step, notes)
			}
			if strings.Contains(text, ".claude/skills/other") || strings.Contains(text, "verify skill") || strings.Contains(text, "## Verify") {
				t.Errorf("--step %s names a verify skill the base lacks:\n%s", step, text)
			}
		}
	})

	t.Run("T-048 AC-5: with no verify: the build's and the tests judge's briefs print what they print without the feature, and the verify text is the only difference from a declaring adapter", func(t *testing.T) {
		for _, step := range []string{"build", "judge-tests"} {
			textNone, partsNone, errsNone := rulesBrief(t, dir, none, step)
			textMissing, partsMissing, _ := rulesBrief(t, dir, missing, step)
			textDecl, partsDecl, _ := rulesBrief(t, dir, declared, step)
			if errsNone != "" {
				t.Errorf("--step %s with no verify: printed on stderr: %q", step, errsNone)
			}
			if strings.Contains(textNone, "verify skill") || strings.Contains(textNone, "## Verify") || strings.Contains(textNone, "`verify` row") {
				t.Errorf("--step %s with no verify: speaks of verify:\n%s", step, textNone)
			}
			if textNone != textMissing || strings.Join(partsNone, ",") != strings.Join(partsMissing, ",") {
				t.Errorf("--step %s: no verify: and an unusable verify: differ", step)
			}
			if strings.Join(partsNone, ",") != strings.Join(partsDecl, ",") {
				t.Errorf("--step %s: parts differ: %v vs %v", step, partsNone, partsDecl)
			}
			added := verifyParagraphs(textDecl, textNone)
			if len(added) == 0 {
				t.Fatalf("--step %s: the declaring brief adds nothing", step)
			}
			for _, p := range added {
				if !strings.Contains(p, verifyPath) && !strings.Contains(strings.ToLower(p), "verify") {
					t.Errorf("--step %s: a paragraph other than the verify text differs:\n%s", step, p)
				}
			}
			for _, p := range strings.Split(textNone, "\n\n") {
				if !strings.Contains(textDecl, p) {
					t.Errorf("--step %s: the declaring brief drops a paragraph:\n%s", step, p)
				}
			}
		}
	})
}
