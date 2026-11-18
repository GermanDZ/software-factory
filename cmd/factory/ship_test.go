package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/state"
)

// The helpers here are prefixed ship*, so they sit beside the other test
// files' without clashing; they reuse claimRepo, claimItem, claimGit,
// claimSame, toolsWrite and toolsGit.

// shipGateScript is a gate that writes the directory it ran in to
// $SHIP_PWD, prints 40 numbered lines and exits $SHIP_EXIT (default 0).
const shipGateScript = "#!/bin/sh\npwd > \"$SHIP_PWD\"\ni=1\nwhile [ $i -le 40 ]; do echo \"line $i\"; i=$((i+1)); done\nexit ${SHIP_EXIT:-0}\n"

// shipRepo is a bare origin and a clone w whose origin/main holds an
// adapter with the given commands: lines (indented two spaces each), T-1
// and ci/gate.sh. T-1 is claimed with the real binary, so its branch is
// pushed and its worktree wt registered. A later commit on origin/main
// (later.txt) is not yet on the branch, and w's refs/remotes/origin/main
// (shared with wt) is put back to before it, so only a fetch brings it.
func shipRepo(t *testing.T, commands string) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, commands, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	toolsWrite(t, w, "ci/gate.sh", shipGateScript, 0o755)
	toolsWrite(t, w, "shared.txt", "one\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "gate script")
	toolsGit(t, w, "push", "-q", "origin", "main")
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, w, "later.txt", "later\n", 0o644)
	toolsGit(t, w, "add", "-A")
	old := claimGit(w, "rev-parse", "refs/remotes/origin/main")
	toolsGit(t, w, "commit", "-qm", "later on main")
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "update-ref", "refs/remotes/origin/main", old)
	return w, wt, branch
}

// shipRun runs the binary in dir with the extra environment and returns
// stdout, stderr and the exit code.
func shipRun(t *testing.T, dir string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return out.String(), errb.String(), 0
	case errors.As(err, &ee):
		return out.String(), errb.String(), ee.ExitCode()
	}
	t.Fatalf("running factory %v: %v", args, err)
	return "", "", -1
}

// shipGate runs factory --offline gate T-1 from w, the gate writing its
// directory to a file it returns.
func shipGate(t *testing.T, w string, env ...string) (stdout, stderr string, code int, pwdFile string) {
	t.Helper()
	pwdFile = filepath.Join(t.TempDir(), "pwd")
	stdout, stderr, code = shipRun(t, w, append([]string{"SHIP_PWD=" + pwdFile}, env...), "--offline", "gate", "T-1")
	return stdout, stderr, code, pwdFile
}

const shipGateCmd = "commands:\n  gate: sh ci/gate.sh\n"

