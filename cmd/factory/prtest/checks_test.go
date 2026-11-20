package prtest

import (
	"os"
	"path/filepath"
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
