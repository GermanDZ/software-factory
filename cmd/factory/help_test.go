package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var helpFlags = []string{"-h", "-help", "--help"}

// helpFix is one clone with a fake claude that records each call; every
// call in a subtest runs on the same one, so the checks for no session, no
// run log and no pushed branch hold over all of them together.
type helpFix struct {
	bin, repo, argsFile string
	env                 []string
}

func helpSetup(t *testing.T, bin string) *helpFix {
	t.Helper()
	repo := plugRepo(t)
	fake, argsFile := plugFake(t)
	env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	return &helpFix{bin: bin, repo: repo, argsFile: argsFile, env: env}
}

func (h *helpFix) run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return plugRun(t, h.bin, h.env, append([]string{"--repo", h.repo, "--offline"}, args...)...)
}

// help runs factory <args> and checks what every help request must hold:
// exit 0, a usage naming cmd on stdout, nothing on stderr. It returns stdout.
func (h *helpFix) help(t *testing.T, cmd string, args ...string) string {
	t.Helper()
	stdout, stderr, err := h.run(t, args...)
	if err != nil {
		t.Errorf("factory %q: %v\nstderr:\n%s", args, err, stderr)
	}
	if stderr != "" {
		t.Errorf("factory %q wrote to stderr:\n%s", args, stderr)
	}
	if !strings.Contains(stdout, "usage: factory "+cmd) {
		t.Errorf("factory %q printed no usage naming %s:\n%s", args, cmd, stdout)
	}
	return stdout
}

// untouched checks that nothing ran: no session, no run log, no branch.
func (h *helpFix) untouched(t *testing.T) {
	t.Helper()
	if args := plugArgs(t, h.argsFile); args != nil {
		t.Errorf("a session started: %q", args)
	}
	if _, err := os.Stat(filepath.Join(h.repo, ".git", "factory", "runs.jsonl")); err == nil {
		t.Error("the run log was written")
	}
	out, err := exec.Command("git", "-C", h.repo, "ls-remote", "--heads", "origin").Output()
	if err != nil {
		t.Fatal(err)
	}
	if heads := strings.TrimSpace(string(out)); strings.Count(heads, "\n") != 0 || !strings.HasSuffix(heads, "refs/heads/main") {
		t.Errorf("a branch was pushed:\n%s", heads)
	}
}

