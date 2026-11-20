package tools

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
)

// ShellDelay bounds how long a repository command's child may hold the
// output pipe after the command exits, as factory gate's does. It is not a
// timeout: a command that hangs holds its caller (D-081, T-058).
const ShellDelay = 10 * time.Second

// TailLines is how many lines of a failing repository command's output its
// error keeps (D-081 §2: the tail bounds what reaches a log).
const TailLines = 40

// ShellIn runs line with /bin/sh -c in dir, with the operator's environment
// (given, the process's when nil) cut to PATH's absolute entries, as a
// tool's (childEnv), plus extra, and returns its combined output. An
// ErrWaitDelay after the shell exited 0 is success: a child it left held
// the pipe.
func ShellIn(given []string, dir, line string, extra ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &buf, &buf
	cmd.WaitDelay = ShellDelay
	cmd.Env = append(absPath(environ.Of(given)), extra...)
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	return buf.String(), err
}

// absPath is env with PATH cut to its absolute entries, so an empty or
// relative entry cannot resolve a command to a file in the worktree.
func absPath(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			var keep []string
			for _, d := range filepath.SplitList(p) {
				if filepath.IsAbs(d) {
					keep = append(keep, d)
				}
			}
			kv = "PATH=" + strings.Join(keep, string(os.PathListSeparator))
		}
		out = append(out, kv)
	}
	return out
}

// LastLines is the last n lines of s.
func LastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// RunCommand runs the adapter's commands.<name> in dir as D-081 §1 says:
// source, an absolute path, as FACTORY_SOURCE, and {source} in the line
// read as "$FACTORY_SOURCE", quoted by the shell, so no path is spliced
// into it. It gets no other FACTORY_* variable: D-081 §1 names only the
// source, and the same command runs for adopt, where there is no item. An
// empty line runs nothing. A failure is
// "commands.<name> (<line>): <exit>" and the output's last TailLines lines;
// the exit is formatted, not wrapped, so a caller that adds stderr's last
// line to an *exec.ExitError does not add it twice.
func RunCommand(given []string, a *adapter.Adapter, name, source, dir string) error {
	line := a.Commands[name]
	if line == "" {
		return nil
	}
	line = strings.ReplaceAll(line, "{source}", `"$FACTORY_SOURCE"`)
	if out, err := ShellIn(given, dir, line, "FACTORY_SOURCE="+source); err != nil {
		return fmt.Errorf("commands.%s (%s): %v\n%s", name, line, err, LastLines(out, TailLines))
	}
	return nil
}
