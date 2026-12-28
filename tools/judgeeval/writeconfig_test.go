package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// A build case and a replay run this repository's own adapter with forge:
// none, under which adapter.Parse refuses gate_owner_exit (D-151 §1).
func TestWriteConfigWithNoForge(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join("..", "..", adapter.DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	_, repo := gitfixture.Copy(t, dir, "main", "origin.git", "w")
	p := filepath.Join(repo, adapter.DefaultPath)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "adapter"},
		{"push", "-q", "origin", "HEAD:main"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	path, err := evalcase.WriteConfig(repo, dir, nil, map[string]any{"forge": "none"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := adapter.Load(path)
	if err != nil {
		t.Fatalf("this repository's adapter with forge: none does not parse: %v", err)
	}
	if a.Forge != "none" || a.GateOwnerExit != 0 || a.Commands["gate"] == "" {
		t.Errorf("forge %q, gate_owner_exit %d, gate %q: want none, 0 and the base's gate", a.Forge, a.GateOwnerExit, a.Commands["gate"])
	}
}
