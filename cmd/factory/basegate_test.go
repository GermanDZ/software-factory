package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The helpers here are prefixed bgate*, so they sit beside the other test
// files' without clashing; they reuse claimRepo, claimItem, claimGit,
// claimSame, toolsWrite, toolsGit, toolsPathDir, shipRun and shipRead.

// bgateScript is a gate that writes the directory it ran in and its HEAD
// to $BGATE_OUT, prints 40 numbered lines and fails when red.txt is in
// the tree it runs on.
const bgateScript = "#!/bin/sh\npwd > \"$BGATE_OUT\"\ngit rev-parse HEAD >> \"$BGATE_OUT\"\ni=1\nwhile [ $i -le 40 ]; do echo \"line $i\"; i=$((i+1)); done\nif [ -f red.txt ]; then echo RED; exit 3; fi\n"

const bgateCmd = "sh ci/bgate.sh"

// bgateRepo is a bare origin and a clone w whose origin/main holds an
// adapter with the gate command, the extra adapter lines, T-1 and
// ci/bgate.sh. T-1 is claimed with the real binary, so a second worktree
// is registered; a third is registered with its directory gone (what a
// global prune would drop); an untracked file sits in w. A later commit
// on origin's main (later.txt, and red.txt when red) is not yet in w's
// refs/remotes/origin/main, so only a fetch brings it. It returns w and
// the later commit's sha, the tip gate --base must run at.
func bgateRepo(t *testing.T, extra string, red bool) (w, tip string) {
	t.Helper()
	w, _ = claimRepo(t, "commands:\n  gate: "+bgateCmd+"\n"+extra, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	toolsWrite(t, w, "ci/bgate.sh", bgateScript, 0o755)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "gate script")
	toolsGit(t, w, "push", "-q", "origin", "main")
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	gone := filepath.Join(t.TempDir(), "gone")
	toolsGit(t, w, "worktree", "add", "-q", "--detach", gone, "HEAD")
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	old := claimGit(w, "rev-parse", "refs/remotes/origin/main")
	toolsWrite(t, w, "later.txt", "later\n", 0o644)
	if red {
		toolsWrite(t, w, "red.txt", "red\n", 0o644)
	}
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "later on main")
	tip = claimGit(w, "rev-parse", "HEAD")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "reset", "-q", "--hard", old)
	toolsGit(t, w, "update-ref", "refs/remotes/origin/main", old)
	toolsWrite(t, w, "untracked.txt", "mine\n", 0o644)
	return w, tip
}

// bgateSnapshot is what gate --base must leave as it was: every local
// branch, the checkout's HEAD and files, and the registered worktrees.
func bgateSnapshot(w string) string {
	return strings.Join([]string{
		claimGit(w, "for-each-ref", "refs/heads"),
		claimGit(w, "rev-parse", "HEAD"),
		claimGit(w, "symbolic-ref", "-q", "HEAD"),
		claimGit(w, "status", "--porcelain", "--untracked-files=all"),
		claimGit(w, "worktree", "list", "--porcelain"),
	}, "\n--\n")
}

// bgateRun runs factory --offline gate --base in w with the extra
// environment; it returns stdout, stderr, the exit code, and what the gate
// script wrote: the directory it ran in and its HEAD.
func bgateRun(t *testing.T, w string, env ...string) (out, errs string, code int, ranDir, ranHead string) {
	t.Helper()
	outFile := filepath.Join(t.TempDir(), "ran")
	out, errs, code = shipRun(t, w, append([]string{"BGATE_OUT=" + outFile}, env...), "--offline", "gate", "--base")
	if b, err := os.ReadFile(outFile); err == nil {
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) == 2 {
			ranDir, ranHead = lines[0], lines[1]
		}
	}
	return out, errs, code, ranDir, ranHead
}

// bgateLeftTemp is the factory-gate-base-* entries in the temporary
// directory the binary is given.
func bgateLeftTemp(t *testing.T, tmp string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(tmp, "factory-gate-base-*"))
	return m
}

