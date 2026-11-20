package statustest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The review rules a diff triggers (T-045), through the binary on a fixture
// clone: the base holds docs/review.md, and T-1's branch edits
// internal/state/state.go and the rules file itself. Helpers are rules*.

// rulesBase is the base's review file: R-1 to R-3 match
// internal/state/state.go, R-4 to R-6 do not, R-7 has no paths: line and
// R-8 no from: line.
const rulesBase = `# Review rules

### R-1 The base's check one

paths: internal/state/**
from: T-9

Check one in full.

### R-2 Check two

paths: **/state.go, cmd/**
from: D-1

### R-3 Check three

paths: ` + "`internal/*/state.go`" + `
from: #12

### R-4 Tests only

paths: internal/state/*_test.go
from: T-9

### R-5 Commands

paths: cmd/**
from: T-9

### R-6 The directory, not under it

paths: internal/state
from: T-9

### R-7 No trigger

from: T-9

internal/state/** is named here but not on a paths: line.

### R-8 No origin

paths: internal/state/**
`

// rulesBranch is the branch's copy: R-1's check edited, R-2 removed, R-9
// added, all of which the brief must not show.
const rulesBranch = `# Review rules

### R-1 The branch's softer check

paths: internal/state/**
from: T-9

### R-3 Check three

paths: internal/*/state.go
from: #12

### R-9 Added on the branch

paths: internal/state/**
from: T-1
`

// rulesRepo is cliRepo with the rules on the base, T-1's branch changing
// internal/state/state.go and docs/review.md, and a --config adapter naming
// review: docs/review.md.
func rulesRepo(t *testing.T) (dir, cfg string) {
	t.Helper()
	dir, _ = cliRepo(t, map[string]string{
		"docs/review.md":          rulesBase,
		"docs/other.md":           "### R-1 Elsewhere\n\npaths: nowhere/**\nfrom: T-9\n",
		"internal/state/state.go": "package state\n",
	})
	sh(t, dir, "git", "switch", "-q", cliClaim)
	write(t, dir, "internal/state/state.go", "package state\n\n// changed\n")
	write(t, dir, "docs/review.md", rulesBranch)
	sh(t, dir, "git", "commit", "-qam", "work on T-1")
	sh(t, dir, "git", "push", "-q", "origin", cliClaim)
	sh(t, dir, "git", "switch", "-q", "main")
	return dir, rulesConfig(t, "review: docs/review.md\n")
}

// rulesConfig is cliAdapter with more, as a --config file.
func rulesConfig(t *testing.T, more string) string {
	t.Helper()
	tmp := t.TempDir()
	write(t, tmp, "factory.yml", cliAdapter+more)
	return filepath.Join(tmp, "factory.yml")
}

// rulesBrief runs factory --json brief T-1 --step step and returns the
// brief, its parts' names and stderr; a non-zero exit fails the test.
func rulesBrief(t *testing.T, dir, cfg, step string) (text string, parts []string, stderr string) {
	t.Helper()
	out, errs, code := cliRun(t, dir, cfg, "--json", "brief", "T-1", "--step", step)
	if code != 0 {
		t.Fatalf("brief --step %s exited %d:\n%s%s", step, code, out, errs)
	}
	var b struct {
		Brief string `json:"brief"`
		Parts []struct {
			Name string `json:"name"`
		} `json:"parts"`
	}
	if err := json.Unmarshal([]byte(out), &b); err != nil {
		t.Fatalf("brief --json: %v\n%s", err, out)
	}
	for _, p := range b.Parts {
		parts = append(parts, p.Name)
	}
	return b.Brief, parts, errs
}

// rulesSection is the brief's review section, heading to the next "## ".
func rulesSection(t *testing.T, text string) string {
	t.Helper()
	if n := strings.Count(text, "\n## Review rules for this diff\n"); n != 1 {
		t.Fatalf("the brief has %d review rules headings, want 1:\n%s", n, text)
	}
	_, sec, _ := strings.Cut(text, "\n## Review rules for this diff\n")
	sec, _, _ = strings.Cut(sec, "\n## The step\n")
	return sec
}

