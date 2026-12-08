package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// pluginName is the plugin's name in this repository's marketplace.json and
// plugin.json, and so the name part of its Claude Code install key.
const pluginName = "software-factory"

// installCommands are the two Claude Code commands that install the plugin,
// one place for the help's note and pluginDir's error (T-099).
var installCommands = []string{
	"/plugin marketplace add GermanDZ/software-factory",
	"/plugin install " + pluginName + "@" + pluginName,
}

// pluginNote is what factory's and adopt's help add after the usage line:
// where a session's skills come from and how to install them (T-099).
var pluginNote = "The sf-* skills and the reviewer each session loads come from the " + pluginName + " Claude Code plugin.\n" +
	"It is installed once per machine, shared by every repository, and never copied into a repository:\n" +
	"factory adopt writes no skills into the repository it adopts. Install it in Claude Code with:\n" +
	"  " + installCommands[0] + "\n" +
	"  " + installCommands[1] + "\n" +
	"or set FACTORY_PLUGIN_DIR to a plugin directory to use that copy instead."

// studyDesignNote is what study-design's help says after its usage
// (T-101). It names where the model and the cap come from, not their
// values: help reads no adapter (BUG-014); factory journeys, with no
// product: declared, names the values (D-181).
const studyDesignNote = `Runs one Claude session that writes the product's personas and journeys from the product definition,
never from the code, onto the branch docs/study-design-<date> for the owner to merge.
It needs product: in the adapter (.claude/factory.yml), such as product: {dir: docs/product}; without it no session starts.
The session reads the definition from the files the adapter names under read_first: {study-design: [...]}.
The session runs at the study-design step's model and effort unless the adapter's models: overrides them,
and is capped by session.max_budget_usd (no cap when not set above 0).
Before product: is declared, factory journeys names the model, effort and cap.`

// statusNote is what status --help adds to its usage (T-102): what status
// leaves out without --all, and what --all and --base list.
const statusNote = "Without --all, status shows only what is in flight or waits on a judge or a person: items with a branch,\n" +
	"the decisions the owner judge owes or has judged, and rows waiting on the questions judge, the owner or a person.\n" +
	"An item with no branch yet (ready, pending, blocked, done) is left out; under the table status counts them by state.\n" +
	"--all lists every item, ready and done ones included. --base reads the adapter and the items at that ref and lists every item."

// helpText is the help a help flag prints for a command: its usage line and
// its sentence from Summaries (factory itself: factoryHelp, T-105), then
// for factory and adopt the plugin's note, for study-design
// studyDesignNote, and for status statusNote. A wrong call's error stays
// the bare usage line.
func helpText(name string) string {
	if name == "factory" {
		return factoryHelp() + "\n\n" + pluginNote
	}
	text := Usages[name] + "\n" + Summaries[name]
	switch name {
	case "adopt":
		return text + "\n\n" + pluginNote
	case "status":
		return text + "\n\n" + statusNote
	case "study-design":
		return text + "\n\n" + studyDesignNote
	}
	return text
}

// pluginDir is the plugin each session loads with --plugin-dir (D-014):
// FACTORY_PLUGIN_DIR, else the factory checkout the binary was built in
// (<checkout>/bin/factory), else the copy Claude Code installed. Only the
// commands that start sessions call it, before any worktree or session.
func (p *proc) pluginDir() (string, error) {
	if d := p.getenv("FACTORY_PLUGIN_DIR"); d != "" {
		if abs, err := p.absolute(d); err == nil && isPlugin(abs) {
			return abs, nil
		}
		return "", fmt.Errorf("FACTORY_PLUGIN_DIR=%s holds no .claude-plugin/plugin.json", d)
	}
	var looked []string
	if exe, err := os.Executable(); err == nil {
		if exe, err = filepath.EvalSymlinks(exe); err == nil {
			root := filepath.Dir(filepath.Dir(exe))
			if isPlugin(root) {
				return root, nil
			}
			looked = append(looked, root)
		}
	}
	if root, ok := p.pluginsRoot(); ok {
		record := filepath.Join(root, "installed_plugins.json")
		if d := installedPlugin(record); d != "" {
			return d, nil
		}
		looked = append(looked, record)
	}
	return "", fmt.Errorf("no %s plugin found: set FACTORY_PLUGIN_DIR to the plugin's directory, or install it in Claude Code "+
		"(%s, then %s); looked in: %s",
		pluginName, installCommands[0], installCommands[1], strings.Join(looked, ", "))
}

func isPlugin(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".claude-plugin", "plugin.json"))
	return err == nil
}

// pluginsRoot is where Claude Code keeps installed plugins:
// CLAUDE_CODE_PLUGIN_CACHE_DIR, else $CLAUDE_CONFIG_DIR/plugins, else
// ~/.claude/plugins (env-vars and plugin loading reference, 2026-11-08).
func (p *proc) pluginsRoot() (string, bool) {
	if d := p.getenv("CLAUDE_CODE_PLUGIN_CACHE_DIR"); d != "" {
		return d, true
	}
	if d := p.getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "plugins"), true
	}
	home := p.getenv("HOME")
	if home == "" {
		return "", false
	}
	return filepath.Join(home, ".claude", "plugins"), true
}

// installedPlugin reads Claude Code's install record and returns the first
// installPath of software-factory that holds plugin.json: the
// software-factory marketplace first, then any other, user scope first.
// The record, not cache/, is read: an updated version's old directory stays
// in cache/ for 14 days. A missing or unreadable record is "not found".
func installedPlugin(record string) string {
	b, err := os.ReadFile(record)
	if err != nil {
		return ""
	}
	var rec struct {
		Plugins map[string][]install `json:"plugins"`
	}
	if json.Unmarshal(b, &rec) != nil {
		return ""
	}
	var keys []string
	for k := range rec.Plugins {
		if name, _, ok := strings.Cut(k, "@"); ok && name == pluginName {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	own := pluginName + "@" + pluginName
	if i := slices.Index(keys, own); i > 0 {
		keys = append([]string{own}, slices.Delete(keys, i, i+1)...)
	}
	for _, k := range keys {
		installs := slices.Clone(rec.Plugins[k])
		slices.SortStableFunc(installs, func(a, b install) int { return a.rank() - b.rank() })
		for _, in := range installs {
			if in.InstallPath != "" && isPlugin(in.InstallPath) {
				return in.InstallPath
			}
		}
	}
	return ""
}

// install is one entry of installed_plugins.json (its version 2 format).
type install struct {
	Scope       string `json:"scope"`
	InstallPath string `json:"installPath"`
}

// rank puts user-scope installs first.
func (in install) rank() int {
	if in.Scope == "user" {
		return 0
	}
	return 1
}
