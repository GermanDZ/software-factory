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

// AcceptanceHeading heads the report of the acceptance tests a build
// changes (T-127), in evidence, the pull request and the tests judge's
// brief.
const AcceptanceHeading = "## Acceptance tests changed"

// AcceptanceIntro is that section's fixed sentence; like checksIntro it
// names no sha or date (D-024 §2).
const AcceptanceIntro = "The branch changes acceptance tests another session wrote before the build, against the commit that recorded them in the item's `acceptance.md`. A decision the branch adds should say why. Nothing is gated on this list."

// acceptanceSection is the acceptance tests head changes since their
// record's commit, "" with no record or no change; decisions as for
// checksSection.
func acceptanceSection(env Env, head string, decisions bool) string {
	changes, err := env.Engine.AcceptanceChanged(head, env.Vars.ID)
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: acceptance tests changed: %v\n", err)
		return AcceptanceHeading + "\n\nThe changed acceptance tests could not be read: git could not diff them against their record's commit.\n"
	}
	if len(changes) == 0 {
		return ""
	}
	var named map[string][]string
	if decisions {
		named = checksNamed(env, head, changes)
	}
	return AcceptanceHeading + "\n\n" + AcceptanceIntro + "\n\n" + ChecksLines(changes, named)
}

// changedSections is the checks section, then the acceptance one, each
// present only when it says something, a blank line between them.
func changedSections(env Env, head string, decisions bool) string {
	var parts []string
	for _, s := range []string{checksSection(env, head, decisions), acceptanceSection(env, head, decisions)} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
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

// namesCheck says whether text names the changed path or its checks
// entry as a whole path: tools/process does not name tools/processor/.
func namesCheck(text string, c state.CheckChange) bool {
	return mentions(text, c.Path) || (c.Entry != "" && mentions(text, c.Entry))
}

// mentions finds p in text with a path boundary on each side: before it
// nothing that continues a path, after it the end, a "/", or anything but
// a path character (a "." only when it ends the sentence).
func mentions(text, p string) bool {
	pathChar := func(b byte) bool {
		return b == '_' || b == '-' || b == '.' || b == '/' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	for i := 0; ; {
		j := strings.Index(text[i:], p)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(p)
		i = start + 1
		if start > 0 && pathChar(text[start-1]) {
			continue
		}
		if end == len(text) || text[end] == '/' || !pathChar(text[end]) {
			return true
		}
		if text[end] == '.' && (end+1 == len(text) || !pathChar(text[end+1])) {
			return true
		}
	}
}

// printChecks writes evidence's section after its table, with a blank line.
func printChecks(w io.Writer, section string) error {
	if section == "" {
		return nil
	}
	_, err := fmt.Fprint(w, "\n"+section)
	return err
}
