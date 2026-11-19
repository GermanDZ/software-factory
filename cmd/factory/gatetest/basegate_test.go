package gatetest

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
	t.Parallel()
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
				// The command's own output is streamed too; the last lines are
				// checked in the summary that follows it.
				i := strings.Index(out, "\ngate: "+wantResult+" (exit ")
				j := strings.Index(out, "\nsmoke: ")
				if i < 0 || j < i {
					t.Fatalf("stdout has no gate summary before the smoke's:\n%s", out)
				}
				summary := out[i:j]
				first, last := "line 11", "line 40"
				if red {
					first, last = "line 12", "RED"
				}
				for _, want := range []string{bgateCmd, tip, "origin/main", first, last} {
					if !strings.Contains(summary, want) {
						t.Errorf("the summary lacks %q:\n%s", want, summary)
					}
				}
				if prev := "line " + strconv.Itoa(map[bool]int{false: 10, true: 11}[red]); strings.Contains(summary+"\n", "\n"+prev+"\n") {
					t.Errorf("the summary holds %q; it keeps the last 30 lines:\n%s", prev, summary)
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

	t.Run("the gate and smoke commands come from the adapter at the fetched tip, not the one read before the fetch", func(t *testing.T) {
		w, _ := bgateWalkRepo(t, "forge: none\n", "p")
		old := claimGit(w, "rev-parse", "refs/remotes/origin/main")
		toolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  gate: \"echo FROM-TIP\"\nforge: none\n", 0o644)
		toolsGit(t, w, "commit", "-qam", "a new gate")
		toolsGit(t, w, "push", "-q", "origin", "main")
		tip := claimGit(w, "rev-parse", "HEAD")
		toolsGit(t, w, "reset", "-q", "--hard", old)
		toolsGit(t, w, "update-ref", "refs/remotes/origin/main", old)
		out, errs, code, _, _ := bgateRun(t, w)
		if code != 0 || !strings.Contains(out, "`echo FROM-TIP` at "+tip) || strings.Contains(out, bgateCmd) {
			t.Errorf("exit %d, want the tip's gate command run at the tip:\n%s%s", code, out, errs)
		}
	})

	t.Run("an adapter's override of gate is not run for an item the engine does not know", func(t *testing.T) {
		w, _ := claimRepo(t, "tools:\n  gate: \"touch override-ran\"\nforge: none\n", map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
		out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-999")
		if _, err := os.Stat(filepath.Join(w, "override-ran")); err == nil || code != 1 || !strings.Contains(errs, "T-999") {
			t.Errorf("exit %d, or the override ran for an unknown item:\n%s%s", code, out, errs)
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
			want := "api --method POST repos/{owner}/{repo}/statuses/" + tip + " -f state=" + state + " -f context=factory/gate -f description=" + result + " at " + tip[:7] + ": " + bgateCmd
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

// bgateFakeGH is a gh that logs each call's arguments to $GH_LOG and
// answers api repos/{owner}/{repo}/commits/<sha>/status with GitHub's
// combined status: a factory/gate success when $GH_GREEN/<sha> exists,
// another context's success when $GH_OTHER/<sha> exists, else no status;
// it exits 1 on that read when $GH_BROKEN/<sha> exists. A status post
// exits 0.
const bgateFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
if [ "$1" = api ]; then
  case "$2" in
  repos/*/commits/*/status*)
    sha=${2#*commits/}; sha=${sha%/status*}
    if [ -f "$GH_BROKEN/$sha" ]; then echo "boom" >&2; exit 1; fi
    if [ -f "$GH_GREEN/$sha" ]; then echo '{"state":"success","statuses":[{"context":"factory/gate","state":"success"}]}'
    elif [ -f "$GH_OTHER/$sha" ]; then echo '{"state":"success","statuses":[{"context":"ci/other","state":"success"},{"context":"factory/gate","state":"failure"}]}'
    else echo '{"state":"pending","statuses":[]}'; fi ;;
  esac
fi
exit 0
`

// bgateGH is the environment that puts bgateFakeGH first on PATH, its log,
// and a function that marks a sha in one of its directories (GREEN, OTHER
// or BROKEN).
func bgateGH(t *testing.T) (env []string, logFile string, mark func(kind, sha string)) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": bgateFakeGH})
	s := t.TempDir()
	logFile = filepath.Join(s, "log")
	env = []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile}
	for _, k := range []string{"GREEN", "OTHER", "BROKEN"} {
		p := filepath.Join(s, k)
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
		env = append(env, "GH_"+k+"="+p)
	}
	mark = func(kind, sha string) {
		toolsWrite(t, filepath.Join(s, kind), sha, "", 0o644)
	}
	return env, logFile, mark
}

// bgateHistory adds to w's main, in order, one first-parent commit per
// letter of steps: m a --no-ff merge of a short branch, p a plain commit;
// the last one also adds red.txt. It pushes and returns the commits'
// shas, oldest first.
func bgateHistory(t *testing.T, w, steps string) []string {
	t.Helper()
	var shas []string
	for i, s := range steps {
		n := strconv.Itoa(i)
		last := i == len(steps)-1
		switch s {
		case 'm':
			toolsGit(t, w, "switch", "-q", "-c", "b"+n)
			toolsWrite(t, w, "b"+n+".txt", n+"\n", 0o644)
			if last {
				toolsWrite(t, w, "red.txt", "red\n", 0o644)
			}
			toolsGit(t, w, "add", "-A")
			toolsGit(t, w, "commit", "-qm", "work "+n)
			toolsGit(t, w, "switch", "-q", "main")
			toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "merge b"+n, "b"+n)
		default:
			toolsWrite(t, w, "p"+n+".txt", n+"\n", 0o644)
			if last {
				toolsWrite(t, w, "red.txt", "red\n", 0o644)
			}
			toolsGit(t, w, "add", "-A")
			toolsGit(t, w, "commit", "-qm", "plain "+n)
		}
		shas = append(shas, claimGit(w, "rev-parse", "HEAD"))
	}
	toolsGit(t, w, "push", "-q", "origin", "main")
	return shas
}

// bgateWalkRepo is a clone whose origin/main ends with the given history
// on top of the gate script, the tip red.
func bgateWalkRepo(t *testing.T, extra, steps string) (w string, shas []string) {
	t.Helper()
	w, _ = claimRepo(t, "commands:\n  gate: "+bgateCmd+"\n"+extra, nil)
	toolsWrite(t, w, "ci/bgate.sh", bgateScript, 0o755)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "gate script")
	toolsGit(t, w, "push", "-q", "origin", "main")
	return w, bgateHistory(t, w, steps)
}

// bgateReads are the status reads in the fake gh's log.
func bgateReads(t *testing.T, logFile string) []string {
	t.Helper()
	var reads []string
	for _, l := range strings.Split(shipRead(t, logFile), "\n") {
		if strings.HasPrefix(l, "api repos/{owner}/{repo}/commits/") {
			reads = append(reads, l)
		}
	}
	return reads
}

// bgateAfter is out from the walk's line on, where the merges are listed.
func bgateAfter(t *testing.T, out string) string {
	t.Helper()
	i := strings.Index(out, "walked back")
	if i < 0 {
		t.Fatalf("stdout has no walk:\n%s", out)
	}
	return out[i:]
}

func TestGateBaseWalk(t *testing.T) {
	t.Parallel()
	t.Run("T-025 AC-3: on a red tip with forge github it walks back at most 20 first-parent commits, names the newest with a factory/gate success, and lists exactly the merges above it", func(t *testing.T) {
		//            0    1    2    3    4    5    6
		steps := "mpmpmpm" // 3 is green, 6 the red tip
		w, shas := bgateWalkRepo(t, "", steps)
		env, logFile, mark := bgateGH(t)
		mark("GREEN", shas[3])
		mark("GREEN", shas[1])
		mark("OTHER", shas[5]) // another context's success is not green
		out, errs, code, _, _ := bgateRun(t, w, env...)
		if code != 1 {
			t.Fatalf("exit %d on a red tip, want 1:\n%s%s", code, out, errs)
		}
		walk := bgateAfter(t, out)
		if !strings.Contains(walk, "20") {
			t.Errorf("the walk does not print N = 20:\n%s", walk)
		}
		if !strings.Contains(walk, "last green tip: "+shas[3][:7]) {
			t.Errorf("the walk does not name %s as the last green tip:\n%s", shas[3][:7], walk)
		}
		for i, sha := range shas {
			listed := strings.Contains(walk, sha[:7]+" merge b"+strconv.Itoa(i))
			want := steps[i] == 'm' && i > 3
			if listed != want {
				t.Errorf("commit %d (%c): listed %v, want %v:\n%s", i, steps[i], listed, want, walk)
			}
			if steps[i] == 'p' && strings.Contains(walk, sha[:7]) && i != 3 {
				t.Errorf("plain commit %d is listed:\n%s", i, walk)
			}
		}
		if reads := bgateReads(t, logFile); len(reads) != 3 {
			t.Errorf("%d status reads, want 3 (tip~1 to the green tip~3):\n%s", len(reads), strings.Join(reads, "\n"))
		}
	})

	t.Run("T-025 AC-3: with no green tip within 20 it says so and lists the merges among the tip and the 20, none deeper", func(t *testing.T) {
		steps := strings.Repeat("mp", 13) + "m" // 27 first-parent commits, 26 the red tip
		w, shas := bgateWalkRepo(t, "", steps)
		env, logFile, mark := bgateGH(t)
		mark("GREEN", shas[2]) // tip~24: beyond the window
		out, errs, code, _, _ := bgateRun(t, w, env...)
		if code != 1 {
			t.Fatalf("exit %d on a red tip, want 1:\n%s%s", code, out, errs)
		}
		walk := bgateAfter(t, out)
		if !strings.Contains(walk, "no green tip within 20") {
			t.Errorf("the walk does not say no green tip was found within 20:\n%s", walk)
		}
		tip := len(shas) - 1
		for i, sha := range shas {
			listed := strings.Contains(walk, sha[:7]+" merge b"+strconv.Itoa(i))
			want := steps[i] == 'm' && i >= tip-20
			if listed != want {
				t.Errorf("commit %d (tip~%d, %c): listed %v, want %v", i, tip-i, steps[i], listed, want)
			}
		}
		reads := bgateReads(t, logFile)
		if len(reads) != 20 {
			t.Errorf("%d status reads, want exactly 20:\n%s", len(reads), strings.Join(reads, "\n"))
		}
		if strings.Contains(strings.Join(reads, "\n"), shas[tip][:7]) {
			t.Errorf("the tip's own status was read; the walk reads tip~1 to tip~20")
		}
	})

	t.Run("T-025 AC-3: a failed status read ends the walk, is printed, and the merges walked so far are listed; the exit stays 1", func(t *testing.T) {
		steps := "mpmpm"
		w, shas := bgateWalkRepo(t, "", steps)
		env, logFile, mark := bgateGH(t)
		mark("BROKEN", shas[2])
		mark("GREEN", shas[1])
		out, errs, code, _, _ := bgateRun(t, w, env...)
		if code != 1 {
			t.Fatalf("exit %d, want 1:\n%s%s", code, out, errs)
		}
		walk := bgateAfter(t, out)
		if !strings.Contains(walk, "could not read") || !strings.Contains(walk, shas[2][:7]) {
			t.Errorf("the walk does not say which status it could not read:\n%s", walk)
		}
		if !strings.Contains(walk, shas[4][:7]+" merge b4") || strings.Contains(walk, "last green tip") {
			t.Errorf("the walk does not list the merges read so far, or names a green tip it never reached:\n%s", walk)
		}
		if reads := bgateReads(t, logFile); len(reads) != 2 {
			t.Errorf("%d status reads, want 2 (the walk ends at the failed one)", len(reads))
		}
	})

	t.Run("T-025 AC-3: a history shorter than 20 says the walk reached the root", func(t *testing.T) {
		w, shas := bgateWalkRepo(t, "", "mpm")
		env, logFile, _ := bgateGH(t)
		out, errs, code, _, _ := bgateRun(t, w, env...)
		walk := bgateAfter(t, out)
		if code != 1 || !strings.Contains(walk, "no green tip within the 4 first-parent commits under it, down to the root (N = 20)") || !strings.Contains(walk, shas[0][:7]+" merge b0") {
			t.Errorf("exit %d:\n%s%s", code, out, errs)
		}
		if reads := bgateReads(t, logFile); len(reads) != 4 {
			t.Errorf("%d status reads, want 4", len(reads))
		}
	})

	t.Run("T-025 AC-3: a green tip, or forge none, walks nothing", func(t *testing.T) {
		w, _ := bgateRepo(t, "", false)
		env, logFile, _ := bgateGH(t)
		out, errs, code, _, _ := bgateRun(t, w, env...)
		if code != 0 || strings.Contains(out, "walked back") || len(bgateReads(t, logFile)) != 0 {
			t.Errorf("a green tip walked or read statuses (exit %d):\n%s%s", code, out, errs)
		}
		w, _ = bgateWalkRepo(t, "forge: none\n", "mpm")
		env, logFile, _ = bgateGH(t)
		out, errs, code, _, _ = bgateRun(t, w, env...)
		if code != 1 || strings.Contains(out, "walked back") {
			t.Errorf("forge none on a red tip: exit %d, or it walked:\n%s%s", code, out, errs)
		}
		if _, err := os.Stat(logFile); !os.IsNotExist(err) {
			t.Errorf("forge none called gh:\n%s", shipRead(t, logFile))
		}
		if !strings.Contains(out, "the forge is not read") {
			t.Errorf("forge none does not say the forge is not read:\n%s", out)
		}
	})
}
