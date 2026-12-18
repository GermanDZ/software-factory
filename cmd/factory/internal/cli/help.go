package cli

import (
	"strings"
	"text/tabwriter"

	"github.com/GermanDZ/software-factory/internal/tools"
)

// Summaries say what each of factory's own commands does, in a sentence:
// factory --help gives it on the command's line, and factory <command>
// --help on the line after its usage (T-105). A built-in tool's sentence is
// its Args.Summary, in the registry. A wrong call's error is the bare usage.
var Summaries = map[string]string{
	"status":       "lists what is in flight or waits on a judge or a person, each with its derived state and next step; --all lists every item",
	"state":        "prints one item's or decision's derived state and next step, and what a wait is for",
	"next":         "prints the id of the item or decision to work on next",
	"brief":        "prints the brief a session gets for the item's next step, or for the step --step names",
	"step":         "runs one Claude session on the item's next step and reports where the item moved",
	"run":          "runs sessions on whatever is ready, step after step, until nothing is or --max or --budget is reached",
	"inception":    "starts a project from a stakeholder brief: one session writes the vision, decisions, process, adapter and first items",
	"adopt":        "puts an existing repository on the factory: one session writes its adapter, items and decisions and opens one pull request",
	"file":         "files a work item from a sentence: one session writes it on a branch of its own, and the new id is printed",
	"inbox":        "files a work item for each open forge issue the adapter's inbox takes and no item names yet, up to --max",
	"retro":        "runs one session that reads the run log and the shipped items' outcomes and writes a dated retrospective",
	"log":          "prints the run log, one row per item with its sessions and cost; --outcomes prints what came of each shipped item",
	"tools":        "lists every tool name, where the tool it runs comes from, and what it hides",
	"version":      "prints this factory's release",
	"dashboard":    "serves a page of the items, decisions and runs on 127.0.0.1, read fresh on each request",
	"board":        "writes one self-contained HTML page of the factory at a glance (each milestone by name with its items ready, in progress, coming next and blocked; for the owner, spend by day, the queue, merges, decisions) to --out or stdout, read offline",
	"journeys":     "lists the product's journeys with their personas and expectations, and the walks a study would run",
	"study-design": "runs one session that writes the product's personas and journeys onto a dated branch for the owner to merge",
	"walk":         "runs one session that walks one journey as one persona on a staged product and records what it saw",
	"study":        "walks the product's journeys as their personas, then one session writes the study's report; --analyze reports on a day's walks",
	"decisions":    "lists the decisions the owner judge judged in the owner's place, newest first; with none judged, those still proposed; --audit samples them blind for the owner to label, --audit-read reports how often the labels agree",
	"overrule":     "records the owner's own call in place of a decision: a new accepted decision that supersedes it, pushed on a branch of its own",
}

// factoryHelp is factory's own help: the usage, the global flags, and one
// line per command and per built-in tool, each its name, its arguments and
// what it does (T-105). factory with no command prints it as its error.
func factoryHelp() string {
	var b strings.Builder
	b.WriteString("usage: factory [flags] <command> [<arguments>]\n")
	b.WriteString("flags: --repo <dir>, --config <file>, --offline, --fetch, --json, --allow-cmd <command>\n")
	b.WriteString("\ncommands:\n")
	w := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)
	for _, c := range Commands {
		w.Write([]byte("  " + listedUsage(Usages[c]) + "\t" + Summaries[c] + "\n"))
	}
	w.Flush()
	b.WriteString("\nbuilt-in tools (factory <tool> <arguments>; an adapter's tools: or a factory-tool-<name> on the PATH runs in place of the built-in, and factory tools lists them):\n")
	w = tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)
	for _, t := range tools.BuiltIns() {
		w.Write([]byte("  " + listedUsage(tools.Usage(t)) + "\t" + tools.ArgsOf(t).Summary + "\n"))
	}
	w.Flush()
	return strings.TrimRight(b.String(), "\n")
}

// listedUsage is a usage line as factoryHelp lists it: the name and its
// arguments, without "usage: factory " or a closing note in parentheses
// (next's, adopt's), which factory <command> --help still prints.
func listedUsage(usage string) string {
	u := strings.TrimPrefix(usage, "usage: factory ")
	if i := strings.Index(u, " ("); i >= 0 && strings.HasSuffix(u, ")") {
		u = u[:i]
	}
	return u
}
