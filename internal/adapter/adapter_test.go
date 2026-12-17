package adapter

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Run("T-001 AC-1: an adapter that names only commands gets every default", func(t *testing.T) {
		a, err := Parse([]byte("commands:\n  gate: make check\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			field string
			got   any
			want  any
		}{
			{"items_dir", a.ItemsDir, "docs/work-items"},
			{"base", a.Base, "origin/main"},
			{"order", a.Order, []string{"priority", "id"}},
			{"skip_plan_kinds", a.SkipPlanKinds, []string{"bug", "chore"}},
			{"judges", a.Judges, []string{"questions", "tests", "spec", "owner"}},
			{"merge", a.Merge, "owner"},
			{"item_file", a.ItemFile, "{id}"},
			{"forge", a.Forge, "github"},
			{"session.permission_mode", a.Session.PermissionMode, "auto"},
			{"session.retries", a.Session.Retries, 3},
			{"commands", a.Commands, map[string]string{"gate": "make check"}},
			{"test_globs", a.TestGlobs, []string(nil)},
			{"tools", a.Tools, map[string]string(nil)},
			{"decisions", a.Decisions, ""},
			{"read_first", a.ReadFirst, ReadList(nil)},
			{"session.allowed_tools", a.Session.AllowedTools, []string(nil)},
			{"session.max_budget_usd", a.Session.MaxBudgetUSD, 0.0},
			{"session.worktrees", a.Session.Worktrees, ""},
		} {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Errorf("%s = %#v, want %#v", c.field, c.got, c.want)
			}
		}
	})

	t.Run("an empty order and zero retries are not values: they get the defaults", func(t *testing.T) {
		a, err := Parse([]byte("order: []\nsession:\n  retries: 0\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a.Order, []string{"priority", "id"}) || a.Session.Retries != 3 {
			t.Errorf("order %v, retries %d", a.Order, a.Session.Retries)
		}
	})

	t.Run("a value the adapter states is kept, an empty skip_plan_kinds or judges included", func(t *testing.T) {
		a, err := Parse([]byte(`items_dir: items
base: origin/trunk
order: [milestone, id]
skip_plan_kinds: []
judges: []
merge: self
forge: none
session:
  permission_mode: acceptEdits
  retries: 5
`), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			field string
			got   any
			want  any
		}{
			{"items_dir", a.ItemsDir, "items"},
			{"base", a.Base, "origin/trunk"},
			{"order", a.Order, []string{"milestone", "id"}},
			{"skip_plan_kinds", a.SkipPlanKinds, []string{}},
			{"judges", a.Judges, []string{}},
			{"merge", a.Merge, "self"},
			{"forge", a.Forge, "none"},
			{"session.permission_mode", a.Session.PermissionMode, "acceptEdits"},
			{"session.retries", a.Session.Retries, 5},
		} {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Errorf("%s = %#v, want %#v", c.field, c.got, c.want)
			}
		}
		if a.Runs("questions") {
			t.Error("judges: [] still runs the questions judge")
		}
	})

	t.Run("the defaults are the adapter's own: filling one adapter changes no other", func(t *testing.T) {
		known := slices.Clone(KnownJudges)
		t.Cleanup(func() { KnownJudges = known })
		a, err := Parse(nil, "a.yml")
		if err != nil {
			t.Fatal(err)
		}
		a.Judges[0], a.Order[0], a.SkipPlanKinds[0] = "x", "x", "x"
		b, err := Parse(nil, "b.yml")
		if err != nil {
			t.Fatal(err)
		}
		if b.Judges[0] != "questions" || b.Order[0] != "priority" || b.SkipPlanKinds[0] != "bug" {
			t.Errorf("a second adapter's defaults are %v %v %v", b.Judges, b.Order, b.SkipPlanKinds)
		}
		if KnownJudges[0] != "questions" {
			t.Errorf("KnownJudges = %v", KnownJudges)
		}
	})

	t.Run("YAML that does not parse is an error naming the file", func(t *testing.T) {
		_, err := Parse([]byte("order: [priority\n"), "repo/.claude/factory.yml")
		if err == nil || !strings.HasPrefix(err.Error(), "repo/.claude/factory.yml: ") {
			t.Errorf("err = %v, want one naming the file", err)
		}
	})
}

