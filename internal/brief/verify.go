package brief

import (
	"fmt"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// verifySkill is the adapter's verify skill directory for a step that reads
// verify, when the base holds its SKILL.md (T-048): read at the base, never
// on the branch or the checkout (D-010), so a branch cannot weaken the
// verify that judges it. With verify: set and no SKILL.md at the base it
// returns "" and the note saying so; with none set, or a step that does not
// read it, "" and no note.
func verifySkill(e *state.Engine, st steps.Step) (path, note string) {
	a := e.Adapter
	if !wants(st, "verify") || a.Verify == "" {
		return "", ""
	}
	if _, ok := e.Show(a.Base, a.Verify+"/SKILL.md"); !ok {
		return "", fmt.Sprintf("verify: `%s/SKILL.md` is not at %s, so no verify skill is named", a.Verify, adapter.Short(a.Base))
	}
	return a.Verify, ""
}
