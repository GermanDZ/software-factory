package tools

import (
	"os"
	"os/exec"
)

// shell is an adapter override: one line run with sh -c in the tool's
// directory, its placeholders expanded by Expand and its values also in
// the environment as FACTORY_*. A line Expand refuses never runs.
type shell struct{ name, line string }

func (s shell) Name() string   { return s.name }
func (s shell) Source() Source { return FromAdapter }
func (s shell) Run(env Env) error {
	line, err := Expand(s.line, env.Vars)
	if err != nil {
		return err
	}
	cmd := exec.Command("sh", "-c", line)
	cmd.Dir = env.Dir
	cmd.Stdout, cmd.Stderr = env.Stdout, env.Stderr
	cmd.Env = append(os.Environ(), Environ(env)...)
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
		"FACTORY_REPO=" + env.Root,
	}
}
