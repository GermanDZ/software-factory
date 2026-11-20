// Command factory is the software factory's engine: it derives where work
// items stand, briefs sessions, and runs them one step at a time (D-001, D-003).
// Its logic is cli.Run, which takes what main reads from the process (T-064).
//
//	factory [--repo DIR] [--config FILE] [--offline] [--fetch] [--json] status [--all]
//	factory ... state <ID>
//	factory ... next
//	factory ... brief <ID> [--step plan|build|ship]
//	factory ... step <ID> [--step S]     run one step as a claude -p session
//	factory ... run [--max N] [--budget USD]
//	factory ... inception <stakeholder-brief.md>
//	factory ... log [--raw] [--json]     the run log, one row per item; --raw prints it as is
//	factory ... log --outcomes [--json]  each done item's pull request and the fixes after its merge (D-025)
//	factory ... tools [--json]           list the tools, where each comes from, what it hides
//	factory ... <tool> <ID>              run a tool: the adapter's override, a factory-tool-<name> on the path, or the built-in
//	factory ... next-id <PREFIX>         a tool with its own arguments: the next free id for T, BUG, D…
//	factory ... new item|plan|decision <ID> [<title>]   write one from its template into this checkout
//	factory version
package main

import (
	"context"
	"os"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/cli"
	"github.com/GermanDZ/software-factory/internal/release"
)

func main() {
	release.Version = version
	// dir "": the process's own directory, so a relative --repo stays as
	// given, in what factory prints too, and no getcwd can fail.
	os.Exit(cli.Run(context.Background(), os.Args[1:], "", os.Environ(), os.Stdin, os.Stdout, os.Stderr))
}
