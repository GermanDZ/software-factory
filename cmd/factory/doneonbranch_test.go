package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// noPRFakeGH answers pr list with no pull request, logs every call to
// $GH_LOG, and fails on anything else.
const noPRFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
case "$1 $2" in
"pr list") echo '[]' ;;
*) echo "fake gh: unknown call: $*" >&2; exit 1 ;;
esac
`

// doneRow is T-1's row of factory status's output, or "".
func doneRow(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "T-1 ") {
			return l
		}
	}
	return ""
}

func TestDoneOnlyOnItsBranchOnTheBinary(t *testing.T) {
	t.Parallel()
	plugin := plugPlugin(t, t.TempDir())

	t.Run("BUG-011 AC-1: factory status lists an item done only on its branch with no pull request, verified and next sf-ship, with a note", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		if got := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(got, "status: done") {
			t.Fatalf("factory done left no status: done on the branch:\n%s", got)
		}
		fake := toolsPathDir(t, map[string]string{"gh": noPRFakeGH})
		logFile := filepath.Join(t.TempDir(), "gh.log")
		out, errs, code := shipRun(t, w, []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile}, "status")
		if code != 0 {
			t.Fatalf("factory status exited %d:\n%s%s", code, out, errs)
		}
		row := doneRow(out)
		for _, want := range []string{"verified", "sf-ship", "done on its branch, but no pull request: not shipped"} {
			if !strings.Contains(row, want) {
				t.Errorf("T-1's row lacks %q:\n%s", want, out)
			}
		}
		if log := shipRead(t, logFile); !strings.Contains(log, "pr list") {
			t.Errorf("the forge was not asked for the branch's pull request:\n%s", log)
		}
	})

	t.Run("BUG-011 AC-2: factory step on a ship that commits status done and opens no pull request logs no advance and says the item is not shipped", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		if out, _, _ := shipRun(t, w, nil, "--offline", "state", "T-1"); !strings.Contains(out, "verified") {
			t.Fatalf("before the step, want verified: %s", out)
		}
		// The fake ship session runs factory done and ends: no factory pr.
		dir := toolsPathDir(t, map[string]string{
			"gh": noPRFakeGH,
			"claude": "#!/bin/sh\ncat > /dev/null\ncd '" + wt + "' && '" + bin + "' --offline done T-1 >&2 || exit 1\n" +
				`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"shipped"}'` + "\n",
		})
		env := plugEnv(t.TempDir(), dir, "FACTORY_PLUGIN_DIR="+plugin, "GH_LOG="+filepath.Join(t.TempDir(), "gh.log"))
		stdout, stderr, err := plugRun(t, bin, env, "--repo", w, "step", "T-1")
		if err != nil {
			t.Fatalf("factory step: %v\n%s%s", err, stdout, stderr)
		}
		if got := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(got, "status: done") {
			t.Fatalf("the fake session left no status: done on the branch:\n%s", got)
		}
		raw := shipRead(t, filepath.Join(claimGit(w, "rev-parse", "--path-format=absolute", "--git-common-dir"), "factory", "runs.jsonl"))
		var last struct{ Item, Step, Outcome, Reached string }
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil {
			t.Fatalf("run log: %v\n%s", err, raw)
		}
		if last.Item != "T-1" || last.Step != "ship" || last.Outcome == "advanced" || last.Reached == "done" {
			t.Errorf("run log entry: %+v, want T-1's ship, not advanced, not done\n%s", last, raw)
		}
		if strings.Contains(stdout, "advanced") || !strings.Contains(stdout+stderr, "not shipped") {
			t.Errorf("factory step's output does not say T-1 is not shipped:\n%s%s", stdout, stderr)
		}
	})
}
