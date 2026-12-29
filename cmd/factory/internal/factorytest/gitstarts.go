package factorytest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// GitStarts runs the built binary bin in dir with args, a git first on
// PATH that logs each start's arguments, and env's entries after the
// process's (a PATH in env is kept after the wrapper's directory). It
// returns stdout, stderr, the run's error and the git starts in order
// (T-086). The binary, not cli.Run: a git started in-process is looked up
// on the test process's PATH, which the wrapper is not on.
//
//lint:ignore ST1008 the git calls come after the run's error, the order the callers read them in
func GitStarts(t *testing.T, bin, dir string, env []string, args ...string) (stdout, stderr string, err error, calls []string) {
	t.Helper()
	real, lerr := exec.LookPath("git")
	if lerr != nil {
		t.Fatal(lerr)
	}
	wrap := t.TempDir()
	log := filepath.Join(wrap, "git.log")
	if werr := testbin.WriteFile(filepath.Join(wrap, "git"), []byte("#!/bin/sh\necho \"$*\" >> '"+log+"'\nexec '"+real+"' \"$@\"\n"), 0o755); werr != nil {
		t.Fatal(werr)
	}
	path := os.Getenv("PATH")
	var rest []string
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			path = p
			continue
		}
		rest = append(rest, kv)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), rest...), "PATH="+wrap+string(os.PathListSeparator)+path)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err = cmd.Run()
	if b, rerr := os.ReadFile(log); rerr == nil {
		calls = strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
	return out.String(), errb.String(), err, calls
}