func TestGate(t *testing.T) {
	t.Parallel()
	t.Run("T-013 AC-1: factory gate merges the base, runs the gate in the worktree and commits gate.md with the command, the sha and the last lines", func(t *testing.T) {
		w, wt, branch := shipRepo(t, shipGateCmd)
		later := claimGit(w, "rev-parse", "main")
		if shipAncestor(w, later, "origin/main") {
			t.Fatalf("origin/main in the clone already holds the later commit; the test would not prove gate fetches")
		}
		out, errs, code, pwdFile := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if !shipAncestor(w, later, branch) {
			t.Errorf("%s does not hold origin/main's later commit after the gate: gate did not fetch and merge it", branch)
		}
		if !shipAncestor(w, "origin/main", branch) {
			t.Errorf("%s does not hold origin/main after the gate", branch)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		if parents := strings.Fields(claimGit(w, "rev-list", "--parents", "-n1", merge)); len(parents) != 3 {
			t.Errorf("%s^ is not the base's merge: parents %v", branch, parents)
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate pass at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.log\ndocs/work-items/T-1/gate.md" {
			t.Errorf("the record's commit touches %q, want only gate.log and gate.md", files)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"tool: gate\n", "command: sh ci/gate.sh\n", "sha: " + merge + "\n", "result: pass\n", "exit: 0\n"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		lines := strings.Split(rec, "\n")
		has := func(l string) bool {
			for _, x := range lines {
				if x == l {
					return true
				}
			}
			return false
		}
		for i := 11; i <= 40; i++ {
			if l := "line " + strconv.Itoa(i); !has(l) {
				t.Errorf("gate.md lacks %q", l)
			}
		}
		if has("line 10") {
			t.Errorf("gate.md holds line 10; it keeps the last 30 lines:\n%s", rec)
		}
		ran, err := os.ReadFile(pwdFile)
		if err != nil || !claimSame(strings.TrimSpace(string(ran)), wt) {
			t.Errorf("the gate ran in %q (%v), want the worktree %s", ran, err, wt)
		}
		for _, want := range []string{"docs/work-items/T-1/gate.md", merge[:7], "pass"} {
			if !strings.Contains(out, want) {
				t.Errorf("gate's output lacks %q:\n%s", want, out)
			}
		}
		if s := claimGit(wt, "status", "--porcelain", "--untracked-files=no"); s != "" {
			t.Errorf("the worktree is left dirty:\n%s", s)
		}
		if claimGit(w, "ls-remote", "origin", "refs/heads/"+branch) == claimGit(w, "rev-parse", branch) {
			t.Errorf("gate pushed %s; pushing is pr's", branch)
		}
	})

	t.Run("T-022 AC-2: factory gate commits gate.log beside gate.md with the full output, and gate.md records its sha256, the tree and the host", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		out, errs, code, _ := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.log\ndocs/work-items/T-1/gate.md" {
			t.Errorf("the record's commit touches %q, want exactly gate.log and gate.md", files)
		}
		log := shipShow(t, w, branch+":docs/work-items/T-1/gate.log")
		var want strings.Builder
		for i := 1; i <= 40; i++ {
			want.WriteString("line " + strconv.Itoa(i) + "\n")
		}
		if string(log) != want.String() {
			t.Errorf("gate.log is not the gate's full output:\n%s", log)
		}
		rec := shipGateRecord(t, w, branch)
		if sum := sha256.Sum256(log); rec["log_sha256"] != hex.EncodeToString(sum[:]) {
			t.Errorf("log_sha256 is %q, sha256 of gate.log at the branch is %x", rec["log_sha256"], sum)
		}
		if tree := claimGit(w, "rev-parse", merge+"^{tree}"); rec["tree"] != tree {
			t.Errorf("tree is %q, want %s", rec["tree"], tree)
		}
		host, err := exec.Command("uname", "-srm").Output()
		if err != nil {
			t.Fatalf("uname -srm: %v", err)
		}
		if h := strings.TrimSpace(string(host)); rec["host"] != h {
			t.Errorf("host is %q, want %q", rec["host"], h)
		}
		if rec["log"] != "gate.log" {
			t.Errorf("log is %q, want gate.log", rec["log"])
		}
		if body := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md"); !strings.Contains(body, rec["log_sha256"]) || !strings.Contains(body, "line 40") {
			t.Errorf("gate.md's body does not name the log's digest or keep the tail:\n%s", body)
		}
	})

	t.Run("a gate that prints nothing records an empty log and no lines", func(t *testing.T) {
		w, _, branch := shipRepo(t, "commands:\n  gate: \"true\"\n")
		out, errs, code, _ := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if log := shipShow(t, w, branch+":docs/work-items/T-1/gate.log"); len(log) != 0 {
			t.Errorf("gate.log holds %q, want nothing", log)
		}
		empty := sha256.Sum256(nil)
		if rec := shipGateRecord(t, w, branch); rec["log_sha256"] != hex.EncodeToString(empty[:]) {
			t.Errorf("log_sha256 is %q, want the sha256 of nothing", rec["log_sha256"])
		}
		if body := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md"); !strings.Contains(body, "The last 0 lines") {
			t.Errorf("gate.md does not say it kept no lines:\n%s", body)
		}
	})

	t.Run("T-022 AC-3: with SSH signing configured, the gate record's commit passes git verify-commit and gate.md says signed: yes", func(t *testing.T) {
		if _, err := exec.LookPath("ssh-keygen"); err != nil {
			t.Skip("ssh-keygen is not on PATH; SSH signing cannot be set up here")
		}
		w, _, branch := shipRepo(t, shipGateCmd)
		dir := t.TempDir()
		key := filepath.Join(dir, "key")
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "t@example.com", "-f", key).CombinedOutput(); err != nil {
			t.Fatalf("ssh-keygen: %v\n%s", err, out)
		}
		pub, err := os.ReadFile(key + ".pub")
		if err != nil {
			t.Fatal(err)
		}
		allowed := filepath.Join(dir, "allowed_signers")
		toolsWrite(t, dir, "allowed_signers", "t@example.com namespaces=\"git\" "+string(pub), 0o644)
		toolsGit(t, w, "config", "gpg.format", "ssh")
		toolsGit(t, w, "config", "user.signingkey", key)
		toolsGit(t, w, "config", "commit.gpgsign", "true")
		out, errs, code, _ := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		cmd := exec.Command("git", "-c", "gpg.ssh.allowedSignersFile="+allowed, "verify-commit", branch)
		cmd.Dir = w
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("git verify-commit %s: %v\n%s", branch, err, out)
		}
		if rec := shipGateRecord(t, w, branch); rec["signed"] != "yes" {
			t.Errorf("signed is %q, want yes", rec["signed"])
		}
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.log\ndocs/work-items/T-1/gate.md" {
			t.Errorf("the record is not one commit of gate.log and gate.md: %q", files)
		}
	})

	t.Run("T-022 AC-3: without signing, gate.md says signed: no and the gate still runs and records", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		toolsGit(t, w, "config", "commit.gpgsign", "false")
		out, errs, code, pwdFile := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if _, err := os.Stat(pwdFile); err != nil {
			t.Errorf("the gate command did not run")
		}
		rec := shipGateRecord(t, w, branch)
		if rec["signed"] != "no" || rec["result"] != "pass" {
			t.Errorf("signed %q, result %q; want no and pass", rec["signed"], rec["result"])
		}
		if obj := claimGit(w, "cat-file", "commit", branch); strings.Contains(obj, "gpgsig") {
			t.Errorf("the record's commit carries a signature:\n%s", obj)
		}
	})

	t.Run("a failing gate is recorded as fail with its exit, committed, and exits 1", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		out, errs, code, _ := shipGate(t, w, "SHIP_EXIT=3")
		if code != 1 {
			t.Fatalf("factory gate exited %d with a red gate, want 1:\n%s%s", code, out, errs)
		}
		merge := claimGit(w, "rev-parse", branch+"^")
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
		for _, want := range []string{"result: fail\n", "exit: 3\n", "sha: " + merge + "\n", "line 40"} {
			if !strings.Contains(rec, want) {
				t.Errorf("gate.md lacks %q:\n%s", want, rec)
			}
		}
		if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate fail at "+merge[:7] {
			t.Errorf("the record's commit reads %q", msg)
		}
	})

	t.Run("T-018 AC-1: with commands.smoke set, factory gate runs it in the worktree after the gate and records the command, the sha, pass or fail and the last lines", func(t *testing.T) {
		for _, c := range []struct {
			name, exit, result string
			code               int
		}{
			{"a passing smoke", "0", "pass", 0},
			{"a failing smoke", "3", "fail", 3},
		} {
			t.Run(c.name, func(t *testing.T) {
				w, wt, branch := shipSmokeRepo(t)
				smokePwd := filepath.Join(t.TempDir(), "smoke-pwd")
				out, errs, code, _ := shipGate(t, w, "SHIP_SMOKE_PWD="+smokePwd, "SHIP_SMOKE_EXIT="+c.exit)
				if code != 0 {
					t.Fatalf("factory gate T-1 exited %d with a green gate and a %s, want 0:\n%s%s", code, c.name, out, errs)
				}
				ran, err := os.ReadFile(smokePwd)
				if err != nil {
					t.Fatalf("the smoke command did not run: %v\n%s%s", err, out, errs)
				}
				if !claimSame(strings.TrimSpace(string(ran)), wt) {
					t.Errorf("the smoke ran in %q, want the worktree %s", ran, wt)
				}
				merge := claimGit(w, "rev-parse", branch+"^")
				rec := shipGateRecord(t, w, branch)
				want := map[string]string{
					"smoke_command": "sh ci/smoke.sh", "smoke_sha": merge, "sha": merge,
					"smoke_result": c.result, "smoke_exit": c.exit, "smoke_log": "smoke.log", "result": "pass",
				}
				for k, v := range want {
					if rec[k] != v {
						t.Errorf("gate.md's %s is %q, want %q", k, rec[k], v)
					}
				}
				log := shipShow(t, w, branch+":docs/work-items/T-1/smoke.log")
				if !strings.HasPrefix(string(log), "gate ran first\n") {
					t.Errorf("smoke.log does not show the gate ran before the smoke:\n%s", log)
				}
				if sum := sha256.Sum256(log); rec["smoke_log_sha256"] != hex.EncodeToString(sum[:]) {
					t.Errorf("smoke_log_sha256 is %q, sha256 of smoke.log is %x", rec["smoke_log_sha256"], sum)
				}
				if gl := string(shipShow(t, w, branch+":docs/work-items/T-1/gate.log")); strings.Contains(gl, "smoke ") {
					t.Errorf("gate.log holds the smoke's output:\n%s", gl)
				}
				body := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md")
				i := strings.Index(body, "\n## Smoke\n")
				if i < 0 {
					t.Fatalf("gate.md has no Smoke section:\n%s", body)
				}
				gatePart, smoke := body[:i], body[i:]
				if !strings.Contains(gatePart, "\nline 40\n") || strings.Contains(gatePart, "smoke 40") {
					t.Errorf("the gate's tail is not before ## Smoke, or the smoke's is:\n%s", body)
				}
				lines := strings.Split(smoke, "\n")
				has := func(l string) bool {
					for _, x := range lines {
						if x == l {
							return true
						}
					}
					return false
				}
				for n := 11; n <= 40; n++ {
					if l := "smoke " + strconv.Itoa(n); !has(l) {
						t.Errorf("the Smoke section lacks %q", l)
					}
				}
				if has("smoke 10") {
					t.Errorf("the Smoke section holds smoke 10; it keeps the last 30 lines:\n%s", smoke)
				}
				for _, w := range []string{"`sh ci/smoke.sh`", merge, c.result, rec["smoke_log_sha256"]} {
					if !strings.Contains(smoke, w) {
						t.Errorf("the Smoke section lacks %q:\n%s", w, smoke)
					}
				}
				if files := claimGit(w, "diff", "--name-only", branch+"^", branch); files != "docs/work-items/T-1/gate.log\ndocs/work-items/T-1/gate.md\ndocs/work-items/T-1/smoke.log" {
					t.Errorf("the record's commit touches %q, want exactly gate.log, gate.md and smoke.log", files)
				}
				if msg := claimGit(w, "log", "-1", "--format=%s", branch); msg != "chore(T-1): gate pass at "+merge[:7]+", smoke "+c.result {
					t.Errorf("the record's commit reads %q", msg)
				}
				if !strings.Contains(out, "smoke: "+c.result) {
					t.Errorf("gate's output does not report the smoke:\n%s", out)
				}
			})
		}
	})

	t.Run("T-018 AC-1: with no smoke command declared, the gate record says so", func(t *testing.T) {
		w, _, branch := shipRepo(t, shipGateCmd)
		out, errs, code, _ := shipGate(t, w)
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		rec := shipGateRecord(t, w, branch)
		if rec["smoke_result"] != "none" || rec["smoke_command"] != "" || rec["smoke_log"] != "" {
			t.Errorf("smoke_result %q, smoke_command %q, smoke_log %q; want none and two empties", rec["smoke_result"], rec["smoke_command"], rec["smoke_log"])
		}
		if body := claimGit(w, "show", branch+":docs/work-items/T-1/gate.md"); !strings.Contains(body, "## Smoke\n\nNo smoke command is declared (commands.smoke).") {
			t.Errorf("gate.md does not say no smoke command is declared:\n%s", body)
		}
		if files := claimGit(w, "diff", "--name-only", branch+"^", branch); strings.Contains(files, "smoke.log") {
			t.Errorf("the record's commit holds a smoke.log with no smoke command: %q", files)
		}
		if !strings.Contains(out, "smoke: none") {
			t.Errorf("gate's output does not say no smoke ran:\n%s", out)
		}
	})

	t.Run("a smoke after a failing gate still runs and is recorded, and the gate exits 1", func(t *testing.T) {
		w, _, branch := shipSmokeRepo(t)
		smokePwd := filepath.Join(t.TempDir(), "smoke-pwd")
		out, errs, code, _ := shipGate(t, w, "SHIP_EXIT=2", "SHIP_SMOKE_PWD="+smokePwd)
		if code != 1 {
			t.Fatalf("factory gate exited %d with a red gate, want 1:\n%s%s", code, out, errs)
		}
		if rec := shipGateRecord(t, w, branch); rec["result"] != "fail" || rec["smoke_result"] != "pass" {
			t.Errorf("result %q, smoke_result %q; want fail and pass", rec["result"], rec["smoke_result"])
		}
	})

	t.Run("a smoke command that leaves a child holding its output does not hang the gate", func(t *testing.T) {
		pidFile := filepath.Join(t.TempDir(), "pid")
		w, _, branch := shipRepo(t, shipGateCmd+"  smoke: sleep 60 & echo $! > \"$SHIP_PID\"; echo started\n")
		t.Cleanup(func() {
			if b, err := os.ReadFile(pidFile); err == nil {
				if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
					if p, err := os.FindProcess(pid); err == nil {
						_ = p.Kill()
					}
				}
			}
		})
		start := time.Now()
		out, errs, code, _ := shipGate(t, w, "SHIP_PID="+pidFile)
		if d := time.Since(start); d > 40*time.Second {
			t.Errorf("factory gate took %s: the child holding the smoke's output held the gate", d)
		}
		if code != 0 {
			t.Fatalf("factory gate T-1 exited %d:\n%s%s", code, out, errs)
		}
		if rec := shipGateRecord(t, w, branch); rec["smoke_result"] != "pass" {
			t.Errorf("smoke_result is %q, want pass", rec["smoke_result"])
		}
		if log := shipShow(t, w, branch+":docs/work-items/T-1/smoke.log"); !strings.Contains(string(log), "started") {
			t.Errorf("smoke.log lacks the smoke's output: %q", log)
		}
	})

	refused := []struct {
		name, commands, want string
		setup                func(t *testing.T, w, wt, branch string)
	}{
		{"no worktree", shipGateCmd, "no worktree", func(t *testing.T, w, wt, _ string) {
			toolsGit(t, w, "worktree", "remove", wt)
		}},
		{"a worktree on another branch", shipGateCmd, "is on other", func(t *testing.T, _, wt, _ string) {
			toolsGit(t, wt, "switch", "-q", "-c", "other")
		}},
		{"a dirty tracked tree", shipGateCmd, "uncommitted", func(t *testing.T, _, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "dirty\n", 0o644)
		}},
		{"no gate command", "", "no gate command", nil},
		{"a merge conflict", shipGateCmd, "shared.txt", func(t *testing.T, w, wt, _ string) {
			toolsWrite(t, wt, "shared.txt", "branch\n", 0o644)
			toolsGit(t, wt, "commit", "-qam", "branch side")
			toolsWrite(t, w, "shared.txt", "main\n", 0o644)
			toolsGit(t, w, "commit", "-qam", "main side")
			toolsGit(t, w, "push", "-q", "origin", "main")
		}},
	}
	for _, c := range refused {
		t.Run("refuses "+c.name+" and commits nothing", func(t *testing.T) {
			w, wt, branch := shipRepo(t, c.commands)
			if c.setup != nil {
				c.setup(t, w, wt, branch)
			}
			before := claimGit(w, "rev-parse", branch)
			out, errs, code, pwdFile := shipGate(t, w)
			if code != 1 {
				t.Fatalf("factory gate exited %d, want 1:\n%s%s", code, out, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("the error does not say %q:\n%s", c.want, errs)
			}
			if after := claimGit(w, "rev-parse", branch); after != before {
				t.Errorf("%s moved from %s to %s", branch, before, after)
			}
			if _, err := os.Stat(pwdFile); err == nil {
				t.Errorf("the gate command ran")
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/gate.md")); err == nil {
				t.Errorf("gate.md was written")
			}
			if shipIsDir(wt) {
				if claimGit(wt, "rev-parse", "-q", "--verify", "MERGE_HEAD") != "" {
					t.Errorf("the merge was left in progress")
				}
			}
		})
	}
}

