package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ownerFakeGH is a forge on which T-1's pull request is open, not a draft,
// mergeable, at the pushed branch's head, with factory/gate green and no
// review threads, and that logs every call to $GH_LOG: everything the
// merge tool asks before it merges says merge, so only the hand-off stops
// it. pr edit copies the body it is given to $GH_BODY.
const ownerFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
case "$1 $2" in
"pr list") echo '[{"number":7,"state":"OPEN","url":"https://forge.test/pr/7","body":"","isDraft":false}]' ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[]}}}}}' ;;
"pr view") printf '{"number":7,"state":"OPEN","isDraft":false,"mergeable":"MERGEABLE","headRefOid":"%s","files":[],"statusCheckRollup":[]}\n' "$(git rev-parse origin/feat/T-1-ship-it)" ;;
"pr merge"|"pr ready") ;;
"pr edit") for a in "$@"; do [ "$prev" = --body-file ] && cp "$a" "$GH_BODY"; prev="$a"; done ;;
"repo view") echo https://forge.test/o/r ;;
*) case "$1" in api) echo '{"statuses":[{"context":"factory/gate","state":"success"}]}' ;; *) exit 1 ;; esac ;;
esac
`

func TestGateOwnerExitHandsOff(t *testing.T) {
	t.Parallel()
	t.Run("BUG-024 AC-3: a draft opened for gate_owner_exit reads shipped, next none, with a DETAIL naming the owner's reading; next skips it, merge self does not merge it, and a push ends the hand-off", func(t *testing.T) {
		w, wt, branch := shipPRRepoFiles(t, "exit 3", "forge: github\nmerge: self\njudges: []\ngate_owner_exit: 3\n", nil, nil)
		// Done on the branch, as the ship leaves it, then the gate at the
		// tip: the merge tool's own done check would let it merge.
		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate T-1 (exit 3, gate_owner_exit 3) exited %d:\n%s%s", code, out, errs)
		}
		toolsGit(t, wt, "push", "-q", "origin", branch)
		d := toolsPathDir(t, map[string]string{"gh": ownerFakeGH})
		logFile := filepath.Join(t.TempDir(), "log")
		bodyFile := filepath.Join(t.TempDir(), "body")
		env := []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_BODY=" + bodyFile}
		// pr's body says the hand-off while it holds.
		if out, errs, code := shipRun(t, w, env, "pr", "T-1"); code != 0 || !strings.Contains(shipRead(t, bodyFile), "gate_owner_exit") {
			t.Fatalf("factory pr T-1 at the hand-off exited %d, its body without the hand-off:\n%s%s\n%s", code, out, errs, shipRead(t, bodyFile))
		}

		r := mergeRow(t, w, env, "T-1", "status")
		if r == nil || r["state"] != "shipped" || r["next"] != "none" {
			t.Fatalf("status row %v, want shipped, next none", r)
		}
		out, _, _ := shipRun(t, w, env, "status")
		if !strings.Contains(out, "the draft waits on the owner's reading of the gate") {
			t.Errorf("status's DETAIL does not say the draft waits on the owner:\n%s", out)
		}
		if out, _, _ := shipRun(t, w, env, "next"); strings.Contains(out, "T-1") {
			t.Errorf("factory next names the handed-off T-1: %q", out)
		}
		out, errs, code := shipRun(t, w, env, "merge", "T-1")
		if code != 0 || !strings.Contains(out, "not merged") {
			t.Errorf("merge T-1 exited %d: %s%s", code, out, errs)
		}
		if b, _ := os.ReadFile(logFile); strings.Contains(string(b), "pr merge") {
			t.Errorf("the hand-off draft was merged:\n%s", b)
		}

		// A push of any commit after the gate's record ends the hand-off:
		// items only, then code.
		for _, c := range []struct{ path, body string }{
			{"docs/work-items/T-1/ship-notes.md", "## Summary\n\nmore notes\n"},
			{"a/two.go", "package a\n"},
		} {
			toolsWrite(t, wt, c.path, c.body, 0o644)
			toolsGit(t, wt, "add", "-A")
			toolsGit(t, wt, "commit", "-qm", "more "+c.path)
			toolsGit(t, wt, "push", "-q", "origin", branch)
			r = mergeRow(t, w, env, "T-1", "status")
			if r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
				t.Errorf("after a push of %s: row %v, want shipped, next sf-ship (the ship runs the gate again)", c.path, r)
			}
			if out, _, _ := shipRun(t, w, env, "status"); strings.Contains(out, "owner's reading") {
				t.Errorf("after a push of %s the hand-off survives:\n%s", c.path, out)
			}
			// pr reads the hand-off by the same rule as status.
			if out, errs, code := shipRun(t, w, env, "pr", "T-1"); code != 0 || strings.Contains(shipRead(t, bodyFile), "gate_owner_exit") {
				t.Errorf("after a push of %s, factory pr exited %d and its body still hands off:\n%s%s\n%s", c.path, code, out, errs, shipRead(t, bodyFile))
			}
		}
	})

	t.Run("BUG-024 AC-3: with no gate_owner_exit the same gate is a red pull request as today: shipped, next sf-ship, no hand-off", func(t *testing.T) {
		w, wt, branch := shipPRRepoFiles(t, "false", "forge: github\nmerge: self\njudges: []\n", nil, nil)
		toolsGit(t, wt, "push", "-q", "origin", branch)
		env, _ := mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" || r["owner_reads"] != nil {
			t.Errorf("status row %v, want shipped, next sf-ship, no owner_reads", r)
		}
	})
}
