package stage

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// walker is what a walk's shell has: an empty HOME and CLAUDE_CONFIG_DIR, so
// no installed plugin, and a stub claude first on PATH.
type walker struct {
	env   []string
	calls string // one file of arguments per call of the stub
}

// newWalker makes a walker, its environment with extra added last.
func newWalker(t *testing.T, extra ...string) walker {
	t.Helper()
	bin, home, calls := t.TempDir(), t.TempDir(), t.TempDir()
	stub := "#!/bin/sh\ncat > /dev/null\n" +
		"printf '%s\\n' \"$@\" > \"$(mktemp '" + calls + "/call.XXXXXX')\"\n" +
		`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"
	if err := testbin.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "HOME", "PATH", "FACTORY_PLUGIN_DIR", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_DIRS",
			// The operator's usage limits would make factory run wait.
			"FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD", "FACTORY_USAGE_COMMAND":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+home, "CLAUDE_CONFIG_DIR="+home, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return walker{env: append(env, extra...), calls: calls}
}

// session runs factory in dir and returns the arguments of each session it
// started. The stub does no work, so the command's own exit is not read.
func (w walker) session(t *testing.T, dir, factory string, args ...string) [][]string {
	t.Helper()
	cmd := exec.Command(factory, args...)
	cmd.Dir, cmd.Env = dir, w.env
	out, err := cmd.CombinedOutput()
	if strings.Contains(string(out), "no software-factory plugin found") {
		t.Errorf("factory %v found no plugin:\n%s", args, out)
	}
	files, globErr := filepath.Glob(filepath.Join(w.calls, "call.*"))
	if globErr != nil {
		t.Fatal(globErr)
	}
	if len(files) == 0 {
		t.Fatalf("factory %v started no session (%v):\n%s", args, err, out)
	}
	var calls [][]string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		calls = append(calls, strings.Split(string(b), "\n"))
	}
	return calls
}

// wantFlag fails for each call that does not carry flag with value.
func wantFlag(t *testing.T, calls [][]string, flag, value string) {
	t.Helper()
	for _, args := range calls {
		i := slices.Index(args, flag)
		if i < 0 || i+1 >= len(args) {
			t.Errorf("the session got no %s", flag)
		} else if args[i+1] != value {
			t.Errorf("the session got %s %q, want %q", flag, args[i+1], value)
		}
	}
}

func TestStagePlugin(t *testing.T) {
	t.Parallel()
	// A name a careless shell line would split or expand.
	stage := filepath.Join(t.TempDir(), "a walk's $stage")
	out, err := runMake(t, "stage", stage, str("roadmap"))
	if err != nil {
		t.Fatalf("make stage: %v\n%s", err, out)
	}
	plugin := filepath.Join(stage, "plugin")

	t.Run("T-094 AC-1: the stage holds the plugin with every skill of the tree, and no other source of this repository", func(t *testing.T) {
		if _, err := os.Stat(filepath.Join(plugin, ".claude-plugin", "plugin.json")); err != nil {
			t.Error(err)
		}
		tree := export(t)
		var files []string
		for _, glob := range []string{"skills/*/SKILL.md", "agents/*.md"} {
			m, err := filepath.Glob(filepath.Join(tree, glob))
			if err != nil || len(m) == 0 {
				t.Fatalf("the tree holds no %s: %v", glob, err)
			}
			files = append(files, m...)
		}
		for _, f := range files {
			rel, _ := filepath.Rel(tree, f)
			want, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(filepath.Join(plugin, rel)); err != nil || string(got) != string(want) {
				t.Errorf("the staged plugin's %s is not the tree's: %v", rel, err)
			}
		}
		noSource(t, stage)
	})

	t.Run("T-094 AC-4: make stage names the plugin's directory and says the staged factory loads it", func(t *testing.T) {
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, plugin+" ") && strings.Contains(line, "the plugin the staged factory loads") {
				return
			}
		}
		t.Errorf("make stage does not say the staged factory loads %s:\n%s", plugin, out)
	})

	// The stub does no work, so the commands share one stage, as a walk's do.
	clone := filepath.Join(stage, "repo")
	staged := filepath.Join(stage, "factory")
	capped := func(t *testing.T, factory string, args ...string) {
		t.Helper()
		calls := newWalker(t).session(t, clone, factory, args...)
		wantFlag(t, calls, "--plugin-dir", plugin)
		wantFlag(t, calls, "--max-budget-usd", "1.00")
	}
	t.Run("T-094 AC-2: factory step in the staged clone starts a capped session with the staged plugin", func(t *testing.T) {
		capped(t, "../factory", "step", "T-2")
	})
	t.Run("T-094 AC-2: factory file in the staged clone starts a capped session with the staged plugin", func(t *testing.T) {
		capped(t, "../factory", "file", "greet says goodbye too")
	})
	t.Run("T-094 AC-3: factory run in the staged clone starts a capped session with the staged plugin", func(t *testing.T) {
		capped(t, staged, "run", "--max", "1")
	})

	inception := func(t *testing.T, w walker) {
		t.Helper()
		repo, brief := filepath.Join(t.TempDir(), "new"), filepath.Join(t.TempDir(), "brief.md")
		gitfixture.Init(t, repo, "-b", "main")
		if err := os.WriteFile(brief, []byte("# A greeter\n\nIt greets people.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		wantFlag(t, w.session(t, repo, filepath.Join(stage, "factory"), "inception", brief), "--plugin-dir", plugin)
	}
	t.Run("T-094 AC-3: factory inception in a new repository outside the clone starts a session with the staged plugin", func(t *testing.T) {
		inception(t, newWalker(t))
	})
	// A walk's shell has the operator's environment (D-144 §1).
	t.Run("T-094 AC-3: the staged factory loads the staged plugin when the operator's FACTORY_PLUGIN_DIR names another", func(t *testing.T) {
		inception(t, newWalker(t, "FACTORY_PLUGIN_DIR="+t.TempDir()))
	})
}
