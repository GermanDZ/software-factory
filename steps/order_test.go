package steps

import (
	"strings"
	"testing"
)

func TestCheckOrder(t *testing.T) {
	t.Parallel()
	step := func(name, model, judges string) Step { return Step{Step: name, Model: model, Judges: judges} }

	t.Run("T-010 AC-2: a step that sets a judge below the step it judges is refused, naming both", func(t *testing.T) {
		for _, c := range []struct{ judge, work string }{{"sonnet", "opus"}, {"haiku", "sonnet"}, {"haiku", "opus"}} {
			_, err := CheckOrder([]Step{step("build", c.work, ""), step("judge-tests", c.judge, "build")})
			if err == nil {
				t.Fatalf("judge on %s over build on %s passed", c.judge, c.work)
			}
			for _, w := range []string{"judge-tests", c.judge, "build", c.work} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not name %q", err, w)
				}
			}
		}
	})
	t.Run("a judge on the same model or a stronger one passes", func(t *testing.T) {
		for _, c := range []struct{ judge, work string }{{"opus", "opus"}, {"sonnet", "haiku"}, {"opus", "sonnet"}, {"haiku", "haiku"}} {
			notes, err := CheckOrder([]Step{step("build", c.work, ""), step("judge-tests", c.judge, "build")})
			if err != nil || len(notes) != 0 {
				t.Errorf("judge %s over %s: notes %q, err %v", c.judge, c.work, notes, err)
			}
		}
	})
	t.Run("every judge below its work is named, not only the first", func(t *testing.T) {
		_, err := CheckOrder([]Step{step("plan", "opus", ""), step("build", "opus", ""),
			step("judge-questions", "haiku", "plan"), step("judge-tests", "sonnet", "build")})
		if err == nil || !strings.Contains(err.Error(), "judge-questions") || !strings.Contains(err.Error(), "judge-tests") {
			t.Errorf("err %v, want both judges named", err)
		}
	})
	t.Run("a model the order does not know skips the pair with a note", func(t *testing.T) {
		notes, err := CheckOrder([]Step{step("build", "claude-opus-5-5", ""), step("judge-tests", "haiku", "build")})
		if err != nil {
			t.Fatal(err)
		}
		if len(notes) != 1 || !strings.Contains(notes[0], "claude-opus-5-5") || !strings.Contains(notes[0], "judge-tests") {
			t.Errorf("notes %q, want one naming the unordered model and the judge", notes)
		}
	})
	t.Run("a judge of a step that does not exist is an error", func(t *testing.T) {
		_, err := CheckOrder([]Step{step("judge-tests", "opus", "bulid")})
		if err == nil || !strings.Contains(err.Error(), "bulid") {
			t.Errorf("err %v, want the unknown step named", err)
		}
	})
	t.Run("the shipped steps keep the order, and every judges: names an item step", func(t *testing.T) {
		all, err := All()
		if err != nil {
			t.Fatal(err)
		}
		notes, err := CheckOrder(all)
		if err != nil || len(notes) != 0 {
			t.Fatalf("notes %q, err %v", notes, err)
		}
		judged := map[string]string{}
		for _, s := range all {
			if s.Judges != "" {
				judged[s.Step] = s.Judges
			}
		}
		if judged["judge-questions"] != "plan" || judged["judge-tests"] != "build" || judged["judge-owner"] != "plan" || len(judged) != 3 {
			t.Errorf("judges: %v, want judge-questions plan, judge-tests build and judge-owner plan", judged)
		}
		for _, s := range all {
			if j, ok := judged[s.Step]; ok {
				js, err := Get(j)
				if err != nil || js.Scope == "project" {
					t.Errorf("%s judges %q, not an item step (%v)", s.Step, j, err)
				}
			}
		}
	})
}
