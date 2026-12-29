package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestThisRepositoryNamesItsChecks(t *testing.T) {
	t.Parallel()
	t.Run("T-044 AC-4: this repository's adapter names its gate's machinery as checks, each matching tracked files", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"Makefile", "tools/process", "tools/gate", "tools/smoke", "tools/stage", "go.mod", ".github", "steps/judge-*.md", "steps/acceptance.md", ".claude/factory.yml", "docs/product"}
		if !slices.Equal(a.Checks, want) {
			t.Fatalf("this repository's checks are %q, want %q", a.Checks, want)
		}
		// Each entry names something git tracks, read as the engine reads it.
		for i, spec := range a.ChecksPathspec()[1:] {
			cmd := exec.Command("git", "ls-files", "--", spec)
			cmd.Dir = root
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("git ls-files %s: %v", spec, err)
			}
			if strings.TrimSpace(string(out)) == "" {
				t.Errorf("checks entry %q matches no tracked file", a.Checks[i])
			}
		}
	})
	t.Run("T-111 AC-3: this repository's adapter sets gate_owner_exit, and its checks name the smoke and stage tools, go.mod, .github and the gate script's directory", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if a.GateOwnerExit != 3 {
			t.Errorf("gate_owner_exit is %d, want 3, the code tools/gate/gate.sh exits", a.GateOwnerExit)
		}
		for _, p := range []string{"tools/smoke/smoke.sh", "tools/stage/stage.sh", "go.mod", ".github/workflows/check.yml", "tools/gate/gate.sh"} {
			if a.ChecksEntry(p) == "" {
				t.Errorf("no checks entry covers %s", p)
			}
			if _, err := os.Stat(filepath.Join(root, p)); err != nil {
				t.Errorf("the checked path is gone: %v", err)
			}
		}
	})
}
