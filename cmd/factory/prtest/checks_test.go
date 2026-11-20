package prtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// T-044's fixtures: an adapter naming checks and decisions, a base holding
// two check paths, and a branch that changes both and adds a decision
// naming one of them.
const (
	checksList  = "checks: [Makefile, tools/process/]\n"
	checksDecis = "decisions: docs/decisions\n"
)

var (
	checksOnMain = map[string]string{
		"Makefile":                          "check:\n\tgo test ./...\n",
		"tools/process/conformance_test.go": "a\nb\nc\n",
	}
	checksOnBranch = map[string]string{
		"Makefile":                          "check:\n\tgo vet ./...\n",
		"tools/process/conformance_test.go": "a\nB\nc\nd\n",
		"docs/decisions/D-9.md":             "# D-9 — loosen the conformance check\n\n**status**: proposed\n\n`tools/process/conformance_test.go` now reads d too.\n",
	}
)

// checksRepo is shipPRRepoFiles under checks:, judged pass with a passing gate.
func checksRepo(t *testing.T) (w, wt string) {
	t.Helper()
	w, wt, _ = shipPRRepoFiles(t, "true", checksDecis+checksList, checksOnMain, checksOnBranch)
	return w, wt
}

// noChecks is the fixture's adapter as the base holds it, less checks:,
// for --config.
func noChecks(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yml")
	yml := "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  gate: \"true\"\n  test: sh {paths}\n" + checksDecis
	if err := os.WriteFile(p, []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// checksPR runs factory pr T-1 against a fresh fake gh and returns the body
// it was handed and whether it was created a draft.
func checksPR(t *testing.T, w string, args ...string) (body string, draft bool) {
	t.Helper()
	env, logFile, bodyFile := shipGH(t)
	out, errs, code := shipRun(t, w, env, append(append([]string{"--offline"}, args...), "pr", "T-1")...)
	if code != 0 {
		t.Fatalf("factory pr %v exited %d:\n%s%s", args, code, out, errs)
	}
	return shipRead(t, bodyFile), strings.Contains(shipRead(t, logFile), "--draft")
}

func TestChecksPR(t *testing.T) {
	t.Parallel()
	t.Run("T-044 AC-2: factory pr puts the Checks changed section in the body, each path with the added decisions naming it or no decision, never changing the draft flag, the same on a second run", func(t *testing.T) {
		w, _ := checksRepo(t)
		body, draft := checksPR(t, w)
		dec, sec, ev := strings.Index(body, "## Decisions"), strings.Index(body, "## Checks changed"), strings.Index(body, "## Evidence")
		if dec < 0 || sec < dec || ev < sec {
			t.Fatalf("the body does not hold Decisions, Checks changed, Evidence in that order:\n%s", body)
		}
		section := body[sec:ev]
		for _, want := range []string{
			"- `Makefile`: +1 −1: no decision\n",
			"- `tools/process/conformance_test.go`: +2 −1: D-9\n",
		} {
			if !strings.Contains(section, want) {
				t.Errorf("the section lacks %q:\n%s", want, section)
			}
		}
		if strings.Count(body, "## Checks changed") != 1 {
			t.Errorf("the section is in the body more than once:\n%s", body)
		}
		again, _ := checksPR(t, w)
		if again != body {
			t.Errorf("a second run changed the body:\n--- first\n%s\n--- second\n%s", body, again)
		}
		plain, plainDraft := checksPR(t, w, "--config", noChecks(t))
		if plainDraft != draft {
			t.Errorf("with checks the pull request is draft=%v, without them %v", draft, plainDraft)
		}
		if strings.Contains(plain, "Checks changed") {
			t.Errorf("with no checks the body has the section:\n%s", plain)
		}
	})
}

// checksRule is the judge step's sentence, read with its whitespace folded.
const checksRule = "a change to a path listed there that no decision on the branch names is an `Important` finding"

func fold(s string) string { return strings.Join(strings.Fields(s), " ") }

// checksBrief is factory brief T-1 --step judge-tests, text and parts.
func checksBrief(t *testing.T, w string, args ...string) (text string, parts []string) {
	t.Helper()
	out, errs, code := shipRun(t, w, nil, append(append([]string{"--offline", "--json"}, args...), "brief", "T-1", "--step", "judge-tests")...)
	if code != 0 {
		t.Fatalf("factory brief %v exited %d:\n%s%s", args, code, out, errs)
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
	return b.Brief, parts
}

func TestChecksJudgeBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-044 AC-3: factory brief --step judge-tests names each changed check path under one heading, and the step says an unexplained change to a listed path is a finding", func(t *testing.T) {
		w, _ := checksRepo(t)
		text, parts := checksBrief(t, w)
		if n := strings.Count(text, "\n## Checks changed\n"); n != 1 {
			t.Fatalf("the brief has %d Checks changed headings, want 1:\n%s", n, text)
		}
		_, sec, _ := strings.Cut(text, "\n## Checks changed\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		for _, want := range []string{"- `Makefile`: +1 −1\n", "- `tools/process/conformance_test.go`: +2 −1\n"} {
			if !strings.Contains(sec, want) {
				t.Errorf("the section lacks %q:\n%s", want, sec)
			}
		}
		_, step, _ := strings.Cut(text, "\n## The step\n")
		step, _, _ = strings.Cut(step, "\n## What good looks like\n")
		if !strings.Contains(fold(step), checksRule) {
			t.Errorf("the judge step lacks the rule %q:\n%s", checksRule, step)
		}
		if !slices.Contains(parts, "checks") {
			t.Errorf("the brief's parts lack checks: %v", parts)
		}
	})
}

