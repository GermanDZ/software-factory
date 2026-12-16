package adapter

import (
	"strings"
	"testing"
)

func TestMilestones(t *testing.T) {
	t.Parallel()
	t.Run("T-133 AC-1: an adapter's milestones: is read into the adapter in order, absent is none, and Parse refuses an entry with no id or no name and an id given twice", func(t *testing.T) {
		t.Parallel()
		a, err := Parse([]byte("milestones:\n  - {id: M2, name: Adoption, delivers: Other repositories run on it.}\n  - {id: M1, name: Proof}\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		want := []Milestone{{ID: "M2", Name: "Adoption", Delivers: "Other repositories run on it."}, {ID: "M1", Name: "Proof"}}
		if len(a.Milestones) != 2 || a.Milestones[0] != want[0] || a.Milestones[1] != want[1] {
			t.Fatalf("milestones = %+v, want %+v", a.Milestones, want)
		}
		if m, ok := a.Milestone("M1"); !ok || m != want[1] {
			t.Errorf("Milestone(M1) = %+v, %v", m, ok)
		}
		if _, ok := a.Milestone("M3"); ok {
			t.Errorf("Milestone(M3) found, the adapter names none")
		}
		if len(a.Unknown) != 0 {
			t.Errorf("unknown keys %v", a.Unknown)
		}
		a, err = Parse([]byte("forge: none\n"), "factory.yml")
		if err != nil || a.Milestones != nil {
			t.Errorf("absent: %+v, %v; want nil", a.Milestones, err)
		}
		if _, ok := a.Milestone("M1"); ok {
			t.Errorf("absent: Milestone(M1) found")
		}
		for _, c := range []struct{ text, want string }{
			{"milestones: [{name: x}]", "milestones[0].id is empty"},
			{"milestones: [{id: M1}]", "milestones[0].name is empty"},
			{"milestones: [{id: M1, name: x}, {id: ' '}]", "milestones[1].id is empty"},
			{"milestones: [{id: M1, name: x}, {id: M1, name: y}]", "milestones[1].id M1 is given twice"},
			{"milestones: [{id: 'M1 ', name: x}]", "milestones[0].id \"M1 \" has spaces around it"},
		} {
			_, err := Parse([]byte(c.text), "factory.yml")
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "factory.yml: ") {
				t.Errorf("%s: %v, want an error naming %q", c.text, err, c.want)
			}
		}
	})
}
