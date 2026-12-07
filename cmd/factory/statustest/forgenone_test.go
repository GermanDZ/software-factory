package statustest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// exit4FakeGH logs each call and exits 4, as gh does on a repository with
// no GitHub remote.
const exit4FakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
echo "fake gh: no GitHub remote" >&2
exit 4
`

const lookupFailed = "pull request lookup failed"

// forgeRepo is a clone whose adapter says the forge given, with T-1
// claimed on a pushed branch and a proposed D-1 whose docs/D-1-judge
// branch is pushed. It returns the clone and the env of a gh that exits 4
// and logs each call to the file it returns.
func forgeRepo(t *testing.T, forge string) (w string, env []string, logFile string) {
	t.Helper()
	w, _ = factorytest.ClaimRepo(t, "forge: "+forge+"\ndecisions: docs/decisions\n", map[string]string{
		"T-1": factorytest.ClaimItem("T-1", "Claim it", "pending", "bug"),
	})
	git := func(args ...string) {
		t.Helper()
		factorytest.ToolsGit(t, w, args...)
	}
	toolsWrite(t, w, "docs/decisions/D-1.md", "# D-1 — Do the thing\n\n**status**: proposed\n\nText.\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "D-1")
	git("push", "-q", "origin", "main")
	if out, errs, err := toolsRun(factorytest.Bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	if factorytest.ClaimGit(w, "rev-parse", "--verify", "-q", "origin/fix/T-1-claim-it") == "" {
		t.Fatalf("the claim pushed no fix/T-1-claim-it:\n%s", factorytest.ClaimGit(w, "branch", "-a"))
	}
	git("switch", "-q", "-c", "docs/D-1-judge")
	toolsWrite(t, w, "docs/decisions/judgments/D-1.md", "---\nverdict: accept\n---\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "D-1 judged")
	git("push", "-q", "-u", "origin", "docs/D-1-judge")
	git("switch", "-q", "main")
	logFile = filepath.Join(t.TempDir(), "gh.log")
	fake := factorytest.ToolsPathDir(t, map[string]string{"gh": exit4FakeGH})
	env = []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile}
	return w, env, logFile
}

// forgeRun runs factory with env and fails the test on a non-zero exit.
func forgeRun(t *testing.T, w string, env []string, args ...string) string {
	t.Helper()
	out, errs, code := factorytest.ShipRun(t, w, env, args...)
	if code != 0 {
		t.Fatalf("factory %v exited %d:\n%s%s", args, code, out, errs)
	}
	return out + errs
}

// rowOf is the line of out whose first field is id.
func rowOf(out, id string) string {
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) > 0 && f[0] == id {
			return l
		}
	}
	return ""
}

func ghCalls(t *testing.T, logFile string) string {
	t.Helper()
	b, err := os.ReadFile(logFile)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestForgeNoneAsksNoPullRequest(t *testing.T) {
	t.Parallel()

	t.Run("BUG-028 AC-1: under forge none, with a pushed item branch and a gh that exits 4, factory status --all prints no row noting pull request lookup failed, in the table or in --json", func(t *testing.T) {
		t.Parallel()
		w, env, _ := forgeRepo(t, "none")
		table := forgeRun(t, w, env, "status", "--all")
		row := rowOf(table, "T-1")
		if row == "" || !strings.Contains(row, "fix/T-1-claim-it") {
			t.Fatalf("status --all lists no T-1 row on its branch:\n%s", table)
		}
		if strings.Contains(table, lookupFailed) {
			t.Errorf("status --all notes %q under forge none:\n%s", lookupFailed, table)
		}
		js := forgeRun(t, w, env, "--json", "status", "--all")
		if !strings.Contains(js, `"T-1"`) {
			t.Fatalf("status --all --json lists no T-1:\n%s", js)
		}
		if strings.Contains(js, lookupFailed) {
			t.Errorf("status --all --json notes %q under forge none:\n%s", lookupFailed, js)
		}
	})

	t.Run("BUG-028 AC-2: under forge none, factory state and factory brief for the claimed item print no pull request lookup failed note", func(t *testing.T) {
		t.Parallel()
		w, env, _ := forgeRepo(t, "none")
		st := forgeRun(t, w, env, "state", "T-1")
		if !strings.Contains(st, "claimed") {
			t.Fatalf("state T-1 does not read claimed:\n%s", st)
		}
		br := forgeRun(t, w, env, "brief", "T-1")
		if !strings.Contains(br, "# ") || !strings.Contains(br, "T-1") {
			t.Fatalf("brief T-1 printed no brief:\n%s", br)
		}
		for name, out := range map[string]string{"state": st, "brief": br} {
			if strings.Contains(out, lookupFailed) {
				t.Errorf("factory %s T-1 notes %q under forge none:\n%s", name, lookupFailed, out)
			}
		}
	})

	t.Run("BUG-028 AC-3: under forge none, with a decision's docs/D-NNN-judge branch pushed, its row in factory status --all holds no pull request lookup failed note", func(t *testing.T) {
		t.Parallel()
		w, env, _ := forgeRepo(t, "none")
		out := forgeRun(t, w, env, "status", "--all")
		row := rowOf(out, "D-1")
		if row == "" {
			t.Fatalf("status --all lists no D-1:\n%s", out)
		}
		if strings.Contains(row, lookupFailed) {
			t.Errorf("D-1's row notes %q under forge none:\n%s", lookupFailed, row)
		}
	})

	t.Run("BUG-028 AC-4: under forge none, factory status --all, state and brief run no gh", func(t *testing.T) {
		t.Parallel()
		w, env, logFile := forgeRepo(t, "none")
		for _, args := range [][]string{{"status", "--all"}, {"--json", "status", "--all"}, {"state", "T-1"}, {"brief", "T-1"}} {
			forgeRun(t, w, env, args...)
			if calls := ghCalls(t, logFile); calls != "" {
				t.Errorf("factory %v ran gh under forge none:\n%s", args, calls)
			}
		}
	})

	t.Run("BUG-028: under forge github the same failing gh still notes pull request lookup failed on the item's and the decision's rows", func(t *testing.T) {
		t.Parallel()
		w, env, logFile := forgeRepo(t, "github")
		out := forgeRun(t, w, env, "status", "--all")
		for _, id := range []string{"T-1", "D-1"} {
			if row := rowOf(out, id); !strings.Contains(row, lookupFailed) {
				t.Errorf("%s's row lacks %q under forge github:\n%s", id, lookupFailed, out)
			}
		}
		if st := forgeRun(t, w, env, "state", "T-1"); !strings.Contains(st, lookupFailed) {
			t.Errorf("state T-1 lacks %q under forge github:\n%s", lookupFailed, st)
		}
		if calls := ghCalls(t, logFile); !strings.Contains(calls, "pr list") {
			t.Errorf("gh was not asked for a pull request under forge github:\n%s", calls)
		}
	})
}
