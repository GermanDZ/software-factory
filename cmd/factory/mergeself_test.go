package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mergeFakeGH answers pr list with T-1's pull request in $GH_PR_STATE
// (OPEN when the file is missing), api graphql with no review threads, and
// logs every call to $GH_LOG; anything else fails, so the engine is seen
// to ask the forge nothing more (it reads no draft flag and no status).
const mergeFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
st=OPEN
[ -f "$GH_PR_STATE" ] && st=$(cat "$GH_PR_STATE")
case "$1 $2" in
"pr list") echo '[{"number":7,"state":"'"$st"'","url":"https://forge.test/pr/7","body":"","isDraft":false}]' ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[]}}}}}' ;;
*) echo "fake gh: unknown call: $*" >&2; exit 1 ;;
esac
`

// mergeGH is the environment that puts mergeFakeGH first on PATH, and the
// file its pull request's state is read from.
func mergeGH(t *testing.T) (env []string, stateFile string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": mergeFakeGH})
	s := t.TempDir()
	stateFile = filepath.Join(s, "state")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + filepath.Join(s, "log"), "GH_PR_STATE=" + stateFile}, stateFile
}

// mergeShipped is a T-1 shipped with an open pull request: its work and
// gate record pushed, under the given merge and no judge (so no tests
// verdict has to name the head in the body), plus extra adapter lines.
func mergeShipped(t *testing.T, merge, extra string) (w, wt, branch string) {
	t.Helper()
	w, wt, branch = shipPRRepo(t, "merge: "+merge+"\nforge: github\njudges: []\n"+extra)
	toolsGit(t, wt, "push", "-q", "origin", branch)
	return w, wt, branch
}

// mergeRows decodes factory's --json stream (status or next).
func mergeRows(t *testing.T, out string) map[string]map[string]any {
	t.Helper()
	rows := map[string]map[string]any{}
	dec := json.NewDecoder(strings.NewReader(out))
	for dec.More() {
		var r map[string]any
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("--json: %v\n%s", err, out)
		}
		id, _ := r["id"].(string)
		rows[id] = r
	}
	return rows
}

// mergeRow is id's row of factory --json <args>, run from w with env.
func mergeRow(t *testing.T, w string, env []string, id string, args ...string) map[string]any {
	t.Helper()
	out, errs, code := shipRun(t, w, env, append([]string{"--json"}, args...)...)
	if code != 0 {
		t.Fatalf("factory --json %v exited %d:\n%s%s", args, code, out, errs)
	}
	return mergeRows(t, out)[id]
}

func TestMergeSelfShipped(t *testing.T) {
	t.Run("T-035 AC-4: under merge self a shipped pull request reads next sf-ship in status and next, and under merge owner next merge, not named by next", func(t *testing.T) {
		w, _, _ := mergeShipped(t, "self", "")
		env, _ := mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
			t.Fatalf("merge self: status row %v, want shipped → sf-ship", r)
		}
		if r := mergeRow(t, w, env, "T-1", "next"); r == nil || r["next"] != "sf-ship" {
			t.Fatalf("merge self: factory next does not take the shipped T-1: %v", r)
		}

		w, _, _ = mergeShipped(t, "owner", "")
		env, _ = mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "merge" {
			t.Fatalf("merge owner: status row %v, want shipped → merge", r)
		}
		out, _, _ := shipRun(t, w, env, "next")
		if strings.Contains(out, "T-1") {
			t.Errorf("merge owner: factory next names the shipped T-1: %q", out)
		}
	})

	t.Run("T-035 AC-4: under merge self with forge none a shipped item is not read, so nothing changes there", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "merge: self\nforge: none\njudges: []\n")
		out, errs, code := shipRun(t, w, nil, "--json", "state", "T-1")
		if code != 0 || strings.Contains(out, `"shipped"`) {
			t.Fatalf("forge none: state %d %s%s", code, out, errs)
		}
	})

	t.Run("T-035 AC-3: once the forge reports the pull request merged, status reads the item done from the base, never shipped or next merge", func(t *testing.T) {
		w, wt, branch := mergeShipped(t, "self", "")
		env, stateFile := mergeGH(t)
		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		toolsGit(t, wt, "push", "-q", "origin", branch)
		// The merge as gh pr merge --merge leaves it: a merge commit on the
		// base, the branch left in place.
		toolsGit(t, w, "fetch", "-q", "origin")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge pull request #7", "origin/"+branch)
		toolsGit(t, w, "push", "-q", "origin", "main")
		if err := os.WriteFile(stateFile, []byte("MERGED"), 0o644); err != nil {
			t.Fatal(err)
		}
		r := mergeRow(t, w, env, "T-1", "status", "--all")
		if r == nil || r["state"] != "done" {
			t.Fatalf("after the merge: row %v, want done", r)
		}
		if r["next"] == "merge" || r["next"] == "sf-ship" {
			t.Errorf("a merged item reads next %v", r["next"])
		}
		out, _, _ := shipRun(t, w, env, "status")
		if strings.Contains(out, "T-1 ") {
			t.Errorf("factory status still lists the merged T-1:\n%s", out)
		}
	})
}
