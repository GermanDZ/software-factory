// Command factory is the software factory's engine. This first cut only
// reads: it says where work items stand and which one is next (D-001).
//
//	factory [--repo DIR] [--config FILE] [--offline] [--fetch] [--json] status [--all]
//	factory ... state <ID>
//	factory ... next
//	factory ... brief <ID> [--step plan|build|ship]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "factory:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("factory", flag.ContinueOnError)
	repo := fs.String("repo", ".", "the repository to read")
	config := fs.String("config", "", "the adapter (default <repo>/"+adapter.DefaultPath+")")
	offline := fs.Bool("offline", false, "don't ask GitHub for pull requests")
	fetch := fs.Bool("fetch", false, "git fetch before reading")
	asJSON := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("usage: factory [flags] status [--all] | state <ID> | next | brief <ID> [--step S]")
	}
	a, err := adapter.Resolve(*repo, *config)
	if err != nil {
		return err
	}
	if *fetch {
		cmd := exec.Command("git", "fetch", "--quiet", "--prune", "origin")
		cmd.Dir, cmd.Stderr = *repo, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git fetch: %w", err)
		}
	}
	var lookup state.PRLookup
	if !*offline {
		lookup = state.GitHubPR(*repo)
	}
	e, err := state.New(*repo, a, lookup)
	if err != nil {
		return err
	}

	switch rest[0] {
	case "state":
		if len(rest) != 2 {
			return fmt.Errorf("usage: factory state <ID>")
		}
		s, err := e.Of(rest[1])
		if err != nil {
			return err
		}
		return print(*asJSON, []state.State{s})
	case "status":
		// Ready and blocked items are the roadmap's business; status shows
		// what is in flight unless --all.
		all := len(rest) > 1 && rest[1] == "--all"
		list, err := e.All(all)
		if err != nil {
			return err
		}
		if !all {
			kept := list[:0]
			for _, s := range list {
				if s.Branch != "" || s.State == state.NeedsOwner {
					kept = append(kept, s)
				}
			}
			list = kept
		}
		return print(*asJSON, list)
	case "brief":
		bf := flag.NewFlagSet("brief", flag.ContinueOnError)
		step := bf.String("step", "", "the step to brief (default: the item's next)")
		if len(rest) < 2 {
			return fmt.Errorf("usage: factory brief <ID> [--step S]")
		}
		if err := bf.Parse(rest[2:]); err != nil {
			return err
		}
		b, err := brief.Build(e, rest[1], *step)
		if err != nil {
			return err
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(map[string]any{
				"id": rest[1], "step": b.Step.Step, "skill": b.Step.Skill,
				"model": b.Step.Model, "effort": b.Step.Effort,
				"from": b.Step.From, "to": b.Step.To,
				"state": b.State, "brief": b.Text,
			})
		}
		fmt.Print(b.Text)
		return nil
	case "next":
		s, err := e.NextReady()
		if err != nil {
			return err
		}
		if s == nil {
			return fmt.Errorf("no item is ready")
		}
		if *asJSON {
			return print(true, []state.State{*s})
		}
		fmt.Println(s.ID) // bare, for $(factory next)
		return nil
	}
	return fmt.Errorf("unknown command %q", rest[0])
}

func print(asJSON bool, list []state.State) error {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if len(list) == 1 {
			return enc.Encode(list[0])
		}
		return enc.Encode(list)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATE\tNEXT\tBRANCH\tDETAIL")
	for _, s := range list {
		var detail []string
		if len(s.Missing) > 0 {
			detail = append(detail, "unnamed: "+strings.Join(s.Missing, ","))
		}
		if len(s.Waiting) > 0 {
			detail = append(detail, "waits on: "+strings.Join(s.Waiting, ","))
		}
		if s.PR != "" {
			detail = append(detail, s.PR)
		}
		detail = append(detail, s.Notes...)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", s.ID, s.State, s.Next, s.Branch, strings.Join(detail, "; "))
	}
	return w.Flush()
}
