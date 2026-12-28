package process

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// checkWorkflowProblems says what in a workflow file departs from D-256: make
// check on each push to main that changes a file outside docs/, and by hand,
// within 20 minutes, and on nothing else.
func checkWorkflowProblems(b []byte) []string {
	var wf struct {
		On   map[string]yaml.Node `yaml:"on"`
		Jobs map[string]struct {
			If      string `yaml:"if"`
			Timeout int    `yaml:"timeout-minutes"`
			Steps   []struct {
				If  string `yaml:"if"`
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		return []string{err.Error()}
	}
	var out []string
	bad := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }

	var triggers []string
	for name := range wf.On {
		triggers = append(triggers, name)
	}
	slices.Sort(triggers)
	if !slices.Equal(triggers, []string{"push", "workflow_dispatch"}) {
		bad("triggers are %v, want exactly push and workflow_dispatch", triggers)
	}

	// Every filter of the push, so one this test does not know is a problem.
	var push map[string][]string
	node := wf.On["push"]
	if err := node.Decode(&push); err != nil {
		bad("push: %v", err)
	}
	want := map[string][]string{"branches": {"main"}, "paths-ignore": {"docs/**"}}
	for name, values := range want {
		if !slices.Equal(push[name], values) {
			bad("push %s is %v, want %v", name, push[name], values)
		}
	}
	for name := range push {
		if want[name] == nil {
			bad("push has the filter %s, want only branches and paths-ignore", name)
		}
	}

	if len(wf.Jobs) != 1 {
		bad("%d jobs, want one", len(wf.Jobs))
	}
	for name, job := range wf.Jobs {
		runs := false
		for _, s := range job.Steps {
			runs = runs || s.If == "" && strings.TrimSpace(s.Run) == "make check"
		}
		if !runs || job.If != "" {
			bad("job %s does not always run make check", name)
		}
		if job.Timeout < 1 || job.Timeout > 20 {
			bad("job %s has timeout-minutes %d, want it set, at 20 or less", name, job.Timeout)
		}
	}
	return out
}

func TestCheckWorkflow(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(root, ".github/workflows/check.yml"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("T-115 AC-1: check.yml runs make check on a push to main outside docs/ and by hand, never on a pull request, within 20 minutes", func(t *testing.T) {
		for _, p := range checkWorkflowProblems(b) {
			t.Errorf("check.yml: %s", p)
		}
	})

	// The file with one condition broken at a time, each of which is a problem.
	t.Run("T-115 AC-1: each condition broken alone is reported", func(t *testing.T) {
		for _, c := range []struct{ name, old, new, want string }{
			{"a pull request trigger", "  workflow_dispatch:\n", "  workflow_dispatch:\n  pull_request:\n", "triggers are"},
			{"no run by hand", "  workflow_dispatch:\n", "", "triggers are"},
			{"another branch", "branches: [main]", "branches: [main, dev]", "push branches"},
			{"every branch", "    branches: [main]\n", "", "push branches"},
			{"another ignored path", "paths-ignore: ['docs/**']", "paths-ignore: ['docs/**', 'steps/**']", "push paths-ignore"},
			{"no ignored path", "    paths-ignore: ['docs/**']\n", "", "push paths-ignore"},
			{"tags too", "    branches: [main]\n", "    branches: [main]\n    tags: ['v*']\n", "filter tags"},
			{"another command", "- run: make check\n", "- run: make lint\n", "does not always run make check"},
			{"no time limit", "    timeout-minutes: 20\n", "", "timeout-minutes 0"},
			{"a longer time limit", "timeout-minutes: 20", "timeout-minutes: 21", "timeout-minutes 21"},
		} {
			if n := strings.Count(string(b), c.old); n != 1 {
				t.Errorf("%s: check.yml holds %q %d times, want once", c.name, c.old, n)
				continue
			}
			got := checkWorkflowProblems([]byte(strings.Replace(string(b), c.old, c.new, 1)))
			if len(got) != 1 || !strings.Contains(got[0], c.want) {
				t.Errorf("%s: problems %q, want one holding %q", c.name, got, c.want)
			}
		}
	})
}
