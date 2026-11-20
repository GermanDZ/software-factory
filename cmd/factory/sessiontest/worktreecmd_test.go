package sessiontest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// wtFake is a fake claude that keeps its stdin as prompt, the directory it
// ran in as pwd, and whether .ready was there when it started as ready,
// and reports no session id, so one attempt runs.
func wtFake(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat > '" + dir + "/prompt'\npwd -P > '" + dir + "/pwd'\nif test -e .ready; then echo yes; else echo no; fi > '" + dir + "/ready'\n" +
		`echo '{"session_id":"","total_cost_usd":0.1,"num_turns":2,"is_error":false,"result":"ok"}'` + "\n"
	plugWrite(t, filepath.Join(dir, "claude"), script)
	if err := os.Chmod(filepath.Join(dir, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// wtSetup is plugRepo with a name for claim's commit, the fake on PATH, a
// plugin, and an --config adapter whose commands.worktree is line.
type wtSetup struct {
	repo, fake, cfg string
	env             []string
}

func newWT(t *testing.T, line string) *wtSetup {
	t.Helper()
	s := &wtSetup{repo: plugRepo(t), fake: wtFake(t), cfg: filepath.Join(t.TempDir(), "factory.yml")}
	plugGit(t, s.repo, "config", "user.name", "t")
	plugGit(t, s.repo, "config", "user.email", "t@example.com")
	s.env = plugEnv(t.TempDir(), s.fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	s.setLine(t, line)
	return s
}

func (s *wtSetup) setLine(t *testing.T, line string) {
	t.Helper()
	plugWrite(t, s.cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\njudges: [questions, tests]\ncommands:\n  worktree: |-\n    "+line+"\n")
}

func (s *wtSetup) run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	return plugRun(t, bin, s.env, append([]string{"--repo", s.repo, "--config", s.cfg, "--offline"}, args...)...)
}

func (s *wtSetup) wt() string { return filepath.Join(filepath.Dir(s.repo), "repo-worktrees", "T-1") }

// removeWorktree drops the item's worktree and its local branch, as on a
// clone that has only the pushed claim.
func (s *wtSetup) removeWorktree(t *testing.T) {
	t.Helper()
	plugGit(t, s.repo, "worktree", "remove", "--force", s.wt())
	plugGit(t, s.repo, "branch", "-D", "feat/T-1-a-feature")
}

// wtLog is the run log's lines, parsed.
type wtEntry struct {
	Step    string `json:"step"`
	Outcome string `json:"outcome"`
	Reached string `json:"reached"`
	Turns   int    `json:"turns"`
	Error   string `json:"error"`
}

func (s *wtSetup) log(t *testing.T) []wtEntry {
	t.Helper()
	raw, _, err := s.run(t, "log", "--raw")
	if err != nil {
		t.Fatal(err)
	}
	var out []wtEntry
	for _, l := range strings.Split(strings.TrimSpace(raw), "\n") {
		if l == "" {
			continue
		}
		var e wtEntry
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatalf("run log line %q: %v", l, err)
		}
		out = append(out, e)
	}
	return out
}

func lines(t *testing.T, p string) int {
	t.Helper()
	return strings.Count(readOr(t, p), "\n")
}

func TestStepWorktreeCommand(t *testing.T) {
	t.Parallel()
	t.Run("T-058 AC-2: factory step on an item with no worktree starts its session in a worktree commands.worktree already ran in, made by the claim before it", func(t *testing.T) {
		ran := filepath.Join(t.TempDir(), "ran")
		s := newWT(t, "pwd -P > '"+ran+"' && touch .ready")
		if _, stderr, err := s.run(t, "step", "T-1"); err != nil {
			t.Fatalf("factory step: %v\n%s", err, stderr)
		}
		where := strings.TrimSpace(readOr(t, ran))
		if where == "" {
			t.Fatal("commands.worktree never ran")
		}
		if got := strings.TrimSpace(readOr(t, filepath.Join(s.fake, "pwd"))); got != where {
			t.Errorf("the session ran in %q, the command in %q", got, where)
		}
		if got := strings.TrimSpace(readOr(t, filepath.Join(s.fake, "ready"))); got != "yes" {
			t.Errorf("the session started before the command filled the worktree (ready %q)", got)
		}
	})

	t.Run("T-058 AC-2: factory step with no claim before it makes the worktree of a pushed claim and runs commands.worktree before the session", func(t *testing.T) {
		ran := filepath.Join(t.TempDir(), "ran")
		s := newWT(t, "pwd -P >> '"+ran+"' && touch .ready")
		if _, stderr, err := s.run(t, "claim", "T-1"); err != nil {
			t.Fatalf("factory claim: %v\n%s", err, stderr)
		}
		s.removeWorktree(t)
		// judge-questions lists no before tools, so the runner makes the tree.
		if _, stderr, err := s.run(t, "step", "T-1", "--step", "judge-questions"); err != nil {
			t.Fatalf("factory step: %v\n%s", err, stderr)
		}
		if n := lines(t, ran); n != 2 {
			t.Fatalf("commands.worktree ran %d times, want once for the claim and once for the step", n)
		}
		last := strings.Split(strings.TrimSpace(readOr(t, ran)), "\n")[1]
		if got := strings.TrimSpace(readOr(t, filepath.Join(s.fake, "pwd"))); got != last {
			t.Errorf("the session ran in %q, the command in %q", got, last)
		}
		if got := strings.TrimSpace(readOr(t, filepath.Join(s.fake, "ready"))); got != "yes" {
			t.Errorf("the session started before the command filled the worktree (ready %q)", got)
		}
	})

	t.Run("T-058 AC-3: a worktree that exists is reused and commands.worktree does not run again", func(t *testing.T) {
		count := filepath.Join(t.TempDir(), "count")
		s := newWT(t, "echo x >> '"+count+"'")
		for _, args := range [][]string{{"claim", "T-1"}, {"claim", "T-1"}, {"step", "T-1"}, {"step", "T-1", "--step", "judge-questions"}} {
			if _, stderr, err := s.run(t, args...); err != nil {
				t.Fatalf("factory %v: %v\n%s", args, err, stderr)
			}
		}
		if readOr(t, filepath.Join(s.fake, "prompt")) == "" {
			t.Fatal("no session ran")
		}
		if n := lines(t, count); n != 1 {
			t.Errorf("commands.worktree ran %d times over two claims and two steps, want 1", n)
		}
	})

	failing := "echo noise; echo tail-line; exit 3"
	checkStuck := func(t *testing.T, s *wtSetup, stdout, stderr string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("factory step exited 0 with a failing commands.worktree\n%s", stderr)
		}
		for _, want := range []string{"commands.worktree", failing, "exit status 3", "tail-line"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr lacks %q:\n%s", want, stderr)
			}
		}
		if !strings.Contains(stdout, "T-1") {
			t.Errorf("stdout %q, want the step's row", stdout)
		}
		if readOr(t, filepath.Join(s.fake, "prompt")) != "" {
			t.Error("a session started after commands.worktree failed")
		}
		es := s.log(t)
		if len(es) != 1 {
			t.Fatalf("run log %+v, want one line", es)
		}
		e := es[0]
		if e.Outcome != "stuck" || e.Turns != 0 || e.Reached == "" {
			t.Errorf("entry %+v, want stuck with no turns, at the state it reached", e)
		}
		for _, want := range []string{"commands.worktree (" + failing + ")", "exit status 3", "noise\ntail-line"} {
			if !strings.Contains(e.Error, want) {
				t.Errorf("the entry's error lacks %q: %q", want, e.Error)
			}
		}
		if _, err := os.Lstat(s.wt()); err == nil {
			t.Errorf("%s is left behind", s.wt())
		}
	}
	rerun := func(t *testing.T, s *wtSetup, args ...string) {
		t.Helper()
		count := filepath.Join(t.TempDir(), "count")
		s.setLine(t, "echo x >> '"+count+"'")
		if _, stderr, err := s.run(t, args...); err != nil {
			t.Fatalf("the next step: %v\n%s", err, stderr)
		}
		if n := lines(t, count); n != 1 {
			t.Errorf("the next step ran commands.worktree %d times, want 1", n)
		}
		if readOr(t, filepath.Join(s.fake, "prompt")) == "" {
			t.Error("the next step started no session")
		}
		if _, err := os.Stat(s.wt()); err != nil {
			t.Errorf("the next step left no worktree: %v", err)
		}
	}

	t.Run("T-058 AC-6: a failing commands.worktree in a step's claim starts no session, exits non-zero with the line and its tail, and logs it stuck; the next step runs it again", func(t *testing.T) {
		s := newWT(t, failing)
		stdout, stderr, err := s.run(t, "step", "T-1")
		checkStuck(t, s, stdout, stderr, err)
		rerun(t, s, "step", "T-1")
	})

	t.Run("T-058 AC-6: a failing commands.worktree in the runner's own worktree starts no session, exits non-zero with the line and its tail, and logs it stuck; the next step runs it again", func(t *testing.T) {
		s := newWT(t, "true")
		if _, stderr, err := s.run(t, "claim", "T-1"); err != nil {
			t.Fatalf("factory claim: %v\n%s", err, stderr)
		}
		s.removeWorktree(t)
		s.setLine(t, failing)
		stdout, stderr, err := s.run(t, "step", "T-1", "--step", "judge-questions")
		checkStuck(t, s, stdout, stderr, err)
		if plugGitOut(t, s.repo, "branch", "--list", "feat/T-1-a-feature") != "" {
			t.Error("the branch the runner made for the worktree is left behind")
		}
		rerun(t, s, "step", "T-1", "--step", "judge-questions")
	})
}

func plugGitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return strings.TrimSpace(sh(t, dir, "git", args...))
}
