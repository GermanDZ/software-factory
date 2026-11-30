package tools

import (
	"regexp"
	"strings"
)

// checkboxRe is a top-level markdown checkbox line: its marker, its tick
// and its label.
var checkboxRe = regexp.MustCompile(`^([-*] \[)([ xX])(\] )(.*)$`)

// foldLabel is a checkbox label or a box name with markup (*, _,
// backticks) dropped and case and blanks folded.
func foldLabel(s string) string {
	s = strings.NewReplacer("*", "", "_", "", "`", "").Replace(s)
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// codeLines marks the lines of md inside a fenced block or a multi-line
// HTML comment, and a one-line comment, which no checkbox in counts.
func codeLines(lines []string) []bool {
	code := make([]bool, len(lines))
	fence, comment := "", false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		switch {
		case comment:
			code[i] = true
			comment = !strings.Contains(l, "-->")
		case fence != "":
			code[i] = true
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
		case strings.HasPrefix(t, "```"), strings.HasPrefix(t, "~~~"):
			// The whole run opens the fence; only a run as long closes it.
			n := len(t) - len(strings.TrimLeft(t, t[:1]))
			code[i], fence = true, t[:n]
		case strings.HasPrefix(t, "<!--"):
			code[i], comment = true, !strings.Contains(t, "-->")
		}
	}
	return code
}

// readsBox: a folded label names the folded box, whole or followed by a
// separator (a dash, a colon, a parenthesis), not by more words: "low risk
// — additive" reads "low risk", "low risk paths covered" does not.
func readsBox(label, box string) bool {
	rest, ok := strings.CutPrefix(label, box)
	if !ok {
		return false
	}
	rest = strings.TrimSpace(rest)
	return rest == "" || strings.ContainsRune("-—–:(", []rune(rest)[0])
}

// retick ticks box alone in the body's risk section under a current merge
// verdict that names one (T-087, D-155 §7): the first top-level checkbox,
// outside fences and HTML comments, whose folded label reads the folded
// box (readsBox); every other top-level checkbox of that line's ## section is
// unticked. When that changed a tick, one line naming the verdict file
// and the judge's reason follows the section's last checkbox and its
// indented sub-bullets. found is false when no checkbox reads the box;
// the body is then as given.
func retick(body, box, reason, verdictPath string) (out string, found bool) {
	fbox := foldLabel(box)
	if fbox == "" {
		return body, false
	}
	lines := strings.Split(body, "\n")
	code := codeLines(lines)
	at := -1
	for i, l := range lines {
		if m := checkboxRe.FindStringSubmatch(l); m != nil && !code[i] && readsBox(foldLabel(m[4]), fbox) {
			at = i
			break
		}
	}
	if at < 0 {
		return body, false
	}
	heading := func(i int) bool { return !code[i] && strings.HasPrefix(lines[i], "## ") }
	start, end := at, at+1
	for start > 0 && !heading(start) {
		start--
	}
	for end < len(lines) && !heading(end) {
		end++
	}
	changed, last := false, at
	for i := start; i < end; i++ {
		m := checkboxRe.FindStringSubmatch(lines[i])
		if m == nil || code[i] {
			continue
		}
		tick := " "
		if i == at {
			tick = "x"
		}
		if strings.ToLower(m[2]) != tick {
			changed = true
		}
		lines[i] = m[1] + tick + m[3] + m[4]
		last = i
	}
	if !changed {
		return strings.Join(lines, "\n"), true
	}
	ins := last + 1
	for ins < end && lines[ins] != "" && (lines[ins][0] == ' ' || lines[ins][0] == '\t') {
		ins++
	}
	if reason == "" {
		reason = "no reason given"
	}
	add := []string{"", "Re-ticked by the merge judge (`" + verdictPath + "`): " + reason}
	if ins < len(lines) && strings.TrimSpace(lines[ins]) != "" {
		add = append(add, "")
	}
	lines = append(lines[:ins], append(add, lines[ins:]...)...)
	return strings.Join(lines, "\n"), true
}
