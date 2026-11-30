package prtest

import (
	"strings"
	"testing"
)

// factory pr and the repository's pull request template (BUG-023, BUG-025):
// the ship session fills the template in ship-notes.md, and pr puts the notes
// in its place when they hold every ## heading of it; notes holding some of
// them get the sections they lack, and notes holding none get the template
// before them; either way Not checked says it was not filled.

const riskTemplate = `## Summary

<!-- What this pull request changes. -->

## Risk classification

- [ ] Low risk
- [ ] High risk

Any change in db/migrate is high risk.

## Owed checks

<!-- The checks a person owes after the merge, one bullet each. -->
`

const filledNotes = `## Summary

NOTES-MARKER

## Risk classification

- [ ] Low risk
- [x] High risk

## Owed checks

- OWED-MARKER: the sign-in screen at phone width

## Not checked

- the colour of the button
`

var templateHeadings = []string{"## Summary", "## Risk classification", "## Owed checks"}

// notCheckedOf is the body's Not checked section.
func notCheckedOf(t *testing.T, body string) string {
	t.Helper()
	_, after, ok := strings.Cut(body, "\n## Not checked\n")
	if !ok {
		t.Fatalf("the body has no Not checked section:\n%s", body)
	}
	return after
}

// countLines is how many lines of s read exactly line.
func countLines(s, line string) int {
	n := 0
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimRight(l, " \t\r") == line {
			n++
		}
	}
	return n
}

func TestPRTemplateFilled(t *testing.T) {
	t.Parallel()
	t.Run("BUG-023 AC-1: factory pr puts ship-notes filled from the template in the template's place, each heading once with the risk box ticked, to the forge and to shipped.md", func(t *testing.T) {
		check := func(t *testing.T, where, body string) {
			t.Helper()
			for _, h := range templateHeadings {
				if n := countLines(body, h); n != 1 {
					t.Errorf("%s holds %q %d times, want once:\n%s", where, h, n, body)
				}
			}
			if countLines(body, "- [x] High risk") != 1 {
				t.Errorf("%s does not hold the ticked High risk box:\n%s", where, body)
			}
			if countLines(body, "- [ ] High risk") != 0 {
				t.Errorf("%s still holds the template's unticked High risk box:\n%s", where, body)
			}
			for _, want := range []string{"NOTES-MARKER", "OWED-MARKER", "## Evidence", "the colour of the button"} {
				if !strings.Contains(body, want) {
					t.Errorf("%s lacks %q:\n%s", where, want, body)
				}
			}
			if strings.Contains(body, "<!-- The checks a person owes") || strings.Contains(notCheckedOf(t, body), "pull request template") {
				t.Errorf("%s carries the unfilled template or calls it unfilled:\n%s", where, body)
			}
		}
		files := map[string]string{".github/pull_request_template.md": riskTemplate, "docs/work-items/T-1/ship-notes.md": filledNotes}

		w, _, _ := shipPRRepoFiles(t, "true", "", nil, files)
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		check(t, "the forge's body", shipRead(t, bodyFile))

		w, _, branch := shipPRRepoFiles(t, "true", "forge: none\n", nil, files)
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr (forge none) exited %d:\n%s%s", code, out, errs)
		}
		check(t, "shipped.md", claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md"))
	})
}

