package statustest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/steps"
)

// stagedItem is a feature with three criteria, and stagedPlan the plan that
// puts them in three stages.
const (
	stagedItem = "---\nid: T-1\ntitle: staged\nstatus: pending\nkind: feature\npriority: medium\nmilestone: M1\nacceptance:\n  - \"AC-1 one\"\n  - \"AC-2 two\"\n  - \"AC-3 three\"\n---\n\n# T-1\n"
	stagedPlan = "# T-1 plan\n\n## Stages\n\n### Stage 1\n\nAC-1.\n\n### Stage 2\n\nAC-2.\n\n### Stage 3\n\nAC-3.\n"
)

func TestBuildAsksForEveryStage(t *testing.T) {
	t.Parallel()
	t.Run("BUG-010 AC-1: the build brief for a planned or building item asks for every stage the plan has left, so a session that does what it says reaches built in one attempt, not one per stage", func(t *testing.T) {
		got := readFirstBrief(t, map[string]string{
			"docs/work-items/T-1.md":      stagedItem,
			"docs/work-items/T-1/plan.md": stagedPlan,
		}, "", "build")
		part := readFirstTiles(t, got)
		step := strings.Join(strings.Fields(part["step"]), " ")
		for _, want := range []string{
			"every stage the plan has left",                // the whole of what built needs
			"in the plan's order",                          // one stage after another
			"When a stage is named, build only that stage", // argument_hint <ID> [stage]
			"Finish every stage before you end the turn",
			"are the whole job", // a refuted item's findings
		} {
			if !strings.Contains(step, want) {
				t.Errorf("the build step lacks %q:\n%s", want, part["step"])
			}
		}
		for _, stale := range []string{"Don't start the next stage", "or else the first stage in the plan"} {
			if strings.Contains(step, stale) {
				t.Errorf("the build step still asks for one stage (%q):\n%s", stale, part["step"])
			}
		}
		if !strings.Contains(part["head"], "State: planned") {
			t.Errorf("the item is not planned:\n%s", part["head"])
		}
		if !strings.Contains(part["plan"], "### Stage 3") {
			t.Errorf("the brief does not carry the plan's stages:\n%s", part["plan"])
		}

		st, err := steps.Get("sf-build")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(st.Description, "one stage") || !strings.Contains(st.Description, "every stage") {
			t.Errorf("sf-build's description still reads one stage: %q", st.Description)
		}
	})
}

func TestTurnEndsTheSession(t *testing.T) {
	t.Parallel()
	t.Run("BUG-010 AC-2: every step's brief says that the end of the session's turn ends the session, and that a check runs in the foreground with a timeout long enough for it, never in the background or under a watch the turn ends waiting on", func(t *testing.T) {
		all, err := steps.All()
		if err != nil {
			t.Fatal(err)
		}
		if len(all) < 6 {
			t.Fatalf("steps.All gave %d steps", len(all))
		}
		var items int
		for _, st := range all {
			if st.Scope == "project" {
				// Its prompt is the runner's (internal/runner, the same test name);
				// factory brief refuses it instead of panicking.
				dir := clone(t, map[string]string{"docs/work-items/T-1.md": stagedItem})
				if _, stderr, code := cliRun(t, dir, filepath.Join(dir, ".claude/factory.yml"), "brief", "T-1", "--step", st.Step); code == 0 || !strings.Contains(stderr, "project step") {
					t.Errorf("brief --step %s: exit %d, stderr %q", st.Step, code, stderr)
				}
				continue
			}
			if st.Step == brief.Discuss {
				// Briefed only with a reply owed on the forge:
				// TestDiscussReplyGuards (sessiontest) reads its prompt.
				continue
			}
			items++
			got := readFirstBrief(t, map[string]string{
				"docs/work-items/T-1.md":      stagedItem,
				"docs/work-items/T-1/plan.md": stagedPlan,
			}, "", st.Step)
			head := strings.Join(strings.Fields(readFirstTiles(t, got)["head"]), " ")
			for _, want := range []string{
				"The end of your turn is the end of this session",
				"in the foreground",
				"timeout long enough for it",
				"never in the background",
				"never end your turn waiting on a background task or a Monitor",
			} {
				if !strings.Contains(head, want) {
					t.Errorf("--step %s: the brief's head lacks %q:\n%s", st.Step, want, head)
				}
			}
		}
		if items < 5 {
			t.Errorf("only %d item steps briefed", items)
		}
	})
}
