package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// root is the repository's root, two levels up.
var root, _ = filepath.Abs("../..")

// T-120 AC-5: this repository's adapter names the mutator, and factory
// evidence, run with those lines on a fixture Go module whose branch
// changes a line holding one of the operators, tries some mutants.
func TestRepositoryMutants(t *testing.T) {
	t.Parallel()
	t.Run("T-120 AC-5: this repository's .claude/factory.yml sets commands.mutants, and factory evidence on a branch changing a Go line with one of the operators prints a Mutants cell whose tried count is above 0", func(t *testing.T) {
		t.Parallel()
		raw, err := os.ReadFile(filepath.Join(root, adapter.DefaultPath))
		if err != nil {
			t.Fatal(err)
		}
		a, err := adapter.Parse(raw, adapter.DefaultPath)
		if err != nil {
			t.Fatal(err)
		}
		cmds := a.Commands
		if strings.TrimSpace(cmds["mutants"]) == "" {
			t.Fatalf("%s sets no commands.mutants", adapter.DefaultPath)
		}

		tmp := t.TempDir()
		bin := filepath.Join(tmp, "factory")
		build := exec.Command("go", "build", "-o", bin, "./cmd/factory")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		src, err := os.ReadFile(filepath.Join(root, "tools/mutants/main.go"))
		if err != nil {
			t.Fatal(err)
		}

		origin, w := filepath.Join(tmp, "o.git"), filepath.Join(tmp, "w")
		gitfixture.Init(t, origin, "--bare", "-b", "main")
		gitfixture.Clone(t, origin, w)
		gitIn(t, w, "config", "user.name", "t")
		gitIn(t, w, "config", "user.email", "t@example.com")
		yml := "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\njudges: []\nforge: none\ncommands:\n"
		for _, k := range []string{"test", "test_build", "mutants"} {
			yml += "  " + k + ": " + quoteYAML(cmds[k]) + "\n"
		}
		files := map[string]string{
			adapter.DefaultPath:      yml,
			"go.mod":                 "module example.com/m\n\ngo 1.21\n",
			"tools/mutants/main.go":  string(src),
			"a/a.go":                 "package a\n\n// Less is whether x is below y.\nfunc Less(x, y int) bool {\n\treturn false\n}\n",
			"docs/work-items/T-1.md": "---\nid: T-1\ntitle: \"Less\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 Less compares\"\n---\n\n# T-1\n",
		}
		for p, body := range files {
			writeFile(t, w, p, body)
		}
		gitIn(t, w, "add", "-A")
		gitIn(t, w, "commit", "-qm", "init")
		gitIn(t, w, "push", "-q", "origin", "main")
		factory := func(args ...string) (string, string, error) {
			cmd := exec.Command(bin, args...)
			cmd.Dir = w
			var out, errs strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &errs
			err := cmd.Run()
			return out.String(), errs.String(), err
		}
		if out, errs, err := factory("--offline", "claim", "T-1"); err != nil {
			t.Fatalf("claim: %v\n%s%s", err, out, errs)
		}
		wt := filepath.Join(tmp, "w-worktrees", "T-1")
		writeFile(t, wt, "a/a.go", "package a\n\n// Less is whether x is below y.\nfunc Less(x, y int) bool {\n\treturn x < y\n}\n")
		writeFile(t, wt, "a/a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestLess(t *testing.T) {\n\tt.Run(\"T-1 AC-1: Less compares\", func(t *testing.T) {\n\t\tif !Less(1, 2) || Less(2, 2) || Less(3, 2) {\n\t\t\tt.Error(\"Less is wrong\")\n\t\t}\n\t})\n}\n")
		gitIn(t, wt, "add", "-A")
		gitIn(t, wt, "commit", "-qm", "T-1: Less")

		out, errs, err := factory("--offline", "evidence", "T-1")
		if err != nil {
			t.Fatalf("evidence: %v\n%s%s", err, out, errs)
		}
		row := regexp.MustCompile("(?m)^\\| AC-1 Less compares \\| `a/a_test.go:6` \\| pass \\| [^|]+ \\| (\\d+)/([1-9]\\d*) \\|$")
		m := row.FindStringSubmatch(out)
		if m == nil || !strings.Contains(out, "| Mutants |") {
			t.Fatalf("no Mutants cell with a tried count above 0:\n%s%s", out, errs)
		}
		if m[1] == "0" {
			t.Errorf("Less(2, 2) kills x <= y, yet AC-1 killed none:\n%s%s", out, errs)
		}
	})
}

// quoteYAML is s as a YAML double-quoted scalar.
func quoteYAML(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func writeFile(t *testing.T, dir, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
