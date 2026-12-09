package tools

import (
	"os"
	"os/exec"

	"github.com/GermanDZ/software-factory/internal/environ"
)

// shell is an adapter override: one line run with sh -c in the tool's
// directory, its placeholders expanded by Expand and its values also in
// the environment as FACTORY_*. A line Expand refuses never runs. The
// tool's arguments reach it as $1… ($0 is the tool's name), so they are
// data, never spliced into the line.
type shell struct{ name, line string }

func (s shell) Name() string   { return s.name }
func (s shell) Source() Source { return FromAdapter }
func (s shell) Run(env Env) error {
	line, err := Expand(s.line, env.Vars)
	if err != nil {
		return err
	}
	cmd := exec.Command("/bin/sh", append([]string{"-c", line, s.name}, env.Args...)...)
	cmd.Dir = env.Dir
	cmd.Stdout, cmd.Stderr = env.Stdout, env.Stderr
	cmd.Env = childEnv(env)
	return cmd.Run()
}

// Environ is the FACTORY_* environment a non-built-in tool runs with. The
// values are data here, whatever they hold, as long as the line quotes
// them ("$FACTORY_BRANCH").
func Environ(env Env) []string {
	return []string{
		"FACTORY_ID=" + env.Vars.ID,
		"FACTORY_BRANCH=" + env.Vars.Branch,
		"FACTORY_BASE=" + env.Vars.Base,
		"FACTORY_ITEMS_DIR=" + env.Vars.ItemsDir,
		"FACTORY_REPO=" + env.Root, // the main worktree
		"FACTORY_CLAIM_BRANCH=" + env.ClaimBranch,
	}
}

// childEnv is the environment a tool runs with: the operator's (the one
// factory was given, Env.Environ), plus
// FACTORY_*, with PATH cut to its absolute entries so an empty or relative
// entry cannot resolve a command to a file in the item's worktree.
func childEnv(env Env) []string {
	return append(absPath(environ.Of(env.Environ)), Environ(env)...)
}

// lockedEnv is childEnv locked as a runner session's is (environ.Locked,
// D-096): the environment of a command that runs the branch's own code,
// the gate, the smoke and the evidence's tests (BUG-033). Its empty gh
// config lives in a directory of its own that done removes.
func lockedEnv(env Env) (vars []string, done func(), err error) {
	dir, err := os.MkdirTemp("", "factory-locked-")
	if err != nil {
		return nil, func() {}, err
	}
	done = func() { os.RemoveAll(dir) }
	vars, err = environ.Locked(childEnv(env), dir)
	if err != nil {
		done()
		return nil, func() {}, err
	}
	return vars, done, nil
}
