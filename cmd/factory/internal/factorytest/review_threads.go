package factorytest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/state"
)

// ReviewFakeGH answers pr list with the open pull request in $GH_PRS and
// api graphql with the threads in $GH_THREADS, logs every call to $GH_LOG,
// and fails on anything else.
const ReviewFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
case "$1 $2" in
"pr list") cat "$GH_PRS" ;;
"api graphql") cat "$GH_THREADS" ;;
*) echo "fake gh: unknown call: $*" >&2; exit 1 ;;
esac
`

// ReviewGH writes the fake's answers: T-1's open pull request with body,
// and threads as GitHub's GraphQL shapes them.
func ReviewGH(t *testing.T, body string, threads []map[string]any) (env []string, logFile string) {
	return ReviewGHMore(t, body, threads, false)
}

// ReviewGHMore is ReviewGH with, when more, the threads split into two
// pages, printed one after the other as gh api graphql --paginate does.
func ReviewGHMore(t *testing.T, body string, threads []map[string]any, more bool) (env []string, logFile string) {
	t.Helper()
	d := ToolsPathDir(t, map[string]string{"gh": ReviewFakeGH})
	s := t.TempDir()
	prs, _ := json.Marshal([]map[string]any{{"number": 9, "state": "OPEN", "url": "https://example.com/pr/9", "body": body}})
	page := func(nodes []map[string]any, next bool) []byte {
		b, _ := json.Marshal(map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": map[string]any{"reviewThreads": map[string]any{"pageInfo": map[string]any{"hasNextPage": next, "endCursor": "c1"}, "nodes": nodes}}}}})
		return b
	}
	resp := page(threads, false)
	if more && len(threads) > 1 {
		resp = append(append(page(threads[:1], true), '\n'), page(threads[1:], false)...)
	}
	for p, b := range map[string][]byte{"prs": prs, "threads": resp} {
		if err := os.WriteFile(filepath.Join(s, p), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	logFile = filepath.Join(s, "log")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_PRS=" + filepath.Join(s, "prs"), "GH_THREADS=" + filepath.Join(s, "threads")}, logFile
}

// ReviewRepo is ShipPRRepo (T-1 claimed, built, judged and gated in its
// worktree) and the pull request body factory pr writes for its head.
func ReviewRepo(t *testing.T, extra string) (w, body string) {
	t.Helper()
	w, wt, _ := ShipPRRepo(t, extra)
	code := ClaimGit(wt, "rev-list", "-1", "HEAD", "--", ".", ":(exclude)docs/work-items")
	return w, "## Evidence\n\nrows\n\n## Tests judge\n\n" + state.CoversHead(code, code) + ": outside docs/work-items.\n\n## Not checked\n\n- none\n"
}
