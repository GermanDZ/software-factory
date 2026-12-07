package state

import (
	"os"
	"strings"
	"testing"
	"testing/quick"
)

func TestDecisionText(t *testing.T) {
	t.Parallel()
	t.Run("T-096 AC-2: the decision part runs from its label to the next label line or heading, a Decision heading's section is read as written up to a heading of its level, fences never end it, and neither form reads empty", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ name, body, want string }{
			{"inline", "# D-9 — x\n\n**status**: proposed\n\n**Decision**: do it.\nThen more.\n\n**Consequences**: later.\n", "do it.\nThen more."},
			{"list", "**Decision**:\n\n1. one\n   - nested\n2. two\n\n**Supersedes**: nothing.\n", "1. one\n   - nested\n2. two"},
			{"lowercase, at the end", "**decision**: last words\n", "last words"},
			{"a note in the label", "**Decision** (agent's choice):\n\n1. Do A.\n2. Do B.\n\n**Consequences** (later): x\n", "1. Do A.\n2. Do B."},
			{"colon inside the bold", "**Decision:** do it.\n**Consequences:** later.\n", "do it."},
			{"a label ended by a heading", "**Decision**: A\n\n## Consequences\n\nlong text\n", "A"},
			{"CRLF", "**Decision**: A\r\nB  \r\n\r\n**Consequences**: x\r\n", "A\nB"},
			{"heading", "# D-9 — x\n\n## Context\n\nwhy\n\n## Decision\n\n- keep it\n  - as written\n\n## Consequences\n\nlater\n", "- keep it\n  - as written"},
			{"a deeper heading inside", "## Decision Outcome\n\nA\n\n### Why\n\nB\n\n## Consequences\n\nC\n", "A\n\n### Why\n\nB"},
			{"a fence inside", "## Decision\n\n```sh\n# run this\n**Note**: x\nmake x\n```\n\nmore\n\n## Consequences\n", "```sh\n# run this\n**Note**: x\nmake x\n```\n\nmore"},
			{"a fenced label is not the start", "```\n**Decision**: no\n```\n\n**Decision**: yes\n", "yes"},
			{"neither", "# D-9 — x\n\n**status**: proposed\n\n**Context**: why.\n", ""},
		} {
			if got := DecisionText([]byte(c.body)); got != c.want {
				t.Errorf("%s: DecisionText = %q, want %q", c.name, got, c.want)
			}
		}
	})

	t.Run("T-096 AC-2: this repository's two label forms read: D-172's three points cut before **Consequences**, and D-018's **Decision** (all agent's choice):", func(t *testing.T) {
		t.Parallel()
		read := func(id string) string {
			b, err := os.ReadFile("../../docs/decisions/" + id + ".md")
			if err != nil {
				t.Fatal(err)
			}
			return DecisionText(b)
		}
		got := read("D-172")
		if !strings.HasPrefix(got, "1. `testgit.Config` gains") || !strings.Contains(got, "\n3. Not chosen") || strings.Contains(got, "Consequences") {
			t.Errorf("D-172's decision part = %q", got)
		}
		if got := read("D-018"); got == "" || strings.Contains(got, "**Consequences**") {
			t.Errorf("D-018's decision part = %q", got)
		}
	})

	t.Run("T-096 AC-2: any text placed after **Decision**: and before a **Label**: line comes back as written, trimmed, whatever it holds", func(t *testing.T) {
		t.Parallel()
		f := func(raw string) bool {
			// A line that is a label, a heading or a fence ends or opens a
			// part (the consequence D-177 names); keep such lines out.
			var lines []string
			for _, l := range strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n") {
				if t := strings.TrimLeft(l, " \t"); t != "" && strings.ContainsAny(t[:1], "*#`~") {
					l = "x" + l
				}
				lines = append(lines, l)
			}
			text := strings.Join(lines, "\n")
			body := "# D-9 — x\n\n**Decision**: " + text + "\n\n**Consequences**: later.\n"
			want := lines
			want[0] = strings.TrimLeft(want[0], " \t")
			for i := range want {
				want[i] = strings.TrimRight(want[i], " \t")
			}
			return DecisionText([]byte(body)) == strings.Trim(strings.Join(want, "\n"), "\n")
		}
		if err := quick.Check(f, nil); err != nil {
			t.Error(err)
		}
	})
}
