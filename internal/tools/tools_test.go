package tools

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestExpand(t *testing.T) {
	v := Vars{ID: "T-7", Branch: "feat/T-7-x", Base: "origin/main", ItemsDir: "docs/work-items"}
	for _, c := range []struct{ name, line, vars, want string }{
		{"each placeholder", "bin/claim {id} {branch} {base} {items_dir}", "", "bin/claim T-7 feat/T-7-x origin/main docs/work-items"},
		{"twice", "{id}-{id}", "", "T-7-T-7"},
		{"other braces are left as written", "go test {packages} {ID} {id", "", "go test {packages} {ID} {id"},
		{"a value with shell in it is quoted", "x {branch}", "branch", "x 'feat/T-7-$(rm -rf ~)'"},
		{"a single quote in a value is escaped", "x {items_dir}", "items", `x 'it'\''s'`},
		{"no branch leaves {branch} as written", "x {branch} {id}", "nobranch", "x {branch} T-7"},
		{"an empty value is an empty word", "x {base} y", "nobase", "x '' y"},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := v
			switch c.vars {
			case "branch":
				v.Branch = "feat/T-7-$(rm -rf ~)"
			case "items":
				v.ItemsDir = "it's"
			case "nobranch":
				v.Branch = ""
			case "nobase":
				v.Base = ""
			}
			if got := Expand(c.line, v); got != c.want {
				t.Errorf("Expand(%q) = %q, want %q", c.line, got, c.want)
			}
		})
	}
}

func TestRender(t *testing.T) {
	v := Vars{ID: "T-7", Base: "origin/main", ItemsDir: "docs/work-items"}
	a := &adapter.Adapter{Tools: map[string]string{"claim": "bin/claim {id}"}}
	if got := Render(a, "claim", v); got != "`bin/claim T-7`" {
		t.Errorf("override renders %q", got)
	}
	if got := Render(a, "noop", v); got != "`factory noop T-7`" {
		t.Errorf("built-in renders %q", got)
	}
	if got := Render(&adapter.Adapter{}, "claim", v); got != "`factory claim T-7`" {
		t.Errorf("an adapter with no tools renders %q", got)
	}
}
