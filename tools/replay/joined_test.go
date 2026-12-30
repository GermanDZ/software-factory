package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// joinedSplit is one way a joined session ends, and what the run then does.
type joinedSplit struct {
	name, mode, questions, steps, split, state string
	sessions                                   int
}

// A joined session that leaves only a plan and cannot be resumed, or that
// builds with no plan: the case goes on from where it stands on the
// baseline's factory and adapter, and the report says it did not hold as one
// session doing both. One that commits its plan and its build held, though
// neither commit is on origin yet: the fake pushes nothing, as a session that
// holds no credentials does not (BUG-058).
func TestJoinedSessionSplits(t *testing.T) {
	t.Parallel()
	for _, c := range []joinedSplit{
		{"a plan with nothing to ask is built by the baseline's build", "stops", "None.",
			"sf-build sf-build sf-ship", "the joined session ended at planned, next sf-build", "done", 3},
		{"a plan with an open question ends where the baseline's would", "stops", "1. Which name? I recommend ann.",
			"sf-build", "the joined session ended at needs-owner, next owner", "needs-owner", 1},
	} {
		t.Run(c.name, c.check)
	}
	t.Run("BUG-058 AC-1: a session that commits the plan and the build, and pushes neither, has no note", joinedSplit{
		mode: "whole", questions: "None.", steps: "sf-build sf-ship", state: "done", sessions: 2}.check)
	t.Run("BUG-058 AC-1: a session that commits a build and no plan has the note", joinedSplit{
		mode: "no-plan", questions: "None.", steps: "sf-build sf-ship",
		split: "the joined session ended at built with no plan on its branch", state: "done", sessions: 2}.check)
}

// check replays the feature case in the joined arm with the sessions faked.
func (c joinedSplit) check(t *testing.T) {
	t.Parallel()
	s := joinSource(t)
	benchDir := t.TempDir()
	cases := accWriteBench(t, benchDir, s.accSource, s.feature)
	accWrite(t, benchDir, "replay/arms/joined.md", joinArm)
	fake := joinFakes(t, c.mode)
	claude := filepath.Join(fake, "claude")
	b, err := os.ReadFile(claude)
	if err != nil {
		t.Fatal(err)
	}
	// The joined session reports no id, so the runner cannot resume
	// it; only its plan holds the question.
	text := strings.Replace(string(b), "\ncost=0\n", "\ncost=0\nif [ \"$step $part\" = 'sf-build yes' ]; then sid= ask='"+c.questions+"'; else ask=None.; fi\n", 1)
	text = strings.Replace(text, "<<'EOF'\n# The plan\n\n## Owner questions\n\nNone.\n", "<<EOF\n# The plan\n\n## Owner questions\n\n$ask\n", 1)
	if !strings.Contains(text, "sid= ask=") || !strings.Contains(text, "\n$ask\n") {
		t.Fatalf("fixture: the fake was not changed:\n%s", text)
	}
	if c.mode == "no-plan" {
		text = strings.Replace(text, "  else\n    write_plan\n    write_greet\n", "  else\n    write_greet\n", 1)
	}
	if err := testbin.WriteFile(claude, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "run")
	stdout, stderr, code := accRun(t, accEnv(t, fake), cases, accVars(out, benchDir, "ARM=joined"))
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	var arm []joinCall
	var names []string
	for _, call := range joinCalls(t, fake) {
		if call.run == "joined" {
			arm, names = append(arm, call), append(names, call.step)
		}
	}
	if got := strings.Join(names, " "); got != c.steps {
		t.Fatalf("the arm ran %q, want %q\nstderr:\n%s", got, c.steps, stderr)
	}
	// Twice the allowance for the joined session alone (the
	// fixture's cap is 10).
	for i, call := range arm {
		if joined, limit := i == 0, map[bool]string{true: "20", false: "10"}[i == 0]; call.planPart != joined || strings.TrimSuffix(call.cap, ".00") != limit {
			t.Errorf("session %d: plan part %v under a cap of %s, want %v under %s", i, call.planPart, call.cap, joined, limit)
		}
	}
	if c.split == "" {
		if strings.Contains(stdout, "the joined session ended at") || strings.Contains(stdout, "note: T-3") {
			t.Errorf("the table has a note for a joined session that held:\n%s", stdout)
		}
	} else if want := "\nnote: T-3 (joined): " + c.split + "\n"; !strings.Contains(stdout, want) || strings.Contains(stdout, "note: T-3 (baseline)") {
		t.Errorf("the table does not say the arm's case split, and only it, as %q:\n%s", want, stdout)
	}
	var rep struct {
		Arms []struct {
			Join     []string `json:"join"`
			Overlay  string   `json:"overlay"`
			StepHash string   `json:"step_hash"`
		} `json:"arms"`
		Cases []struct {
			Runs map[string]struct {
				State    string `json:"state"`
				Split    string `json:"split"`
				Joined   int    `json:"joined"`
				Sessions int    `json:"sessions"`
				StepHash string `json:"step_hash"`
			} `json:"runs"`
		} `json:"cases"`
	}
	if b, err = os.ReadFile(filepath.Join(out, "report.json")); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &rep); err != nil || len(rep.Arms) != 1 || len(rep.Cases) != 1 {
		t.Fatalf("report.json: %v\n%s", err, b)
	}
	r, base := rep.Cases[0].Runs["joined"], rep.Cases[0].Runs["baseline"]
	if r.State != c.state || r.Split != c.split || r.Joined != 1 || r.Sessions != c.sessions {
		t.Errorf("joined: %+v, want state %s, split %q, joined once, %d sessions", r, c.state, c.split, c.sessions)
	}
	if base.State != "done" || base.Split != "" || base.Joined != 0 || base.StepHash != "" {
		t.Errorf("baseline: %+v, want done with nothing joined", base)
	}
	if a := rep.Arms[0]; strings.Join(a.Join, " ") != "plan build" || a.Overlay != "join" || a.StepHash == "" || a.StepHash != r.StepHash {
		t.Errorf("the arm reads %+v, the run's step hash %s", a, r.StepHash)
	}
}
