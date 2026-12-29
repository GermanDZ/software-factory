package statustest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The sentence the tests judge's brief and the sf-ac-reviewer agent share:
// how an Important finding was shown (T-138).
const shownRule = "Each `Important` finding ends, on the same line, with how it was shown: `ran: <the command you ran> printed <the line of its output that shows the failure>`, or `read only: <why no command shows it>` when it comes from reading alone. A `Nit` or `Pre-existing` line needs neither."

func TestFindingsSayHowTheyWereShown(t *testing.T) {
	t.Parallel()
	t.Run("T-138 AC-1: factory brief --step judge-tests tells the judge that each Important finding line ends, on the same line, with ran: and the command and its output line, or read only: and why; a Nit or Pre-existing line needs neither", func(t *testing.T) {
		t.Parallel()
		judge := severityStep(t, "judge-tests")
		if !strings.Contains(judge, shownRule) {
			t.Errorf("the judge-tests brief lacks %q:\n%s", shownRule, judge)
		}
		// The rule names the commands a read-only judge may run, and keeps it from writing code.
		for _, want := range []string{
			"A `ran:` command runs in the worktree and changes nothing",
			"never put a finding on a second line",
			"write the command and its output line with single spaces",
		} {
			if !strings.Contains(judge, want) {
				t.Errorf("the judge-tests brief lacks %q:\n%s", want, judge)
			}
		}
	})

	t.Run("T-138 AC-2: the verdict template in the judge-tests brief shows one Important line of each kind, and its judgment bullets say a finding names its severity, file:line, what fails, the smallest fix and how it was shown", func(t *testing.T) {
		t.Parallel()
		judge := severityStep(t, "judge-tests")
		for _, want := range []string{
			// the answer's findings, one of each kind
			`{"severity": "Important", "text": "<file:line>: <what fails>; <the smallest fix>; ran: <the command> printed <the output line that shows the failure>"}`,
			`{"severity": "Important", "text": "<file:line>: <what fails>; <the smallest fix>; read only: <why no command shows it>"}`,
			// the verdict's lines the tool writes from them
			"- Important: <file:line>: <what fails>; <the smallest fix>; ran: <the command> printed <the output line that shows the failure>",
			"- Important: <file:line>: <what fails>; <the smallest fix>; read only: <why no command shows it>",
			// the judgment bullet
			"Each finding names its severity, file:line, what fails, the smallest fix and how it was shown (`ran:` with the command and its output line, or `read only:` and why)",
		} {
			if !strings.Contains(judge, want) {
				t.Errorf("the judge-tests brief lacks %q:\n%s", want, judge)
			}
		}
		if strings.Contains(judge, "Each finding names its severity, file:line, what fails and the smallest fix;") {
			t.Errorf("the judgment still lists a finding without how it was shown:\n%s", judge)
		}
	})

	t.Run("T-138 AC-3: agents/sf-ac-reviewer.md holds the same rule as the tests judge's brief", func(t *testing.T) {
		t.Parallel()
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", "sf-ac-reviewer.md"))
		if err != nil {
			t.Fatal(err)
		}
		agent := reviewFlat(string(raw))
		if !strings.Contains(agent, shownRule) {
			t.Errorf("agents/sf-ac-reviewer.md lacks %q:\n%s", shownRule, agent)
		}
		if !strings.Contains(agent, "Report one line per finding, its severity first: file:line, what fails, the smallest fix, how it was shown.") {
			t.Errorf("agents/sf-ac-reviewer.md's report line does not ask how a finding was shown:\n%s", agent)
		}
	})

	t.Run("T-138 AC-4: factory brief --step build for a refuted item carries the finding's ran: line whole and tells the session to run that command first and see the quoted output before it changes code", func(t *testing.T) {
		t.Parallel()
		dir, head := builtClone(t)
		const (
			ran  = "Important: x_test.go:6: the test asserts nothing; assert on X(); ran: go test -run TestX ./... printed --- FAIL: TestX"
			read = "Important: x_test.go:5: the test hands X its own answer; call X(); read only: the assertion compares two constants"
		)
		verdictAt(t, dir, "fail", head, "- "+ran+"\n- "+read+"\n")
		if s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]; s.State != "refuted" || s.Next != "sf-build" {
			t.Fatalf("a fail with two Important lines: %+v", s)
		}
		brief := factory(t, dir, "brief", "T-7", "--step", "build")
		for _, want := range []string{"- Note: " + ran, "- Note: " + read} {
			if !strings.Contains(brief, want) {
				t.Errorf("the build brief does not carry the finding whole, %q:\n%s", want, brief)
			}
		}
		flat := reviewFlat(brief)
		if strings.Contains(flat, "a command that no longer shows it is a finding wrongly raised") {
			t.Errorf("the build brief lets a rerun that passes dismiss the finding:\n%s", flat)
		}
		for _, want := range []string{
			"Where an `Important` finding ends with `ran:`, run that command first, in the worktree, and see the output it quotes before you change code",
			"A `read only:` finding names no command: read what it names first",
			// a run that does not show it again drops nothing, and only a read-only command is run
			"when it is a test, smoke, `git` or `grep` command that changes nothing",
			"A command that does not print what it quotes on your run is no reason to drop the finding",
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("the refuted item's build brief lacks %q:\n%s", want, flat)
			}
		}
	})
}
