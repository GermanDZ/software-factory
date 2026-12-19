package sessiontest

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// paceRepo is a clone of a bare origin whose adapter sets budget, with one
// ready feature, T-1, and a run log line that spent $5 ten minutes ago.
func paceRepo(t *testing.T, budget string) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\nbudget: "+budget+"\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), "---\nid: T-1\ntitle: a feature\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 it works\"]\n---\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	line, _ := json.Marshal(map[string]any{"time": time.Now().Add(-10 * time.Minute), "item": "-", "step": "retro", "attempt": 1, "cost_usd": 5, "outcome": "advanced"})
	plugWrite(t, filepath.Join(dir, ".git/factory/runs.jsonl"), string(line)+"\n")
	return dir
}

func paceHead(t *testing.T, dir, ref string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", ref).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestARunThatWaits(t *testing.T) {
	t.Parallel()
	repo := paceRepo(t, "{hourly_usd: 5, daily_usd: 40}")
	fake, argsFile := plugFake(t)
	env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	head, origin := paceHead(t, repo, "HEAD"), paceHead(t, repo, "origin/main")
	logPath := filepath.Join(repo, ".git/factory/runs.jsonl")

	t.Run("T-032 AC-5: a run interrupted during a wait starts no session and commits nothing", func(t *testing.T) {
		cmd := exec.Command(bin, "--repo", repo, "--offline", "run", "--max", "1")
		cmd.Dir, cmd.Env = t.TempDir(), env
		stderr, err := cmd.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		seen := make(chan string, 1)
		go func() {
			sc := bufio.NewScanner(stderr)
			var all strings.Builder
			for sc.Scan() {
				all.WriteString(sc.Text() + "\n")
				if strings.Contains(sc.Text(), "waiting until") {
					seen <- sc.Text()
				}
			}
			seen <- "EOF\n" + all.String()
		}()
		select {
		case l := <-seen:
			if !strings.Contains(l, "waiting until") || !strings.Contains(l, "hourly budget $5.00") {
				cmd.Process.Kill()
				t.Fatalf("factory run did not wait on the hourly budget: %s", l)
			}
		case <-time.After(60 * time.Second):
			cmd.Process.Kill()
			t.Fatal("no wait line within a minute")
		}
		if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
			t.Fatal(err)
		}
		err = cmd.Wait()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() == 0 {
			t.Errorf("factory run exited %v, want non-zero", err)
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("a session started: %q", args)
		}
		if _, err := os.Stat(filepath.Join(repo, ".git/factory/sessions")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a session file was written: %v", err)
		}
		if paceHead(t, repo, "HEAD") != head || paceHead(t, filepath.Join(repo, "../o.git"), "main") != origin {
			t.Error("the run committed or pushed")
		}
		b, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		var last struct {
			Item, Step string
			Wait       *struct {
				Reason      string    `json:"reason"`
				Started     time.Time `json:"started"`
				Until       time.Time `json:"until"`
				Ended       time.Time `json:"ended"`
				Interrupted bool      `json:"interrupted"`
			}
		}
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil || last.Wait == nil {
			t.Fatalf("the last log line is no wait: %s", lines[len(lines)-1])
		}
		w := last.Wait
		if last.Item != "-" || last.Step != "wait" || w.Reason != "budget" || !w.Interrupted || w.Started.IsZero() || w.Ended.Before(w.Started) || !w.Until.After(w.Ended) {
			t.Errorf("wait line %s, want an interrupted budget wait with its start, until and end", lines[len(lines)-1])
		}
	})

	t.Run("T-032 AC-5: a wait is a run log line with reason, start and end, and factory log shows waited apart from seconds", func(t *testing.T) {
		// A wait of ten minutes on a 429, beside the interrupted one.
		start := time.Now().Add(-20 * time.Minute).UTC()
		line, _ := json.Marshal(map[string]any{"time": start, "item": "-", "step": "wait", "attempt": 1, "outcome": "waited", "seconds": 600,
			"wait": map[string]any{"reason": "refused", "started": start, "until": start.Add(10 * time.Minute), "ended": start.Add(10 * time.Minute)}})
		f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		f.Write(append(line, '\n'))
		f.Close()
		out := factory(t, repo, "log")
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if got := lines[len(lines)-1]; !strings.HasPrefix(got, "waited 10m") || !strings.Contains(got, "refused 10m0s") || !strings.Contains(got, "budget 0s") {
			t.Errorf("factory log's last line %q, want waited 10m… (… refused 10m0s …)", got)
		}
		for _, l := range lines {
			if f := strings.Fields(l); len(f) > 0 && f[0] == "wait" {
				t.Errorf("a wait reads as a row: %s", l)
			}
		}
		// The "-" row is the retro line's alone: no wait's seconds in it.
		for _, l := range lines {
			if f := strings.Fields(l); len(f) > 9 && (f[0] == "-" || f[0] == "total") && f[9] != "0" {
				t.Errorf("a row's seconds hold the wait: %s", l)
			}
		}
	})
}
