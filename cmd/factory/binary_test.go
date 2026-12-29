package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// binBuild builds the real binary, stamped with version, into <tmp>/bin.
func binBuild(t *testing.T, version string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin", "factory")
	cmd := exec.Command("go", "build", "-ldflags", "-X main.version="+version, "-o", bin, "github.com/GermanDZ/software-factory/cmd/factory")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// binExit is err's exit status: 0 for nil, the process's for an exit.
func binExit(t *testing.T, err error) int {
	t.Helper()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		return ee.ExitCode()
	}
	t.Fatalf("running factory: %v", err)
	return -1
}

// The behaviours only the built binary has (T-064 AC-3): every other test
// may run factory in-process, so these run the binary main builds.
func TestBinary(t *testing.T) {
	t.Parallel()
	bin := binBuild(t, "v9.9.9-t064")
	fake, _ := plugFake(t)

	t.Run("T-064 AC-3: factory version prints the build stamp main was built with", func(t *testing.T) {
		stdout, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), fake), "version")
		if code := binExit(t, err); code != 0 || stdout != "v9.9.9-t064\n" || stderr != "" {
			t.Errorf("version exited %d, printed %q and %q; want 0, %q", code, stdout, stderr, "v9.9.9-t064\n")
		}
	})

	t.Run("T-039 AC-1: factory --json brief --step <judge> reports the step_hash, release, model and effort the brief's verdict frontmatter names, release being the binary's own stamp", func(t *testing.T) {
		repo := plugRepo(t)
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		if err := os.WriteFile(cfg, []byte("forge: none\ntest_globs: [\"*_test.go\"]\nmodels:\n  judge-tests: {model: sonnet, effort: low}\n  judge-owner: {effort: max}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		env := plugEnv(t.TempDir(), fake)
		for _, c := range []struct{ step, model, effort string }{
			{"judge-spec", "opus", "medium"},
			{"judge-questions", "opus", "medium"},
			{"judge-tests", "sonnet", "low"},
			{"judge-owner", "opus", "max"},
		} {
			stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", cfg, "--offline", "--json", "brief", "T-1", "--step", c.step)
			if code := binExit(t, err); code != 0 {
				t.Fatalf("brief --step %s exited %d: %s", c.step, code, stderr)
			}
			var b struct {
				Brief, Model, Effort string
				StepHash             string `json:"step_hash"`
				Release              string
			}
			if err := json.Unmarshal([]byte(stdout), &b); err != nil {
				t.Fatalf("%s: %v\n%s", c.step, err, stdout)
			}
			if b.Release != "v9.9.9-t064" || b.Model != c.model || b.Effort != c.effort || len(b.StepHash) != 12 {
				t.Errorf("%s: release %q model %q effort %q step_hash %q; want v9.9.9-t064 %s %s and 12 hex digits", c.step, b.Release, b.Model, b.Effort, b.StepHash, c.model, c.effort)
			}
			for _, line := range []string{"\nstep_hash: " + b.StepHash + "\n", "\nrelease: " + b.Release + "\n", "\nmodel: " + b.Model + "\n", "\neffort: " + b.Effort + "\n"} {
				if !strings.Contains(b.Brief, line) {
					t.Errorf("%s: the brief has no line %q", c.step, strings.TrimSpace(line))
				}
			}
		}
	})

	t.Run("T-064 AC-3: the shell sees exit 1 and factory: <error> from main on an error, and exit 0 with the usage on --help", func(t *testing.T) {
		repo := plugRepo(t)
		env := plugEnv(t.TempDir(), fake)
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "nosuch")
		if code := binExit(t, err); code != 1 || stdout != "" || stderr != "factory: unknown command \"nosuch\"\n" {
			t.Errorf("an unknown command exited %d with %q and %q", code, stdout, stderr)
		}
		stdout, stderr, err = plugRun(t, bin, env, "--repo", repo, "--offline", "status", "--help")
		if code := binExit(t, err); code != 0 || !strings.HasPrefix(stdout, usages["status"]+"\n") || stderr != "" {
			t.Errorf("status --help exited %d with %q and %q", code, stdout, stderr)
		}
	})

	t.Run("T-064 AC-3: main runs version and a command with an absolute --repo from a directory that no longer exists, as before", func(t *testing.T) {
		repo := plugRepo(t)
		for _, args := range [][]string{{"version"}, {"--repo", repo, "--offline", "status", "--all"}} {
			gone := filepath.Join(t.TempDir(), "gone")
			if err := os.Mkdir(gone, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("/bin/sh", "-c", "cd \"$1\" && rm -rf \"$1\" && shift && exec \"$@\"", "sh", gone, bin)
			cmd.Args = append(cmd.Args, args...)
			cmd.Env = plugEnv(t.TempDir(), fake)
			var o, e strings.Builder
			cmd.Stdout, cmd.Stderr = &o, &e
			if code := binExit(t, cmd.Run()); code != 0 || o.Len() == 0 {
				t.Errorf("factory %v from a removed directory exited %d with %q and %q", args, code, o.String(), e.String())
			}
		}
	})

	t.Run("T-064 AC-3: a session command finds the plugin and starts the claude first on PATH (PlugRun)", func(t *testing.T) {
		repo := plugRepo(t)
		fake, out := t.TempDir(), t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(fileFake), 0o755); err != nil {
			t.Fatal(err)
		}
		plugin := plugPlugin(t, t.TempDir())
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin, "FILE_OUT="+out, "FILE_MODE=branch")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "file", "tea shops want a loyalty card")
		if code := binExit(t, err); code != 0 || strings.TrimSpace(stdout) != "T-2" {
			t.Fatalf("file exited %d and printed %q:\n%s", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "factory: plugin "+plugin+"\n") {
			t.Errorf("stderr does not name the plugin %s:\n%s", plugin, stderr)
		}
		if p, _ := os.ReadFile(filepath.Join(out, "prompt.md")); !strings.Contains(string(p), "tea shops want a loyalty card") {
			t.Errorf("the fake claude on PATH got no prompt with the idea:\n%s", p)
		}
	})

	t.Run("T-064 AC-3: a tool the binary starts sees the binary's environment and the FACTORY_* variables", func(t *testing.T) {
		repo := plugRepo(t)
		tools := t.TempDir()
		if err := testbin.WriteFile(filepath.Join(tools, "factory-tool-envsee"), []byte("#!/bin/sh\necho \"$T064_SEEN $FACTORY_ID\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		env := plugEnv(t.TempDir(), tools, "T064_SEEN=from-the-shell")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "envsee", "T-1")
		if code := binExit(t, err); code != 0 || stdout != "from-the-shell T-1\n" {
			t.Errorf("the tool exited %d and printed %q, want %q:\n%s", code, stdout, "from-the-shell T-1\n", stderr)
		}
	})

	t.Run("T-064 AC-3: SIGTERM ends factory dashboard and the binary exits 0", func(t *testing.T) {
		repo := plugRepo(t)
		cmd := exec.Command(bin, "--repo", repo, "--offline", "dashboard", "--port", "0")
		cmd.Env = plugEnv(t.TempDir(), fake)
		var stderr lockedOut
		cmd.Stderr = &stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		deadline := time.Now().Add(20 * time.Second)
		for !strings.Contains(stderr.String(), "factory: dashboard on http://") {
			if time.Now().After(deadline) {
				cmd.Process.Kill()
				t.Fatalf("the dashboard never said it listens:\n%s", stderr.String())
			}
			time.Sleep(20 * time.Millisecond)
		}
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if code := binExit(t, err); code != 0 {
				t.Errorf("after SIGTERM the dashboard exited %d:\n%s", code, stderr.String())
			}
		case <-time.After(20 * time.Second):
			cmd.Process.Kill()
			t.Fatalf("the dashboard outlived SIGTERM:\n%s", stderr.String())
		}
	})
}

// lockedOut is a strings.Builder the copy goroutine writes while the test
// reads it.
type lockedOut struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *lockedOut) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedOut) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
