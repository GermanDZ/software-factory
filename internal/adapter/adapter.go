// Package adapter reads a repository's factory.yml: where its work items
// live, how its branches and tests name them, and the commands each step
// runs. The engine names no repository's tooling itself (D-001).
package adapter

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DefaultPath is where a repository keeps its adapter.
const DefaultPath = ".claude/factory.yml"

// Adapter is one repository's factory.yml.
type Adapter struct {
	// ItemsDir holds one <ID>.md per work item; <ID>/plan.md is its plan.
	ItemsDir string `yaml:"items_dir"`
	// Base is the ref branches are compared with, e.g. origin/main.
	Base string `yaml:"base"`
	// TestGlobs are the pathspecs a criterion's name is searched in.
	TestGlobs []string `yaml:"test_globs"`
	// Order sorts ready items: any of milestone, priority, id.
	Order []string `yaml:"order"`
	// Small kinds skip the plan step (default bug and chore).
	SkipPlanKinds []string `yaml:"skip_plan_kinds"`
	// Commands are the repository's own tools, run by the skills, never
	// by the engine's state function.
	Commands map[string]string `yaml:"commands"`
	// Tools overrides the engine's deterministic tools by name (D-007): a
	// shell line in which {id}, {branch}, {base} and {items_dir} are
	// expanded (internal/tools). Unlike Commands, the engine expands these.
	Tools map[string]string `yaml:"tools"`
	// Decisions is where decisions live: a directory of <ID>.md files, or
	// one .md file with a "## D-NNN" heading per decision.
	Decisions string `yaml:"decisions"`
	// ReadFirst are the files every session reads before working, in order.
	// The brief lists them; it does not copy them.
	ReadFirst []string `yaml:"read_first"`
	// Merge is who merges a green pull request: self (Claude) or owner.
	Merge string `yaml:"merge"`
	// Forge is where pull requests live: github (default), or none for a
	// repository whose only remote is a plain git one. With none, the ship
	// step fast-forwards the base itself and an item is done only once the
	// base says so.
	Forge string `yaml:"forge"`
	// Session is how `factory step` starts each claude -p session.
	Session Session `yaml:"session"`
}

// Session configures the headless sessions the engine starts.
type Session struct {
	PermissionMode string   `yaml:"permission_mode"` // default auto
	AllowedTools   []string `yaml:"allowed_tools"`
	MaxBudgetUSD   float64  `yaml:"max_budget_usd"` // per session; 0 means no cap
	// Worktrees is the directory item worktrees go in, relative to the
	// repository (default ../<repo>-worktrees).
	Worktrees string `yaml:"worktrees"`
	Retries   int    `yaml:"retries"` // re-prompts before stuck (default 3)
}

// Load reads the adapter at path and fills defaults.
func Load(path string) (*Adapter, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, path)
}

// Parse reads an adapter's text and fills defaults; name is for errors.
func Parse(b []byte, name string) (*Adapter, error) {
	var a Adapter
	if err := yaml.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	a.defaults()
	return &a, nil
}

// Defaults fills what an adapter built in code leaves empty.
func (a *Adapter) Defaults() { a.defaults() }

// Resolve finds the adapter: the path given, or DefaultPath under root.
func Resolve(root, path string) (*Adapter, error) {
	if path == "" {
		path = filepath.Join(root, DefaultPath)
	}
	return Load(path)
}

// WorktreePath is where item id's worktree lives for the repository at
// root: under session.worktrees, relative to root, default
// ../<repo>-worktrees. It says where; it makes nothing.
func (a *Adapter) WorktreePath(root, id string) string {
	dir := a.Session.Worktrees
	if dir == "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			abs = root
		}
		dir = filepath.Join("..", filepath.Base(abs)+"-worktrees")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return filepath.Join(dir, id)
}

func (a *Adapter) defaults() {
	if a.ItemsDir == "" {
		a.ItemsDir = "docs/work-items"
	}
	if a.Base == "" {
		a.Base = "origin/main"
	}
	if len(a.Order) == 0 {
		a.Order = []string{"priority", "id"}
	}
	if a.SkipPlanKinds == nil {
		a.SkipPlanKinds = []string{"bug", "chore"}
	}
	if a.Merge == "" {
		a.Merge = "owner"
	}
	if a.Forge == "" {
		a.Forge = "github"
	}
	if a.Session.PermissionMode == "" {
		a.Session.PermissionMode = "auto"
	}
	if a.Session.Retries == 0 {
		a.Session.Retries = 3
	}
}
