package tools

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestExpand(t *testing.T) {
	v := Vars{ID: "T-7", Branch: "feat/T-7-x", Base: "origin/main", ItemsDir: "docs/work-items"}
	for _, c := range []struct {
		name, line string
		set        func(*Vars)
		want, err  string // err: a substring of the error, "" for none
	}{
		{"each placeholder", "bin/claim {id} {branch} {base} {items_dir}", nil, "bin/claim T-7 feat/T-7-x origin/main docs/work-items", ""},
		{"twice", "{id}-{id}", nil, "T-7-T-7", ""},
		{"other braces are left as written", "go test {packages} {ID} {id", nil, "go test {packages} {ID} {id", ""},
		{"a branch holding $( ) is refused, not spliced", `x "{branch}"`, func(v *Vars) { v.Branch = "feat/T-7-$(touch${IFS}pwned)" }, `x "{branch}"`, "$FACTORY_BRANCH"},
		{"a backtick is refused", "x {branch}", func(v *Vars) { v.Branch = "feat/T-7-`id`" }, "x {branch}", "{branch}"},
		{"a quote is refused", "x {items_dir}", func(v *Vars) { v.ItemsDir = "it's" }, "x {items_dir}", "{items_dir}"},
		{"whitespace is refused", "x {base}", func(v *Vars) { v.Base = "origin/main\nrm" }, "x {base}", "{base}"},
		{"a leading dash is refused", "x {branch}", func(v *Vars) { v.Branch = "-rf" }, "x {branch}", "not starting with -"},
		{"an id that is not one is refused", "x {id}", func(v *Vars) { v.ID = "T-7;ls" }, "x {id}", "{id}"},
		{"the safe values still expand beside a refused one", "x {id} {branch}", func(v *Vars) { v.Branch = "a b" }, "x T-7 {branch}", "{branch}"},
		{"no branch leaves {branch} as written", "x {branch} {id}", func(v *Vars) { v.Branch = "" }, "x {branch} T-7", "no branch claims T-7"},
		{"an empty value is refused", "x {base} y", func(v *Vars) { v.Base = "" }, "x {base} y", "{base}"},
		{"a refused value not named in the line is no error", "x {id}", func(v *Vars) { v.Branch = "$(x)" }, "x T-7", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := v
			if c.set != nil {
				c.set(&v)
			}
			got, err := Expand(c.line, v)
			if got != c.want {
				t.Errorf("Expand(%q) = %q, want %q", c.line, got, c.want)
			}
			switch {
			case c.err == "" && err != nil:
				t.Errorf("Expand(%q): %v", c.line, err)
			case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
				t.Errorf("Expand(%q) error %v, want one mentioning %q", c.line, err, c.err)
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
