package process

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The section of the ShareShed brief the holdout drives (D-030, T-043).
const tryItHeading = "## How the association will try it"

// The six scenarios the section states, as its ### subsections.
var shareShedScenarios = []string{"Sign up", "Approve a member", "List a tool", "Reserve it", "Return it", "Rate the lender"}

func TestShareShedBrief(t *testing.T) {
	t.Run("T-043 AC-1: the ShareShed brief ends with one section naming make serve, $PORT, $DATA_DIR and the request and answer of each of the six scenarios, and the text before it hashes to the sha256 in benchmarks/README.md", func(t *testing.T) {
		brief, err := os.ReadFile(filepath.Join(root, "benchmarks/shareshed/brief.md"))
		if err != nil {
			t.Fatal(err)
		}
		prefix, section, problems := splitBrief(brief)
		for _, p := range problems {
			t.Error(p)
		}
		if section == "" {
			return
		}
		for _, w := range []string{"make serve", "$PORT", "$DATA_DIR"} {
			if !strings.Contains(section, w) {
				t.Errorf("the section does not name %s", w)
			}
		}
		subs := subsections(section)
		reqRe := regexp.MustCompile(`\b(GET|POST) /api/`)
		statusRe := regexp.MustCompile("`[1-5][0-9][0-9]`")
		fieldRe := regexp.MustCompile("`[a-z_]+`")
		for _, s := range shareShedScenarios {
			body, ok := subs[s]
			if !ok {
				t.Errorf("the section has no ### %s", s)
				continue
			}
			if !reqRe.MatchString(body) || !statusRe.MatchString(body) || !fieldRe.MatchString(body) {
				t.Errorf("### %s does not state a request, a status and a field", s)
			}
		}
		readme, err := os.ReadFile(filepath.Join(root, "benchmarks/README.md"))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`shareshed brief sha256: ([0-9a-f]{64})`).FindSubmatch(readme)
		if m == nil {
			t.Fatal("benchmarks/README.md records no shareshed brief sha256")
		}
		sum := sha256.Sum256(prefix)
		if got := hex.EncodeToString(sum[:]); got != string(m[1]) {
			t.Errorf("the brief before the section hashes to %s, the README records %s", got, m[1])
		}
	})
	t.Run("a brief whose section is not the last, or is there twice, is a problem", func(t *testing.T) {
		for name, b := range map[string]string{
			"missing":  "# B\n\n## One\n",
			"not last": "# B\n\n" + tryItHeading + "\n\n### Sign up\n\n## After\n",
			"twice":    "# B\n\n" + tryItHeading + "\n\n" + tryItHeading + "\n",
		} {
			if _, _, p := splitBrief([]byte(b)); len(p) == 0 {
				t.Errorf("%s: no problem reported", name)
			}
		}
		if _, s, p := splitBrief([]byte("# B\n\n" + tryItHeading + "\n\n### Sign up\n")); len(p) != 0 || !strings.Contains(s, "### Sign up") {
			t.Errorf("a well-formed brief: problems %v, section %q", p, s)
		}
	})
}

// splitBrief returns the bytes before the try-it heading, the section from
// the heading on, and what is wrong with where the heading stands.
func splitBrief(b []byte) (prefix []byte, section string, problems []string) {
	lines := strings.SplitAfter(string(b), "\n")
	at, last, n := -1, -1, 0
	off := 0
	var cut int
	for i, l := range lines {
		h := strings.TrimRight(l, "\n")
		if strings.HasPrefix(h, "## ") {
			last = i
			if h == tryItHeading {
				n++
				at, cut = i, off
			}
		}
		off += len(l)
	}
	switch {
	case n == 0:
		return nil, "", []string{"the brief has no " + tryItHeading}
	case n > 1:
		problems = append(problems, "the brief has "+tryItHeading+" more than once")
	case at != last:
		problems = append(problems, tryItHeading+" is not the brief's last section")
	}
	return b[:cut], string(b[cut:]), problems
}

// subsections maps each ### heading of a section to its body.
func subsections(section string) map[string]string {
	out := map[string]string{}
	var name string
	var body bytes.Buffer
	flush := func() {
		if name != "" {
			out[name] = body.String()
		}
		body.Reset()
	}
	for _, l := range strings.Split(section, "\n") {
		if strings.HasPrefix(l, "### ") {
			flush()
			name = strings.TrimSpace(strings.TrimPrefix(l, "### "))
			continue
		}
		body.WriteString(l + "\n")
	}
	flush()
	return out
}
