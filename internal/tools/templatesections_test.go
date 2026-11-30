package tools

import "testing"

func TestTemplateSections(t *testing.T) {
	t.Parallel()
	t.Run("BUG-025 AC-1: the sections ship-notes lacks are cut from the template as it writes them, a fenced or commented heading and a section pr writes itself ending none or one", func(t *testing.T) {
		tmpl := "Preamble.\n\n## A\n\na text\n\n## B  \n\nb text\n\n```\n## Fenced\n```\n\n<!--\n## Commented\n-->\nb tail\n\n## Verify\n\nverify text\n\n## C\n\n- [ ] c box\n\n\n## B\n\nsecond b\n"
		for _, c := range []struct {
			heads []string
			want  string
		}{
			{[]string{"## B"}, "## B  \n\nb text\n\n```\n## Fenced\n```\n\n<!--\n## Commented\n-->\nb tail"},
			{[]string{"##  c"}, "## C\n\n- [ ] c box"},
			{[]string{"## C", "## A"}, "## A\n\na text\n\n## C\n\n- [ ] c box"},
			{[]string{"## Fenced"}, ""},
			{nil, ""},
		} {
			if got := templateSections(tmpl, c.heads); got != c.want {
				t.Errorf("templateSections(%q) =\n%q\nwant\n%q", c.heads, got, c.want)
			}
		}
	})
}
