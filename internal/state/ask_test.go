package state

import (
	"reflect"
	"testing"
)

func TestVerdictAsk(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		body string
		want Ask
	}{
		{"none", "## Reasons\n\n- a reason\n\n## Read\n\n- a file\n", Ask{}},
		{"all four, markers removed", "## Reasons\n\n- r\n\n## Doing\n\nshipping the deploy step\nfor kaze\n\n## Options\n\n- deploy now\n* wait a week\n3. drop it\n\n## Recommendation\n\n  deploy now  \nbecause the window is open\n\n## Blocked\n\nT-9 and T-10\n\n## Read\n\n- x\n",
			Ask{Doing: "shipping the deploy step\nfor kaze", Options: []string{"deploy now", "wait a week", "drop it"}, Recommendation: "deploy now\nbecause the window is open", Blocked: "T-9 and T-10"}},
		{"a wrapped option joins the one above", "## Options\n\n- merge now, which\n  unblocks T-12\n- wait\n", Ask{Options: []string{"merge now, which unblocks T-12", "wait"}}},
		{"options with no markers are a line each", "## Options\n\nmerge now\nwait\n", Ask{Options: []string{"merge now", "wait"}}},
		{"a section at the end, CRLF", "## Blocked\r\n\r\nthe release\r\n", Ask{Blocked: "the release"}},
		{"an empty section is absent", "## Options\n\n## Read\n- f\n", Ask{}},
		{"a heading with words after it is not the section", "## Doing (person only)\n\nx\n", Ask{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := (Verdict{Body: c.body}).Ask(); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Ask() = %#v, want %#v", got, c.want)
			}
		})
	}
	if got := FirstLine("\n- deploy now\nbecause"); got != "deploy now" {
		t.Errorf("FirstLine = %q", got)
	}
}
