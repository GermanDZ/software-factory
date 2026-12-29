package testgit

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestMain(m *testing.M) { os.Exit(Main(m)) }

// hostile is a global git config the operator could have: a commit that
// reads it fails (a signing program that fails, a pre-commit hook that
// exits 1), and it names a setting git config --global --list would show.
func hostile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks")
	if err := os.Mkdir(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := testbin.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "gitconfig")
	body := "[commit]\n\tgpgsign = true\n[gpg]\n\tprogram = false\n[core]\n\thooksPath = " + hooks + "\n[operator]\n\tmark = mine\n"
	if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// starts reads a GIT_TRACE2_EVENT target (a directory: one file per
// process) and returns every child's argv, from the "start" events.
func starts(t *testing.T, dir string) [][]string {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var argvs [][]string
	for _, f := range files {
		fh, err := os.Open(filepath.Join(dir, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var e struct {
				Event string   `json:"event"`
				Argv  []string `json:"argv"`
			}
			if json.Unmarshal(sc.Bytes(), &e) == nil && e.Event == "start" {
				argvs = append(argvs, e.Argv)
			}
		}
		fh.Close()
	}
	return argvs
}

func TestEnv(t *testing.T) {
	t.Parallel()
	t.Run("T-068 AC-1: a repository and a bare origin made with the helper's environment commit, push and fetch with no git maintenance or git gc started, read maintenance.auto false and gc.auto 0, and list none of the operator's global settings", func(t *testing.T) {
		dir := t.TempDir()
		trace := filepath.Join(dir, "trace")
		if err := os.Mkdir(trace, 0o755); err != nil {
			t.Fatal(err)
		}
		// The operator's config is in the process's environment; the
		// helper's entries come after it and win.
		env := append(os.Environ(), "GIT_CONFIG_GLOBAL="+hostile(t), "GIT_CONFIG_NOSYSTEM=")
		env = append(env, Env()...)
		env = append(env, "GIT_TRACE2_EVENT="+trace)
		git := func(in string, args ...string) string {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = in
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		origin := filepath.Join(dir, "o.git")
		work := filepath.Join(dir, "w")
		git(dir, "init", "-q", "--bare", "-b", "main", origin)
		git(dir, "init", "-q", "-b", "main", work)
		git(work, "config", "user.name", "t")
		git(work, "config", "user.email", "t@example.com")
		git(work, "remote", "add", "origin", origin)
		for i := 0; i < 3; i++ {
			if err := os.WriteFile(filepath.Join(work, "f.txt"), []byte(strings.Repeat("x", i+1)), 0o644); err != nil {
				t.Fatal(err)
			}
			git(work, "add", "f.txt")
			git(work, "commit", "-q", "-m", "c")
			git(work, "push", "-q", "origin", "main")
			git(work, "fetch", "-q", "origin")
		}
		argvs := starts(t, trace)
		var commits int
		for _, a := range argvs {
			if len(a) < 2 {
				continue
			}
			switch a[1] {
			case "maintenance", "gc":
				t.Errorf("a git %s started: %v", a[1], a)
			case "commit":
				commits++
			}
		}
		if commits != 3 {
			t.Fatalf("the trace holds %d git commit starts of %d processes, want 3: it was not read", commits, len(argvs))
		}
		if got := git(work, "config", "--get", "maintenance.auto"); got != "false" {
			t.Errorf("maintenance.auto = %q, want false", got)
		}
		if got := git(work, "config", "--get", "gc.auto"); got != "0" {
			t.Errorf("gc.auto = %q, want 0", got)
		}
		global := git(work, "config", "--global", "--list")
		if strings.Contains(global, "operator.") || strings.Contains(global, "gpgsign") || strings.Contains(global, "hookspath") {
			t.Errorf("git config --global --list shows the operator's settings:\n%s", global)
		}
		want := map[string]bool{}
		for _, l := range strings.Split(global, "\n") {
			want[l] = true
		}
		if !want["maintenance.auto=false"] || !want["gc.auto=0"] {
			t.Errorf("git config --global --list = %q, want the helper's two settings", global)
		}
	})
	t.Run("the process environment Main sets is the helper's, so a git started with it reads the same config", func(t *testing.T) {
		got, err := exec.Command("git", "config", "--global", "--get", "maintenance.auto").Output()
		if err != nil || strings.TrimSpace(string(got)) != "false" {
			t.Errorf("git under Main's environment reads maintenance.auto %q (%v), want false", got, err)
		}
		if os.Getenv("GIT_CONFIG_NOSYSTEM") != "1" {
			t.Errorf("GIT_CONFIG_NOSYSTEM = %q under Main", os.Getenv("GIT_CONFIG_NOSYSTEM"))
		}
	})
}

func TestSetup(t *testing.T) {
	t.Run("Setup drops config the environment carries above the global file, and Cleanup lets a later Setup write the file again", func(t *testing.T) {
		t.Setenv("GIT_CONFIG_PARAMETERS", "'operator.mark'='mine'")
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "operator.other")
		t.Setenv("GIT_CONFIG_VALUE_0", "mine")
		Cleanup()
		Setup()
		out, err := exec.Command("git", "config", "--list", "--show-scope").CombinedOutput()
		if err != nil {
			t.Fatalf("git config --list: %v\n%s", err, out)
		}
		if strings.Contains(string(out), "operator.") {
			t.Errorf("git reads the environment's config under Setup:\n%s", out)
		}
		if !strings.Contains(string(out), "global\tmaintenance.auto=false") {
			t.Errorf("git reads no helper config after Cleanup and Setup:\n%s", out)
		}
	})
}

func TestNoHostIdentity(t *testing.T) {
	t.Parallel()
	t.Run("BUG-027 AC-1: under the helper's environment a git init repository with no user.name or user.email of its own cannot commit, and git says the identity is unknown, whatever the host name", func(t *testing.T) {
		dir := t.TempDir()
		// Drop every variable that hands git an identity, so the only
		// source left is the one git would derive from the host.
		var env []string
		for _, kv := range os.Environ() {
			k, _, _ := strings.Cut(kv, "=")
			switch k {
			case "GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL":
				continue
			}
			env = append(env, kv)
		}
		env = append(env, Env()...)
		git := func(args ...string) (string, error) {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
		if out, err := git("init", "-q", "-b", "main"); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		out, err := git("commit", "-q", "--allow-empty", "-m", "no identity")
		if err == nil {
			log, _ := git("log", "-1", "--format=%an <%ae>")
			t.Fatalf("git commit with no identity succeeded as %q; want it refused", strings.TrimSpace(log))
		}
		if !strings.Contains(out, "Author identity unknown") && !strings.Contains(out, "Committer identity unknown") {
			t.Errorf("git commit failed without saying the identity is unknown:\n%s", out)
		}
		// The same repository commits once it names an identity, so the
		// failure above is the identity's and nothing else's.
		if out, err := git("-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "named"); err != nil {
			t.Errorf("git commit with an identity of its own failed: %v\n%s", err, out)
		}
	})
}

// TestChurnChild writes three files under t.TempDir and keeps them past
// the counter's interval; TestChurn runs it in a child with the counter on.
func TestChurnChild(t *testing.T) {
	if os.Getenv("TESTGIT_CHURN_CHILD") == "" {
		t.Skip("run by TestChurn")
	}
	d := t.TempDir()
	for _, n := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(d, n), []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(4 * ChurnEvery)
}

func TestChurn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		on       bool
		gotmpdir bool
	}{
		{"the counter on, GOTMPDIR unset", true, false},
		// The gate sets GOTMPDIR (BUG-049), and t.TempDir follows it.
		{"the counter on, GOTMPDIR outside TMPDIR", true, true},
		{"the counter off", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			tmp := t.TempDir()
			cmd := exec.Command(os.Args[0], "-test.run", "^TestChurnChild$", "-test.count=1")
			env := []string{"TESTGIT_CHURN_CHILD=1", "TMPDIR=" + tmp}
			for _, kv := range os.Environ() {
				k, _, _ := strings.Cut(kv, "=")
				if k != ChurnVar && k != "TMPDIR" && k != "GOTMPDIR" {
					env = append(env, kv)
				}
			}
			if c.on {
				env = append(env, ChurnVar+"=1")
			}
			if c.gotmpdir {
				env = append(env, "GOTMPDIR="+t.TempDir())
			}
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("child: %v\n%s", err, out)
			}
			m := regexp.MustCompile(`(?m)^churn: (\d+) files$`).FindStringSubmatch(string(out))
			if !c.on {
				if m != nil {
					t.Errorf("with %s unset the child printed %q", ChurnVar, m[0])
				}
				return
			}
			if m == nil {
				t.Fatalf("with %s set the child printed no churn line:\n%s", ChurnVar, out)
			}
			// Three files the test wrote and testgit's own config file.
			if n, _ := strconv.Atoi(m[1]); n < 3 {
				t.Errorf("churn counted %d files, want at least the 3 the test wrote:\n%s", n, out)
			}
			if ents, _ := os.ReadDir(tmp); len(ents) != 0 {
				t.Errorf("the counted TMPDIR was left under %s: %v", tmp, ents)
			}
		})
	}
}

