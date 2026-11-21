package brief

import (
	"fmt"
	"slices"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// MaxEarlierRounds and MaxEarlierFindings cap the earlier part: the last
// rounds shown with their findings, and the findings shown per round; the
// rest are named by file and commit (D-079 §5).
const (
	MaxEarlierRounds   = 5
	MaxEarlierFindings = 10
)

// earlier writes the "## Earlier rounds" part (T-054, D-079 §5): every
// earlier tests verdict in ref's first-parent history (Engine.Earlier), the
// "## Not checked" lines of the item's ship-notes.md at ref, and the command
// that lists the branch's own commits since the latest verdict's sha. It is
// read from git, as the rest of the brief; a git error is a line in the
// part, never the brief's error (D-001). With findings false (an observed
// tests judge, in any brief but the judge's own, D-126 §4) each round is
// named without its findings.
func earlier(b *strings.Builder, e *state.Engine, ref, id string, findings bool) {
	items := e.Adapter.ItemsDir
	verdict := items + "/" + id + "/judgments/tests.md"
	notesPath := items + "/" + id + "/ship-notes.md"
	b.WriteString("\n## Earlier rounds\n\n")
	rs, err := e.Earlier(ref, id, "tests")
	if err != nil {
		fmt.Fprintf(b, "The tests verdict's history could not be read (%s): read it with `git log --first-parent -p -- %s`.\n\n", strings.TrimSpace(err.Error()), verdict)
	}
	// The lines the base already holds are an earlier stage's, merged.
	notes, _ := e.Show(ref, notesPath)
	baseNotes, _ := e.Show(e.Adapter.Base, notesPath)
	var left []string
	for _, l := range tools.NotChecked(string(notes)) {
		if !slices.Contains(tools.NotChecked(string(baseNotes)), l) {
			left = append(left, l)
		}
	}
	if err == nil && len(rs) == 0 && len(left) == 0 {
		fmt.Fprintf(b, "None: the branch's history holds no earlier tests verdict and `%s` has no `## Not checked` lines.\n", notesPath)
		return
	}
	if len(rs) > 0 {
		if findings {
			fmt.Fprintf(b, "The tests judge's earlier verdicts on this branch, oldest first, each at the commit it reviewed, with its findings; a line with no severity is read as `Important`.\n")
		} else {
			fmt.Fprintf(b, "The tests judge's earlier verdicts on this branch, oldest first, each at the commit it reviewed.\n")
		}
		older := max(len(rs)-MaxEarlierRounds, 0)
		if older > 0 {
			fmt.Fprintf(b, "\n%d older round%s not shown: `git log --first-parent -- %s` lists them.\n", older, plural(older), verdict)
		}
		for i, r := range rs[older:] {
			fmt.Fprintf(b, "\n### Round %d: the tests judge at %s: %s (verdict commit %s; read it with `git show %s:%s`)\n\n", older+i+1, short(r.Subject), r.Verdict, short(r.Commit), short(r.Commit), verdict)
			if !findings {
				b.WriteString("Findings not carried: the tests judge is observed here (D-126), so its findings go to the pull request, not to this session.\n")
				continue
			}
			shown := r.Findings
			if len(shown) > MaxEarlierFindings {
				shown = shown[:MaxEarlierFindings]
			}
			for _, f := range shown {
				fmt.Fprintf(b, "- %s\n", f)
			}
			if rest := len(r.Findings) - len(shown); rest > 0 {
				fmt.Fprintf(b, "\n%d more in that file at %s.\n", rest, short(r.Commit))
			}
			if len(r.Findings) == 0 {
				b.WriteString("No findings listed.\n")
			}
		}
	}
	if len(left) > 0 {
		fmt.Fprintf(b, "\n### Left under Not checked\n\nWhat an earlier round left, with its reason, in `%s` at the branch:\n\n%s\n", notesPath, strings.Join(left, "\n"))
	}
	since := adapter.Short(e.Adapter.Base)
	for i := len(rs) - 1; i >= 0; i-- { // the latest round whose sha names a commit
		if e.IsCommit(rs[i].Subject) {
			since = short(rs[i].Subject)
			break
		}
	}
	fmt.Fprintf(b, "\nThe fix commits since, the branch's own outside `%s`: `git log --first-parent --no-merges --oneline %s..HEAD -- . ':(exclude)%s'`.\n", items, since, items)
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
