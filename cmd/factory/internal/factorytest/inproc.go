package factorytest

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/cli"
)

// Run is one factory command run in this process (cli.Run, T-064): in dir,
// with the process's environment and env after it, as a child would
// inherit them, and empty stdin. It returns stdout, stderr and the exit
// status the binary would exit with. Nothing it does is process-wide, so
// parallel tests call it side by side; the processes the command starts
// (git, gh, a gate's shell) still start.
func Run(ctx context.Context, dir string, env []string, args ...string) (stdout, stderr string, code int) {
	var out, errb lockedBuffer
	code = cli.Run(ctx, args, dir, append(os.Environ(), env...), strings.NewReader(""), &out, &errb)
	return out.String(), errb.String(), code
}

// ctxOf is a context the test's end, or its deadline, cancels.
func ctxOf(t *testing.T) context.Context {
	ctx := t.Context()
	if d, ok := t.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, d)
		t.Cleanup(cancel)
	}
	return ctx
}

// cwd is the test process's directory, where the binary would have run.
func cwd() string {
	d, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return d
}

// ExitStatus is the error a helper returns for a command that exited
// non-zero, as *exec.ExitError reads.
type ExitStatus int

func (e ExitStatus) Error() string { return fmt.Sprintf("exit status %d", int(e)) }

// ExitCode is the status, as *exec.ExitError's method.
func (e ExitStatus) ExitCode() int { return int(e) }

// lockedBuffer is a bytes.Buffer safe for the writes of two goroutines: a
// command's tools copy a child's stdout and stderr each in its own, and the
// binary's *os.File took both (BUG-018).
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
