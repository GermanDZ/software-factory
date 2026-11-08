// Command factory is the software factory's engine: it derives where work
// items stand, briefs sessions, and runs them one step at a time (D-001, D-003).
//
//	factory [--repo DIR] [--config FILE] [--offline] [--fetch] [--json] status [--all]
//	factory ... state <ID>
//	factory ... next
//	factory ... brief <ID> [--step plan|build|ship]
//	factory ... step <ID> [--step S]     run one step as a claude -p session
//	factory ... run [--max N] [--budget USD]
//	factory ... inception <stakeholder-brief.md>
//	factory ... log [--raw] [--json]     the run log, one row per item; --raw prints it as is
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/runner"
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
	var allowCmds multi
	fs.Var(&allowCmds, "allow-cmd", "a command adapters may allow beyond the safe list (repeatable; operator only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("usage: factory [flags] status [--all] | state <ID> | next | brief <ID> [--step S] | step <ID> [--step S] | run [--max N] [--budget USD] | inception <brief.md> | log [--raw] [--json]")
	}
	r := &runner.Runner{Root: *repo, PluginDir: pluginDir(), Out: os.Stderr, AllowCommands: allowCmds}
	if rest[0] == "inception" {
		if len(rest) != 2 {
			return fmt.Errorf("usage: factory inception <stakeholder-brief.md>")
		}
		return r.Inception(rest[1])
	}
	if rest[0] == "log" {
		return logCmd(r, *asJSON, rest[1:])
	}
	a, err := loadAdapter(*repo, *config)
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

	r.Engine = func() (*state.Engine, error) {
		a, err := loadAdapter(*repo, *config)
		if err != nil {
			return nil, err
		}
		return state.New(*repo, a, lookup)
	}

	switch rest[0] {
	case "step":
		sf := flag.NewFlagSet("step", flag.ContinueOnError)
		step := sf.String("step", "", "the step to run (default: the item's next)")
		if len(rest) < 2 {
			return fmt.Errorf("usage: factory step <ID> [--step S]")
		}
		if err := sf.Parse(rest[2:]); err != nil {
			return err
		}
		res, err := r.Step(rest[1], *step)
		if err != nil {
			return err
		}
		return report([]runner.Result{*res})
	case "run":
		rf := flag.NewFlagSet("run", flag.ContinueOnError)
		max := rf.Int("max", 20, "the most steps to run")
		budget := rf.Float64("budget", 0, "stop once this many USD are spent (0: no limit)")
		if err := rf.Parse(rest[1:]); err != nil {
			return err
		}
		res, err := r.Run(*max, *budget)
		if rerr := report(res); err == nil {
			err = rerr
		}
		return err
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

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// loadAdapter: the --config file, else the adapter as the base holds it
// (so an item that changes it takes effect when it merges), else the file in
// the checkout.
func loadAdapter(repo, config string) (*adapter.Adapter, error) {
	if config != "" {
		return adapter.Load(config)
	}
	cmd := exec.Command("git", "show", "origin/main:"+adapter.DefaultPath)
	cmd.Dir = repo
	if b, err := cmd.Output(); err == nil {
		return adapter.Parse(b, "origin/main:"+adapter.DefaultPath)
	}
	return adapter.Resolve(repo, "")
}

// pluginDir is the factory checkout the binary was built in (bin/factory),
// so each session loads the same skills and agents.
func pluginDir() string {
	if d := os.Getenv("FACTORY_PLUGIN_DIR"); d != "" {
		return d
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	exe, _ = filepath.EvalSymlinks(exe)
	root := filepath.Dir(filepath.Dir(exe))
	if _, err := os.Stat(filepath.Join(root, ".claude-plugin", "plugin.json")); err == nil {
		return root
	}
	return ""
}

func report(list []runner.Result) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTEP\tFROM\tTO\tRESULT\tATTEMPTS\tCOST")
	total := 0.0
	for _, r := range list {
		out := "stuck"
		if r.Advanced {
			out = "advanced"
		}
		total += r.CostUSD
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t$%.2f\n", r.Item, r.Step, r.From, r.To, out, r.Attempts, r.CostUSD)
	}
	fmt.Fprintf(w, "\t\t\t\t\ttotal\t$%.2f\n", total)
	return w.Flush()
}

// logCmd reports the run log, one row per item and a totals line (D-013);
// --raw prints the file as it is. It reads nothing but the log.
// logCmd prints the run log report (D-013). asJSON is the global --json,
// parsed before the command; log's own --json is the same flag.
func logCmd(r *runner.Runner, asJSON bool, args []string) error {
	const usage = "usage: factory log [--raw] [--json]"
	lf := flag.NewFlagSet("log", flag.ContinueOnError)
	raw := lf.Bool("raw", false, "print the run log's JSON lines unchanged")
	lf.BoolVar(&asJSON, "json", asJSON, "print the rows as a JSON array")
	if err := lf.Parse(args); err != nil {
		return err
	}
	if lf.NArg() > 0 || (*raw && asJSON) {
		return errors.New(usage)
	}
	p, err := r.LogPath()
	if err != nil {
		return err
	}
	// A clone that has run no session has no log: that is an empty report.
	var in io.Reader = strings.NewReader("")
	f, err := os.Open(p)
	switch {
	case err == nil:
		defer f.Close()
		in = f
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if *raw {
		_, err := io.Copy(os.Stdout, in)
		return err
	}
	entries, skipped, err := runner.ReadLog(in)
	if err != nil {
		return err
	}
	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "factory: skipped %d unreadable lines in %s\n", skipped, p)
	}
	rows := runner.Report(entries)
	if asJSON {
		if rows == nil {
			rows = []runner.Row{}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	}
	return logReport(rows)
}

func logReport(rows []runner.Row) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ITEM\tSTEPS\tFIRST\tRETRIES\tCOST\tSECONDS\tCYCLE")
	for _, r := range rows {
		cycle := "-"
		if r.CycleSeconds != nil {
			cycle = time.Duration(*r.CycleSeconds * float64(time.Second)).Round(time.Minute).String()
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t$%.2f\t%.0f\t%s\n", r.Item, r.Steps, r.First, r.Retries, r.CostUSD, r.Seconds, cycle)
	}
	t := runner.Totals(rows)
	fmt.Fprintf(w, "%s\t%d\t%d/%d\t%d\t$%.2f\t%.0f\t\n", t.Item, t.Steps, t.First, t.Steps, t.Retries, t.CostUSD, t.Seconds)
	return w.Flush()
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