// shipSmokeScript is a smoke that checks the gate ran first ($SHIP_PWD
// written), writes its directory to $SHIP_SMOKE_PWD, prints 40 numbered
// lines and exits $SHIP_SMOKE_EXIT (default 0).
const shipSmokeScript = "#!/bin/sh\ntest -s \"$SHIP_PWD\" || { echo 'the gate has not run'; exit 9; }\necho 'gate ran first'\npwd > \"$SHIP_SMOKE_PWD\"\ni=1\nwhile [ $i -le 40 ]; do echo \"smoke $i\"; i=$((i+1)); done\nexit ${SHIP_SMOKE_EXIT:-0}\n"

// shipSmokeRepo is shipRepo with commands.smoke set to sh ci/smoke.sh,
// the script committed on the item's branch.
func shipSmokeRepo(t *testing.T) (w, wt, branch string) {
	t.Helper()
	w, wt, branch = shipRepo(t, shipGateCmd+"  smoke: sh ci/smoke.sh\n")
	toolsWrite(t, wt, "ci/smoke.sh", shipSmokeScript, 0o755)
	toolsGit(t, wt, "add", "ci/smoke.sh")
	toolsGit(t, wt, "commit", "-qm", "smoke script")
	return w, wt, branch
}

// shipShow is git show's raw bytes for rev:path in dir.
func shipShow(t *testing.T, dir, obj string) []byte {
	t.Helper()
	cmd := exec.Command("git", "show", obj)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git show %s: %v", obj, err)
	}
	return out
}

// shipGateRecord is gate.md's frontmatter at branch, its values as strings.
func shipGateRecord(t *testing.T, dir, branch string) map[string]string {
	t.Helper()
	b := string(shipShow(t, dir, branch+":docs/work-items/T-1/gate.md"))
	parts := strings.SplitN(b, "---\n", 3)
	if len(parts) != 3 {
		t.Fatalf("gate.md has no frontmatter:\n%s", b)
	}
	m := map[string]string{}
	if err := yaml.Unmarshal([]byte(parts[1]), &m); err != nil {
		t.Fatalf("gate.md's frontmatter: %v\n%s", err, parts[1])
	}
	return m
}

// shipAncestor reports whether a is an ancestor of b in dir.
func shipAncestor(dir, a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = dir
	return cmd.Run() == nil
}

func shipIsDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// shipEvidenceItem is T-1 with three criteria, one with a pipe in it.
const shipEvidenceItem = "---\nid: T-1\ntitle: \"Ship it\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 one works\"\n  - \"AC-2 two | pipes\"\n  - \"AC-3 three\"\n---\n\n# T-1\n"

// shipEvidenceRepo is a claimed T-1 (shipEvidenceItem) whose worktree wt
// holds the given test files, committed; the adapter's commands: are given.
func shipEvidenceRepo(t *testing.T, commands string, files map[string]string) (w, wt string) {
	t.Helper()
	return shipEvidenceRepoOn(t, commands, nil, files)
}

