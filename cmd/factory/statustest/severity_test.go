package statustest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// builtClone files T-7 on the base and pushes its branch claimed, planned
// and built, with a test naming its one criterion. It returns the clone,
// on the branch, and the built head.
func builtClone(t *testing.T) (string, string) {
	t.Helper()
	dir := clone(t, map[string]string{"docs/work-items/T-7.md": item("T-7", "pending")})
	sh(t, dir, "git", "switch", "-q", "-c", "feat/T-7-seventh")
	write(t, dir, "docs/work-items/T-7.md", item("T-7", "in-progress"))
	write(t, dir, "docs/work-items/T-7/plan.md", "# plan\n\n## Owner questions\n\nNone.\n\n## Stages\n\n1. AC-1\n")
	write(t, dir, "x.go", "package x\n\nfunc X() int { return 1 }\n")
	write(t, dir, "x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: X is one\", func(t *testing.T) {})\n}\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "feat(T-7): build")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-seventh")
	return dir, strings.TrimSpace(sh(t, dir, "git", "rev-parse", "HEAD"))
}

// verdictAt commits and pushes a tests verdict pinned to sha with the given
// finding lines as its body.
func verdictAt(t *testing.T, dir, verdict, sha, body string) {
	t.Helper()
	write(t, dir, "docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: "+verdict+"\nsha: "+sha+"\n---\n\n## Findings\n\n"+body)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "docs(T-7): tests judged")
	sh(t, dir, "git", "push", "-q", "origin", "feat/T-7-seventh")
}

// severityStep renders step for T-1 through the binary and returns its step part, flattened.
func severityStep(t *testing.T, step string) string {
	t.Helper()
	got := readFirstBrief(t, map[string]string{}, "", step)
	return reviewFlat(readFirstTiles(t, got)["step"])
}

func TestFindingsCarryASeverity(t *testing.T) {
	t.Parallel()
	t.Run("T-054 AC-5: the judge-tests, ship and build briefs and the sf-ac-reviewer agent say every finding line carries one severity, Important, Nit or Pre-existing, and the tests judge fails exactly when an Important finding stands", func(t *testing.T) {
		texts := map[string]string{}
		for _, step := range []string{"judge-tests", "ship", "build"} {
			texts[step] = severityStep(t, step)
		}
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", "sf-ac-reviewer.md"))
		if err != nil {
			t.Fatal(err)
		}
		texts["agents/sf-ac-reviewer.md"] = reviewFlat(string(raw))
		for name, text := range texts {
			for _, want := range []string{
				"one severity, `Important`, `Nit` or `Pre-existing`",
				"a line with no severity is read as `Important`",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("%s lacks %q:\n%s", name, want, text)
				}
			}
		}
		judge := texts["judge-tests"]
		for _, want := range []string{
			"Write `verdict: fail` exactly when an `Important` finding stands",
			"a `Nit` or `Pre-existing` finding alone never sends the branch back",
			"a finding against a criterion's outcome is always `Important`",
			"- Important: <file:line>: <what fails>; <the smallest fix>",
		} {
			if !strings.Contains(judge, want) {
				t.Errorf("the judge-tests step lacks %q:\n%s", want, judge)
			}
		}
		if strings.Contains(judge, "exactly when a finding stands") {
			t.Errorf("the judge-tests step still fails on any finding:\n%s", judge)
		}
		// The judgment bullets close the step part, under "What good looks like".
		if !strings.Contains(judge, "The verdict is fail exactly when an `Important` finding stands") {
			t.Errorf("the judge-tests judgment does not fail on Important only:\n%s", judge)
		}
	})

	t.Run("T-054 AC-6: a tests verdict whose finding lines carry no severity routes as before: a fail reads refuted with its line as a note, a pass verified; the judge's brief reads such a line as Important", func(t *testing.T) {
		dir, head := builtClone(t)
		if s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]; s.State != "built" || s.Next != "sf-judge-tests" {
			t.Fatalf("built branch, no verdict: %+v", s)
		}
		old := "- x_test.go:3: assertion echoes input; assert on output\n"
		verdictAt(t, dir, "fail", head, old)
		s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]
		if s.State != "refuted" || s.Next != "sf-build" {
			t.Fatalf("an old-format fail: %+v", s)
		}
		found := false
		for _, n := range s.Notes {
			found = found || strings.Contains(n, "x_test.go:3: assertion echoes input; assert on output")
		}
		if !found {
			t.Errorf("the finding is not a note: %+v", s.Notes)
		}

		verdictAt(t, dir, "pass", head, "- Nit: x.go:1: name\n")
		if s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]; s.State != "verified" || s.Next != "sf-ship" {
			t.Fatalf("a pass with a Nit: %+v", s)
		}

		if judge := severityStep(t, "judge-tests"); !strings.Contains(judge, "a line with no severity is read as `Important`") {
			t.Errorf("the judge's brief does not read a line with no severity as Important:\n%s", judge)
		}
	})

	t.Run("T-047 AC-3: a refuted item's notes, in factory status and the build brief, list the Important lines and those with no severity first as the build's job, then the Nit and Pre-existing lines under their own heading, and the build brief says to fix each of those or leave it under Not checked in ship-notes.md with its reason", func(t *testing.T) {
		dir, head := builtClone(t)
		const (
			nit  = "Nit: x.go:1: name it X1"
			imp  = "Important: x_test.go:6: the test asserts nothing; assert on X()"
			bare = "x_test.go:3: no severity here; read as Important"
			pre  = "Pre-existing: y.go:9: nil map on the base; init it"
		)
		verdictAt(t, dir, "fail", head, "- "+nit+"\n- "+imp+"\n- "+bare+"\n- "+pre+"\n")
		jobHead := "the tests judge refuted the branch at " + head[:7] + "; the build's job, its Important findings:"
		restHead := "its Nit and Pre-existing findings: fix each, or leave it under ## Not checked in docs/work-items/T-7/ship-notes.md with its reason:"
		order := []string{jobHead, imp, bare, restHead, nit, pre}

		s := states(t, factory(t, dir, "--json", "state", "T-7"))["T-7"]
		if s.State != "refuted" || s.Next != "sf-build" {
			t.Fatalf("a fail with an Important line: %+v", s)
		}
		var got []string
		for _, n := range s.Notes {
			for _, w := range order {
				if n == w {
					got = append(got, n)
				}
			}
		}
		if strings.Join(got, "\n") != strings.Join(order, "\n") {
			t.Errorf("the notes, in order:\n%s\nwant:\n%s\nall notes: %q", strings.Join(got, "\n"), strings.Join(order, "\n"), s.Notes)
		}

		inOrder := func(name, text string, want []string) {
			t.Helper()
			at := 0
			for _, w := range want {
				i := strings.Index(text[at:], w)
				if i < 0 {
					t.Errorf("%s lacks %q after byte %d, or has it out of order:\n%s", name, w, at, text)
					return
				}
				at += i + len(w)
			}
		}
		inOrder("factory status", factory(t, dir, "status"), order)
		var notes []string
		for _, w := range order {
			notes = append(notes, "- Note: "+w)
		}
		brief := factory(t, dir, "brief", "T-7", "--step", "build")
		inOrder("the build brief", brief, notes)
		if flat := reviewFlat(brief); !strings.Contains(flat, "the `Important` lines, and those with no severity, are the whole job") || !strings.Contains(flat, "under `## Not checked` in docs/work-items/T-7/ship-notes.md with its reason") {
			t.Errorf("the build brief does not tell the Important lines from the rest:\n%s", flat)
		}
	})
}
