package gatetest

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// The helpers here are prefixed ship*, as are factorytest's for pr, so they
// sit beside the other test files' without clashing; they reuse claimRepo,
// claimItem, claimGit, claimSame, toolsWrite and toolsGit.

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

func shipIsDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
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