func TestGateBase(t *testing.T) {
	t.Run("T-025 AC-1: factory gate --base runs the gate at the fetched tip in a scratch worktree, prints the command, the sha, the result and the last lines, and leaves branches, the checkout and the worktrees as they were", func(t *testing.T) {
		for _, red := range []bool{false, true} {
			t.Run("red="+strconv.FormatBool(red), func(t *testing.T) {
				w, tip := bgateRepo(t, "forge: none\n", red)
				if claimGit(w, "rev-parse", "refs/remotes/origin/main") == tip {
					t.Fatalf("origin/main already holds the tip; the test would not prove the fetch")
				}
				before := bgateSnapshot(w)
				tmp := t.TempDir()
				out, errs, code, ranDir, ranHead := bgateRun(t, w, "TMPDIR="+tmp)
				wantCode, wantResult := 0, "pass"
				if red {
					wantCode, wantResult = 1, "fail"
				}
				if code != wantCode {
					t.Fatalf("exit %d, want %d:\n%s%s", code, wantCode, out, errs)
				}
				if ranHead != tip {
					t.Errorf("the gate ran at %q, want the fetched tip %s", ranHead, tip)
				}
				if ranDir == "" || claimSame(ranDir, w) || strings.Contains(ranDir, "w-worktrees") {
					t.Errorf("the gate ran in %q, want a scratch directory that is no worktree of the clone", ranDir)
				}
				if !strings.HasPrefix(filepath.Base(ranDir), "factory-gate-base-") {
					t.Errorf("the gate ran in %q, want a factory-gate-base-* scratch directory", ranDir)
				}
				for _, want := range []string{bgateCmd, tip, "origin/main", wantResult, "line 40", "line 11"} {
					if !strings.Contains(out, want) {
						t.Errorf("stdout lacks %q:\n%s", want, out)
					}
				}
				if after := bgateSnapshot(w); after != before {
					t.Errorf("gate --base changed the clone:\nbefore:\n%s\nafter:\n%s", before, after)
				}
				if got := claimGit(w, "rev-parse", "refs/remotes/origin/main"); got != tip {
					t.Errorf("refs/remotes/origin/main is %s after the fetch, want %s", got, tip)
				}
				if left := bgateLeftTemp(t, tmp); len(left) != 0 {
					t.Errorf("the scratch directory is left behind: %v", left)
				}
			})
		}
	})

	t.Run("T-025 AC-1: a declared smoke runs after the gate at the same tip and is printed; a failing smoke with a passing gate exits 0", func(t *testing.T) {
		w, tip := bgateRepo(t, "  smoke: \"echo SMOKE-RAN; git rev-parse HEAD; exit 4\"\nforge: none\n", false)
		out, errs, code, _, _ := bgateRun(t, w)
		if code != 0 {
			t.Fatalf("exit %d with a passing gate and a failing smoke:\n%s%s", code, out, errs)
		}
		gi, si := strings.Index(out, "gate: pass"), strings.Index(out, "smoke: fail")
		if gi < 0 || si < 0 || si < gi {
			t.Errorf("stdout does not print the gate's pass and then the smoke's fail:\n%s", out)
		}
		if !strings.Contains(out[si:], tip) || !strings.Contains(out[si:], "SMOKE-RAN") {
			t.Errorf("the smoke's part names no tip or no output:\n%s", out[si:])
		}
	})

	t.Run("T-025 AC-1: with no smoke declared, the output says so", func(t *testing.T) {
		w, _ := bgateRepo(t, "forge: none\n", false)
		out, errs, code, _, _ := bgateRun(t, w)
		if code != 0 || !strings.Contains(out, "No smoke command is declared (commands.smoke).") {
			t.Errorf("exit %d, want 0 and the sentence that no smoke is declared:\n%s%s", code, out, errs)
		}
	})

	t.Run("refuses with no gate command, and refuses another argument", func(t *testing.T) {
		w, _ := claimRepo(t, "forge: none\n", map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
		out, errs, code := shipRun(t, w, nil, "--offline", "gate", "--base")
		if code != 1 || !strings.Contains(errs, "commands.gate") {
			t.Errorf("exit %d, want a refusal naming commands.gate:\n%s%s", code, out, errs)
		}
		for _, args := range [][]string{{"gate", "--base", "x"}, {"gate", "--bases"}, {"gate"}} {
			out, errs, code := shipRun(t, w, nil, append([]string{"--offline"}, args...)...)
			if code != 1 || !strings.Contains(errs, "usage: factory gate <ID> | --base") {
				t.Errorf("%v: exit %d, want the usage:\n%s%s", args, code, out, errs)
			}
		}
	})

	t.Run("factory gate with an unknown item still fails as the engine says", func(t *testing.T) {
		w, _ := claimRepo(t, "commands:\n  gate: \"true\"\nforge: none\n", map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
		out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-999")
		if code != 1 || !strings.Contains(errs, "T-999") || strings.Contains(errs, "no branch claims") {
			t.Errorf("exit %d, want the engine's error for an unknown item:\n%s%s", code, out, errs)
		}
	})

	t.Run("T-025 AC-2: with forge github it posts factory/gate on the fetched tip, success or failure with the command in the description; with forge none it calls no gh", func(t *testing.T) {
		for _, red := range []bool{false, true} {
			w, tip := bgateRepo(t, "", red)
			env, logFile, _ := shipGH(t)
			out, errs, code, _, _ := bgateRun(t, w, env...)
			state, result := "success", "pass"
			if red {
				state, result = "failure", "fail"
			}
			if (code == 0) == red {
				t.Errorf("red=%v: exit %d:\n%s%s", red, code, out, errs)
			}
			want := "api --method POST repos/{owner}/{repo}/statuses/" + tip + " -f state=" + state + " -f context=factory/gate -f description=" + bgateCmd + " at " + tip[:7] + ": " + result
			calls := shipStatusCalls(t, logFile)
			if len(calls) == 0 || calls[0] != want {
				t.Errorf("red=%v: gh api calls %q, want first %q", red, calls, want)
			}
			for _, c := range calls {
				if strings.Contains(c, "target_url") {
					t.Errorf("red=%v: the base's status names a target_url: %q", red, c)
				}
			}
			if !strings.Contains(out, "factory/gate") || !strings.Contains(out, state) {
				t.Errorf("red=%v: stdout does not say the status was posted:\n%s", red, out)
			}
		}

		w, _ := bgateRepo(t, "forge: none\n", false)
		env, logFile, _ := shipGH(t)
		out, errs, code, _, _ := bgateRun(t, w, env...)
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errs)
		}
		if _, err := os.Stat(logFile); !os.IsNotExist(err) {
			t.Errorf("forge none called gh:\n%s", shipRead(t, logFile))
		}
		if !strings.Contains(out, "no status is posted") {
			t.Errorf("stdout does not say no status is posted:\n%s", out)
		}
	})

	t.Run("a refused status post exits 1 after printing the result", func(t *testing.T) {
		w, _ := bgateRepo(t, "", false)
		env, _, _ := shipGH(t)
		out, errs, code, _, _ := bgateRun(t, w, append(env, "GH_API_EXIT=1")...)
		if code != 1 || !strings.Contains(out, "gate: pass") || !strings.Contains(errs, "factory/gate") {
			t.Errorf("exit %d, want 1 with the result printed and the post's failure named:\n%s%s", code, out, errs)
		}
	})
}