// TestChurnPutsTheEnvironmentBack is serial: it stops the process's own
// counter, if one runs, and starts it again once its variables are back.
func TestChurnPutsTheEnvironmentBack(t *testing.T) {
	Cleanup()
	t.Cleanup(Setup) // after t.Setenv's own cleanups, which run first
	tmp, gotmp := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("GOTMPDIR", gotmp)
	t.Setenv(ChurnVar, "1")
	Setup()
	counted := os.Getenv("TMPDIR")
	left, set := os.LookupEnv("GOTMPDIR")
	Cleanup()
	if filepath.Dir(counted) != filepath.Clean(tmp) {
		t.Errorf("TMPDIR while counting = %q, want a directory under %s", counted, tmp)
	}
	if set {
		t.Errorf("GOTMPDIR while counting = %q, want it unset", left)
	}
	if got := os.Getenv("TMPDIR"); got != tmp {
		t.Errorf("TMPDIR after Cleanup = %q, want %q", got, tmp)
	}
	if got := os.Getenv("GOTMPDIR"); got != gotmp {
		t.Errorf("GOTMPDIR after Cleanup = %q, want %q", got, gotmp)
	}

	os.Unsetenv("GOTMPDIR")
	Setup()
	Cleanup()
	if got, ok := os.LookupEnv("GOTMPDIR"); ok {
		t.Errorf("GOTMPDIR after Cleanup = %q, want it unset as before Setup", got)
	}
}
