package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// failingFakeGH logs each call and fails every one, as a gh offline, not
// logged in or rate limited does.
const failingFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
echo "fake gh: cannot reach github.com" >&2
exit 1
`

// doneOnBranch is a shipPRRepo whose T-1 is verified, then done on its
// branch alone, as a ship that ran factory done leaves it.
func doneOnBranch(t *testing.T) (w, wt, branch string) {
	t.Helper()
	w, wt, branch = shipPRRepo(t, "")
	if out, _, _ := shipRun(t, w, nil, "--offline", "state", "T-1"); !strings.Contains(out, "verified") {
		t.Fatalf("before factory done, want verified: %s", out)
	}
	if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
		t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
	}
	if got := claimGit(wt, "show", "HEAD:docs/work-items/T-1.md"); !strings.Contains(got, "status: done") {
		t.Fatalf("factory done left no status: done on the branch:\n%s", got)
	}
	if got := claimGit(w, "show", "origin/main:docs/work-items/T-1.md"); strings.Contains(got, "status: done") {
		t.Fatalf("the base already reads done:\n%s", got)
	}
	return w, wt, branch
}

// failingGH is the env for a run whose gh fails every call, logging to the
// file it returns.
func failingGH(t *testing.T) (env []string, logFile string) {
	t.Helper()
	fake := toolsPathDir(t, map[string]string{"gh": failingFakeGH})
	logFile = filepath.Join(t.TempDir(), "gh.log")
	return []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile}, logFile
}

func statusRow(t *testing.T, w string, env []string, args ...string) string {
	t.Helper()
	out, errs, code := shipRun(t, w, env, args...)
	if code != 0 {
		t.Fatalf("factory %v exited %d:\n%s%s", args, code, out, errs)
	}
	row := doneRow(out)
	if row == "" {
		t.Fatalf("factory %v does not list T-1:\n%s%s", args, out, errs)
	}
	return row
}

func TestDoneOnItsBranchUnaskedOnTheBinary(t *testing.T) {
	t.Parallel()

	// Since BUG-041 (D-196) a failed lookup leaves no next step.
	t.Run("BUG-021 AC-1: factory status with a gh that fails lists an item done only on its branch as verified, saying the lookup failed, with no next step since BUG-041", func(t *testing.T) {
		w, wt, _ := doneOnBranch(t)
		toolsGit(t, wt, "push", "-q")
		env, logFile := failingGH(t)
		row := statusRow(t, w, env, "status")
		for _, want := range []string{"verified", "pull request lookup failed"} {
			if !strings.Contains(row, want) {
				t.Errorf("T-1's row lacks %q:\n%s", want, row)
			}
		}
		if f := strings.Fields(row); len(f) < 3 || f[1] != "verified" || f[2] != "none" {
			t.Errorf("T-1 does not read verified, next none:\n%s", row)
		}
		if log := shipRead(t, logFile); !strings.Contains(log, "pr list") {
			t.Errorf("the forge was not asked for the branch's pull request:\n%s", log)
		}
	})

	t.Run("BUG-021 AC-2: factory --offline status, with and without --all, lists an item done only on its branch as verified, next sf-ship, saying the forge was not asked", func(t *testing.T) {
		w, _, _ := doneOnBranch(t)
		for _, args := range [][]string{{"--offline", "status"}, {"--offline", "status", "--all"}} {
			row := statusRow(t, w, nil, args...)
			if f := strings.Fields(row); len(f) < 3 || f[1] != "verified" || f[2] != "sf-ship" {
				t.Errorf("factory %v: T-1 does not read verified, next sf-ship:\n%s", args, row)
			}
			for _, want := range []string{"verified", "sf-ship", "done on its branch, not yet in origin/main", "the forge was not asked about its pull request"} {
				if !strings.Contains(row, want) {
					t.Errorf("factory %v: T-1's row lacks %q:\n%s", args, want, row)
				}
			}
		}
	})

	t.Run("BUG-021 AC-3: once the base reads done, factory --offline status --all and factory status --all with a failing gh read the item done, with no next step and no done-on-its-branch note", func(t *testing.T) {
		w, wt, branch := doneOnBranch(t)
		toolsGit(t, wt, "push", "-q")
		toolsGit(t, w, "fetch", "-q")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge "+branch, "origin/"+branch)
		toolsGit(t, w, "push", "-q", "origin", "main")
		env, _ := failingGH(t)
		for _, run := range []struct {
			env  []string
			args []string
		}{{nil, []string{"--offline", "status", "--all"}}, {env, []string{"status", "--all"}}} {
			row := statusRow(t, w, run.env, run.args...)
			fields := strings.Fields(row)
			if len(fields) < 2 || fields[1] != "done" {
				t.Errorf("factory %v: T-1 does not read done:\n%s", run.args, row)
			}
			for _, not := range []string{"sf-", "done on its branch"} {
				if strings.Contains(row, not) {
					t.Errorf("factory %v: T-1's row holds %q:\n%s", run.args, not, row)
				}
			}
		}
	})
}