func TestReviewRulesMatched(t *testing.T) {
	t.Parallel()
	dir, cfg := rulesRepo(t)
	text, parts, _ := rulesBrief(t, dir, cfg, "judge-tests")
	sec := rulesSection(t, text)

	t.Run("T-045 AC-1: factory brief --step judge-tests prints under Review rules for this diff every entry whose globs match a changed path and no other", func(t *testing.T) {
		for _, want := range []string{"### R-1 ", "### R-2 ", "### R-3 ", "Check one in full."} {
			if !strings.Contains(sec, want) {
				t.Errorf("the section lacks %q:\n%s", want, sec)
			}
		}
		for _, not := range []string{"R-4", "R-5", "R-6", "R-7", "R-8"} {
			if strings.Contains(sec, "### "+not+" ") {
				t.Errorf("the section holds %s, which matches no changed path or is unreadable:\n%s", not, sec)
			}
		}
		if !slices.Contains(parts, "review") {
			t.Errorf("the brief's parts lack review: %v", parts)
		}
	})

	t.Run("T-045 AC-2: the rules are read from the base: the branch's added, removed and edited entries do not reach the brief", func(t *testing.T) {
		for _, want := range []string{"### R-1 The base's check one", "### R-2 Check two"} {
			if !strings.Contains(sec, want) {
				t.Errorf("the section lacks the base's %q:\n%s", want, sec)
			}
		}
		for _, not := range []string{"R-9", "Added on the branch", "softer"} {
			if strings.Contains(sec, not) {
				t.Errorf("the section holds the branch's %q:\n%s", not, sec)
			}
		}
	})
}

func TestReviewRulesSkipped(t *testing.T) {
	t.Parallel()
	t.Run("T-045 AC-4: an entry with no paths: or no from: line is left out and named in one note; the brief still prints and exits 0", func(t *testing.T) {
		dir, cfg := rulesRepo(t)
		out, errs, code := cliRun(t, dir, cfg, "brief", "T-1", "--step", "judge-tests")
		if code != 0 {
			t.Fatalf("brief exited %d:\n%s", code, errs)
		}
		if !strings.Contains(out, "# sf-judge-tests T-1:") || !strings.Contains(out, "\n## The step\n") {
			t.Errorf("stdout is not the brief:\n%s", out)
		}
		sec := rulesSection(t, out)
		for _, not := range []string{"### R-7 ", "### R-8 "} {
			if strings.Contains(sec, not) {
				t.Errorf("the section holds the unreadable %q:\n%s", not, sec)
			}
		}
		var notes []string
		for _, l := range strings.Split(strings.TrimSpace(errs), "\n") {
			if strings.HasPrefix(l, "factory: review rules:") {
				notes = append(notes, l)
			}
		}
		if len(notes) != 1 {
			t.Fatalf("stderr has %d review rules notes, want 1:\n%s", len(notes), errs)
		}
		for _, want := range []string{"R-7: no paths: line", "R-8: no from: line"} {
			if !strings.Contains(notes[0], want) {
				t.Errorf("the note lacks %q: %s", want, notes[0])
			}
		}
		for _, not := range []string{"R-1", "R-4"} {
			if strings.Contains(notes[0], not+":") {
				t.Errorf("the note names the readable %s: %s", not, notes[0])
			}
		}
	})
}

func TestReviewRulesNone(t *testing.T) {
	t.Parallel()
	t.Run("T-045 AC-6: with no review: in the adapter no brief prints a review rules section or note, and each brief is what a review file matching nothing gives", func(t *testing.T) {
		dir, _ := rulesRepo(t)
		none := rulesConfig(t, "")
		other := rulesConfig(t, "review: docs/other.md\n")
		for _, step := range []string{"judge-tests", "build", "ship"} {
			textNone, partsNone, errsNone := rulesBrief(t, dir, none, step)
			textOther, _, errsOther := rulesBrief(t, dir, other, step)
			if textNone != textOther {
				t.Errorf("--step %s differs:\n--- no review\n%s\n--- review matching nothing\n%s", step, textNone, textOther)
			}
			if strings.Contains(textNone, "Review rules") || strings.Contains(textNone, "/code-review` the rules") {
				t.Errorf("--step %s with no review: speaks of review rules:\n%s", step, textNone)
			}
			if errsNone != "" || errsOther != "" {
				t.Errorf("--step %s printed on stderr: %q, %q", step, errsNone, errsOther)
			}
			if slices.Contains(partsNone, "review") {
				t.Errorf("--step %s with no review has a review part: %v", step, partsNone)
			}
		}
	})
}
