package tools

import (
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"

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
	// Environ is the environment factory was given; a tool's children run
	// with it (childEnv), so two commands run in one process each keep
	// their own (T-064). Nil is the process's.
	Environ []string
	// State is the item's state when the tool starts, for a tool whose Args
	// say it reads it (State); zero otherwise, and when the arguments name
	// no item the engine knows (T-086, D-157).
	State state.State
	Vars  Vars
	// Args are the tool's arguments as given, after its Args check.
	Args []string
	// ClaimBranch is the branch that claims the item, else the one claim
	// would make for it; empty when the arguments name no known item or
	// claim names no branch for its kind. FACTORY_CLAIM_BRANCH carries it;
	// it is no placeholder (D-012 §2, D-018 §8).
	ClaimBranch string
	// Root is the repository's main worktree, absolute, whichever of its
	// worktrees factory runs in; item worktrees are placed from it. Here is
	// the checkout factory runs in (the toplevel of --repo). Dir is where the
	// tool runs: the item's worktree when it exists, else Root.
	Root, Here, Dir string
	// Step is a step of the library by name: its blob hash and its
	// frontmatter's model and effort, for a tool that writes what a judge
	// was judged by (verdict, T-112). The callers give brief.ToolStep;
	// tools cannot import the steps package, whose tests import tools.
	Step func(name string) (StepFields, error)
	// Busy says, from the run log, which live run holds an item, nil for
	// none: discuss commits an agreed change on no item a session is
	// running on (T-150). A nil Busy holds nothing.
	Busy func(id string) error
	// Unsettled is where merge says why a pull request it left may be
	// mergeable in a moment: a check still runs, or the forge has not
	// worked out whether it merges. Nil when the caller does not ask.
	Unsettled *string
	// wts is the git worktree list Run read once for this run (T-086); nil
	// when Run did not fill the Env, and the tool asks git.
	wts []worktreeEntry
}

// StepFields are what a tool reads of a step: its Hash (steps.Step.Hash)
// and its frontmatter's model and effort, before the adapter's models:.
type StepFields struct{ Hash, Model, Effort string }

// Args is what a tool takes after its name: one work item the engine
// knows (Item, D-012 §7), or what its own Check accepts.
type Args struct {
	Item bool
	// Check refuses arguments the tool cannot take, before anything runs,
	// and returns the item they name, or "" when they name none.
	Check func(args []string) (id string, err error)
	// Known says an id Check returns must be an item the engine knows: the
	// engine's error is the tool's, as with Item (gate, T-025). Without it
	// a Check may name an item yet to be filed.
	Known bool
	// Usage is what follows "factory <name> " in the usage line.
	Usage string
	// Summary is what the tool does, in a sentence: factory --help gives it
	// on the tool's line and factory <name> --help after the usage (T-105).
	Summary string
	// State says the tool reads Env.State: only then does Run derive the
	// item's state (Engine.Of), which costs git processes no other tool
	// needs; the rest get the id checked as known alone (T-086, D-157).
	State bool
}

// ItemArgs is the default: exactly one argument, a known item.
var ItemArgs = Args{Item: true, Usage: "<ID>"}

// argsTaker is a built-in that says what it takes and what it does
// (Summary, T-105); every built-in is one.
type argsTaker interface{ Args() Args }

// ArgsOf is what tool name takes: the built-in of that name's Args, so an
// override or path tool standing in for a built-in takes the same
// arguments, else ItemArgs.
func ArgsOf(name string) Args {
	for _, t := range builtIns {
		if a, ok := t.(argsTaker); ok && t.Name() == name {
			return a.Args()
		}
	}
	return ItemArgs
}

