package factorytest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// MergeJudgeFakeGH is a forge on which T-1's pull request is open, not a
// draft, mergeable, at the pushed branch's head, with factory/gate green
// and no review threads (T-087). pr list prints $GH_PRLIST, so a test sets
// the body the engine reads; every call is logged to $GH_LOG, and pr edit
// and pr create copy the body they are given to $GH_BODY.
const MergeJudgeFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
case "$1 $2" in
"pr list") cat "$GH_PRLIST" ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[]}}}}}' ;;
"pr view") printf '{"number":7,"state":"OPEN","isDraft":false,"mergeable":"MERGEABLE","headRefOid":"%s","files":[],"statusCheckRollup":[]}\n' "$(git rev-parse origin/feat/T-1-ship-it)" ;;
"pr merge"|"pr ready") ;;
"pr edit"|"pr create") for a in "$@"; do [ "$prev" = --body-file ] && cp "$a" "$GH_BODY"; prev="$a"; done; echo https://forge.test/pr/7 ;;
"repo view") echo https://forge.test/o/r ;;
*) case "$1" in api) echo '{"statuses":[{"context":"factory/gate","state":"success"}]}' ;; *) exit 1 ;; esac ;;
esac
`

// MergeRubric is the fixture's merge rubric, on the base.
const MergeRubric = "# Merge rubric\n\n## R-1 Additive\n\nA change that only adds code is fine to merge: Low risk.\n\n## R-2 Migrations\n\nA change under db/migrate/ is held for the owner: High risk.\n"

// MergeJudge is a fixture for the merge judge (T-087): T-1 shipped under
// merge: self with the tests judge, a passing tests verdict, a current
// passing gate record and the done commit, pushed, with the rubric at
// docs/merge-rubric.md on the base and named by the adapter when rubric
// is set. Env puts MergeJudgeFakeGH first on PATH, its pull request's body
// naming the head the tests verdict covers.
type MergeJudge struct {
	W, WT, Branch string
	Env           []string
	Log, Body     string
}

// NewMergeJudge builds the fixture; extra adds adapter lines.
func NewMergeJudge(t *testing.T, rubric bool, extra string) *MergeJudge {
	t.Helper()
	lines := "forge: github\nmerge: self\njudges: [tests]\n" + extra
	if rubric {
		lines += "merge_rubric: docs/merge-rubric.md\n"
	}
	w, wt, branch := ShipPRRepoFiles(t, "true", lines, map[string]string{"docs/merge-rubric.md": MergeRubric}, nil)
	if out, errs, err := ToolsRun(Bin, w, "--offline", "done", "T-1"); err != nil {
		t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
	}
	ToolsGit(t, wt, "push", "-q", "origin", branch)
	d := ToolsPathDir(t, map[string]string{"gh": MergeJudgeFakeGH})
	s := t.TempDir()
	m := &MergeJudge{W: w, WT: wt, Branch: branch, Log: filepath.Join(s, "log"), Body: filepath.Join(s, "body")}
	list := filepath.Join(s, "prlist")
	m.Env = []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + m.Log, "GH_BODY=" + m.Body, "GH_PRLIST=" + list}
	m.SetBody(t, "## Risk classification\n\n- [ ] **Low risk**\n- [x] **High risk**\n")
	return m
}

// SetBody sets the pull request's body to text and a Tests judge section
// naming the head the current tests verdict covers, as factory pr writes it.
func (m *MergeJudge) SetBody(t *testing.T, text string) {
	t.Helper()
	verdict := ""
	for _, l := range strings.Split(ClaimGit(m.WT, "show", "HEAD:docs/work-items/T-1/judgments/tests.md"), "\n") {
		if v, ok := strings.CutPrefix(l, "sha: "); ok {
			verdict = strings.TrimSpace(v)
		}
	}
	code := ClaimGit(m.WT, "rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
	body := text + "\n## Tests judge\n\n" + state.CoversHead(verdict, code) + "\n"
	b, err := json.Marshal([]map[string]any{{"number": 7, "state": "OPEN", "url": "https://forge.test/pr/7", "body": body, "isDraft": false}})
	if err != nil {
		t.Fatal(err)
	}
	list := ""
	for _, e := range m.Env {
		if v, ok := strings.CutPrefix(e, "GH_PRLIST="); ok {
			list = v
		}
	}
	if err := os.WriteFile(list, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Verdict commits T-1's merge verdict at the worktree's head, as the merge
// judge would, and pushes it; it returns the sha the verdict names.
func (m *MergeJudge) Verdict(t *testing.T, verdict, box, reason string) string {
	t.Helper()
	sha := ClaimGit(m.WT, "rev-parse", "HEAD")
	ToolsWrite(t, m.WT, "docs/work-items/T-1/judgments/merge.md", "---\njudge: merge\nverdict: "+verdict+"\nsha: "+sha+"\nbox: "+box+"\nreason: "+strconv.Quote(reason)+"\n---\n\n| Rule | Applies | Reading |\n|---|---|---|\n| R-1 Additive | yes | a/ only |\n\n## Findings\n\n- R-1 Additive: "+reason+"\n", 0o644)
	ToolsGit(t, m.WT, "add", "-A")
	ToolsGit(t, m.WT, "commit", "-qm", "docs(T-1): merge judged")
	ToolsGit(t, m.WT, "push", "-q", "origin", m.Branch)
	return sha
}

// Commit commits path with body on T-1's branch and pushes it.
func (m *MergeJudge) Commit(t *testing.T, path, body string) {
	t.Helper()
	ToolsWrite(t, m.WT, path, body, 0o644)
	ToolsGit(t, m.WT, "add", "-A")
	ToolsGit(t, m.WT, "commit", "-qm", "more "+path)
	ToolsGit(t, m.WT, "push", "-q", "origin", m.Branch)
}

// Logged is the fake gh's log.
func (m *MergeJudge) Logged(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(m.Log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}
