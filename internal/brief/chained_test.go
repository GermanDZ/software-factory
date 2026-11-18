package brief

import (
	"os"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// chainedShip is a verified T-7 whose passing verdict holds a Nit line, and
// the ship's brief for it, flattened, with its earlier part and its skill.
func chainedShip(t *testing.T) (text, earlier, skill string) {
	t.Helper()
	_, dir := testsFixture(t)
	e := judge(t, dir, "pass", "Nit: x.go:1: name it Y")
	b, err := Build(e, "T-7", "")
	if err != nil {
		t.Fatal(err)
	}
	if b.Step.Skill != "sf-ship" || b.State.State != state.Verified {
		t.Fatalf("step %s from %s, want sf-ship from verified", b.Step.Skill, b.State.State)
	}
	off := 0
	for _, p := range b.Parts {
		if p.Name == "earlier" {
			earlier = b.Text[off : off+p.Bytes]
		}
		off += p.Bytes
	}
	raw, err := os.ReadFile("../../skills/sf-ship/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	return flat(b.Text), earlier, flat(string(raw))
}

func TestTheShipChainsTheReviews(t *testing.T) {
	t.Parallel()
	t.Run("T-054 AC-2: the ship brief hands sf-ac-reviewer and /code-review the findings of the rounds before them (the tests verdict, the build's Not checked lines) and the fix commits since", func(t *testing.T) {
		text, earlier, skill := chainedShip(t)
		if !strings.Contains(earlier, "## Earlier rounds") || !strings.Contains(earlier, "- Nit: x.go:1: name it Y") || !strings.Contains(earlier, "..HEAD -- . ':(exclude)docs/work-items'") {
			t.Errorf("the ship brief's earlier part lacks the verdict's line or the range:\n%s", earlier)
		}
		want := "Whenever you start the sf-ac-reviewer agent or run `/code-review`, hand it the findings of the rounds before it on this item (the tests verdict, `docs/work-items/T-7/judgments/tests.md`, and the build's `## Not checked` lines in `docs/work-items/T-7/ship-notes.md`, both under `## Earlier rounds` above; by hand without `factory`, `git log --first-parent -p` of the verdict) and the fix commits since (the `git log` range there)"
		if !strings.Contains(text, want) {
			t.Errorf("the ship brief lacks %q:\n%s", want, text)
		}
		if !strings.Contains(skill, "Whenever you start the sf-ac-reviewer agent or run `/code-review`, hand it the findings of the rounds before it on this item (the tests verdict, `<items_dir>/$0/judgments/tests.md`") {
			t.Errorf("skills/sf-ship/SKILL.md does not hand the reviewers the earlier rounds")
		}
	})

	t.Run("T-054 AC-3: the ship brief tells sf-ac-reviewer and /code-review not to raise again a finding left under Not checked with a reason, unless a commit since changed the file it names", func(t *testing.T) {
		text, _, skill := chainedShip(t)
		want := "Tell both not to raise again a finding an earlier round left under `## Not checked` with a reason, unless a commit since that round changed the file the finding names."
		for name, s := range map[string]string{"the ship brief": text, "skills/sf-ship/SKILL.md": skill} {
			if !strings.Contains(s, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	})

	t.Run("T-054 AC-4: the ship brief lists each earlier finding left unfixed with its reason under Not checked, and copies every Nit and Pre-existing line of the tests verdict there, passing or failing", func(t *testing.T) {
		text, _, skill := chainedShip(t)
		for _, want := range []string{
			"List there too each earlier round's finding you leave unfixed, with its reason, and copy there every `Nit` and `Pre-existing` line of the tests verdict, whether it passed or failed",
			// T-028's sentences survive around it.
			"A finding you leave rather than fix goes, with the reason, as a list item under `## Not checked` in `docs/work-items/T-7/ship-notes.md`, and does not send the branch back",
			"keeping the build's `## Not checked` lines",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("the ship brief lacks %q:\n%s", want, text)
			}
		}
		if !strings.Contains(skill, "copy there every `Nit` and `Pre-existing` line of the tests verdict, whether it passed or failed") {
			t.Errorf("skills/sf-ship/SKILL.md does not copy the verdict's Nit and Pre-existing lines")
		}
	})
}