// shipEvidenceRepoOn is shipEvidenceRepo whose origin/main also holds the
// base files, committed and pushed before T-1 is claimed.
func shipEvidenceRepoOn(t *testing.T, commands string, base, files map[string]string) (w, wt string) {
	t.Helper()
	w, _ = claimRepo(t, commands, map[string]string{"T-1": shipEvidenceItem})
	if len(base) > 0 {
		for p, body := range base {
			toolsWrite(t, w, p, body, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "base files")
		toolsGit(t, w, "push", "-q", "origin", "main")
	}
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	for p, body := range files {
		toolsWrite(t, wt, p, body, 0o644)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "tests")
	return w, wt
}

var shipEvidenceFiles = map[string]string{
	"a/one_test.go": "#!/bin/sh\n# T-1 AC-1: one works\nexit 0\n",
	"b/two_test.go": "# T-1 AC-2: two\nexit 1\n",
	"c/ten_test.go": "# T-1 AC-30: not AC-3\nexit 0\n",
}

func TestEvidence(t *testing.T) {
	t.Parallel()
	t.Run("T-013 AC-2: factory evidence prints one row per AC-n with the test by file:line, or none, and the test command's result at the head", func(t *testing.T) {
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", shipEvidenceFiles)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("factory evidence exited %d with a failing and an unnamed row, want 1:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		for _, want := range []string{
			"Evidence for T-1 at " + head[:7] + " (`sh {paths}`):",
			"| Criterion | Test | Result |",
			"| AC-1 one works | `a/one_test.go:2` | pass |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | fail |",
			"| AC-3 three | none | none |",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "ten_test.go") {
			t.Errorf("AC-30 counted for AC-3:\n%s", out)
		}
		if n := strings.Count(out, "\n| AC-"); n != 3 {
			t.Errorf("evidence has %d rows, want 3:\n%s", n, out)
		}
	})

	t.Run("{packages} is the test's directory, and each distinct line runs once on each side", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "log")
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "a/two_test.go": "# T-1 AC-2\n", "b/x_test.go": "# T-1 AC-3\n"}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: echo {packages} >> \"$SHIP_LOG\"\n", files)
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("exit %d:\n%s%s", code, out, errs)
		}
		got, _ := os.ReadFile(log)
		// The head's two lines, then the same two on the base (T-017).
		if string(got) != "./a\n./b\n./a\n./b\n" {
			t.Errorf("the test command ran as %q, want ./a then ./b once each, on the head and on the base", got)
		}
	})

	t.Run("a command with no placeholder runs once for the whole table, on the head and on the base", func(t *testing.T) {
		log := filepath.Join(t.TempDir(), "log")
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "b/two_test.go": "# T-1 AC-2\n", "c/x_test.go": "# T-1 AC-3\n"}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: echo ran >> \"$SHIP_LOG\"\n", files)
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 0 || strings.Count(out, "| pass |") != 3 {
			t.Errorf("exit %d, want 0 and three passing rows:\n%s%s", code, out, errs)
		}
		// Once on the head and once on the base (T-017): still one run per
		// distinct line on each side, not one per row.
		if got, _ := os.ReadFile(log); string(got) != "ran\nran\n" {
			t.Errorf("the test command ran %q, want once on the head and once on the base", got)
		}
	})

	t.Run("a test path outside the safe set is not run", func(t *testing.T) {
		files := map[string]string{"a/one_test.go": "# T-1 AC-1\n", "c/$(touch x)_test.go": "# T-1 AC-3\n"}
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "| not run (unsafe path) |") {
			t.Errorf("the unsafe row is not marked:\n%s", out)
		}
		for _, d := range []string{wt, filepath.Join(wt, "c"), w} {
			if _, err := os.Stat(filepath.Join(d, "x")); err == nil {
				t.Errorf("the path was run as shell: %s/x exists", d)
			}
		}
	})

	t.Run("T-017 AC-1: factory evidence has an On base column per AC-n, red when the test fails or does not build on the base with the branch's tests laid over it, green when it passes", func(t *testing.T) {
		base := map[string]string{"c/three_test.go": "# T-1 AC-3\nexit 1\n"}
		files := map[string]string{
			"feature":         "the change\n",
			"helper.sh":       "true\n",
			"a/one_test.go":   "# T-1 AC-1\ntest -f feature\n",
			"b/two_test.go":   "# T-1 AC-2\n. ./helper.sh\n",
			"c/three_test.go": "# T-1 AC-3\nexit 0\n",
		}
		build := "  test_build: test -f helper.sh || ! grep -q helper.sh {paths}\n"
		w, _ := shipEvidenceRepoOn(t, "commands:\n  test: sh {paths}\n"+build, base, files)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("exit %d, want 0 with every head row passing:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			"| Criterion | Test | Result | On base |\n|---|---|---|---|\n",
			"| AC-1 one works | `a/one_test.go:1` | pass | red (fails) |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | red (does not build) |",
			"| AC-3 three | `c/three_test.go:1` | pass | green |",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}

		// With no commands.test_build the two reds are not told apart.
		w, _ = shipEvidenceRepoOn(t, "commands:\n  test: sh {paths}\n", base, files)
		out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		for _, want := range []string{
			"| AC-1 one works | `a/one_test.go:1` | pass | red (fails or does not build) |",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | red (fails or does not build) |",
			"| AC-3 three | `c/three_test.go:1` | pass | green |",
			"commands.test_build",
		} {
			if code != 0 || !strings.Contains(out, want) {
				t.Errorf("exit %d; evidence with no test_build lacks %q:\n%s%s", code, want, out, errs)
			}
		}
	})

	t.Run("T-017 AC-2: a criterion green on the base is listed under the table as passing without the change, and evidence exits 0", func(t *testing.T) {
		files := map[string]string{
			"feature":       "the change\n",
			"a/one_test.go": "# T-1 AC-1\nexit 0\n",
			"b/two_test.go": "# T-1 AC-2\ntest -f feature\n",
		}
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		mb := claimGit(w, "rev-parse", "origin/main")
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1 for the unnamed AC-3 alone:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "| AC-1 one works | `a/one_test.go:1` | pass | green |") ||
			!strings.Contains(out, "| AC-3 three | none | none | none |") {
			t.Errorf("rows are not as expected:\n%s", out)
		}
		var listed string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "Passing without the change") {
				listed = l
			}
		}
		if listed != "Passing without the change (green on "+mb[:7]+"): AC-1." {
			t.Errorf("the list under the table is %q, want AC-1 alone at %s:\n%s", listed, mb[:7], out)
		}

		// Green on the base never changes the exit: every head row passes.
		files["c/three_test.go"] = "# T-1 AC-3\nexit 0\n"
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, errs, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 || !strings.Contains(out, "): AC-1, AC-3.") {
			t.Errorf("exit %d, want 0 with AC-1 and AC-3 listed:\n%s%s", code, out, errs)
		}

		// A row that fails on the head is not "passing without the change",
		// even when it reads green on the base.
		files["c/three_test.go"] = "# T-1 AC-3\ntest ! -f feature\n"
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		out, _, code = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(out, "): AC-1.") || strings.Contains(out, "AC-1, AC-3") {
			t.Errorf("exit %d, want 1 with AC-1 alone listed (AC-3 fails on the head):\n%s", code, out)
		}
	})

	t.Run("T-017 AC-3: the scratch worktree is removed and the item's worktree, branch and index are as they were", func(t *testing.T) {
		files := map[string]string{
			"feature":         "the change\n",
			"a/one_test.go":   "# T-1 AC-1\n[ -f feature ] || touch made-on-base\ntest -f feature\n",
			"b/two_test.go":   "# T-1 AC-2\nexit 0\n",
			"c/three_test.go": "# T-1 AC-3\nexit 1\n",
		}
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", files)
		tmp := t.TempDir()
		snapshot := func() string {
			var b strings.Builder
			for _, c := range []struct {
				dir  string
				args []string
			}{
				{w, []string{"worktree", "list", "--porcelain"}},
				{w, []string{"for-each-ref"}},
				{wt, []string{"rev-parse", "HEAD"}},
				{wt, []string{"symbolic-ref", "HEAD"}},
				{wt, []string{"ls-files", "-s"}},
				{wt, []string{"status", "--porcelain=v1", "--untracked-files=all"}},
			} {
				fmt.Fprintf(&b, "%v:\n%s\n", c.args, claimGit(c.dir, c.args...))
			}
			return b.String()
		}
		before := snapshot()
		out, errs, code := shipRun(t, w, []string{"TMPDIR=" + tmp}, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(out, "| AC-1 one works | `a/one_test.go:1` | pass | red (fails or does not build) |") ||
			!strings.Contains(out, "| fail | red (fails or does not build) |") {
			t.Errorf("exit %d, want 1 with AC-1 red on the base and AC-3 failing:\n%s%s", code, out, errs)
		}
		if after := snapshot(); after != before {
			t.Errorf("the repository changed:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("the temporary directory still holds %v", left)
		}
		if claimGit(w, "worktree", "list", "--porcelain") == "" || strings.Count(claimGit(w, "worktree", "list", "--porcelain"), "worktree ") != 2 {
			t.Errorf("worktrees are not the main one and T-1's:\n%s", claimGit(w, "worktree", "list", "--porcelain"))
		}
	})

	t.Run("refuses with no worktree", func(t *testing.T) {
		w, wt := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", shipEvidenceFiles)
		toolsGit(t, w, "worktree", "remove", wt)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 || !strings.Contains(errs, "no worktree") || strings.Contains(out, "| AC-") {
			t.Errorf("exit %d, want a refusal before any table:\n%s%s", code, out, errs)
		}
	})
}

// shipFakeGH is a gh that logs each call's arguments to $GH_LOG, copies
// the --body-file it is given to $GH_BODY, answers pr list with [] until
// pr create has run ($GH_STATE) and with one open pull request after,
// answers repo view with the repository's URL, and exits $GH_API_EXIT
// (default 0) on api, which posts the commit status.
const shipFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
sub="$1 $2"
for a in "$@"; do
  if [ "$prev" = --body-file ]; then cp "$a" "$GH_BODY"; fi
  prev="$a"
done
case "$sub" in
"pr list") if [ -f "$GH_STATE" ]; then echo '[{"number":7,"url":"https://forge.test/pr/7","isDraft":false}]'; else echo '[]'; fi ;;
"pr create") touch "$GH_STATE"; echo https://forge.test/pr/7 ;;
"repo view") echo https://forge.test/o/r ;;
esac
if [ "$1" = api ]; then exit ${GH_API_EXIT:-0}; fi
`

// shipIssueGH is shipFakeGH that also answers an issue's comments from
// $GH_COMMENTS, one page per comment an OWNER posted, and records a POST
// there.
var shipIssueGH = `#!/bin/sh
if [ "$1" = api ] && [ "$2" = --paginate ]; then
  echo "$*" >> "$GH_LOG"
  if [ -f "$GH_COMMENTS" ]; then cat "$GH_COMMENTS"; else echo '[]'; fi
  exit 0
fi
if [ "$1" = api ] && [ "$2" = -X ] && [ "$3" = POST ]; then
  echo "$*" >> "$GH_LOG"
  body=$(printf '%s' "$6" | sed 's/^body=//' | awk 'BEGIN{ORS="\\n"}1' | sed 's/\\n$//')
  printf '[{"id":1,"body":"%s","author_association":"OWNER"}]\n' "$body" >> "$GH_COMMENTS"
  echo '{}'
  exit 0
