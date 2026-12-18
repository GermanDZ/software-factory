package process

import (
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
		want := []string{"Makefile", "tools/process", "steps/judge-*.md", "steps/acceptance.md", ".claude/factory.yml", "docs/product"}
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
}
