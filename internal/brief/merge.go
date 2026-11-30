package brief

import (
	"fmt"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// MaxPatch is how many bytes of the branch's patch the merge judge's brief
// carries; the rest is cut on a line boundary, with the command that reads
// it (T-087, D-155 §6).
const MaxPatch = 100000

// mergeRubric writes the merge rubric, read at the base, never the branch
// or the checkout (D-155 §1, as D-118 §2), and returns a note when the
// file it names is not at the base.
func mergeRubric(b *strings.Builder, e *state.Engine) []string {
	a := e.Adapter
	base := adapter.Short(a.Base)
	if a.MergeRubric == "" {
		// Said in the section only: a brief asked for by hand on an adapter
		// with no rubric is no fault of the base's (D-155 §6).
		b.WriteString("\n## The merge rubric\n\nThe adapter names no `merge_rubric`: there is no rubric to judge by.\n")
		return nil
	}
	t, ok := e.Show(a.Base, a.MergeRubric)
	if !ok {
		fmt.Fprintf(b, "\n## The merge rubric (`%s` at `%s`)\n\nThere is no `%s` at `%s`: there is no rubric to judge by.\n", a.MergeRubric, base, a.MergeRubric, base)
		return []string{fmt.Sprintf("merge rubric: %s is not at %s", a.MergeRubric, base)}
	}
	fmt.Fprintf(b, "\n## The merge rubric (`%s` at `%s`)\n\n%s\n", a.MergeRubric, base, Fence(t))
	return nil
}

// branchDiff writes the branch's own change against its merge-base, less
// items_dir and the bookkeeping paths: the --stat whole, the patch cut at
// MaxPatch bytes on a line boundary.
func branchDiff(b *strings.Builder, e *state.Engine, ref string) {
	a := e.Adapter
	cmd := fmt.Sprintf("git diff %s...%s %s", adapter.Short(a.Base), adapter.Short(ref), strings.Join(quoteSpec(a.WorkPathspec()), " "))
	fmt.Fprintf(b, "\n## The diff (`%s`)\n\n", cmd)
	if ref == a.Base {
		b.WriteString("No branch claims the item: there is no diff.\n")
		return
	}
	stat, patch, err := e.BranchDiff(ref)
	if err != nil {
		fmt.Fprintf(b, "The diff could not be read (%v): run the command above.\n", err)
		return
	}
	if strings.TrimSpace(patch) == "" {
		b.WriteString("The branch changes nothing outside the items directory.\n")
		return
	}
	cut := ""
	if len(patch) > MaxPatch {
		i := strings.LastIndexByte(patch[:MaxPatch], '\n')
		if i < 0 {
			i = MaxPatch - 1 // one line longer than the cut: cut inside it
		}
		cut = fmt.Sprintf("\nThe patch is cut at %d of its %d bytes: run the command above for the rest.\n", i+1, len(patch))
		patch = patch[:i+1]
	}
	fmt.Fprintf(b, "%s\n%s\n%s", Fence([]byte(stat)), Fence([]byte(patch)), cut)
}

// quoteSpec quotes each pathspec entry for a shell, "--" aside.
func quoteSpec(spec []string) []string {
	out := make([]string, len(spec))
	for i, s := range spec {
		if s != "--" {
			s = "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
		}
		out[i] = s
	}
	return out
}