// ItemTool says why name is not a built-in the runner can run with an
// item's id alone, as a step's before: or after: lists it (T-014, D-047
// §1): nil for one that takes one item, "no such tool" for a name no
// built-in has, and what it takes for one that takes other arguments. A
// built-in whose Check names a known item (gate, which also takes --base;
// evidence, which also takes --read-only) takes an item's id.
// An override or path tool takes its built-in's arguments (ArgsOf), so
// only the built-ins' names are listable: the step library is the
// engine's, and must run on every repository.
func ItemTool(name string) error {
	for _, t := range builtIns {
		if t.Name() == name {
			if a, ok := t.(argsTaker); ok && !a.Args().Item && !a.Args().Known {
				return fmt.Errorf("takes %s, not an item id", a.Args().Usage)
			}
			return nil
		}
	}
	return fmt.Errorf("no such tool")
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

// BuiltIns are the names of the tools the engine ships, in its order.
func BuiltIns() []string {
	names := make([]string, len(builtIns))
	for i, t := range builtIns {
		names[i] = t.Name()
	}
	return names
}

// Help is what factory <name> --help prints for a built-in tool: its usage
// line and, after it, its Summary; false for a name no built-in has. An
// override or a path tool of a built-in's name takes the built-in's
// arguments (ArgsOf), so the help is the built-in's and nothing runs
// (T-105).
func Help(name string) (string, bool) {
	if !slices.Contains(BuiltIns(), name) {
		return "", false
	}
	a := ArgsOf(name)
	return Usage(name) + "\n" + a.Summary, true
}

// Usage is tool name's usage line: usage: factory <name> <its arguments>.
func Usage(name string) string {
	return strings.TrimSpace("usage: factory " + name + " " + ArgsOf(name).Usage)
}

// builtIns are the tools the engine ships.
var builtIns = []Tool{noop{}, nextID{}, newFile{}, claim{}, done{}, gate{}, evidence{}, pr{}, push{}, openPR{}, replies{}, discuss{}, mergeTool{}, sweep{}, verdict{}}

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

// Run runs tool name with args. The arguments pass the tool's Args check
// before anything runs: for the default, one id that looks like one and is
// an item the engine knows. The tool then gets the item's state, its values,
// the main worktree and its directory. Errors are prefixed "tool <name>:".
func Run(r *Registry, env Env, name string, args []string) error {
	if err := run(r, env, name, args); err != nil {
		return fmt.Errorf("tool %s: %w", name, err)
	}
	return nil
}

func run(r *Registry, env Env, name string, args []string) error {
	t, ok := r.Get(name)
	if !ok {
		return fmt.Errorf("no such tool")
	}
	spec := ArgsOf(name)
	var id string
	known := false // id is an item the engine knows
	switch {
	case spec.Check != nil:
		var err error
		if id, err = spec.Check(args); err != nil {
			return fmt.Errorf("%w (usage: factory %s %s)", err, name, spec.Usage)
		}
		// A Check may name an item yet to be filed: no state, no branch.
		if id != "" {
			var err error
			if env.State, err = itemState(env.Engine, id, spec.State); err == nil {
				known = true
			} else if spec.Known {
				return err
			}
		}
	case len(args) != 1:
		return fmt.Errorf("usage: factory %s %s", name, spec.Usage)
	default:
		id = args[0]
		if !IDRe.MatchString(id) {
			return fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
		}
		var err error
		if env.State, err = itemState(env.Engine, id, spec.State); err != nil {
			return err
		}
		known = true
	}
	// An item tool works against the item's own base (T-140, D-207): the
	// engine on its group's branch, so Vars.Base, {base} and every read of
	// the adapter's base name it. open-pr serves filing and judge branches,
	// which stay on the default branch; claim resolves the base itself, as
	// it may make the group's branch first.
	if known && name != "open-pr" && name != "claim" {
		e, err := env.Engine.For(id)
		if err != nil {
			return err
		}
		env.Engine = e
	}
	a := env.Engine.Adapter
	env.Args = args
	env.Vars = Vars{ID: id, Base: a.Base, ItemsDir: a.ItemsDir}
	if known {
		_, env.Vars.Branch = env.Engine.Ref(id)
		env.ClaimBranch = env.Vars.Branch
		if it, ok := env.Engine.Items[id]; ok && env.ClaimBranch == "" {
			env.ClaimBranch, _ = ClaimBranch(it)
		}
	}
	// One git worktree list gives the main worktree, the checkout factory
	// runs in and, for itemWorktree, the item's worktree and its branch.
	var err error
	if env.wts, err = listWorktrees(env.Engine.Root); err != nil {
		return err
	}
	if len(env.wts) == 0 || env.wts[0].Path == "" {
		return fmt.Errorf("git worktree list in %s names no worktree", env.Engine.Root)
	}
	env.Root = env.wts[0].Path
	if env.Here = hereIn(env.wts, env.Engine.Root); env.Here == "" {
		if env.Here, err = toplevel(env.Engine.Root); err != nil {
			return err
		}
	}
	env.Dir = env.Root
	if id != "" {
		if wt := a.WorktreePath(env.Root, id); isDir(wt) {
			env.Dir = wt
		}
	}
	return t.Run(env)
}

// itemState is the item's state when the tool reads it (Engine.Of), else a
// zero state once the engine knows the id, with Of's error when it does
// not (Engine.Known).
func itemState(e *state.Engine, id string, reads bool) (state.State, error) {
	if reads {
		return e.Of(id)
	}
	return state.State{}, e.Known(id)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
