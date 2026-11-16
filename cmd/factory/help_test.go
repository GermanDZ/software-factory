package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var helpFlags = []string{"-h", "-help", "--help"}

// helpCase runs factory <cmd> <flag> on a fresh clone with a fake claude
// that records each call, and checks what every help request must hold:
// exit 0, the command's usage on stdout, nothing on stderr, no session, no
// run log and no branch pushed. It returns stdout for the caller's checks.
func helpCase(t *testing.T, bin, cmd, flag string) string {
	t.Helper()
	repo := plugRepo(t)
	fake, argsFile := plugFake(t)
	env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", cmd, flag)
	if err != nil {
		t.Errorf("factory %s %s: %v\nstderr:\n%s", cmd, flag, err, stderr)
	}
	if stderr != "" {
		t.Errorf("factory %s %s wrote to stderr:\n%s", cmd, flag, stderr)
	}
	if !strings.Contains(stdout, "usage: factory ") || !strings.Contains(stdout, " "+cmd) {
		t.Errorf("factory %s %s printed no usage naming %s:\n%s", cmd, flag, cmd, stdout)
	}
	if args := plugArgs(t, argsFile); args != nil {
		t.Errorf("factory %s %s started a session: %q", cmd, flag, args)
	}
	if _, err := os.Stat(filepath.Join(repo, ".git", "factory", "runs.jsonl")); err == nil {
		t.Errorf("factory %s %s wrote the run log", cmd, flag)
	}
	out, err := exec.Command("git", "-C", repo, "ls-remote", "--heads", "origin").Output()
	if err != nil {
		t.Fatal(err)
	}
	if heads := strings.TrimSpace(string(out)); strings.Count(heads, "\n") != 0 || !strings.HasSuffix(heads, "refs/heads/main") {
		t.Errorf("factory %s %s pushed a branch:\n%s", cmd, flag, heads)
	}
	return stdout
}

func TestHelpFlags(t *testing.T) {
	bin := plugBuild(t)

	t.Run("BUG-014 AC-1: factory file with -h, -help or --help prints file's usage, exits 0, and starts no session, writes no run log and pushes no branch", func(t *testing.T) {
		for _, f := range helpFlags {
			out := helpCase(t, bin, "file", f)
			if !strings.Contains(out, `usage: factory file "`) {
				t.Errorf("file %s: not file's usage:\n%s", f, out)
			}
		}
	})

	t.Run("BUG-014 AC-2: factory inception with -h, -help or --help prints inception's usage, exits 0 and starts no session", func(t *testing.T) {
		for _, f := range helpFlags {
			out := helpCase(t, bin, "inception", f)
			if !strings.Contains(out, "usage: factory inception <") {
				t.Errorf("inception %s: not inception's usage:\n%s", f, out)
			}
		}
	})

	t.Run("BUG-014 AC-3: every other command with -h, -help or --help prints a usage naming it, exits 0 and does not do its work", func(t *testing.T) {
		for _, cmd := range []string{"status", "state", "next", "brief", "step", "run", "retro", "log", "tools", "dashboard", "inbox"} {
			for _, f := range helpFlags {
				out := helpCase(t, bin, cmd, f)
				if !strings.Contains(out, "usage: factory "+cmd) {
					t.Errorf("%s %s: the usage does not start with factory %s:\n%s", cmd, f, cmd, out)
				}
				// The clone's one item, T-1, is what status --all, next and
				// the tables would print; the status and tools tables have
				// these headers.
				for _, work := range []string{"T-1", "STATE", "SOURCE"} {
					if strings.Contains(out, work) {
						t.Errorf("%s %s did the command's work (%q):\n%s", cmd, f, work, out)
					}
				}
			}
		}
	})

	t.Run("BUG-014 AC-4: a sentence is still filed, and one that only starts with dashes is filed as a sentence, not read as a help flag", func(t *testing.T) {
		for _, idea := range []string{"tea shops want a loyalty card", "--help me find the cheapest tea"} {
			repo := plugRepo(t)
			fake, out := t.TempDir(), t.TempDir()
			if err := os.WriteFile(filepath.Join(fake, "claude"), []byte(fileFake), 0o755); err != nil {
				t.Fatal(err)
			}
			env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "FILE_OUT="+out, "FILE_MODE=branch")
			stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "file", idea)
			if err != nil {
				t.Fatalf("file %q: %v\n%s", idea, err, stderr)
			}
			if strings.TrimSpace(stdout) != "T-2" {
				t.Errorf("file %q printed %q, want T-2", idea, stdout)
			}
			p, _ := os.ReadFile(filepath.Join(out, "prompt.md"))
			if !strings.Contains(string(p), "File a work item for: "+idea) {
				t.Errorf("the prompt for %q does not carry it:\n%s", idea, p)
			}
		}
	})
}
