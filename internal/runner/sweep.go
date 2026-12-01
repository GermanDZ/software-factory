package runner

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// sweepNotes is what a run has printed of its sweep: each distinct line
// once, and a failure once.
type sweepNotes struct {
	seen   map[string]bool
	failed bool
}

// sweep runs the adapter's commands.sweep with /bin/sh -c in the main
// worktree, at the start of a pass of Run (T-088, D-159 §8, §9). None named
// runs nothing and returns e. Each distinct line of its output prints as
// "sweep: <line>" once per run, whatever its exit; a non-zero exit prints
// "sweep: failed (exit <N>): <first line>" and records one stuck entry, the
// first time in the run only, and the run goes on. The sweep may delete
// refs, so a fresh engine is returned after it ran.
func (r *Runner) sweep(e *state.Engine, notes *sweepNotes) (*state.Engine, error) {
	line := e.Adapter.Commands["sweep"]
	if strings.TrimSpace(line) == "" {
		return e, nil
	}
	dir, err := tools.MainWorktree(r.Root)
	if err != nil {
		return nil, err
	}
	out, err := tools.ShellIn(r.Environ, dir, line)
	if err != nil && !notes.failed {
		notes.failed = true
		exit := err.Error()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			exit = fmt.Sprintf("exit %d", ee.ExitCode())
		}
		r.logf("sweep: failed (%s): %s", exit, firstLine(out))
		r.record(Entry{Time: r.now(), Item: "-", Step: "sweep", Outcome: "stuck",
			Error: fmt.Sprintf("commands.sweep (%s): %s\n%s", line, exit, tools.LastLines(out, tools.TailLines))})
	}
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || notes.seen[l] {
			continue
		}
		notes.seen[l] = true
		r.logf("sweep: %s", l)
	}
	return r.Engine()
}