func TestChecksNone(t *testing.T) {
	t.Parallel()
	t.Run("T-044 AC-4: with no checks in the adapter, evidence, pr and the tests judge's brief print what they print with checks that name no changed path, with no Checks changed section and no rule", func(t *testing.T) {
		w, _ := checksRepo(t)
		none := noChecks(t)
		other := filepath.Join(t.TempDir(), "factory.yml")
		b, err := os.ReadFile(none)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(other, append(b, "checks: [nothing/here, \"docs/*.txt\"]\n"...), 0o644); err != nil {
			t.Fatal(err)
		}

		evNone, _, codeNone := shipRun(t, w, nil, "--offline", "--config", none, "evidence", "T-1")
		evOther, _, codeOther := shipRun(t, w, nil, "--offline", "--config", other, "evidence", "T-1")
		if evNone != evOther || codeNone != codeOther {
			t.Errorf("evidence differs (exit %d and %d):\n--- no checks\n%s\n--- checks naming nothing changed\n%s", codeNone, codeOther, evNone, evOther)
		}
		prNone, draftNone := checksPR(t, w, "--config", none)
		prOther, draftOther := checksPR(t, w, "--config", other)
		if prNone != prOther || draftNone != draftOther {
			t.Errorf("pr's body or draft flag differs:\n--- no checks\n%s\n--- checks naming nothing changed\n%s", prNone, prOther)
		}
		brNone, partsNone := checksBrief(t, w, "--config", none)
		brOther, _ := checksBrief(t, w, "--config", other)
		if brNone != brOther {
			t.Errorf("the judge's brief differs:\n--- no checks\n%s\n--- checks naming nothing changed\n%s", brNone, brOther)
		}
		for name, s := range map[string]string{"evidence": evNone, "pr": prNone, "brief": brNone} {
			if strings.Contains(s, "Checks changed") || strings.Contains(fold(s), checksRule) || strings.Contains(s, "`checks:`") {
				t.Errorf("%s with no checks says something of them:\n%s", name, s)
			}
		}
		if slices.Contains(partsNone, "checks") {
			t.Errorf("the brief with no checks has a checks part: %v", partsNone)
		}
	})
}
