package factorytest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func ToolsGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func ToolsWrite(t *testing.T, dir, path, body string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// ToolsRun runs the binary in dir and returns stdout, stderr and the error.
func ToolsRun(bin, dir string, args ...string) (string, string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

// ToolsPathDir is a fresh directory holding the given executables, name to
// script body.
func ToolsPathDir(t *testing.T, scripts map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, body := range scripts {
		ToolsWrite(t, d, name, body, 0o755)
	}
	return d
}
