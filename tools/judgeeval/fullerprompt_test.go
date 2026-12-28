package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFullerPromptArm runs the repository's own arm, not a fixture's, and
// reads the prompts the baseline's and the arm's judge sessions were given.
func TestFullerPromptArm(t *testing.T) {
	t.Parallel()
	t.Run("T-129 AC-1: under the tests-fuller-prompt arm the tests judge is told, before it tries to refute a criterion, to write down the change's intent from the item and the plan, to read the files around the diff and to restate each criterion in its own words", func(t *testing.T) {
		t.Parallel()
		const name = "tests-fuller-prompt"
		fakeDir, _, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		b, err := os.ReadFile(filepath.Join(moduleRoot, "evals", "judges", "arms", name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		writeArmFile(t, evals, name, string(b))
		evalCase(t, evals, "tune", "c", src, built, "control", "")
		write(t, filepath.Join(fakeDir, "c.verdict"), "pass\n\nAll criteria hold.\n")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-arms", name, "-out", out); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if a := armOf(r, name); a.Overlay != "text" || a.Step != "judge-tests" || a.StepHash == r.StepHash || a.FalseFlags != (Count{0, 1}) {
			t.Errorf("arm %+v, want a text arm of judge-tests with its own step hash and the control judged clean", a)
		}
		prompt := func(arm string) string {
			b, err := os.ReadFile(filepath.Join(fakeDir, "c."+arm+".prompt"))
			if err != nil {
				t.Fatal(err)
			}
			return strings.Join(strings.Fields(string(b)), " ")
		}
		base, fuller := prompt("baseline"), prompt(name)
		// In this order, the last two being the step's own refutation, kept.
		at := 0
		for i, want := range []string{
			"Before you try to refute any criterion",
			"Write down the change's intent",
			"from the item and, where there is one, its plan",
			"Read the files around the diff, not only its hunks",
			"Restate each criterion in your own words",
			"For each AC-n of the item not marked `[tried]`, try to refute it:",
			"1. Read its `On base` result in the evidence table.",
		} {
			n := strings.Index(fuller[at:], want)
			if n < 0 {
				t.Fatalf("the arm's prompt lacks %q after what comes before it", want)
			}
			at += n + len(want)
			if inBase := strings.Contains(base, want); inBase != (i >= 5) {
				t.Errorf("the current step's prompt holds %q: %v, want %v", want, inBase, i >= 5)
			}
		}
	})
}
