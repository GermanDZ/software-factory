package statustest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// concRun is one in-process command: what it printed and exited with.
type concRun struct {
	stdout, stderr string
	code           int
}

// concFixture is a temp directory holding the clone w of its own bare
// origin, whose main has an adapter and the ready chore T-1 titled title,
// and bin, a PATH directory holding the tool factory-tool-<tool>.
func concFixture(t *testing.T, title, tool string) (dir string, env []string) {
	t.Helper()
	dir = t.TempDir()
	origin, w := filepath.Join(dir, "o.git"), filepath.Join(dir, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	sh(t, w, "git", "config", "user.email", "t@example.com")
	sh(t, w, "git", "config", "user.name", "t")
	toolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\njudges: []\ncommands:\n  gate: \"true\"\n", 0o644)
	toolsWrite(t, w, "docs/work-items/T-1.md", factorytest.ClaimItem("T-1", title, "pending", "chore"), 0o644)
	sh(t, w, "git", "add", "-A")
	sh(t, w, "git", "commit", "-qm", "init")
	sh(t, w, "git", "push", "-q", "origin", "main")
	toolsWrite(t, dir, "bin/factory-tool-"+tool, "#!/bin/sh\necho "+tool+"\n", 0o755)
	return dir, []string{"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// concCommands are read-only, so a fixture gives the same answer run alone
// and run again beside the others. --repo is relative: it resolves against
// the directory each run was given. tools lists the factory-tool-* on the
// PATH of each run's own environment.
var concCommands = [][]string{
	{"--repo", "w", "--offline", "status", "--all"},
	{"--repo", "w", "--offline", "brief", "T-1"},
	{"--repo", "w", "--offline", "tools"},
	{"--repo", "w", "--offline", "next"},
	{"--repo", "w", "--offline", "state", "T-9"},
}

func TestInProcessConcurrent(t *testing.T) {
	t.Parallel()
	const n = 8
	type fixture struct {
		dir, title, tool string
		env              []string
		alone            []concRun
	}
	var fs []*fixture
	for i := range n {
		f := &fixture{title: fmt.Sprintf("Concurrent title %d", i), tool: fmt.Sprintf("only%d", i)}
		f.dir, f.env = concFixture(t, f.title, f.tool)
		for _, args := range concCommands {
			out, errs, code := factorytest.Run(context.Background(), f.dir, f.env, args...)
			f.alone = append(f.alone, concRun{out, errs, code})
		}
		fs = append(fs, f)
	}
	t.Run("T-064 AC-2: eight in-process factory commands at once, each with its own fixture, directory and environment, get what each got alone", func(t *testing.T) {
		for i, f := range fs {
			t.Run(fmt.Sprintf("run%d", i), func(t *testing.T) {
				t.Parallel()
				for j, args := range concCommands {
					out, errs, code := factorytest.Run(t.Context(), f.dir, f.env, args...)
					if got := (concRun{out, errs, code}); got != f.alone[j] {
						t.Errorf("factory %v beside the others:\nexit %d\n%s%s\nalone:\nexit %d\n%s%s", args, code, out, errs, f.alone[j].code, f.alone[j].stdout, f.alone[j].stderr)
					}
				}
			})
		}
	})
	// What each got alone is its own: its item's title, its own tool, and
	// none of the others'.
	for i, f := range fs {
		if !strings.Contains(f.alone[1].stdout, f.title) {
			t.Errorf("fixture %d: brief does not name its title %q:\n%s", i, f.title, f.alone[1].stdout)
		}
		tools := f.alone[2].stdout
		for k, g := range fs {
			if strings.Contains(tools, g.tool) != (k == i) {
				t.Errorf("fixture %d: tools lists %q: %v, want %v:\n%s", i, g.tool, strings.Contains(tools, g.tool), k == i, tools)
			}
		}
		if f.alone[3].code != 0 || f.alone[3].stdout != "T-1\n" || !strings.Contains(f.alone[3].stderr, f.title) {
			t.Errorf("fixture %d: next should name its own T-1: %+v", i, f.alone[3])
		}
		if f.alone[4].code != 1 || !strings.HasPrefix(f.alone[4].stderr, "factory: ") {
			t.Errorf("fixture %d: state T-9 should fail: %+v", i, f.alone[4])
		}
	}
}
