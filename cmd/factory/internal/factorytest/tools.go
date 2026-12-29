package factorytest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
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
	if err := testbin.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// ToolsRun runs bin in dir and returns stdout, stderr and the error. When
// bin is Bin, the factory binary, it runs factory in-process instead (Run,
// T-064), with the process's environment, and a non-zero exit is an
// ExitStatus; any other bin (git) starts as a process.
func ToolsRun(bin, dir string, args ...string) (string, string, error) {
	if bin == Bin && Bin != "" {
		out, errs, code := Run(context.Background(), dir, nil, args...)
		if code != 0 {
			return out, errs, ExitStatus(code)
		}
		return out, errs, nil
	}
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