func TestHelpFlags(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)

	t.Run("BUG-014 AC-1: factory file with -h, -help or --help prints file's usage, exits 0, and starts no session, writes no run log and pushes no branch", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, f := range helpFlags {
			if out := h.help(t, "file", "file", f); !strings.Contains(out, `usage: factory file "`) {
				t.Errorf("file %s: not file's usage:\n%s", f, out)
			}
		}
		h.untouched(t)
	})

	t.Run("BUG-014 AC-2: factory inception with -h, -help or --help prints inception's usage, exits 0 and starts no session", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, f := range helpFlags {
			if out := h.help(t, "inception", "inception", f); !strings.Contains(out, "usage: factory inception <") {
				t.Errorf("inception %s: not inception's usage:\n%s", f, out)
			}
		}
		h.untouched(t)
	})

	t.Run("BUG-014 AC-3: every other command with -h, -help or --help prints a usage naming it, exits 0 and does not do its work", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, cmd := range commands {
			if cmd == "version" || cmd == "file" || cmd == "inception" {
				continue
			}
			for _, f := range helpFlags {
				out := h.help(t, cmd, cmd, f)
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
		h.untouched(t)
	})

	t.Run("a help flag after a command's other arguments prints its usage and exits 0 too", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, c := range [][]string{
			{"step", "T-1", "--help"}, {"brief", "T-1", "-h"}, {"run", "--max", "1", "--help"},
			{"log", "--raw", "--help"}, {"tools", "--json", "-h"}, {"inbox", "--max", "1", "-help"},
			{"dashboard", "--port", "0", "--help"}, {"status", "--all", "--help"}, {"status", "--help", "--all"},
		} {
			if out := h.help(t, c[0], c...); strings.Contains(out, "T-1") {
				t.Errorf("%q did the command's work:\n%s", c, out)
			}
		}
		h.help(t, "", "-h") // factory's own usage
		h.untouched(t)
	})

	t.Run("T-099 AC-1: factory with -h, -help or --help says the skills come from the software-factory plugin, installed once per machine and never copied into a repository, gives both install commands and starts no session", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, f := range helpFlags {
			pluginNote(t, "factory "+f, h.help(t, "", f))
		}
		h.untouched(t)
	})

	t.Run("T-099 AC-2: factory adopt with -h, -help or --help says the same, gives both install commands, starts no session and pushes no branch", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, f := range helpFlags {
			out := h.help(t, "adopt", "adopt", f)
			if !strings.Contains(out, "usage: factory adopt [--brief]") {
				t.Errorf("adopt %s: not adopt's usage:\n%s", f, out)
			}
			pluginNote(t, "adopt "+f, out)
		}
		// A help flag after adopt's own flag goes through its flag set.
		pluginNote(t, "adopt --brief --help", h.help(t, "adopt", "adopt", "--brief", "--help"))
		h.untouched(t)
	})

	t.Run("T-099 AC-3: the install commands in the help are the ones step's missing-plugin error gives", func(t *testing.T) {
		h := helpSetup(t, bin)
		var lines []string
		for _, l := range strings.Split(h.help(t, "", "--help"), "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "/plugin ") {
				lines = append(lines, l)
			}
		}
		if len(lines) != 2 {
			t.Fatalf("the help gives %d install lines, want 2: %q", len(lines), lines)
		}
		fake, argsFile := plugFake(t)
		env := plugEnv(t.TempDir(), fake, "CLAUDE_CODE_PLUGIN_CACHE_DIR="+t.TempDir())
		_, stderr, err := plugRun(t, bin, env, "--repo", plugRepo(t), "--offline", "step", "T-1")
		if err == nil || !strings.Contains(stderr, "no software-factory plugin found") {
			t.Fatalf("step with no plugin: err %v, stderr:\n%s", err, stderr)
		}
		for _, l := range lines {
			if !strings.Contains(stderr, l) {
				t.Errorf("the missing-plugin error lacks the help's %q:\n%s", l, stderr)
			}
		}
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("a session started: %q", args)
		}
	})

	t.Run("a stray word after run, step, status or next is a usage error and starts no session", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, c := range [][]string{{"run", "help"}, {"run", "5"}, {"step", "T-1", "help"}, {"status", "foo"}, {"next", "foo"}} {
			stdout, stderr, err := h.run(t, c...)
			if err == nil || !strings.Contains(stderr, "usage: factory "+c[0]) || strings.Contains(stdout, "T-1") {
				t.Errorf("%q: err %v, stdout %q, stderr:\n%s", c, err, stdout, stderr)
			}
		}
		h.untouched(t)
	})

	t.Run("every command but version has a usage line", func(t *testing.T) {
		for _, c := range commands {
			if _, ok := usages[c]; ok == (c == "version") {
				t.Errorf("%s: usage %v", c, ok)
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

// pluginNote checks a help's note on the plugin: where the skills come from,
// that it is installed once per machine and never copied into a repository,
// and both install commands, each on a line of its own (T-099).
func pluginNote(t *testing.T, what, out string) {
	t.Helper()
	for _, want := range []string{
		"skills", "software-factory Claude Code plugin", "once per machine", "never copied into", "adopt",
		"\n  /plugin marketplace add GermanDZ/software-factory\n",
		"\n  /plugin install software-factory@software-factory\n",
		"FACTORY_PLUGIN_DIR",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%s: the help lacks %q:\n%s", what, want, out)
		}
	}
}

func TestStudyDesignHelp(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)

	t.Run("T-101 AC-4: factory study-design --help says after its usage what the one session writes and where, that it needs product:, and where its model and cap come from, reading no adapter and starting no session", func(t *testing.T) {
		h := helpSetup(t, bin)
		for _, f := range helpFlags {
			// A --config that does not exist: reading any adapter fails.
			out := h.help(t, "study-design", "--config", filepath.Join(t.TempDir(), "none.yml"), "study-design", f)
			usage, rest, _ := strings.Cut(out, "\n")
			if usage != "usage: factory study-design" {
				t.Errorf("study-design %s: first line %q", f, usage)
			}
			for _, w := range []string{
				"one Claude session", "writes the product's personas and journeys", "from the product definition",
				"docs/study-design-<date>", "for the owner to merge", "needs product: in the adapter",
				"step's model", "models:", "session.max_budget_usd",
			} {
				if !strings.Contains(rest, w) {
					t.Errorf("study-design %s: no %q after the usage:\n%s", f, w, out)
				}
			}
		}
		h.untouched(t)
	})

	t.Run("a wrong call to study-design still errs with the usage line alone", func(t *testing.T) {
		h := helpSetup(t, bin)
		_, stderr, err := h.run(t, "study-design", "x")
		if err == nil || strings.TrimSpace(stderr) != "factory: usage: factory study-design" {
			t.Errorf("study-design x: %v, stderr %q", err, stderr)
		}
		h.untouched(t)
	})
}