func TestPRTemplateUnfilled(t *testing.T) {
	t.Parallel()
	t.Run("BUG-023 AC-2: factory pr keeps the template and names it unfilled under Not checked, with the headings ship-notes lacks; with no template, no such line", func(t *testing.T) {
		const line = "- The pull request template (`.github/pull_request_template.md`): not filled in by the ship session; ship-notes.md lacks "
		for _, c := range []struct {
			name, notes     string
			remove          []string
			missing, presnt []string
			whole           bool // the whole template, else only the sections the notes lack (BUG-025)
		}{
			{"notes lacking one heading", strings.Replace(filledNotes, "## Owed checks\n\n- OWED-MARKER: the sign-in screen at phone width\n\n", "", 1), nil,
				[]string{"`## Owed checks`"}, []string{"`## Summary`", "`## Risk classification`"}, false},
			{"notes lacking two headings", "## Summary\n\nNOTES-MARKER\n\n## Not checked\n\n- the colour of the button\n", nil,
				[]string{"`## Risk classification`", "`## Owed checks`"}, []string{"`## Summary`"}, false},
			{"notes holding none of its headings", "## Overview\n\nNOTES-MARKER\n\n## Not checked\n\n- the colour of the button\n", nil,
				[]string{"`## Summary`", "`## Risk classification`", "`## Owed checks`"}, nil, true},
			{"no ship-notes", filledNotes, []string{"docs/work-items/T-1/ship-notes.md"},
				[]string{"`## Summary`", "`## Risk classification`", "`## Owed checks`"}, nil, true},
		} {
			t.Run(c.name, func(t *testing.T) {
				w, wt, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{".github/pull_request_template.md": riskTemplate, "docs/work-items/T-1/ship-notes.md": c.notes})
				for _, p := range c.remove {
					toolsGit(t, wt, "rm", "-q", p)
					toolsGit(t, wt, "commit", "-qm", "docs(T-1): no notes")
				}
				env, _, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				body := shipRead(t, bodyFile)
				if !strings.Contains(body, "<!-- The checks a person owes after the merge, one bullet each. -->") {
					t.Errorf("the body does not carry the template's unfilled section:\n%s", body)
				}
				if c.whole != strings.Contains(body, strings.TrimRight(riskTemplate, "\n")) {
					t.Errorf("the body carries the whole template: %v, want %v:\n%s", !c.whole, c.whole, body)
				}
				if !c.whole {
					for _, h := range templateHeadings {
						if n := countLines(body, h); n != 1 {
							t.Errorf("the body holds %q %d times, want once:\n%s", h, n, body)
						}
					}
				}
				var got string
				for _, l := range strings.Split(notCheckedOf(t, body), "\n") {
					if strings.HasPrefix(l, line) {
						got = l
					}
				}
				if got == "" {
					t.Fatalf("Not checked has no line naming the template unfilled:\n%s", body)
				}
				for _, h := range c.missing {
					if !strings.Contains(got, h) {
						t.Errorf("the line does not name %s as missing: %s", h, got)
					}
				}
				for _, h := range c.presnt {
					if strings.Contains(got, h) {
						t.Errorf("the line names %s, which the notes hold: %s", h, got)
					}
				}
			})
		}
		t.Run("notes quoting the template in a fence", func(t *testing.T) {
			notes := "## Summary\n\nNOTES-MARKER\n\n```markdown\n" + riskTemplate + "```\n\n## Not checked\n\n- the colour of the button\n"
			w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{".github/pull_request_template.md": riskTemplate, "docs/work-items/T-1/ship-notes.md": notes})
			env, _, bodyFile := shipGH(t)
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			nc := notCheckedOf(t, shipRead(t, bodyFile))
			if !strings.Contains(nc, line) || !strings.Contains(nc, "`## Risk classification`") || strings.Contains(nc, "`## Summary`") {
				t.Errorf("a heading quoted in a fence counted as filled:\n%s", nc)
			}
		})
		t.Run("no template", func(t *testing.T) {
			w, wt, _ := shipPRRepoFiles(t, "true", "", nil, nil)
			toolsGit(t, wt, "rm", "-q", ".github/pull_request_template.md")
			toolsGit(t, wt, "commit", "-qm", "no template")
			env, _, bodyFile := shipGH(t)
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			body := shipRead(t, bodyFile)
			if strings.Contains(body, "pull request template") || strings.Contains(body, "TEMPLATE-MARKER") {
				t.Errorf("a branch with no template names one:\n%s", body)
			}
			if !strings.Contains(body, "NOTES-MARKER") {
				t.Errorf("the notes are missing:\n%s", body)
			}
		})
	})
}

