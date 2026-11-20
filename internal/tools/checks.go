package tools

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/GermanDZ/software-factory/internal/state"
)

// ChecksHeading heads the report of the check paths a branch changes
// (T-044, D-117), in evidence, the pull request and the tests judge's brief.
const ChecksHeading = "## Checks changed"

// checksIntro is the section's fixed sentence. It names no sha or date, so
// the pull request's body stays the same across runs (D-024 §2).
const checksIntro = "The branch changes paths the adapter's `checks:` names as what judges a change, against its merge-base with the base. The gate ran the branch's own copy of each; a decision the branch adds should say why (D-117). Nothing is gated on this list."

// checksUnread is said when git could not make the diff; git's own error,
// which names the head, goes to stderr.
const checksUnread = "The changed checks could not be read: git could not diff the branch against its merge-base with the base."

// ChecksLines are the section's lines, one per changed path, "- `path`:
// +A −R". With named non-nil each line ends with the decisions named[path]
// lists, or "no decision".
func ChecksLines(changes []state.CheckChange, named map[string][]string) string {
	var b strings.Builder
	for _, c := range changes {
		fmt.Fprintf(&b, "- `%s`: %s", checkPath(c.Path), c.Counts())
		if named != nil {
			if ds := named[c.Path]; len(ds) > 0 {
				b.WriteString(": " + strings.Join(ds, ", "))
			} else {
				b.WriteString(": no decision")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// checksSection is the whole section for head, "" when the adapter names no
// checks or head changes none of them. A diff git cannot make prints git's
// error on stderr and the section's fixed sentence. decisions says whether
// each line names the decisions the branch adds that name its path (pr's).
func checksSection(env Env, head string, decisions bool) string {
	changes, err := env.Engine.ChecksChanged(head)
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: checks changed: %v\n", err)
		return ChecksHeading + "\n\n" + checksUnread + "\n"
	}
	if len(changes) == 0 {
		return ""
	}
	var named map[string][]string
	if decisions {
		named = checksNamed(env, head, changes)
	}
	return ChecksHeading + "\n\n" + checksIntro + "\n\n" + ChecksLines(changes, named)
}

// checksNamed maps each changed path to the decisions the branch adds
// (Engine.BranchDecisions) whose text at head names it: the path itself or
// the checks entry it matched, as kept and with a trailing "/". The map is
// never nil, so every line reads its decisions or "no decision".
func checksNamed(env Env, head string, changes []state.CheckChange) map[string][]string {
	named := map[string][]string{}
	for _, d := range env.Engine.BranchDecisions(head) {
		text, ok := env.Engine.Show(head, d.Path)
		if !ok {
			continue
		}
		for _, c := range changes {
			if namesCheck(string(text), c) {
				named[c.Path] = append(named[c.Path], d.ID)
			}
		}
	}
	return named
}

// checkPath is a path as a code span holds it: as git names it, or, when
// it holds a backtick or a control character (a newline would end the line
// and could start a heading of its own in a brief), Go-quoted with the
// backtick escaped too.
func checkPath(p string) string {
	if !strings.ContainsFunc(p, func(r rune) bool { return r == '`' || unicode.IsControl(r) }) {
		return p
	}
	return strings.ReplaceAll(strconv.Quote(p), "`", `\x60`)
}

func namesCheck(text string, c state.CheckChange) bool {
	if strings.Contains(text, c.Path) {
		return true
	}
	return c.Entry != "" && (strings.Contains(text, c.Entry) || strings.Contains(text, c.Entry+"/"))
}

// printChecks writes evidence's section after its table, with a blank line.
func printChecks(w io.Writer, section string) error {
	if section == "" {
		return nil
	}
	_, err := fmt.Fprint(w, "\n"+section)
	return err
}
