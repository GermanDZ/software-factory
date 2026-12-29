package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
)

func TestRunnerEnvReachesClaudeAlone(t *testing.T) {
	t.Parallel()
	t.Run("T-060 AC-2: a Runner's extra environment reaches its claude child and no tool it runs, and the test process never sees it", func(t *testing.T) {
		if os.Getenv("X") != "" {
			t.Fatal("X is set in the test's environment already")
		}
		root, dir := bugRepo(t)
		claudeEnv, toolEnv := filepath.Join(root, "claude-env"), filepath.Join(root, "tool-env")
		fake := filepath.Join(root, "claude")
		script := "#!/bin/sh\ncat > /dev/null\nenv > '" + claudeEnv + "'\n" +
			`echo '{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"done"}'` + "\n"
		if err := testbin.WriteFile(fake, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Tools: map[string]string{"noop": "env > '" + toolEnv + "'"}}
		a.Defaults()
		a.Judges = []string{"questions", "tests"}
		a.Session.Retries = 0
		r := &Runner{Root: dir, Claude: fake, Env: []string{"X=1"}, Out: &strings.Builder{}, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		r.stepOverride = func(st *steps.Step) { st.Before, st.After = []string{"noop"}, []string{"noop"} }
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		has := func(p string) bool {
			t.Helper()
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			for _, l := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(l, "X=") {
					return l == "X=1"
				}
			}
			return false
		}
		if !has(claudeEnv) {
			t.Error("the claude child's environment holds no X=1")
		}
		b, err := os.ReadFile(toolEnv)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains("\n"+string(b), "\nX=") {
			t.Errorf("the tool's environment holds X:\n%s", b)
		}
		if !strings.Contains(string(b), "FACTORY_") {
			t.Errorf("the tool's record is not the tool's environment:\n%s", b)
		}
		if v, ok := os.LookupEnv("X"); ok {
			t.Errorf("the test process reads X=%q", v)
		}
	})
}
