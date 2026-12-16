package tools

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Any answer the tool accepts reads back, through the engine's own reader,
// as one finding per answer finding, of the answer's severity, in order
// (T-112's round trip).
func TestVerdictRoundTrip(t *testing.T) {
	t.Parallel()
	sevs := []string{"important", "Nit", "PRE-EXISTING"}
	prop := func(texts []string, body string, pick []uint8) bool {
		var a Answer
		a.Verdict = "fail"
		// A body the tool accepts: every line made safe the way a judge would.
		var lines []string
		for _, l := range strings.Split(body, "\n") {
			if tr := strings.TrimSpace(l); strings.HasPrefix(tr, "- ") || strings.HasPrefix(tr, "* ") {
				l = "| " + l
			}
			lines = append(lines, l)
		}
		a.Body = strings.Join(lines, "\n")
		for i, tx := range texts {
			if len(strings.Fields(tx)) == 0 {
				continue
			}
			s := sevs[0]
			if i < len(pick) {
				s = sevs[int(pick[i])%len(sevs)]
			}
			a.Findings = append(a.Findings, Finding{Severity: s, Text: tx})
		}
		raw := renderAnswer(t, a)
		parsed, err := ParseAnswer(raw)
		if err != nil {
			t.Logf("a safe answer is refused: %v", err)
			return false
		}
		out, err := RenderVerdict(verdictFront{Judge: "tests", Verdict: "fail", SHA: "abc1234"}, parsed)
		if err != nil {
			return false
		}
		var v state.Verdict
		b, err := items.Frontmatter(out, &v)
		if err != nil {
			t.Logf("the verdict does not parse: %v\n%s", err, out)
			return false
		}
		v.Body = string(b)
		got := v.Standing()
		// The body's own lines never read as findings.
		if len(got) != len(a.Findings) {
			t.Logf("%d findings read back, want %d:\n%s", len(got), len(a.Findings), out)
			return false
		}
		var want, gotSev []string
		for i, f := range parsed.Findings {
			want = append(want, f.Severity)
			gotSev = append(gotSev, state.Severity(got[i]))
		}
		return reflect.DeepEqual(want, gotSev)
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 300, Rand: rand.New(rand.NewSource(1))}); err != nil {
		t.Error(err)
	}
}

func renderAnswer(t *testing.T, a Answer) []byte {
	t.Helper()
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
