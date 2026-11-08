package tools

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// Source is where a tool comes from.
type Source string

const (
	BuiltIn     Source = "built-in"
	FromAdapter Source = "adapter"
	FromPath    Source = "path"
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
// a factory-tool-<name> on the path, else the built-in. A name that is one
// of factory's own commands is shadowed: listed, never run.
type Registry struct {
	tools    map[string]Tool
	hidden   map[string][]Source // what each name's tool hides, in precedence order
	shadowed map[string]bool
}

// builtIns are the tools the engine ships.
var builtIns = []Tool{noop{}}

// New is the registry for a repository with adapter a, the PATH-style list
// path, and factory's own commands, which win over any tool of their name.
func New(a *adapter.Adapter, path string, commands []string) *Registry {
	r := &Registry{tools: map[string]Tool{}, hidden: map[string][]Source{}, shadowed: map[string]bool{}}
	// Lowest precedence first; each later source hides what was there.
	add := func(t Tool) {
		if old, ok := r.tools[t.Name()]; ok {
			r.hidden[t.Name()] = append([]Source{old.Source()}, r.hidden[t.Name()]...)
		}
		r.tools[t.Name()] = t
	}
	for _, t := range builtIns {
		add(t)
	}
	for _, t := range scanPath(path) {
		add(t)
	}
	for name, line := range a.Tools {
		if !nameRe.MatchString(name) {
			continue // not a name a command line can carry; never listed or run
		}
		add(shell{name: name, line: line})
	}
	for _, c := range commands {
		r.shadowed[c] = true
	}
	return r
}

// Get is the tool name resolves to; none for a name factory's own command
// shadows.
func (r *Registry) Get(name string) (Tool, bool) {
	if r.shadowed[name] {
		return nil, false
	}
	t, ok := r.tools[name]
	return t, ok
}

// Listed is one line of factory tools.
type Listed struct {
	Name   string `json:"name"`
	Source Source `json:"source"`
	// Runs is the adapter's line as written, or the path tool's file;
	// empty for a built-in.
	Runs string `json:"runs"`
	// Overrides are the sources of the tools this one hides, nearest first.
	Overrides []Source `json:"overrides"`
	// ShadowedBy is "factory <name>" when one of factory's own commands
	// has the tool's name, so the tool never runs.
	ShadowedBy string `json:"shadowed_by"`
}

// List is every name the registry holds, once, sorted, with what it
// resolves to and what that hides.
func (r *Registry) List() []Listed {
	var out []Listed
	for name, t := range r.tools {
		l := Listed{Name: name, Source: t.Source(), Overrides: append([]Source{}, r.hidden[name]...)}
		switch t := t.(type) {
		case shell:
			l.Runs = t.line
		case onPath:
			l.Runs = t.file
		}
		if r.shadowed[name] {
			l.ShadowedBy = "factory " + name
		}
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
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