func TestPRTemplateOwnSections(t *testing.T) {
	t.Parallel()
	t.Run("BUG-023 AC-1: a template's sections pr writes itself, a heading's case and spacing, and its comments and fences do not make filled notes read unfilled", func(t *testing.T) {
		tmpl := "Read CONTRIBUTING first.\n\n## Risk Classification\n\n- [ ] Low risk\n- [ ] High risk\n\n<!--\n## Example\n-->\n\n~~~\n## Quoted\n~~~\n\n## Verify\n\nHow did you verify it?\n\n## Not checked\n"
		notes := "##  risk classification\n\n- [x] High risk\n\n## Not checked\n\n- the colour of the button\n"
		w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{".github/pull_request_template.md": tmpl, "docs/work-items/T-1/ship-notes.md": notes})
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		if strings.Contains(body, "- [ ] High risk") || strings.Contains(notCheckedOf(t, body), "pull request template") {
			t.Errorf("filled notes read as unfilled:\n%s", body)
		}
		for _, h := range []string{"## Verify", "## Not checked"} {
			if n := countLines(body, h); n != 1 {
				t.Errorf("the body holds %q %d times, want once:\n%s", h, n, body)
			}
		}
	})
}

const partialTemplate = `## Risk classification

- [ ] Low risk
- [ ] High risk

## Special requirement for high-risk PRs

SPECIAL-MARKER: deploy to staging first.

- [ ] Staging checked

## Owed checks

<!-- The checks a person owes after the merge, one bullet each. -->
`

const partialNotes = `Summary of the change.

## Risk classification

- [x] Low risk
- [ ] High risk

## Owed checks

- OWED-MARKER: the sign-in screen at phone width

## Not checked

- the colour of the button
`

func TestPRTemplatePartlyFilled(t *testing.T) {
	t.Parallel()
	t.Run("BUG-025 AC-1: factory pr adds only the template's sections ship-notes lacks, each heading once, and names the missing heading under Not checked, to the forge and to shipped.md", func(t *testing.T) {
		const special = "## Special requirement for high-risk PRs\n\nSPECIAL-MARKER: deploy to staging first.\n\n- [ ] Staging checked\n"
		check := func(t *testing.T, where, body string) {
			t.Helper()
			for _, h := range []string{"## Risk classification", "## Special requirement for high-risk PRs", "## Owed checks"} {
				if n := countLines(body, h); n != 1 {
					t.Errorf("%s holds %q %d times, want once:\n%s", where, h, n, body)
				}
			}
			if countLines(body, "- [x] Low risk") != 1 || countLines(body, "- [ ] Low risk") != 0 {
				t.Errorf("%s does not hold the ticked Low risk box alone:\n%s", where, body)
			}
			if strings.Count(body, special) != 1 {
				t.Errorf("%s does not hold the template's missing section once as written:\n%s", where, body)
			}
			if strings.Contains(body, "<!-- The checks a person owes") {
				t.Errorf("%s carries the template's unfilled Owed checks:\n%s", where, body)
			}
			if i, j := strings.Index(body, "OWED-MARKER"), strings.Index(body, "SPECIAL-MARKER"); i < 0 || j < i || j > strings.Index(body, "\n## Decisions\n") {
				t.Errorf("%s does not put the missing section after the notes and before Decisions:\n%s", where, body)
			}
			nc := notCheckedOf(t, body)
			if !strings.Contains(nc, "- The pull request template (`.github/pull_request_template.md`): not filled in by the ship session; ship-notes.md lacks `## Special requirement for high-risk PRs`") {
				t.Errorf("%s's Not checked does not name the missing heading:\n%s", where, nc)
			}
			if strings.Contains(nc, "`## Risk classification`") || strings.Contains(nc, "`## Owed checks`") || !strings.Contains(nc, "the colour of the button") {
				t.Errorf("%s's Not checked is wrong:\n%s", where, nc)
			}
		}
		files := map[string]string{".github/pull_request_template.md": partialTemplate, "docs/work-items/T-1/ship-notes.md": partialNotes}

		w, _, _ := shipPRRepoFiles(t, "true", "", nil, files)
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		check(t, "the forge's body", shipRead(t, bodyFile))

		w, _, branch := shipPRRepoFiles(t, "true", "forge: none\n", nil, files)
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr (forge none) exited %d:\n%s%s", code, out, errs)
		}
		check(t, "shipped.md", claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md"))
	})
}
