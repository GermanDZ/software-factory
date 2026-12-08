package tools

import "fmt"

// noop is the built-in that proves the plumbing: it says where the item
// stands and touches nothing.
type noop struct{}

func (noop) Name() string   { return "noop" }
func (noop) Source() Source { return BuiltIn }
func (noop) Args() Args {
	return Args{Item: true, State: true, Usage: "<ID>",
		Summary: "says where the item stands and touches nothing: it proves a tool runs"}
}
func (noop) Run(env Env) error {
	_, err := fmt.Fprintf(env.Stdout, "noop %s: nothing to do (%s)\n", env.Vars.ID, env.State.State)
	return err
}
