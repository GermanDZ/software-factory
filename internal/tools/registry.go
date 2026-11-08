package tools

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Source is where a tool comes from.
type Source string

const (
	BuiltIn     Source = "built-in"
	FromAdapter Source = "adapter"
)

// Env is what a tool runs with. Run fills everything but Engine, Stdout
// and Stderr.
type Env struct {
	Engine         *state.Engine
	Stdout, Stderr io.Writer
	// State is the item's state when the tool starts.
	State state.State
	Vars  Vars
	// Root is the repository, absolute; Dir is where the tool runs: the
	// item's worktree when it exists, else Root.
	Root, Dir string
}

// Tool is one deterministic tool.
type Tool interface {
	Name() string
	Source() Source
	Run(env Env) error
}

// Registry is every tool a name resolves to: the adapter's override, else
// the built-in.
type Registry struct {
	tools map[string]Tool
}

// builtIns are the tools the engine ships.
var builtIns = []Tool{noop{}}

// New is the registry for a repository with adapter a.
func New(a *adapter.Adapter) *Registry {
	r := &Registry{tools: map[string]Tool{}}
	for _, t := range builtIns {
		r.tools[t.Name()] = t
	}
	for name, line := range a.Tools {
		r.tools[name] = shell{name: name, line: line}
	}
	return r
}

// Get is the tool name resolves to.
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// Run runs tool name for item id. The id must look like one and be an item
// the engine knows before anything runs; the tool then gets the item's
// state, its values and its directory. Errors are prefixed "tool <name>:".
func Run(r *Registry, env Env, name, id string) error {
	if err := run(r, env, name, id); err != nil {
		return fmt.Errorf("tool %s: %w", name, err)
	}
	return nil
}

func run(r *Registry, env Env, name, id string) error {
	t, ok := r.Get(name)
	if !ok {
		return fmt.Errorf("no such tool")
	}
	if !IDRe.MatchString(id) {
		return fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
	}
	s, err := env.Engine.Of(id)
	if err != nil {
		return err
	}
	a := env.Engine.Adapter
	_, branch := env.Engine.Ref(id)
	env.State = s
	env.Vars = Vars{ID: id, Branch: branch, Base: a.Base, ItemsDir: a.ItemsDir}
	env.Root, err = filepath.Abs(env.Engine.Root)
	if err != nil {
		return err
	}
	env.Dir = env.Root
	if wt := a.WorktreePath(env.Root, id); isDir(wt) {
		env.Dir = wt
	}
	return t.Run(env)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
