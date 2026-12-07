package state

import (
	"os"
	"strings"
	"testing"
	"testing/quick"
)

func TestDecisionText(t *testing.T) {
	t.Parallel()
	t.Run("T-096 AC-2: the decision part runs from **Decision**: to the next **Label**: line, a heading's section is read as written, and neither reads empty", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ name, body, want string }{
			{"inline", "# D-9 — x\n\n**status**: proposed\n\n**Decision**: do it.\nThen more.\n\n**Consequences**: later.\n", "do it.\nThen more."},
			{"list", "**Decision**:\n\n1. one\n   - nested\n2. two\n\n**Supersedes**: nothing.\n", "1. one\n   - nested\n2. two"},
			{"lowercase, at the end", "**decision**: last words\n", "last words"},
			{"heading", "# D-9 — x\n\n## Context\n\nwhy\n\n## Decision\n\n- keep it\n  - as written\n\n## Consequences\n\nlater\n", "- keep it\n  - as written"},
			{"neither", "# D-9 — x\n\n**status**: proposed\n\n**Context**: why.\n", ""},
		} {
			if got := DecisionText([]byte(c.body)); got != c.want {
				t.Errorf("%s: DecisionText = %q, want %q", c.name, got, c.want)
			}
		}
	})

	t.Run("T-096 AC-2: D-172's decision part is its three points, cut before **Consequences**", func(t *testing.T) {
		t.Parallel()
		b, err := os.ReadFile("../../docs/decisions/D-172.md")
		if err != nil {
			t.Fatal(err)
		}
		got := DecisionText(b)
		if !strings.HasPrefix(got, "1. `testgit.Config` gains") || !strings.Contains(got, "\n3. Not chosen") {
			t.Errorf("D-172's decision part = %q", got)
		}
		if strings.Contains(got, "Consequences") {
			t.Errorf("D-172's decision part runs into its consequences: %q", got)
		}
	})

	t.Run("T-096 AC-2: any text placed after **Decision**: and before a **Label**: line comes back trimmed, whatever it holds", func(t *testing.T) {
		t.Parallel()
		f := func(raw string) bool {
			// A line of the text that is itself a **Label**: line ends the
			// part (the consequence D-173 names); keep such lines out.
			var lines []string
			for _, l := range strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n") {
				if strings.HasPrefix(l, "**") || strings.HasPrefix(strings.ToLower(l), "## decision") {
					l = "x" + l
				}
				lines = append(lines, l)
			}
			text := strings.Join(lines, "\n")
			body := "# D-9 — x\n\n**Decision**: " + text + "\n\n**Consequences**: later.\n"
			want := strings.Trim(strings.TrimRight(strings.TrimLeft(text, " \t"), " \t\n"), "\n")
			return DecisionText([]byte(body)) == want
		}
		if err := quick.Check(f, nil); err != nil {
			t.Error(err)
		}
	})
}
