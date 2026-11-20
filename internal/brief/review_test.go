package brief

import (
	"reflect"
	"testing"
)

func TestMatchGlob(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		pat, name string
		want      bool
	}{
		{"internal/state/**", "internal/state/state.go", true},
		{"internal/state/**", "internal/state/a/b.go", true},
		{"**/state.go", "internal/state/state.go", true},
		{"**/state.go", "state.go", true},
		{"internal/**/state.go", "internal/state.go", true},
		{"internal/**/state.go", "internal/a/b/state.go", true},
		{"internal/*/state.go", "internal/state/state.go", true},
		{"internal/*/state.go", "internal/a/b/state.go", false},
		{"internal/*", "internal/state/state.go", false},
		{"internal/state", "internal/state/state.go", false},
		{"internal/state/*_test.go", "internal/state/state.go", false},
		{"cmd/**", "internal/state/state.go", false},
		{"internal/state/stat?.go", "internal/state/state.go", true},
		{"internal/state/stat?.go", "internal/state/stat/.go", false},
		{"steps/*.md", "steps/build.md", true},
	} {
		if got := MatchGlob(c.pat, c.name); got != c.want {
			t.Errorf("MatchGlob(%q, %q) = %v, want %v", c.pat, c.name, got, c.want)
		}
	}
}

func TestParseRules(t *testing.T) {
	t.Parallel()
	text := "# Rules\n\nIntro.\n\n### R-1 Keep it\n\npaths: `internal/state/**`, cmd/**\nfrom: T-1 #12\n\nThe check.\n\n```\n### R-9 not a heading\n```\n\n## Other\n\nnot in R-1\n\n### R-2 No from\n\npaths: a/**\n\n### R-3 No paths\n\nfrom: T-2\n\n### R-4 Bad\n\npaths: a/[\nfrom: T-3\n\n### R-5 Empty from\npaths: x\nfrom:\n"
	rules, skipped := ParseRules([]byte(text))
	if len(rules) != 1 || rules[0].ID != "R-1" || rules[0].Check != "Keep it" {
		t.Fatalf("rules = %+v", rules)
	}
	if !reflect.DeepEqual(rules[0].Paths, []string{"internal/state/**", "cmd/**"}) || !reflect.DeepEqual(rules[0].From, []string{"T-1", "#12"}) {
		t.Errorf("R-1 paths %v from %v", rules[0].Paths, rules[0].From)
	}
	wantText := "### R-1 Keep it\n\npaths: `internal/state/**`, cmd/**\nfrom: T-1 #12\n\nThe check.\n\n```\n### R-9 not a heading\n```\n"
	if rules[0].Text != wantText {
		t.Errorf("R-1 text = %q, want %q", rules[0].Text, wantText)
	}
	want := []string{"R-2: no from: line", "R-3: no paths: line", `R-4: bad glob "a/["`, "R-5: no from: line"}
	if !reflect.DeepEqual(skipped, want) {
		t.Errorf("skipped = %q, want %q", skipped, want)
	}
}

func TestParseRulesEdges(t *testing.T) {
	t.Parallel()
	text := "### R-1 Fenced\n\npaths: a/**\nfrom: T-1\n\n````markdown\n```go\n### R-9 inside\n```\npaths: inner/**\n````\n\n  ### R-2 Indented\npaths: ./b/**, c/\nfrom: T-2\n\n###\tR-3 Tab\npaths: d/**\nfrom: T-3\n\n### R-4a Bad id\npaths: e/**\nfrom: T-4\n\n### r-5 Lower\npaths: f/**\nfrom: T-5\n"
	rules, skipped := ParseRules([]byte(text))
	var ids []string
	for _, r := range rules {
		ids = append(ids, r.ID)
	}
	if !reflect.DeepEqual(ids, []string{"R-1", "R-2", "R-3"}) {
		t.Fatalf("rules = %q, want R-1 R-2 R-3", ids)
	}
	if !reflect.DeepEqual(rules[0].Paths, []string{"a/**"}) {
		t.Errorf("R-1 paths = %q: a line inside its fence was read", rules[0].Paths)
	}
	if !reflect.DeepEqual(rules[1].Paths, []string{"b/**", "c"}) {
		t.Errorf("R-2 paths = %q, want cleaned", rules[1].Paths)
	}
	want := []string{`"R-4a Bad id": not an R-<n> heading`, `"r-5 Lower": not an R-<n> heading`}
	if !reflect.DeepEqual(skipped, want) {
		t.Errorf("skipped = %q, want %q", skipped, want)
	}
}