fi
` + shipFakeGH[len("#!/bin/sh\n"):]

// shipPRRepo is a claimed T-1 whose worktree holds a pull request
// template, a passing test naming AC-1 and a passing gate.md from the real
// factory gate; the base's adapter has the given extra lines.
func shipPRRepo(t *testing.T, extra string) (w, wt, branch string) {
	t.Helper()
	return shipPRRepoGate(t, "true", extra)
}

// shipPRRepoGate is shipPRRepo with the given gate command; the gate
// "false" is recorded red, any other must pass.
func shipPRRepoGate(t *testing.T, gate, extra string) (w, wt, branch string) {
	t.Helper()
	return shipPRRepoFiles(t, gate, extra, nil, nil)
}

// shipPRRepoFiles is shipPRRepoGate with files committed and pushed on
// main before the claim (onMain), and files the branch's work commit
// writes, or deletes where the content is "" (onBranch), all before the
// verdict and the gate.
func shipPRRepoFiles(t *testing.T, gate, extra string, onMain, onBranch map[string]string) (w, wt, branch string) {
	t.Helper()
	w, _ = claimRepo(t, "commands:\n  gate: \""+gate+"\"\n  test: sh {paths}\n"+extra, map[string]string{"T-1": claimItem("T-1", "Ship it", "pending", "feature")})
	if len(onMain) > 0 {
		for p, c := range onMain {
			toolsWrite(t, w, p, c, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "base files")
		toolsGit(t, w, "push", "-q", "origin", "main")
	}
	if out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	toolsWrite(t, wt, ".github/pull_request_template.md", "TEMPLATE-MARKER\n", 0o644)
	toolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: x\nexit 0\n", 0o644)
	toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n\n## Not checked\n\n- the colour of the button\n", 0o644)
	for p, c := range onBranch {
		if c == "" {
			toolsGit(t, wt, "rm", "-q", p)
			continue
		}
		toolsWrite(t, wt, p, c, 0o644)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "work")
	shipVerdict(t, wt, "pass")
	if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); (code != 0) != (gate == "false") {
		t.Fatalf("factory gate T-1 (%s) exited %d:\n%s%s", gate, code, out, errs)
	}
	return w, wt, branch
}

// shipVerdict commits T-1's tests verdict, the given result at the
// worktree's head, as the tests judge would (D-017 §1, §6); it returns the
// sha the verdict names.
func shipVerdict(t *testing.T, wt, verdict string) string {
	t.Helper()
	sha := claimGit(wt, "rev-parse", "HEAD")
	toolsWrite(t, wt, "docs/work-items/T-1/judgments/tests.md", "---\njudge: tests\nverdict: "+verdict+"\nsha: "+sha+"\n---\n\n| Criterion | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |\n", 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "docs(T-1): tests judged")
	return sha
}

// shipStatusCalls are the gh api calls in the fake gh's log.
func shipStatusCalls(t *testing.T, logFile string) []string {
	t.Helper()
	var calls []string
	for _, l := range strings.Split(shipRead(t, logFile), "\n") {
		if strings.HasPrefix(l, "api ") {
			calls = append(calls, l)
		}
	}
	return calls
}

// shipGH is the environment that puts the fake gh first on PATH, and its
// log, body and state files.
func shipGH(t *testing.T) (env []string, logFile, bodyFile string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": shipFakeGH})
	s := t.TempDir()
	logFile, bodyFile = filepath.Join(s, "log"), filepath.Join(s, "body")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_BODY=" + bodyFile, "GH_STATE=" + filepath.Join(s, "state")}, logFile, bodyFile
}

func shipRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// shipCodeOnMain commits a file on main in w and pushes it: code the
// branch has not merged yet.
func shipCodeOnMain(t *testing.T, w, file, msg string) {
	t.Helper()
	toolsGit(t, w, "switch", "-q", "main")
	toolsWrite(t, w, file, msg+"\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", msg)
	toolsGit(t, w, "push", "-q", "origin", "main")
}

// shipNotCheckedJudge is the Not checked line of body that names the tests judge or verdict.
func shipNotCheckedJudge(body string) string {
	_, nc, _ := strings.Cut(body, "## Not checked")
	for _, l := range strings.Split(nc, "\n") {
		if strings.Contains(l, "tests judge") || strings.Contains(l, "tests verdict") {
			return l
		}
	}
	return ""
}

func TestPR(t *testing.T) {
	t.Parallel()
	t.Run("T-034 AC-3: an item with issue: ships with Closes #N in the body and one comment on the issue linking the pull request, and a re-ship adds no second; an item with none touches no issue", func(t *testing.T) {
		item := "---\nid: T-1\ntitle: \"Ship it\"\nstatus: in-progress\nkind: feature\npriority: high\nissue: 3\nacceptance: [\"AC-1 x\"]\n---\n\n# T-1\n"
		w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{"docs/work-items/T-1.md": item})
		env, logFile, bodyFile := shipGH(t)
		d := toolsPathDir(t, map[string]string{"gh": shipIssueGH})
		env[0] = "PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH")
		comments := filepath.Join(filepath.Dir(logFile), "comments")
		env = append(env, "GH_COMMENTS="+comments)
		for i := 0; i < 2; i++ {
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr %d exited %d:\n%s%s", i+1, code, out, errs)
			}
			if body := shipRead(t, bodyFile); !strings.Contains(body, "\nCloses #3\n") {
				t.Errorf("run %d: the body lacks Closes #3:\n%s", i+1, body)
			}
		}
		calls := shipRead(t, logFile)
		if n := strings.Count(calls, "api -X POST repos/{owner}/{repo}/issues/3/comments -f body=<!-- factory:shipped T-1 -->\nShipped in https://forge.test/pr/7."); n != 1 {
			t.Errorf("%d shipped comments posted on issue 3, want 1:\n%s", n, calls)
		}
		if strings.Contains(calls, "PATCH") {
			t.Errorf("an unchanged comment was edited:\n%s", calls)
		}

		w, _, _ = shipPRRepo(t, "")
		env, logFile, bodyFile = shipGH(t)
		env[0] = "PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH")
		env = append(env, "GH_COMMENTS="+filepath.Join(filepath.Dir(logFile), "comments"))
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "issues/") {
			t.Errorf("an item with no issue touched one:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); strings.Contains(body, "Closes #") {
			t.Errorf("an item with no issue has a Closes line:\n%s", body)
		}
	})

	t.Run("T-013 AC-3: factory pr pushes and opens the pull request from the template with the evidence, the gate record and Not checked, or writes shipped.md with forge none; run again it updates", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		gateSHA := claimGit(w, "rev-parse", branch+"^")
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != claimGit(wt, "rev-parse", "HEAD") {
			t.Errorf("origin's %s is %v, want the worktree's head", branch, remote)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "pr create --head "+branch+" --base main --title feat: Ship it (T-1)") {
			t.Errorf("gh was not asked to create the pull request:\n%s", calls)
		}
		if strings.Contains(calls, "--draft") {
			t.Errorf("a green branch opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		for _, want := range []string{"TEMPLATE-MARKER", "NOTES-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", gateSHA, "pass", "## Not checked", "CI on the forge: not read by the factory", "the colour of the button"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
		if n := strings.Count(body, "## Not checked"); n != 1 {
			t.Errorf("the body has %d Not checked sections, want 1:\n%s", n, body)
		}
		if !strings.Contains(out, "https://forge.test/pr/7") {
			t.Errorf("pr does not print the URL:\n%s", out)
		}

		out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls = shipRead(t, logFile)
		if n := strings.Count(calls, "pr create"); n != 1 {
			t.Errorf("gh pr create ran %d times, want once:\n%s", n, calls)
		}
		if !strings.Contains(calls, "pr edit 7 --body-file") {
			t.Errorf("the second run did not edit the pull request:\n%s", calls)
		}
	})

	t.Run("BUG-008 AC-1: with the tests judge running, factory pr opens or updates the pull request as a draft, naming under Not checked the commits outside items_dir since the verdict's sha, when no passing verdict is current at the head", func(t *testing.T) {
		// The fix lands after the judge's pass and the gate is run again,
		// as the ship step did on T-013 and T-017: the gate is a current
		// pass, the verdict is not.
		w, wt, _ := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Fatalf("a branch with a current passing verdict opened a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); strings.Contains(body, "Tests judge: no") || strings.Contains(body, "since the tests verdict") {
			t.Errorf("a current verdict is listed under Not checked:\n%s", body)
		}
		toolsWrite(t, wt, "a/fix.txt", "the fix\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "fix(T-1): what the review found")
		fix := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): ship notes")
		notes := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr after the fix exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr ready --undo 7") {
			t.Errorf("the pull request was not turned back into a draft:\n%s", calls)
		}
		if !strings.Contains(out, "draft") {
			t.Errorf("pr does not say it left a draft:\n%s", out)
		}
		body := shipRead(t, bodyFile)
		_, nc, _ := strings.Cut(body, "## Not checked")
		line := ""
		for _, l := range strings.Split(nc, "\n") {
			if strings.Contains(l, "tests judge") {
				line = l
			}
		}
		if !strings.Contains(line, fix) || !strings.Contains(line, "what the review found") {
			t.Errorf("Not checked does not name the fix %s the judge never saw:\n%s", fix, nc)
		}
		if strings.Contains(line, notes) {
			t.Errorf("Not checked names %s, a commit inside items_dir:\n%s", notes, nc)
		}
	})

	t.Run("BUG-008 AC-1: a draft when the verdict is missing, a current fail, or stale through a commit of the branch's own after a base merge; not one when the adapter runs no tests judge", func(t *testing.T) {
		cases := []struct {
			name, extra string
			setup       func(t *testing.T, w, wt string)
			draft       bool
			want        string
		}{
			{"no verdict", "", func(t *testing.T, w, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/judgments/tests.md")
				toolsGit(t, wt, "commit", "-qm", "no verdict")
			}, true, "no tests verdict"},
			{"a current fail", "", func(t *testing.T, w, wt string) {
				shipVerdict(t, wt, "fail")
			}, true, "the tests judge failed"},
			// A clean base merge alone keeps the verdict current (T-029,
			// D-041); a commit of the branch's own after it does not.
			{"a commit of the branch's own after a base merge", "", func(t *testing.T, w, wt string) {
				shipCodeOnMain(t, w, "base.txt", "code on main")
				if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
					t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
				}
				toolsWrite(t, wt, "a/own.txt", "own\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "own change")
			}, true, "own change"},
			{"no tests judge", "judges: [questions]\n", func(t *testing.T, w, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/judgments/tests.md")
				toolsGit(t, wt, "commit", "-qm", "no verdict")
			}, false, ""},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				w, wt, _ := shipPRRepo(t, c.extra)
				c.setup(t, w, wt)
				env, logFile, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				if got := strings.Contains(shipRead(t, logFile), "--draft"); got != c.draft {
					t.Errorf("draft %v, want %v:\n%s", got, c.draft, shipRead(t, logFile))
				}
				_, nc, _ := strings.Cut(shipRead(t, bodyFile), "## Not checked")
				if c.want != "" && !strings.Contains(nc, c.want) {
					t.Errorf("Not checked lacks %q:\n%s", c.want, nc)
				}
				if c.want == "" && strings.Contains(nc, "tests judge") {
					t.Errorf("with no tests judge, Not checked names it:\n%s", nc)
				}
			})
		}
	})

	t.Run("T-029 AC-1: after factory gate merges a base that brought code, pr opens the pull request ready and the verdict covers the pushed head", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "")
		before := claimGit(wt, "rev-parse", "HEAD")
		shipCodeOnMain(t, w, "base.txt", "code on main")
		onMain := claimGit(w, "rev-parse", "main")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		if !shipAncestor(w, onMain, branch) {
			t.Fatalf("the gate did not merge main's code into %s", branch)
		}
		if claimGit(w, "diff", "--name-only", before, branch, "--", ".", ":(exclude)docs/work-items") == "" {
			t.Fatal("the merge brought no code: the test would prove nothing")
		}
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" || got.Next != "sf-ship" {
			t.Fatalf("after a clean base merge the item reads %+v, want verified", got)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") || strings.Contains(calls, "pr ready --undo") {
			t.Errorf("a clean base merge opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		_, sec, _ := strings.Cut(body, "## Tests judge\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if !strings.Contains(sec, "It covers the pushed head") {
			t.Errorf("the Tests judge section does not say the verdict covers the pushed head:\n%s", sec)
		}
		if l := shipNotCheckedJudge(body); l != "" {
			t.Errorf("Not checked names the tests verdict after a clean base merge: %s", l)
		}
	})

	t.Run("T-029 AC-2: a commit of its own or a conflict resolution after the verdict reads stale, and pr drafts naming those and not the base's commits", func(t *testing.T) {
		// check: the item reads built with a stale verdict, and pr opens a
		// draft whose tests-verdict line names want and none of not.
		check := func(t *testing.T, w string, want string, not ...string) {
			t.Helper()
			got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]
			if got.State != "built" || got.Next != "sf-judge-tests" || !slices.ContainsFunc(got.Notes, func(n string) bool { return strings.Contains(n, "the tests verdict is stale") }) {
				t.Fatalf("the item reads %+v, want built with a stale verdict", got)
			}
			env, logFile, bodyFile := shipGH(t)
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			if calls := shipRead(t, logFile); !strings.Contains(calls, "--draft") {
				t.Errorf("a stale verdict did not open a draft:\n%s", calls)
			}
			l := shipNotCheckedJudge(shipRead(t, bodyFile))
			if !strings.Contains(l, want) {
				t.Errorf("Not checked does not name %q: %s", want, l)
			}
			for _, n := range not {
				if strings.Contains(l, n) {
					t.Errorf("Not checked names %q, not the branch's own: %s", n, l)
				}
			}
		}

		t.Run("a commit of its own after a clean merge", func(t *testing.T) {
			w, wt, _ := shipPRRepo(t, "")
			shipCodeOnMain(t, w, "base.txt", "code on main")
			if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
				t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
			}
			toolsWrite(t, wt, "a/own.txt", "own\n", 0o644)
			toolsGit(t, wt, "add", "-A")
			toolsGit(t, wt, "commit", "-qm", "own change")
			own := claimGit(wt, "rev-parse", "--short=7", "HEAD")
			check(t, w, own+" own change", "code on main", "Merge")
		})

		t.Run("a conflict with the base resolved by hand", func(t *testing.T) {
			w, wt, _ := shipPRRepo(t, "")
			// lib.txt comes from main; the branch changes its first line and is judged.
			shipCodeOnMain(t, w, "lib.txt", "first")
			toolsGit(t, wt, "fetch", "-q", "origin")
			toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
			toolsWrite(t, wt, "lib.txt", "first, the branch's\n", 0o644)
			toolsGit(t, wt, "commit", "-qam", "the branch's first line")
			shipVerdict(t, wt, "pass")
			// main changes the same line; the branch resolves to a third text.
			toolsWrite(t, w, "lib.txt", "first, main's\n", 0o644)
			toolsGit(t, w, "commit", "-qam", "main's first line")
			toolsGit(t, w, "push", "-q", "origin", "main")
			toolsGit(t, wt, "fetch", "-q", "origin")
			if err := exec.Command("git", "-C", wt, "merge", "-q", "--no-edit", "origin/main").Run(); err == nil {
				t.Fatal("lib.txt did not conflict")
			}
			toolsWrite(t, wt, "lib.txt", "first, both\n", 0o644)
			toolsGit(t, wt, "add", "lib.txt")
			toolsGit(t, wt, "commit", "-qm", "merge main, resolved by hand")
			merge := claimGit(wt, "rev-parse", "--short=7", "HEAD")
			if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
				t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
			}
			check(t, w, merge+" merge main, resolved by hand", "main's first line", "the branch's first line")
		})
	})

	t.Run("T-029 AC-3: the gate and smoke records still go stale on a clean base merge", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "  smoke: \"true\"\n")
		shipCodeOnMain(t, w, "base.txt", "code on main")
		toolsGit(t, wt, "fetch", "-q", "origin")
		toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" {
			t.Fatalf("the tests verdict after the clean merge: %+v, want verified", got)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "--draft") {
			t.Errorf("stale records did not open a draft:\n%s", calls)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if !strings.Contains(calls, "statuses/"+head+" -f state=pending -f context=factory/gate -f description=stale: the branch changed since ") {
			t.Errorf("factory/gate on %s is not pending stale:\n%s", head, calls)
		}
		body := shipRead(t, bodyFile)
		_, gate, _ := strings.Cut(body, "## Gate\n")
		gate, _, _ = strings.Cut(gate, "\n## ")
		if !strings.Contains(gate, "The record is stale") {
			t.Errorf("the Gate section does not say the record is stale:\n%s", gate)
		}
		_, nc, _ := strings.Cut(body, "## Not checked")
		if !strings.Contains(nc, "The smoke: the record is stale") {
			t.Errorf("Not checked lacks the stale smoke:\n%s", nc)
		}
		if l := shipNotCheckedJudge(body); l != "" {
			t.Errorf("the tests verdict is listed under Not checked after a clean merge: %s", l)
		}
	})

	t.Run("T-023 AC-6: the body of a covered head says state.CoversHead of its code, the phrase the engine reads to leave verified", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		code := claimGit(wt, "rev-parse", "HEAD~2")
		_, sec, _ := strings.Cut(shipRead(t, bodyFile), "## Tests judge\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if want := state.CoversHead(code, code); !strings.Contains(sec, want) {
			t.Errorf("the Tests judge section lacks %q:\n%s", want, sec)
		}
	})

	t.Run("BUG-008 AC-2: the body names the tests verdict's sha and says whether it covers the pushed head", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		verdictSHA := claimGit(wt, "show", "HEAD^:docs/work-items/T-1/judgments/tests.md")
		_, after, _ := strings.Cut(verdictSHA, "sha: ")
		verdictSHA, _, _ = strings.Cut(after, "\n")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		// The head's code is its last commit outside items_dir: the work
		// commit, below the verdict and the gate record.
		code := claimGit(wt, "rev-parse", "--short=7", "HEAD~2")
		section := func(body string) string {
			_, s, _ := strings.Cut(body, "## Tests judge\n")
			s, _, _ = strings.Cut(s, "\n## ")
			return s
		}
		got := section(shipRead(t, bodyFile))
		for _, want := range []string{verdictSHA[:7], "pass", "It covers the pushed head (its code at " + code + ")"} {
			if !strings.Contains(got, want) {
				t.Errorf("the Tests judge section lacks %q:\n%s", want, got)
			}
		}
		toolsWrite(t, wt, "a/fix.txt", "the fix\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "fix after the verdict")
		code = claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		got = section(shipRead(t, bodyFile))
		for _, want := range []string{verdictSHA[:7], "It does not cover the pushed head (its code at " + code + ")"} {
			if !strings.Contains(got, want) {
				t.Errorf("the Tests judge section lacks %q:\n%s", want, got)
			}
		}
	})

	t.Run("T-022 AC-1: factory pr posts factory/gate on the pushed sha: success for a current pass, failure for a current fail, pending saying why when none or stale; run again on a new head it posts for that head", func(t *testing.T) {
		cases := []struct {
			name, gate string
			setup      func(t *testing.T, wt string)
			want       []string
			link       bool
		}{
			{"a current pass", "true", nil, []string{"-f state=success", "-f description=true passed at "}, true},
			{"a current fail", "false", nil, []string{"-f state=failure", "-f description=false failed (exit 1) at "}, true},
			{"no record", "true", func(t *testing.T, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/gate.md")
				toolsGit(t, wt, "commit", "-qm", "no record")
			}, []string{"-f state=pending", "-f description=no gate record: run factory gate T-1"}, false},
			{"a stale record", "true", func(t *testing.T, wt string) {
				toolsWrite(t, wt, "code.txt", "after the gate\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "code after the gate")
			}, []string{"-f state=pending", "-f description=stale: the branch changed since "}, true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				w, wt, branch := shipPRRepoGate(t, c.gate, "")
				gateSHA := claimGit(wt, "rev-parse", "HEAD^")
				if c.setup != nil {
					c.setup(t, wt)
				}
				env, logFile, _ := shipGH(t)
				out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
				if code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				head := claimGit(wt, "rev-parse", "HEAD")
				if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != head {
					t.Fatalf("origin's %s is %v, want %s", branch, remote, head)
				}
				calls := shipStatusCalls(t, logFile)
				if len(calls) != 1 {
					t.Fatalf("gh api ran %d times, want once:\n%s", len(calls), shipRead(t, logFile))
				}
				want := append([]string{"api --method POST repos/{owner}/{repo}/statuses/" + head + " ", "-f context=factory/gate"}, c.want...)
				if c.name != "no record" {
					want = append(want, gateSHA[:7])
				}
				for _, w := range want {
					if !strings.Contains(calls[0], w) {
						t.Errorf("the status call lacks %q:\n%s", w, calls[0])
					}
				}
				link := "-f target_url=https://forge.test/o/r/blob/" + head + "/docs/work-items/T-1/gate.md"
				if got := strings.Contains(calls[0], link); got != c.link {
					t.Errorf("target_url to gate.md at the head present %v, want %v:\n%s", got, c.link, calls[0])
				}
				if !c.link && strings.Contains(calls[0], "target_url") {
					t.Errorf("a status with no record links somewhere:\n%s", calls[0])
				}
				if c.name != "a current pass" {
					return
				}
				toolsWrite(t, wt, "docs/work-items/T-1/later.md", "items only\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "items only")
				next := claimGit(wt, "rev-parse", "HEAD")
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
				}
				calls = shipStatusCalls(t, logFile)
				if len(calls) != 2 || !strings.Contains(calls[1], "statuses/"+next+" ") || !strings.Contains(calls[1], "-f state=success") {
					t.Errorf("the second run did not post success on the new head %s:\n%s", next, strings.Join(calls, "\n"))
				}
			})
		}
	})

	t.Run("a refused status post exits 1 with the pull request in place", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "")
		env, logFile, _ := shipGH(t)
		out, errs, code := shipRun(t, w, append(env, "GH_API_EXIT=1"), "--offline", "pr", "T-1")
		if code != 1 {
			t.Errorf("factory pr exited %d with the status refused, want 1:\n%s%s", code, out, errs)
		}
		if !strings.Contains(shipRead(t, logFile), "pr create") {
			t.Errorf("the pull request was not created before the status:\n%s", shipRead(t, logFile))
		}
		if !strings.Contains(errs, "factory/gate") {
			t.Errorf("the error does not name factory/gate:\n%s", errs)
		}
	})

	t.Run("a long description is cut to 140 bytes", func(t *testing.T) {
		long := "echo " + strings.Repeat("é", 100)
		w, _, _ := shipPRRepoGate(t, long, "")
		env, logFile, _ := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls := shipStatusCalls(t, logFile)
		if len(calls) != 1 {
			t.Fatalf("gh api ran %d times", len(calls))
		}
		_, rest, _ := strings.Cut(calls[0], "-f description=")
		desc, _, _ := strings.Cut(rest, " -f target_url=")
		if len(desc) > 140 || !utf8.ValidString(desc) || !strings.HasPrefix(desc, "echo é") {
			t.Errorf("the description is %d bytes, valid UTF-8 %v: %q", len(desc), utf8.ValidString(desc), desc)
		}
	})

	t.Run("T-018 AC-2: factory pr carries the smoke result beside the evidence table, and a failing smoke still opens the pull request", func(t *testing.T) {
		for _, c := range []struct {
			name, smoke, marker, result string
			draft                       bool
		}{
			{"a passing smoke", "echo SMOKE-OK", "SMOKE-OK", "pass (exit 0)", false},
			{"a failing smoke", "echo SMOKE-BAD; exit 4", "SMOKE-BAD", "fail (exit 4)", true},
		} {
			t.Run(c.name, func(t *testing.T) {
				w, _, branch := shipPRRepo(t, "  smoke: \""+c.smoke+"\"\n")
				gateSHA := claimGit(w, "rev-parse", branch+"^")
				env, logFile, bodyFile := shipGH(t)
				out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
				if code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				calls := shipRead(t, logFile)
				if !strings.Contains(calls, "pr create --head "+branch) {
					t.Fatalf("the pull request was not opened:\n%s", calls)
				}
				if strings.Contains(calls, "--draft") != c.draft {
					t.Errorf("draft is %v, want %v:\n%s", !c.draft, c.draft, calls)
				}
				body := shipRead(t, bodyFile)
				ev, gate, smoke, tests := strings.Index(body, "## Evidence"), strings.Index(body, "## Gate"), strings.Index(body, "## Smoke"), strings.Index(body, "## Tests judge")
				if ev < 0 || gate < ev || smoke < gate || tests < smoke {
					t.Fatalf("the body's sections are not Evidence, Gate, Smoke, Tests judge in order (%d %d %d %d):\n%s", ev, gate, smoke, tests, body)
				}
				if strings.Contains(body[gate:smoke], c.marker) {
					t.Errorf("the Gate section holds the smoke's output:\n%s", body[gate:smoke])
				}
				sec := body[smoke:tests]
				for _, want := range []string{"`" + c.smoke + "`", gateSHA, c.result, c.marker} {
					if !strings.Contains(sec, want) {
						t.Errorf("the Smoke section lacks %q:\n%s", want, sec)
					}
				}
				notChecked := body[strings.Index(body, "## Not checked"):]
				if strings.Contains(notChecked, "The smoke") != c.draft {
					t.Errorf("Not checked names the smoke: %v, want %v:\n%s", !c.draft, c.draft, notChecked)
				}
			})
		}
		t.Run("forge none: shipped.md holds the same Smoke section", func(t *testing.T) {
			w, _, branch := shipPRRepo(t, "  smoke: \"echo SMOKE-BAD; exit 4\"\nforge: none\n")
			if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
			sec := rec[strings.Index(rec, "## Smoke"):]
			if !strings.Contains(sec, "SMOKE-BAD") || !strings.Contains(sec, "fail (exit 4)") || !strings.Contains(rec, "- The smoke:") {
				t.Errorf("shipped.md lacks the failing smoke:\n%s", rec)
			}
		})
	})

	t.Run("with no smoke command declared, the pull request says so under Smoke and Not checked", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Errorf("no smoke declared opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		for _, want := range []string{"## Smoke\n\nNo smoke command is declared (commands.smoke).", "- The running application: no smoke command is declared"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
	})

	t.Run("a gate record from before the smoke, or for another smoke command, opens a draft", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "  smoke: \"echo SMOKE-OK\"\n")
		rel := "docs/work-items/T-1/gate.md"
		b := shipRead(t, filepath.Join(wt, rel))
		toolsWrite(t, wt, rel, strings.Replace(b, "smoke_command: echo SMOKE-OK", "smoke_command: echo OTHER", 1), 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): another smoke")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "--draft") {
			t.Errorf("a record of another smoke command did not open a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "not a record of the adapter's smoke command") {
			t.Errorf("the Smoke section does not say the record is another command's:\n%s", body)
		}
	})

	t.Run("T-013 AC-3: with forge none, factory pr commits shipped.md with the same sections and pushes; run again it adds no commit", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: none\n")
		env, logFile, _ := shipGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if _, err := os.Stat(logFile); err == nil {
			t.Errorf("forge none ran gh (it posts no status):\n%s", shipRead(t, logFile))
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if msg := claimGit(wt, "log", "-1", "--format=%s"); msg != "chore(T-1): shipped record" {
			t.Errorf("the last commit reads %q", msg)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
		for _, want := range []string{"TEMPLATE-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", "## Not checked"} {
			if !strings.Contains(rec, want) {
				t.Errorf("shipped.md lacks %q:\n%s", want, rec)
			}
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != head {
			t.Errorf("origin's %s is %v, want %s", branch, remote, head)
		}
		if out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed again: %s, was %s", again, head)
		}
	})

	t.Run("a stale gate record opens a draft and says so", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		toolsWrite(t, wt, "code.txt", "after the gate\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "code after the gate")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || !strings.Contains(calls, "--draft") {
			t.Errorf("a stale gate did not open a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "stale") {
			t.Errorf("the body does not say the gate is stale:\n%s", body)
		}
	})

	t.Run("an unknown forge is an error before anything is pushed", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: elsewhere\n")
		before := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)
		out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1")
		if code != 1 || !strings.Contains(errs, "elsewhere") {
			t.Errorf("exit %d, want 1 naming the forge:\n%s%s", code, out, errs)
		}
		if after := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch); after != before || strings.Contains(after, claimGit(wt, "rev-parse", "HEAD")) {
			t.Errorf("pr pushed with an unknown forge")
		}
	})

	t.Run("T-027 AC-1: factory pr's body has a Decisions section naming each decision file the branch adds or changes against the base, with its title and status; with forge none shipped.md carries it and a second run adds no commit", func(t *testing.T) {
		onMain := map[string]string{
			"docs/decisions/D-001.md": "# D-001 — the first call\n\n**status**: accepted\n",
			"docs/decisions/D-003.md": "# D-003 — a call to delete\n\n**status**: accepted\n",
		}
		onBranch := map[string]string{
			"docs/decisions/D-001.md":  "# D-001 — the first call, revised\n\n**status**: accepted\n\nMore.\n",
			"docs/decisions/D-002.md":  "# D-002 — the second call\n\n**Date**: 2026-11-12\n\n**status**: accepted\n",
			"docs/decisions/D-003.md":  "",
			"docs/other.md":            "# D-009 — not a decision\n",
			"docs/decisions/D-005.md":  "# D-005 — written on Windows\r\n\r\n**status**: accepted\r\n",
			"docs/decisions/notes.txt": "# not a decision either\n",
		}
		decisions := func(t *testing.T, body string) string {
			t.Helper()
			_, d, ok := strings.Cut(body, "## Decisions\n")
			if !ok {
				t.Fatalf("the body has no Decisions section:\n%s", body)
			}
			d, _, _ = strings.Cut(d, "\n## ")
			return d
		}
		check := func(t *testing.T, d string) {
			t.Helper()
			for _, want := range []string{"- `docs/decisions/D-001.md`: D-001 — the first call, revised (accepted)", "- `docs/decisions/D-002.md`: D-002 — the second call (accepted)", "- `docs/decisions/D-005.md`: D-005 — written on Windows (accepted)\n"} {
				if !strings.Contains(d, want) {
					t.Errorf("the Decisions section lacks %q:\n%s", want, d)
				}
			}
			for _, not := range []string{"D-003", "other.md", "notes.txt", "\r", "(proposed)", "waiting for the owner"} {
				if strings.Contains(d, not) {
					t.Errorf("the Decisions section names %q:\n%s", not, d)
				}
			}
			if strings.Index(d, "D-001.md") > strings.Index(d, "D-002.md") {
				t.Errorf("the decisions are not sorted by path:\n%s", d)
			}
		}

		w, _, _ := shipPRRepoFiles(t, "true", "decisions: docs/decisions\n", onMain, onBranch)
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		check(t, decisions(t, body))
		if strings.Index(body, "## Decisions") > strings.Index(body, "## Evidence") {
			t.Errorf("Decisions does not come before Evidence:\n%s", body)
		}

		w, wt, branch := shipPRRepoFiles(t, "true", "decisions: docs/decisions/\nforge: none\n", onMain, onBranch)
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr (forge none) exited %d:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		check(t, decisions(t, claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")))
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed shipped.md again: %s, was %s", again, head)
		}
	})

	t.Run("T-027 AC-2: with no decision file added or changed the Decisions section says no decision changed; with no decisions in the adapter it says the repository declares none", func(t *testing.T) {
		for _, c := range []struct{ name, extra, onMainPath, want string }{
			{"none changed", "decisions: docs/decisions\n", "docs/decisions/D-001.md", "No decision changed: the branch adds or changes no file under docs/decisions/."},
			{"none declared", "", "docs/decisions/D-001.md", "The repository declares no decisions (the adapter has no decisions)."},
			{"one-file form", "decisions: docs/decisions.md\n", "docs/decisions.md", "Decisions are one file, docs/decisions.md: the one-file form is not read."},
		} {
			t.Run(c.name, func(t *testing.T) {
				onMain := map[string]string{c.onMainPath: "# D-001 — a call\n\n**status**: proposed\n"}
				onBranch := map[string]string{"docs/other.md": "not a decision\n"}
				if c.name == "none declared" {
					onBranch["docs/decisions/D-002.md"] = "# D-002 — added, but undeclared\n\n**status**: proposed\n"
				}
				if c.name == "one-file form" {
					onBranch[c.onMainPath] = "# D-001 — a call\n\n**status**: proposed\n\n## D-002 — another\n\n**status**: proposed\n"
				}
				w, _, _ := shipPRRepoFiles(t, "true", c.extra, onMain, onBranch)
				env, logFile, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				body := shipRead(t, bodyFile)
				_, d, ok := strings.Cut(body, "## Decisions\n\n")
				if !ok {
					t.Fatalf("the body has no Decisions section:\n%s", body)
				}
				d, _, _ = strings.Cut(d, "\n## ")
				if strings.TrimSpace(d) != c.want {
					t.Errorf("the Decisions section reads %q, want %q", strings.TrimSpace(d), c.want)
				}
				if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
					t.Errorf("a green branch opened a draft:\n%s", calls)
				}
			})
		}

		t.Run("a diff git cannot make is said, the same on every run", func(t *testing.T) {
			w, wt, branch := shipPRRepoFiles(t, "true", "decisions: docs/decisions\nforge: none\n", nil, map[string]string{"docs/decisions/D-002.md": "# D-002 — a call\n\n**status**: proposed\n"})
			// The base is rewritten to a history the branch shares nothing with.
			toolsGit(t, w, "switch", "-q", "--orphan", "rewritten")
			toolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  gate: \"true\"\n  test: sh {paths}\ndecisions: docs/decisions\nforge: none\n", 0o644)
			toolsWrite(t, w, "docs/work-items/T-1.md", claimItem("T-1", "Ship it", "pending", "feature"), 0o644)
			toolsGit(t, w, "add", "-A")
			toolsGit(t, w, "commit", "-qm", "rewritten base")
			toolsGit(t, w, "push", "-qf", "origin", "HEAD:main")
			toolsGit(t, w, "fetch", "-q", "origin")
			out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1")
			if code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			head := claimGit(wt, "rev-parse", "HEAD")
			rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
			_, d, _ := strings.Cut(rec, "## Decisions\n\n")
			d, _, _ = strings.Cut(d, "\n## ")
			if !strings.HasPrefix(d, "The decisions could not be read") {
				t.Errorf("the Decisions section does not say the diff failed:\n%s", d)
			}
			if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
			}
			if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
				t.Errorf("the second run committed shipped.md again: %s, was %s\n%s", again, head, claimGit(wt, "diff", head, again))
			}
		})
	})

	t.Run("T-027 AC-3: a proposed decision is listed apart as waiting for the owner, and the pull request still opens ready", func(t *testing.T) {
		onBranch := map[string]string{
			"docs/decisions/D-002.md": "# D-002 — an agent's call\n\n**status**: proposed\n",
			"docs/decisions/D-003.md": "# D-003 — an owner's call\n\n**status**: accepted\n",
			"docs/decisions/D-004.md": "# D-004 — no status here\n\nStatus: proposed\n",
		}
		w, _, _ := shipPRRepoFiles(t, "true", "decisions: docs/decisions\n", nil, onBranch)
		env, logFile, bodyFile := shipGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		_, d, _ := strings.Cut(body, "## Decisions\n\n")
		d, _, _ = strings.Cut(d, "\n## ")
		proposed, rest, ok := strings.Cut(d, "Added or changed, not proposed:")
		if !ok || !strings.HasPrefix(proposed, "Proposed, waiting for the owner:") {
			t.Fatalf("the Decisions section does not list the proposed ones first, apart:\n%s", d)
		}
		if !strings.Contains(proposed, "- `docs/decisions/D-002.md`: D-002 — an agent's call (proposed)") || strings.Contains(proposed, "D-003") || strings.Contains(proposed, "D-004") {
			t.Errorf("the proposed list is wrong:\n%s", proposed)
		}
		rest, unread, ok := strings.Cut(rest, "Status not read")
		if !ok || !strings.Contains(unread, "- `docs/decisions/D-004.md`: D-004 — no status here (no status line)") {
			t.Errorf("a decision with no **status** line is not listed apart as not read:\n%s", d)
		}
		if !strings.Contains(rest, "- `docs/decisions/D-003.md`: D-003 — an owner's call (accepted)") || strings.Contains(rest, "D-002") || strings.Contains(rest, "D-004") {
			t.Errorf("the not-proposed list is wrong:\n%s", rest)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || strings.Contains(calls, "--draft") {
			t.Errorf("a proposed decision made the pull request a draft, or none was created:\n%s", calls)
		}
		if !strings.Contains(out, "(ready)") {
			t.Errorf("pr does not say ready:\n%s", out)
		}
	})
}

func TestShipRecordsRefuseSymlinks(t *testing.T) {
	t.Parallel()
	w, wt, _ := shipRepo(t, shipGateCmd)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Symlink(outside, filepath.Join(wt, "docs/work-items/T-1")); err != nil {
		t.Fatal(err)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "a symlinked record directory")
	out, errs, code, _ := shipGate(t, w)
	if code != 1 || !strings.Contains(errs, "symlink") {
		t.Errorf("exit %d, want a refusal naming the symlink:\n%s%s", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(outside, "gate.md")); err == nil {
		t.Errorf("gate wrote through the symlink")
	}

	t.Run("gate.log a symlink: refused before gate.md is written", func(t *testing.T) {
		w, wt, _ := shipRepo(t, shipGateCmd)
		outside := filepath.Join(t.TempDir(), "outside.log")
		toolsWrite(t, wt, "docs/work-items/T-1/keep.md", "keep\n", 0o644)
		if err := os.Symlink(outside, filepath.Join(wt, "docs/work-items/T-1/gate.log")); err != nil {
			t.Fatal(err)
		}
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "a symlinked gate.log")
		out, errs, code, _ := shipGate(t, w)
		if code != 1 || !strings.Contains(errs, "symlink") {
			t.Errorf("exit %d, want a refusal naming the symlink:\n%s%s", code, out, errs)
		}
		if _, err := os.Lstat(outside); err == nil {
			t.Errorf("gate wrote through the gate.log symlink")
		}
		if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/gate.md")); err == nil {
			t.Errorf("gate.md was written though gate.log is refused")
		}
	})
}
