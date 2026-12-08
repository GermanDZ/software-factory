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

// helpText is the help a help flag prints for a command: its usage line,
// and for factory itself and adopt the plugin's note. A wrong call's error
// stays the bare usage line.
func helpText(name string) string {
	if name == "factory" || name == "adopt" {
		return Usages[name] + "\n\n" + pluginNote
	}
	return Usages[name]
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
