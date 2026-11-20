package prtest

import (
	"strings"
	"testing"
)

// factory pr's Verify section (T-048, D-123 §4, §5): the build's ## Verify
// from ship-notes at the head, between Smoke and Tests judge.

const verifyDir = ".claude/skills/verify"

func TestPRVerify(t *testing.T) {
	t.Parallel()
	t.Run("T-048 AC-3: factory pr puts ship-notes' ## Verify between Smoke and Tests judge, reads not run or none declared without one, and drafts with a Not checked line on fail or not run only", func(t *testing.T) {
		notes := func(verify string) string {
			n := "## Summary\n\nNOTES-MARKER\n\n"
			if verify != "" {
				n += "## Verify\n\n" + verify + "\n\n"
			}
			return n + "## Not checked\n\n- the colour of the button\n"
		}
		for _, c := range []struct {
			name, adapter, verify, section, line string
			draft                                bool
		}{
			{"a pass", "verify: " + verifyDir + "\n", "result: pass\nDrove the sign-in page; saw VERIFY-PASS-MARKER.", "VERIFY-PASS-MARKER", "", false},
			{"a fail", "verify: " + verifyDir + "\n", "Result: FAIL\nDrove the map; saw VERIFY-FAIL-MARKER.", "VERIFY-FAIL-MARKER", "- The verify skill `" + verifyDir + "`: fail (see Verify)", true},
			{"no result line", "verify: " + verifyDir + "\n", "Drove the map; saw VERIFY-NONE-MARKER.", "verify: no result line", "- The verify skill `" + verifyDir + "`: no result line (see Verify)", true},
			{"not run", "verify: " + verifyDir + "\n", "", "verify: not run", "- The verify skill `" + verifyDir + "`: not run", true},
			{"none declared", "", "", "verify: none declared", "", false},
		} {
			t.Run(c.name, func(t *testing.T) {
				var onMain map[string]string
				if c.adapter != "" {
					onMain = map[string]string{verifyDir + "/SKILL.md": "drive it\n"}
				}
				w, _, branch := shipPRRepoFiles(t, "true", c.adapter, onMain, map[string]string{"docs/work-items/T-1/ship-notes.md": notes(c.verify)})
				env, logFile, bodyFile := shipGH(t)
				out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
				if code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				calls := shipRead(t, logFile)
				if !strings.Contains(calls, "pr create --head "+branch) {
					t.Fatalf("the pull request was not opened:\n%s", calls)
				}
				if strings.Contains(calls, "--draft") != c.draft {
					t.Errorf("draft is %v, want %v:\n%s", !c.draft, c.draft, calls)
				}
				body := shipRead(t, bodyFile)
				dec, smoke, verify, tests, nc := strings.Index(body, "## Decisions"), strings.Index(body, "\n## Smoke\n"), strings.Index(body, "\n## Verify\n"), strings.Index(body, "\n## Tests judge\n"), strings.Index(body, "\n## Not checked\n")
				if dec < 0 || smoke < dec || verify < smoke || tests < verify || nc < tests {
					t.Fatalf("the body's sections are not Decisions, Smoke, Verify, Tests judge, Not checked in order (%d %d %d %d %d):\n%s", dec, smoke, verify, tests, nc, body)
				}
				if n := strings.Count(body, "## Verify"); n != 1 {
					t.Errorf("the body has %d Verify headings, want 1:\n%s", n, body)
				}
				if !strings.Contains(body[:dec], "NOTES-MARKER") {
					t.Errorf("the rest of ship-notes is not copied above Decisions:\n%s", body)
				}
				sec := body[verify:tests]
				if !strings.Contains(sec, c.section) {
					t.Errorf("the Verify section lacks %q:\n%s", c.section, sec)
				}
				if c.verify != "" && strings.Contains(body[:verify], "Drove the") {
					t.Errorf("the verify text is printed outside its section too:\n%s", body)
				}
				notChecked := body[nc:]
				if c.line != "" && !strings.Contains(notChecked, c.line) {
					t.Errorf("Not checked lacks %q:\n%s", c.line, notChecked)
				}
				if c.line == "" && strings.Contains(notChecked, "verify skill") {
					t.Errorf("Not checked names the verify:\n%s", notChecked)
				}
			})
		}
	})
	t.Run("a repeated ## Verify section is printed once, and the last one is the result", func(t *testing.T) {
		n := "## Summary\n\nNOTES-MARKER\n\n## Verify\n\nresult: fail\nOLD-RUN\n\n## Verify\n\nresult: pass\nNEW-RUN\n"
		w, _, _ := shipPRRepoFiles(t, "true", "verify: "+verifyDir+"\n", map[string]string{verifyDir + "/SKILL.md": "drive it\n"}, map[string]string{"docs/work-items/T-1/ship-notes.md": n})
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		if strings.Count(body, "## Verify") != 1 || strings.Contains(body, "OLD-RUN") || !strings.Contains(body, "NEW-RUN") {
			t.Errorf("want one Verify section holding the last run:\n%s", body)
		}
		if strings.Contains(shipRead(t, logFile), "--draft") {
			t.Errorf("the last run passed, yet the pull request is a draft")
		}
	})

	t.Run("a verify: whose SKILL.md is not on the base is said under Verify and Not checked, and is not a draft", func(t *testing.T) {
		w, _, _ := shipPRRepoFiles(t, "true", "verify: "+verifyDir+"\n", nil, map[string]string{verifyDir + "/SKILL.md": "only on the branch\n"})
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		want := "`" + verifyDir + "/SKILL.md` is not at origin/main"
		sec := body[strings.Index(body, "\n## Verify\n"):strings.Index(body, "\n## Tests judge\n")]
		if !strings.Contains(sec, want) || !strings.Contains(body[strings.Index(body, "\n## Not checked\n"):], want) {
			t.Errorf("Verify and Not checked do not say %q:\n%s", want, body)
		}
		if strings.Contains(shipRead(t, logFile), "--draft") {
			t.Errorf("a verify the build was never given made the pull request a draft")
		}
	})
}
