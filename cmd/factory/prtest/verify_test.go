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
				w, _, branch := shipPRRepoFiles(t, "true", c.adapter, nil, map[string]string{"docs/work-items/T-1/ship-notes.md": notes(c.verify)})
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
}