func TestLoad(t *testing.T) {
	t.Parallel()
	t.Run("an adapter read from a file gets the defaults", func(t *testing.T) {
		root := t.TempDir()
		p := filepath.Join(root, DefaultPath)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("merge: self\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		a, err := Resolve(root, "")
		if err != nil {
			t.Fatal(err)
		}
		if a.Merge != "self" || a.ItemsDir != "docs/work-items" {
			t.Errorf("merge %q, items_dir %q", a.Merge, a.ItemsDir)
		}
	})

	t.Run("a file that cannot be read is reported with its path", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "nope.yml")
		if _, err := Load(missing); err == nil || !strings.Contains(err.Error(), missing) {
			t.Errorf("err = %v, want one naming %s", err, missing)
		}
		dir := t.TempDir() // a directory: present but not a readable file
		if _, err := Resolve(t.TempDir(), dir); err == nil || !strings.Contains(err.Error(), dir) {
			t.Errorf("err = %v, want one naming %s", err, dir)
		}
	})
}

func TestReadList(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, yml string
		want      map[string][]string
	}{
		{"a list is every step", "read_first: [a, b]\n", map[string][]string{"build": {"a", "b"}, "ship": {"a", "b"}}},
		{"a map gives all then the step, each once", "read_first:\n  all: [a]\n  build: [b, a]\n", map[string][]string{"build": {"a", "b"}, "ship": {"a"}}},
		{"a map without all gives the step's own", "read_first:\n  ship: [s]\n", map[string][]string{"build": nil, "ship": {"s"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, err := Parse([]byte(c.yml), "factory.yml")
			if err != nil {
				t.Fatal(err)
			}
			for step, want := range c.want {
				if got := a.ReadFirst.For(step); !slices.Equal(got, want) {
					t.Errorf("For(%s) = %v, want %v", step, got, want)
				}
			}
		})
	}
	if _, err := Parse([]byte("read_first: a\n"), "factory.yml"); err == nil {
		t.Error("a scalar read_first parsed")
	}
}

func TestJudgeRounds(t *testing.T) {
	t.Parallel()
	t.Run("T-055 AC-4: judge_rounds is 3 when unset, keeps 0 and 5, and refuses a negative value", func(t *testing.T) {
		for _, c := range []struct {
			yml  string
			want int
		}{{"", 3}, {"judge_rounds: 0\n", 0}, {"judge_rounds: 5\n", 5}} {
			a, err := Parse([]byte("base: origin/main\n"+c.yml), "factory.yml")
			if err != nil {
				t.Fatalf("%q: %v", c.yml, err)
			}
			if a.Rounds() != c.want || a.JudgeRounds == nil || *a.JudgeRounds != c.want {
				t.Fatalf("%q: Rounds() = %d, want %d", c.yml, a.Rounds(), c.want)
			}
		}
		if _, err := Parse([]byte("judge_rounds: -1\n"), "factory.yml"); err == nil || !strings.Contains(err.Error(), "judge_rounds") {
			t.Fatalf("judge_rounds: -1 was not refused by name: %v", err)
		}
		if n := (&Adapter{}).Rounds(); n != 3 {
			t.Fatalf("an adapter built in code: Rounds() = %d, want 3", n)
		}
	})
}

func TestObserve(t *testing.T) {
	t.Parallel()
	t.Run("T-050 AC-5: Parse refuses an observe entry that is not tests or spec, or a judge not run", func(t *testing.T) {
		for _, c := range []struct{ yml, want string }{
			{"observe: [owner]\n", `"owner" cannot be observed`},
			{"observe: [questions]\n", `"questions" cannot be observed`},
			{"observe: [nope]\n", `"nope" cannot be observed`},
			{"judges: [tests]\nobserve: [spec]\n", `"spec" is not run`},
			{"judges: []\nobserve: [tests]\n", `"tests" is not run`},
		} {
			_, err := Parse([]byte(c.yml), "factory.yml")
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Parse(%q) = %v, want an error naming %s", c.yml, err, c.want)
			}
		}
		for _, yml := range []string{"observe: [tests]\n", "observe: [spec, tests]\n", "judges: [tests]\nobserve: [tests]\n", "observe: []\n", ""} {
			a, err := Parse([]byte(yml), "factory.yml")
			if err != nil {
				t.Errorf("Parse(%q): %v", yml, err)
				continue
			}
			want := strings.Contains(yml, "tests]") || strings.Contains(yml, "tests ")
			if a.Observes("tests") != want {
				t.Errorf("Parse(%q).Observes(tests) = %v, want %v", yml, a.Observes("tests"), want)
			}
		}
	})
}

func TestPersonQueue(t *testing.T) {
	t.Parallel()
	t.Run("T-090 AC-1: person_queue: 3 reads a limit of 3; absent or 0 reads no limit; a negative value is refused naming person_queue", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			yml  string
			want int
		}{{"", 0}, {"person_queue: 0\n", 0}, {"person_queue: 3\n", 3}} {
			a, err := Parse([]byte("base: origin/main\n"+c.yml), "factory.yml")
			if err != nil {
				t.Fatalf("%q: %v", c.yml, err)
			}
			if a.PersonQueue != c.want {
				t.Errorf("%q: PersonQueue = %d, want %d", c.yml, a.PersonQueue, c.want)
			}
		}
		for _, yml := range []string{"person_queue: -1\n", "person_queue: -3\nbudget: {hourly_usd: 5}\n"} {
			if _, err := Parse([]byte(yml), "factory.yml"); err == nil || !strings.Contains(err.Error(), "person_queue") {
				t.Errorf("%q was not refused by name: %v", yml, err)
			}
		}
	})
}

func TestMutantsMax(t *testing.T) {
	t.Parallel()
	t.Run("T-120 AC-4: mutants_max unset reads 10, 3 reads 3, and 0 or a negative value is refused naming mutants_max", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			yml  string
			want int
		}{{"", 10}, {"mutants_max: 3\n", 3}, {"mutants_max: 1\n", 1}} {
			a, err := Parse([]byte("base: origin/main\n"+c.yml), "factory.yml")
			if err != nil {
				t.Fatalf("%q: %v", c.yml, err)
			}
			if got := a.MutantsLimit(); got != c.want {
				t.Errorf("%q: MutantsLimit() = %d, want %d", c.yml, got, c.want)
			}
			if len(a.Unknown) != 0 {
				t.Errorf("%q: unknown keys %v", c.yml, a.Unknown)
			}
		}
		for _, yml := range []string{"mutants_max: 0\n", "mutants_max: -1\n"} {
			if _, err := Parse([]byte(yml), "factory.yml"); err == nil || !strings.Contains(err.Error(), "mutants_max") {
				t.Errorf("%q was not refused by name: %v", yml, err)
			}
		}
	})
}

func TestItemFileValues(t *testing.T) {
	t.Parallel()
	for v, ok := range map[string]bool{`"{id}"`: true, `"{id}-{slug}"`: true, `"{slug}"`: false, `"{id}.md"`: false} {
		a, err := Parse([]byte("item_file: "+v+"\n"), "factory.yml")
		if ok != (err == nil) {
			t.Errorf("item_file: %s: %v", v, err)
		}
		if !ok && (err == nil || !strings.Contains(err.Error(), "{id}, {id}-{slug}")) {
			t.Errorf("item_file: %s: the error names no values: %v", v, err)
		}
		if ok && a.ItemFile != strings.Trim(v, `"`) {
			t.Errorf("item_file: %s reads %q", v, a.ItemFile)
		}
	}
}
