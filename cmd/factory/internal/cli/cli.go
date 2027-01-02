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
//	factory ... log --outcomes [--json]  each done item's pull request and the fixes after its merge (D-025), then every first-parent commit of the base and how it was verified (T-049)
//	factory ... decisions [--since YYYY-MM-DD] [--json]   the decisions the owner judge judged, newest first (T-092)
//	factory ... decisions [--since D] --audit <n> [--seed <k>] [--out <path>]   a blind sample of them as proposed, and its sheet (T-118)
//	factory ... decisions --audit-read <sheet>   how often the owner's labels agree with the judge's verdicts (T-118)
//	factory ... tools [--json]           list the tools, where each comes from, what it hides
//	factory ... <tool> <ID>              run a tool: the adapter's override, a factory-tool-<name> on the path, or the built-in
//	factory ... next-id <PREFIX>         a tool with its own arguments: the next free id for T, BUG, D…
//	factory ... new item|plan|decision <ID> [<title>]   write one from its template into this checkout
//	factory version
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/dashboard"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/outcome"
	"github.com/GermanDZ/software-factory/internal/release"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// Run is the factory command: main's whole logic, given its arguments
// (without the program's name), the directory relative paths resolve
// against ("": the process's own, as main passes), its environment, stdin, stdout and stderr, and returning the
// exit status main exits with (T-064). It reads no process-wide state:
// cmd/factory's tests call it in-process, many at once (factorytest). ctx
// ends the long-running commands (run, dashboard) when it is cancelled.
func Run(ctx context.Context, args []string, dir string, env []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	p := &proc{ctx: ctx, dir: dir, env: env, stdin: stdin, stdout: stdout, stderr: stderr}
	if err := p.run(args); err != nil && !errors.Is(err, errHelp) {
		fmt.Fprintln(stderr, "factory:", err)
		return 1
	}
	return 0
}

// proc is what one Run was given; every function that prints, reads the
// environment or starts a process is its method.
type proc struct {
	ctx            context.Context
	dir            string
	env            []string
	stdin          io.Reader
	stdout, stderr io.Writer
}

func (p *proc) getenv(key string) string { return environ.Get(p.env, key) }

// abs is path resolved against the directory Run was given, never the
// process's working directory. A dir of "" is the process's own (main's):
// the path stays as given, so the binary prints what it always printed.
func (p *proc) abs(path string) string {
	if p.dir == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(p.dir, path)
}

// absolute is abs made absolute even for main's "" (against the process's
// own directory, as filepath.Abs did here before T-064), for a path handed
// to a child that runs elsewhere: a worktree's root, the plugin's.
func (p *proc) absolute(path string) (string, error) {
	return filepath.Abs(p.abs(path))
}

// Commands are factory's own; they win over any tool of the same name
// (D-012), which factory tools lists as shadowed.
var Commands = []string{"status", "state", "next", "brief", "step", "run", "inception", "adopt", "file", "retro", "log", "tools", "version", "dashboard", "board", "inbox", "journeys", "study-design", "walk", "study", "decisions", "overrule"}

func (p *proc) run(args []string) error {
	fs := flag.NewFlagSet("factory", flag.ContinueOnError)
	repo := fs.String("repo", ".", "the repository to read")
	config := fs.String("config", "", "the adapter (default <repo>/"+adapter.DefaultPath+")")
	offline := fs.Bool("offline", false, "don't ask GitHub for pull requests")
	fetch := fs.Bool("fetch", false, "git fetch before reading")
	asJSON := fs.Bool("json", false, "print JSON")
	var allowCmds multi
	fs.Var(&allowCmds, "allow-cmd", "a command adapters may allow beyond the safe list (repeatable; operator only)")
	if err := p.parseFlags(fs, args); err != nil {
		return err
	}
	rest := fs.Args()
	// Relative paths are the caller's directory's, never the process's.
	*repo = p.abs(*repo)
	if *config != "" {
		*config = p.abs(*config)
	}
	if len(rest) == 0 {
		return errors.New(factoryHelp())
	}
	if len(rest) == 2 && isHelp(rest[1]) {
		// A command's only argument asking for help prints its usage and
		// what it does, and nothing else: no adapter, no engine, no plugin,
		// no session (BUG-014, T-105). Any other text, dashes or not, is the
		// command's. A built-in tool's name, whatever stands in for it,
		// prints the built-in's usage and sentence and runs nothing.
		if _, ok := Usages[rest[0]]; ok && slices.Contains(Commands, rest[0]) {
			fmt.Fprintln(p.stdout, helpText(rest[0]))
			return nil
		}
		if h, ok := tools.Help(rest[0]); ok {
			fmt.Fprintln(p.stdout, h)
			return nil
		}
	}
	if rest[0] == "board" {
		// The board reads offline whatever --offline says: no pull request
		// or thread lookup, as make roadmap reads (T-132, D-191 §3).
		*offline = true
	}
	if rest[0] == "version" {
		fmt.Fprintln(p.stdout, release.String())
		return nil
	}
	// The plugin is looked up only by the commands that start sessions
	// (withPlugin), so the read-only ones work without one.
	r := &runner.Runner{Root: *repo, Out: p.stderr, AllowCommands: allowCmds, Environ: p.env}
	// A step's before: and after: tools resolve as factory <tool> <ID>
	// does, factory's own commands shadowing them (D-047 §1).
	r.Tools = func(a *adapter.Adapter) *tools.Registry { return tools.New(a, p.getenv("PATH"), Commands) }
	if rest[0] == "inception" {
		if len(rest) != 2 {
			return errors.New(Usages["inception"])
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		return r.Inception(p.abs(rest[1]))
	}
	if rest[0] == "adopt" {
		return p.adoptCmd(r, rest[1:], *offline)
	}
	// status --base reads the adapter and the items at a ref the operator
	// names, so its flags are read before the adapter is (T-036, D-080 §6).
	var statusAll bool
	var statusBase string
	if rest[0] == "status" {
		stf := flag.NewFlagSet("status", flag.ContinueOnError)
		stf.BoolVar(&statusAll, "all", false, "every item, not only those in flight")
		stf.StringVar(&statusBase, "base", "", "read the adapter and the items at this remote-tracking ref; lists every item")
		if err := p.parseFlags(stf, rest[1:]); err != nil {
			return err
		}
		if stf.NArg() != 0 {
			return errors.New(Usages["status"])
		}
		if statusBase != "" && *config != "" {
			return errors.New("status --base reads the adapter at the ref; --config cannot go with it\n" + Usages["status"])
		}
	}
	var lo logOpts
	if rest[0] == "log" {
		var err error
		if lo, err = p.parseLog(*asJSON, rest[1:]); err != nil {
			return err
		}
		// Plain log reads no adapter and no engine (D-013 §3); --outcomes
		// reads both, and the forge, below (D-025).
		if !lo.outcomes {
			return p.logCmd(r, lo)
		}
	}
	// Fetch first, so the adapter and a --base ref are read as origin has them.
	if *fetch {
		cmd := environ.Command(p.env, "git", "-c", "core.hooksPath=/dev/null", "fetch", "--quiet", "--prune", "origin")
		cmd.Dir, cmd.Stderr = *repo, p.stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git fetch: %w", err)
		}
	}
	var a *adapter.Adapter
	var err error
	// One refs listing and one git cat-file serve the adapter and the
	// engine (T-086, D-156); the engine owns the reader once built.
	sn := newSnapshot(*repo)
	defer sn.close()
	if statusBase != "" {
		a, err = adapter.AtRef(*repo, statusBase)
	} else {
		a, err = p.loadAdapter(*repo, *config, sn)
	}
	if err != nil {
		return err
	}
	// A key no field reads is a note, not an error: a newer release may
	// read it, and the adapter comes from the base (BUG-038, D-193). Once,
	// here: the runner's later engines reload the same file.
	for _, k := range a.Unknown {
		fmt.Fprintf(p.stderr, "factory: adapter: unknown key %s, not read\n", k)
	}
	if rest[0] == "tools" {
		// Needs only the adapter, not the engine, and writes nothing.
		tf := flag.NewFlagSet("tools", flag.ContinueOnError)
		j := tf.Bool("json", false, "print JSON")
		if err := p.parseFlags(tf, rest[1:]); err != nil {
			return err
		}
		if tf.NArg() != 0 {
			return errors.New(Usages["tools"])
		}
		return p.printTools(*asJSON || *j, tools.New(a, p.getenv("PATH"), Commands).List())
	}
	if rest[0] == "journeys" {
		// Needs the adapter and the base, not the engine, and writes nothing.
		jf := flag.NewFlagSet("journeys", flag.ContinueOnError)
		j := jf.Bool("json", false, "print JSON")
		if err := p.parseFlags(jf, rest[1:]); err != nil {
			return err
		}
		if jf.NArg() != 0 {
			return errors.New(Usages["journeys"])
		}
		return p.journeysCmd(*repo, a, *asJSON || *j)
	}
	r.Engine = func() (*state.Engine, error) {
		// After a tool or a session wrote: a new listing and reader.
		sn := newSnapshot(*repo)
		a, err := p.loadAdapter(*repo, *config, sn)
		if err != nil {
			sn.close()
			return nil, err
		}
		e, err := p.newEngine(*repo, a, *offline, sn)
		if err != nil {
			sn.close()
		}
		return e, err
	}

	if rest[0] == "overrule" {
		// It fetches, then reads its own engine (r.Engine): one read before
		// the fetch would be thrown away.
		return p.overrule(r, *repo, a.Base, rest[1:], *offline)
	}
	e, err := p.newEngine(*repo, a, *offline, sn)
	if err != nil {
		return err
	}
	// Its git cat-file ends with the command, not 2 s later: in-process,
	// no exit ends it (T-064).
	defer e.Close()

	switch rest[0] {
	case "decisions":
		df := flag.NewFlagSet("decisions", flag.ContinueOnError)
		since := df.String("since", "", "only the decisions judged after this date (YYYY-MM-DD)")
		j := df.Bool("json", false, "print JSON")
		audit := df.Int("audit", 0, "sample this many judged decisions, shown as proposed, and write their sheet (T-118)")
		seed := df.Uint64("seed", 0, "with --audit: the seed of the sample (default: one picked and printed)")
		out := df.String("out", "audit-sheet.tsv", "with --audit: the sheet to write; refused when it exists")
		auditRead := df.String("audit-read", "", "a labelled sheet: print how often the owner judge agrees with it")
		if err := p.parseFlags(df, rest[1:]); err != nil {
			return err
		}
		if df.NArg() != 0 {
			return errors.New(Usages["decisions"])
		}
		if *since != "" && state.ParseSince(*since) != nil {
			return fmt.Errorf("--since takes a date YYYY-MM-DD\n%s", Usages["decisions"])
		}
		given := map[string]bool{}
		df.Visit(func(f *flag.Flag) { given[f.Name] = true })
		switch {
		case given["audit"] && given["audit-read"],
			(given["seed"] || given["out"]) && !given["audit"],
			given["audit"] && *audit < 1,
			given["audit-read"] && *auditRead == "",
			(given["audit"] || given["audit-read"]) && (*asJSON || *j),
			given["audit-read"] && given["since"]:
			return errors.New(Usages["decisions"])
		case given["audit"]:
			var k *uint64
			if given["seed"] {
				k = seed
			}
			return p.auditCmd(e, state.OwnerCallsSince(e.OwnerCalls(), *since), *audit, k, p.abs(*out))
		case given["audit-read"]:
			return p.auditReadCmd(e.OwnerCalls(), p.abs(*auditRead))
		}
		return p.decisionsCmd(e, state.OwnerCallsSince(e.OwnerCalls(), *since), *since, *asJSON || *j)
	case "log":
		return p.outcomesCmd(e, p.outcomeForge(a, *repo, *offline), lo.json)
	case "retro":
		if len(rest) != 1 {
			return errors.New(Usages["retro"])
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		rep, err := p.retroReports(r, e, p.outcomeForge(a, *repo, *offline))
		if err != nil {
			return err
		}
		path, err := r.Retro(rep)
		if err != nil {
			return err
		}
		fmt.Fprintln(p.stdout, path)
		return nil
	case "study-design":
		if len(rest) != 1 {
			return errors.New(Usages["study-design"])
		}
		// Before the plugin: with no product: no session starts, whatever
		// is installed (T-078 AC-4).
		if a.Product == nil {
			return runner.ErrNoProduct
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		paths, err := r.StudyDesign()
		if err != nil {
			return err
		}
		for _, path := range paths {
			fmt.Fprintln(p.stdout, path)
		}
		return nil
	case "walk":
		if len(rest) != 3 || strings.TrimSpace(rest[1]) == "" || strings.TrimSpace(rest[2]) == "" {
			return errors.New(Usages["walk"])
		}
		// Before the plugin, as study-design: with no product: no session.
		if a.Product == nil {
			return runner.ErrNoProduct
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		res, err := r.Walk(rest[1], rest[2])
		if err != nil {
			return err
		}
		fmt.Fprintf(p.stdout, "%s\n%s\n", res.Record, res.Data)
		return nil
	case "study":
		sf := flag.NewFlagSet("study", flag.ContinueOnError)
		journey := sf.String("journey", "", "walk only this journey (J-NN)")
		analyze := sf.String("analyze", "", "walk nothing; analyse the walks of this date's branch (YYYY-MM-DD)")
		if err := p.parseFlags(sf, rest[1:]); err != nil {
			return err
		}
		if sf.NArg() != 0 || (*journey != "" && *analyze != "") {
			return errors.New(Usages["study"])
		}
		if *analyze != "" {
			if _, err := time.Parse("2006-01-02", *analyze); err != nil {
				return fmt.Errorf("--analyze takes a date YYYY-MM-DD\n%s", Usages["study"])
			}
		}
		// Before the plugin, as walk: with no product: no session.
		if a.Product == nil {
			return runner.ErrNoProduct
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		// Ctrl-C or a kill ends the study before its next walk (T-080).
		ctx, stop := signal.NotifyContext(p.ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		path, err := r.Study(ctx, runner.StudyOptions{Journey: *journey, Analyze: *analyze})
		if err != nil {
			return err
		}
		fmt.Fprintln(p.stdout, path)
		return nil
	case "step":
		sf := flag.NewFlagSet("step", flag.ContinueOnError)
		step := sf.String("step", "", "the step to run (default: the item's next)")
		if len(rest) < 2 {
			return errors.New(Usages["step"])
		}
		if err := p.parseFlags(sf, rest[2:]); err != nil {
			return err
		}
		if sf.NArg() != 0 {
			return errors.New(Usages["step"])
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		res, err := r.Step(rest[1], *step)
		if res != nil {
			// A step that failed once it started (a before tool, D-047
			// §2, or the read after a paid session) still shows its row,
			// then the error.
			if rerr := p.report([]runner.Result{*res}); err == nil {
				err = rerr
			}
			if err == nil {
				err = res.NotPosted
			}
		}
		return err
	case "file":
		if len(rest) != 2 || strings.TrimSpace(rest[1]) == "" {
			return errors.New(Usages["file"])
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		id, err := r.File(rest[1])
		if err != nil {
			return err
		}
		fmt.Fprintln(p.stdout, id)
		return nil
	case "inbox":
		inf := flag.NewFlagSet("inbox", flag.ContinueOnError)
		max := inf.Int("max", 10, "the most issues to file")
		if err := p.parseFlags(inf, rest[1:]); err != nil {
			return err
		}
		if inf.NArg() != 0 {
			return errors.New(Usages["inbox"])
		}
		if off := e.Adapter.InboxOff(); off != "" {
			fmt.Fprintf(p.stdout, "inbox: off (%s)\n", off)
			return nil
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		lines, err := r.Inbox(*max)
		if err != nil {
			return err
		}
		stuck := 0
		for _, l := range lines {
			fmt.Fprintln(p.stdout, l)
			if l.Stuck() {
				stuck++
			}
		}
		if stuck > 0 {
			return fmt.Errorf("inbox: %d issue(s) stuck", stuck)
		}
		return nil
	case "dashboard":
		df := flag.NewFlagSet("dashboard", flag.ContinueOnError)
		port := df.Int("port", 7733, "the port on 127.0.0.1 (0 picks a free one)")
		if err := p.parseFlags(df, rest[1:]); err != nil {
			return err
		}
		if df.NArg() != 0 {
			return errors.New(Usages["dashboard"])
		}
		if err := p.withPlugin(r); err != nil { // only a new request starts a session
			fmt.Fprintf(p.stderr, "factory: %v; a new request from the page will fail\n", err)
		}
		ctx, stop := signal.NotifyContext(p.ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		d := &dashboard.Server{Engine: r.Engine, Runner: r, Fetch: func() error {
			cmd := environ.Command(p.env, "git", "-c", "core.hooksPath=/dev/null", "fetch", "--quiet", "--prune", "origin")
			cmd.Dir = *repo
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		}}
		return d.Serve(ctx, *port, p.stderr)
	case "board":
		return p.board(r, e, rest[1:])
	case "run":
		rf := flag.NewFlagSet("run", flag.ContinueOnError)
		max := rf.Int("max", 20, "the most steps to run")
		budget := rf.Float64("budget", 0, "stop once this many USD are spent (0: no limit)")
		if err := p.parseFlags(rf, rest[1:]); err != nil {
			return err
		}
		if rf.NArg() != 0 {
			return errors.New(Usages["run"])
		}
		if err := p.withPlugin(r); err != nil {
			return err
		}
		// Ctrl-C or a kill ends the run before any further session: during
		// a wait at once, during a session once it ends (T-032).
		ctx, stop := signal.NotifyContext(p.ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		res, err := r.Run(ctx, *max, *budget)
		if rerr := p.report(res); err == nil {
			err = rerr
		}
		return err
	case "state":
		sf := flag.NewFlagSet("state", flag.ContinueOnError)
		j := sf.Bool("json", false, "print JSON")
		if len(rest) < 2 {
			return errors.New(Usages["state"])
		}
		if err := p.parseFlags(sf, rest[2:]); err != nil {
			return err
		}
		if sf.NArg() != 0 {
			return errors.New(Usages["state"])
		}
		*asJSON = *asJSON || *j
		s, err := e.Of(rest[1])
		if err != nil {
			return err
		}
		e.Explain(&s)
		if err := p.print(*asJSON, e.Adapter.Base, []state.State{s}, nil); err != nil || *asJSON {
			return err
		}
		p.explain(s)
		return nil
	case "status":
		// Ready and blocked items are the roadmap's business; status shows
		// what is in flight, and what waits on the owner (an item that does
		// not parse among them), unless --all.
		// --base lists every item: nothing on an unmerged adopt branch has
		// a branch of its own yet (D-080 §6).
		all := statusAll || statusBase != ""
		// The full list, so the done items All(false) drops can be
		// counted in the left-out line (T-102); dropping them here leaves
		// what All(false) returns.
		p.discussionsNote(e)
		list, err := e.All(true)
		if err != nil {
			return err
		}
		var left []state.State
		if !all {
			// nil when every item is done, as All(false) returned it, so
			// --json prints null there and [] when the filter below keeps
			// nothing of a non-empty list, as before T-102.
			var kept []state.State
			for _, s := range list {
				if s.State == state.Done {
					left = append(left, s)
				} else {
					kept = append(kept, s)
				}
			}
			list = kept
		}
		open := list // the queue is every open item, whatever the filter shows
		if !all {
			open = nil
		}
		est, err := p.estimates(r, e, open)
		if err != nil {
			return err
		}
		if !all {
			kept := list[:0]
			for _, s := range list {
				// Decisions are rows too (T-031): owed, judged or a person's.
				if s.Branch != "" || s.Next == "owner" || slices.Contains([]state.Name{state.Questioned, state.Proposed, state.Judged, state.NeedsPerson, state.NeedsOwner, state.Try, state.ReplyOwed, state.Asked}, s.State) {
					kept = append(kept, s)
				} else {
					left = append(left, s)
				}
			}
			list = kept
		}
		if err := p.print(*asJSON, e.Adapter.Base, list, est); err != nil || *asJSON {
			return err
		}
		if l := leftOutLine(left); l != "" {
			fmt.Fprintf(p.stdout, "\n%s\n", l)
		}
		return nil
	case "brief":
		bf := flag.NewFlagSet("brief", flag.ContinueOnError)
		step := bf.String("step", "", "the step to brief (default: the item's next)")
		if len(rest) < 2 {
			return errors.New(Usages["brief"])
		}
		if err := p.parseFlags(bf, rest[2:]); err != nil {
			return err
		}
		b, err := brief.Build(e, rest[1], *step)
		if err != nil {
			return err
		}
		if *config == "" {
			if n := adapterNote(*repo, a); n != "" {
				b.Notes = append(b.Notes, n)
			}
		}
		// The brief tells a session the runner started that it is in the
		// item's worktree; who runs this command may not be (BUG-059).
		if n := tools.WorktreeNote(e, *repo, b.State, b.Step.Step); n != "" {
			b.Notes = append(b.Notes, n)
		}
		// What the brief left out, for the operator; the brief still
		// prints and the command exits 0 (T-045). Each note names its
		// source (T-048).
		for _, n := range b.Notes {
			fmt.Fprintf(p.stderr, "factory: %s\n", n)
		}
		if *asJSON {
			enc := json.NewEncoder(p.stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(map[string]any{
				"id": rest[1], "step": b.Step.Step, "skill": b.Step.Skill,
				"model": b.Step.Model, "effort": b.Step.Effort,
				// What a judge's verdict records it was judged by (T-039).
				"step_hash": b.Step.Hash, "release": release.String(),
				"from": b.Step.From, "to": b.Step.To,
				"state": b.State, "brief": b.Text,
				"bytes": len(b.Text), "parts": b.Parts, "read_first": b.ReadFirst,
				// The reviewers' words, apart from the engine's notes (T-040).
				"threads": b.State.Threads,
				"notes":   b.Notes,
			})
		}
		fmt.Fprint(p.stdout, b.Text)
		return nil
	case "next":
		if len(rest) != 1 {
			return errors.New(Usages["next"])
		}
		p.discussionsNote(e)
		s, err := e.NextReady()
		if err != nil {
			return err
		}
		if s == nil {
			return fmt.Errorf("no item or decision is ready")
		}
		if *asJSON {
			return p.print(true, e.Adapter.Base, []state.State{*s}, nil)
		}
		if s.State == state.ReplyOwed {
			// The reply's step, not the item's own (T-149).
			fmt.Fprintln(p.stdout, s.ID+" --step discuss")
		} else {
			fmt.Fprintln(p.stdout, s.ID) // bare, for $(factory next)
		}
		// What the id is, on stderr, in status's column order: a reader
		// sees a decision for the owner judge as one (T-103).
		fmt.Fprintf(p.stderr, "%s  %s  %s  %s\n", s.ID, s.State, s.Next, s.Title)
		return nil
	}
	// Any other name is a tool's (D-012); factory's own commands win above.
	reg := tools.New(a, p.getenv("PATH"), Commands)
	// tools.Run checks the arguments against what the tool takes
	// (tools.ArgsOf) and prints its usage on a wrong count.
	if _, ok := reg.Get(rest[0]); ok {
		if len(rest) == 2 && isHelp(rest[1]) {
			// A tool with no built-in of its name: its usage alone, and the
			// tool does not run (T-105).
			fmt.Fprintln(p.stdout, tools.Usage(rest[0]))
			return nil
		}
		return tools.Run(reg, tools.Env{Engine: e, Stdout: p.stdout, Stderr: p.stderr, Environ: p.env, Step: brief.ToolStep, Busy: r.Busy}, rest[0], rest[1:])
	}
	return fmt.Errorf("unknown command %q", rest[0])
}

// Usages are factory's own commands' usage lines, printed on stdout when a
// command's only argument is a help flag (exit 0; helpText adds the
// command's sentence from Summaries, and factory's and adopt's plugin note,
// study-design's studyDesignNote and status's statusNote) and as the error
// of a wrong call (stderr, exit 1). factory's is the error of a wrong global
// flag; factory --help prints factoryHelp.
var Usages = map[string]string{
	"factory":      "usage: factory [flags] <command> [<arguments>] (factory --help lists the commands and tools and says what each does)",
	"version":      "usage: factory version",
	"status":       "usage: factory status [--all] [--base <origin/branch>]",
	"state":        "usage: factory state <ID> [--json]",
	"next":         "usage: factory next (the id on stdout; its state, next step and title on stderr)",
	"brief":        "usage: factory brief <ID> [--step S]",
	"step":         "usage: factory step <ID> [--step S]",
	"run":          "usage: factory run [--max N] [--budget USD]",
	"inception":    "usage: factory inception <stakeholder-brief.md>",
	"adopt":        "usage: factory adopt [--brief] <path to a local clone> (with --offline for a repository not on GitHub)",
	"file":         `usage: factory file "<the idea, bug or chore in a sentence or two>"`,
	"retro":        "usage: factory retro",
	"log":          "usage: factory log [--raw] [--json] | log --outcomes [--json]",
	"tools":        "usage: factory tools [--json]",
	"journeys":     "usage: factory journeys [--json]",
	"study-design": "usage: factory study-design",
	"walk":         "usage: factory walk <journey> <persona>",
	"study":        "usage: factory study [--journey J-NN | --analyze YYYY-MM-DD]",
	"dashboard":    "usage: factory dashboard [--port N]",
	"board":        "usage: factory board [--out <file>]",
	"inbox":        "usage: factory inbox [--max N]",
	"decisions":    "usage: factory decisions [--since YYYY-MM-DD] [--json | --audit <n> [--seed <k>] [--out <path>] | --audit-read <sheet>]",
	"overrule":     `usage: factory overrule <D-n> "<the owner's call>"`,
}

// errHelp is returned once a usage asked for has been printed: main exits 0.
var errHelp = errors.New("help printed")

// parseFlags parses a command's flags quietly. A help flag anywhere among
// them prints the command's usage on stdout and returns errHelp (exit 0); a
// wrong flag is an error carrying the usage, for stderr (BUG-014).
func (p *proc) parseFlags(fs *flag.FlagSet, args []string) error {
	fs.SetOutput(io.Discard)
	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintln(p.stdout, helpText(fs.Name()))
		return errHelp
	case err != nil:
		return fmt.Errorf("%w\n%s", err, Usages[fs.Name()])
	}
	return nil
}

// isHelp: only an argument that is exactly -h, -help or --help asks for
// help; "--help me find tea" is a sentence (BUG-014).
func isHelp(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// loadAdapter: the --config file, else the adapter as the remote holds it
// (adapter.FromBase: origin's default branch, then the base it names), so
// an item that changes it takes effect when it merges, else the file in the
// checkout. The checkout never chooses where the adapter is read from.
func (p *proc) loadAdapter(repo, config string, sn *snapshot) (*adapter.Adapter, error) {
	if config != "" {
		return adapter.Load(config)
	}
	var a *adapter.Adapter
	var err error
	if sn != nil {
		a, err = adapter.FromBaseIn(repo, sn.refs, sn.read)
	} else {
		a, err = adapter.FromBase(repo)
	}
	if errors.Is(err, adapter.ErrNone) {
		return adapter.Resolve(repo, "")
	}
	return a, err
}

// adapterNote says, when the checkout's adapter file differs byte for byte
// from the one a was read from at a remote-tracking ref, which ref was read
// and that the checkout's change is not in the brief (T-100). It is empty
// for an adapter read from a file (--config, or the checkout's when the
// remote holds none), when the checkout has no adapter file, and when the
// checkout's file is the default branch's that named another base. Line
// endings are compared as git stores them: a CRLF checkout is no change.
func adapterNote(repo string, a *adapter.Adapter) string {
	if a.ReadAt == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(repo, adapter.DefaultPath))
	if err != nil {
		return ""
	}
	lf := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	if b = lf(b); bytes.Equal(b, lf(a.Read)) || a.DefaultRead != nil && bytes.Equal(b, lf(a.DefaultRead)) {
		return ""
	}
	return fmt.Sprintf("adapter: read at %s; the working copy's %s differs from it, and that change is not in this brief until it is pushed and merged",
		adapter.Short(a.ReadAt), adapter.DefaultPath)
}

// withPlugin gives the runner the plugin every session loads, or fails
// before any worktree is made or session started (pluginDir, D-014).
func (p *proc) withPlugin(r *runner.Runner) error {
	d, err := p.pluginDir()
	if err != nil {
		return err
	}
	r.PluginDir = d
	fmt.Fprintf(p.stderr, "factory: plugin %s\n", d)
	return nil
}

func (p *proc) report(list []runner.Result) error {
	w := tabwriter.NewWriter(p.stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTEP\tFROM\tTO\tRESULT\tATTEMPTS\tCOST")
	total := 0.0
	for _, r := range list {
		out := "stuck"
		switch {
		case r.SentBack:
			out = "sent back"
		case r.Advanced:
			out = "advanced"
		}
		total += r.CostUSD
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t$%.2f\n", r.Item, r.Step, r.From, r.To, out, r.Attempts, r.CostUSD)
	}
	fmt.Fprintf(w, "\t\t\t\t\ttotal\t$%.2f\n", total)
	return w.Flush()
}

// logOpts are log's flags. asJSON is the global --json, parsed before the
// command; log's own --json is the same flag.
type logOpts struct{ raw, json, outcomes bool }

func (p *proc) parseLog(asJSON bool, args []string) (logOpts, error) {
	usage := Usages["log"]
	o := logOpts{json: asJSON}
	lf := flag.NewFlagSet("log", flag.ContinueOnError)
	lf.BoolVar(&o.raw, "raw", false, "print the run log's JSON lines unchanged")
	lf.BoolVar(&o.json, "json", asJSON, "print the rows as a JSON array")
	lf.BoolVar(&o.outcomes, "outcomes", false, "each done item's pull request and the fixes after its merge")
	if err := p.parseFlags(lf, args); err != nil {
		return o, err
	}
	if lf.NArg() > 0 || (o.raw && o.json) || (o.outcomes && o.raw) {
		return o, errors.New(usage)
	}
	return o, nil
}

// logCmd prints the run log report (D-013).
func (p *proc) logCmd(r *runner.Runner, o logOpts) error {
	if o.raw {
		in, _, closeLog, err := openLog(r)
		if err != nil {
			return err
		}
		defer closeLog()
		_, err = io.Copy(p.stdout, in)
		return err
	}
	rows, waited, err := p.logRows(r)
	if err != nil {
		return err
	}
	if o.json {
		enc := json.NewEncoder(p.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	}
	return p.logReport(p.stdout, rows, waited)
}

// openLog opens the run log; a clone that has run no session has no log,
// which reads as an empty one.
func openLog(r *runner.Runner) (in io.Reader, path string, closeLog func(), err error) {
	p, err := r.LogPath()
	if err != nil {
		return nil, "", nil, err
	}
	f, err := os.Open(p)
	switch {
	case err == nil:
		return f, p, func() { f.Close() }, nil
	case errors.Is(err, fs.ErrNotExist):
		return strings.NewReader(""), p, func() {}, nil
	}
	return nil, "", nil, err
}

// logRows reads the run log into the report's rows, one per item, noting
// on stderr the lines it could not read.
// The wait lines factory run wrote form no row; their time is waited.
func (p *proc) logRows(r *runner.Runner) ([]runner.Row, runner.WaitTotals, error) {
	in, lp, closeLog, err := openLog(r)
	if err != nil {
		return nil, runner.WaitTotals{}, err
	}
	defer closeLog()
	entries, skipped, err := runner.ReadLog(in)
	if err != nil {
		return nil, runner.WaitTotals{}, err
	}
	if skipped > 0 {
		fmt.Fprintf(p.stderr, "factory: skipped %d unreadable lines in %s\n", skipped, lp)
	}
	return runner.Report(entries), runner.Waited(entries), nil
}

// logReport prints the run log report's table to out, as factory log does.
// Under the table, the time factory run waited, apart from the sessions'
// seconds, when it waited at all (T-032, D-060).
func (p *proc) logReport(out io.Writer, rows []runner.Row, waited runner.WaitTotals) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ITEM\tSTEPS\tFIRST\tRETRIES\tREFUSED\tCOST\tIN\tCACHED\tOUT\tSECONDS\tCYCLE")
	partial := false
	for _, r := range rows {
		cycle := "-"
		if r.CycleSeconds != nil {
			cycle = time.Duration(*r.CycleSeconds * float64(time.Second)).Round(time.Minute).String()
		}
		partial = partial || (r.Tokens != nil && r.Untokened > 0)
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t$%.2f\t%s\t%.0f\t%s\n", r.Item, r.Steps, r.First, r.Retries, r.Refused, r.CostUSD, tokenCols(r), r.Seconds, cycle)
	}
	t := runner.Totals(rows)
	fmt.Fprintf(w, "%s\t%d\t%d/%d\t%d\t%d\t$%.2f\t%s\t%.0f\t\n", t.Item, t.Steps, t.First, t.Steps, t.Retries, t.Refused, t.CostUSD, tokenCols(t), t.Seconds)
	if err := w.Flush(); err != nil {
		return err
	}
	if partial {
		fmt.Fprintln(out, "* the sum leaves out sessions logged before tokens were recorded, or that reported none")
	}
	if waited.Waits > 0 {
		d := func(s float64) string { return time.Duration(s * float64(time.Second)).Round(time.Second).String() }
		paused := ""
		if p := waited.ByReason[runner.WaitPaused]; p > 0 { // only a paused run says it (T-033)
			paused = ", paused " + d(p)
		}
		if m := waited.ByReason[runner.WaitMerge]; m > 0 {
			paused += ", merge " + d(m)
		}
		fmt.Fprintf(out, "waited %s (budget %s, refused %s, usage %s%s)\n", d(waited.Seconds),
			d(waited.ByReason[runner.WaitBudget]), d(waited.ByReason[runner.WaitRefused]), d(waited.ByReason[runner.WaitUsage]), paused)
	}
	return nil
}

// tokenCols is a row's IN (input and cache creation: what the model read
// uncached), CACHED and OUT, in thousands; dashes when no entry has tokens
// and a trailing * when some do not (D-026 §4).
func tokenCols(r runner.Row) string {
	if r.Tokens == nil {
		return "-\t-\t-"
	}
	mark := ""
	if r.Untokened > 0 {
		mark = "*"
	}
	k := func(n int64) string { return fmt.Sprintf("%.1fk%s", float64(n)/1000, mark) }
	return k(r.Tokens.Input+r.Tokens.CacheCreation) + "\t" + k(r.Tokens.CacheRead) + "\t" + k(r.Tokens.Output)
}

// outcomesCmd prints each done item's pull request and the fixes after its
// merge (D-025), then every first-parent commit of the base, how it was
// verified and the rework of each way (T-049, D-125). A forge that fails is a note and dashes, never an error:
// the half read from git is still worth printing.
func (p *proc) outcomesCmd(e *state.Engine, forge outcome.Forge, asJSON bool) error {
	rows, err := p.outcomeRows(e, forge, p.stderr)
	if err != nil {
		return err
	}
	merges, err := outcome.Merges(e)
	if err != nil {
		return err
	}
	// A study report that cannot be read is a note, as a forge that fails
	// is: the rest is still worth printing.
	studies, strays, err := outcome.Studies(e, rows)
	if err != nil {
		fmt.Fprintf(p.stderr, "factory: study reports not read: %v\n", err)
	}
	origins := outcome.CountOrigins(rows, e.BaseItems)
	if asJSON {
		enc := json.NewEncoder(p.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Rows           []outcome.Row           `json:"rows"`
			Totals         outcome.Totals          `json:"totals"`
			Note           string                  `json:"note"`
			Merges         []outcome.Merge         `json:"merges"`
			VerifiedTotals []outcome.VerifiedTotal `json:"verified_totals"`
			Observed       []outcome.Observed      `json:"observed"`
			Studies        []outcome.Study         `json:"studies,omitempty"`
			StrayFindings  []outcome.Stray         `json:"stray_findings,omitempty"`
			Origins        outcome.Origins         `json:"origins"`
		}{rows, outcome.Sum(rows), outcome.Note, merges, outcome.SumVerified(merges), outcome.ObservedRows(e, rows), studies, strays, origins})
	}
	return p.outcomesReport(p.stdout, rows, merges, outcome.ObservedRows(e, rows), studies, strays, origins)
}

// outcomeRows reads every done item's outcome, with the forge's merged pull
// requests when there is a forge; a forge that fails is a line on note.
func (p *proc) outcomeRows(e *state.Engine, forge outcome.Forge, note io.Writer) ([]outcome.Row, error) {
	var merged []outcome.PR
	if forge != nil {
		prs, err := forge()
		if err != nil {
			fmt.Fprintf(note, "factory: pull requests not read: %v\n", err)
		}
		merged = prs
	}
	return outcome.Rows(e, merged)
}

// outcomesReport prints the outcomes table and its totals to out, as
// factory log --outcomes does. Its last line is where the rows' items came
// from, after the study section (T-131).
func (p *proc) outcomesReport(out io.Writer, rows []outcome.Row, merges []outcome.Merge, observed []outcome.Observed, studies []outcome.Study, strays []outcome.Stray, origins outcome.Origins) error {
	totals := outcome.Sum(rows)
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ITEM\tPR\tHOURS\tAFTER\tWORK\tTESTS\tREWORKED")
	for _, r := range rows {
		pr, hours, after, work, tests, rw := "-", "-", "-", "-", "-", "-"
		if r.TestsPassed {
			tests = "pass"
		}
		if r.PR != nil {
			pr = fmt.Sprintf("#%d", *r.PR)
		}
		if r.Hours != nil {
			hours = fmt.Sprintf("%.1f", *r.Hours)
		}
		if r.After != nil {
			after = fmt.Sprintf("%d", *r.After)
		}
		if r.Work != nil {
			work = fmt.Sprintf("%d", *r.Work)
		}
		if len(r.Reworked) > 0 {
			f := r.Reworked[0]
			rw = f.SHA[:7] + " " + f.Subject
			if n := len(r.Reworked) - 1; n > 0 {
				rw += fmt.Sprintf(" (+%d more)", n)
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.ID, pr, hours, after, work, tests, rw)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	mao := "-"
	if totals.MergedAsOpened != nil {
		mao = splitLine(*totals.MergedAsOpened)
	}
	fmt.Fprintln(out, "merged as opened  "+mao)
	fmt.Fprintln(out, "reworked  "+splitLine(totals.Reworked))
	fmt.Fprintln(out, outcome.Note)
	// Under D-025's block, unchanged, every first-parent commit of the
	// base and how it was verified (T-049).
	fmt.Fprintln(out)
	w = tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "MERGE\tITEM\tVERIFIED")
	for _, m := range merges {
		item := "-"
		if m.Item != nil {
			item = *m.Item
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", m.SHA[:7], item, outcome.Value(m))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(out)
	for _, v := range outcome.SumVerified(merges) {
		line := fmt.Sprintf("%s: %d merges, %d reworked", v.Value, v.Merges, v.Reworked)
		if v.Value == "none" {
			line += " " + outcome.NoItemNote
		}
		fmt.Fprintln(out, line)
	}
	// Each judge the adapter at a merge observed, and how its verdicts
	// held (T-050, D-126 §6).
	if len(observed) > 0 {
		fmt.Fprintln(out)
	}
	for _, o := range observed {
		fmt.Fprintf(out, "observed %s: failed %d (%d reworked), passed %d (%d reworked)\n", o.Judge, o.Failed, o.FailedReworked, o.Passed, o.PassedReworked)
	}
	if err := studiesReport(out, studies, strays); err != nil {
		return err
	}
	fmt.Fprintln(out)
	_, err := fmt.Fprintf(out, "origins: %d issue, %d finding, %d neither\n", origins.Issue, origins.Finding, origins.Neither)
	return err
}

// studiesReport prints, for each study report on the base, what became of
// its findings, then each item whose finding counts for no study (T-081);
// nothing at all with no report, so the output is what it was.
func studiesReport(out io.Writer, studies []outcome.Study, strays []outcome.Stray) error {
	if len(studies) == 0 {
		return nil
	}
	fmt.Fprintln(out)
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "STUDY\tFINDINGS\tTAKEN\tDECLINED\tNEITHER\tITEMS\tDONE\tPARKED\tREWORKED")
	for _, s := range studies {
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", s.Date, s.Findings, s.Taken, s.Declined, s.Neither, s.Items, s.Done, s.Parked, s.Reworked)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	for _, s := range strays {
		fmt.Fprintf(out, "finding %s: %s %s\n", s.Finding, s.Item, s.Reason)
	}
	return nil
}

// leftOutLine counts, by state, the items status left out without --all
// and names the command that shows them (T-102): ready first, what the
// owner looks for next, then the others in state.Names' order. Decision
// rows are never left out, so only items are counted; a state with none
// left out is not named, and nothing left out is the empty string.
func leftOutLine(left []state.State) string {
	n := map[state.Name]int{}
	for _, s := range left {
		n[s.State]++
	}
	var parts []string
	for _, name := range append([]state.Name{state.Ready}, state.Names()...) {
		if c := n[name]; c > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c, name))
			n[name] = 0 // ready is named once
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "left out: " + strings.Join(parts, ", ") + "; factory status --all shows them"
}

// splitLine is "n/m  (tests passed n/m, not passed n/m)".
func splitLine(s outcome.Split) string {
	c := func(c outcome.Count) string { return fmt.Sprintf("%d/%d", c.N, c.Of) }
	return fmt.Sprintf("%s  (tests passed %s, not passed %s)", c(s.All), c(s.TestsPassed), c(s.NotPassed))
}

func (p *proc) printTools(asJSON bool, list []tools.Listed) error {
	if asJSON {
		enc := json.NewEncoder(p.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(list)
	}
	w := tabwriter.NewWriter(p.stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSOURCE\tRUNS\tNOTE")
	for _, l := range list {
		runs := l.Runs
		if runs == "" {
			runs = "-"
		}
		var note []string
		if len(l.Overrides) > 0 {
			hid := make([]string, len(l.Overrides))
			for i, s := range l.Overrides {
				hid[i] = string(s)
			}
			note = append(note, "overrides "+strings.Join(hid, ", "))
		}
		if l.ShadowedBy != "" {
			note = append(note, "shadowed by "+l.ShadowedBy+", never runs")
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", l.Name, l.Source, runs, strings.Join(note, "; "))
	}
	return w.Flush()
}

// estimates are status's estimated cost and due date per open item, from
// this clone's run log, the queue's order and the adapter's budgets
// (T-032, D-062); an empty map with no run log, so every one reads "-".
// The run log is read, never written, and no state is derived from it.
// open is every open item, or nil to read them.
func (p *proc) estimates(r *runner.Runner, e *state.Engine, open []state.State) (map[string]*runner.ItemEstimate, error) {
	entries, err := r.ReadLogFile()
	if err != nil {
		return map[string]*runner.ItemEstimate{}, err
	}
	return runner.StatusEstimates(entries, e, open, time.Now())
}

// explain prints, after factory state's row, what Engine.Explain filled:
// a decision's title line, then each part under its heading line, its
// text two spaces in (T-096).
func (p *proc) explain(s state.State) {
	if s.Decision != "" && s.Title != "" {
		fmt.Fprintf(p.stdout, "\n%s — %s\n", s.ID, s.Title)
	} else if s.Decision != "" {
		fmt.Fprintf(p.stdout, "\n%s\n", s.ID)
	} else if s.OwnerQuestions != "" {
		fmt.Fprintln(p.stdout)
	}
	for _, part := range []struct{ head, text string }{
		{"owner questions:", s.OwnerQuestions},
		{"decision:", s.Decision},
		{"decided by:", s.DecidedBy},
	} {
		if part.text == "" {
			continue
		}
		fmt.Fprintln(p.stdout, part.head)
		for _, l := range strings.Split(part.text, "\n") {
			fmt.Fprintln(p.stdout, strings.TrimRight("  "+l, " \t"))
		}
	}
}

// rowEstimate is a row's estimate: its id's, but for a discussion's row,
// which shares its item's id and has none (T-149).
func rowEstimate(est map[string]*runner.ItemEstimate, s state.State) *runner.ItemEstimate {
	if state.IsDiscussion(s) {
		return nil
	}
	return est[s.ID]
}

// discussionsNote says on stderr that the adapter's discussions were not
// read, and why, so a list without their rows is not taken for none.
func (p *proc) discussionsNote(e *state.Engine) {
	if _, err := e.Discussions(); err != nil {
		fmt.Fprintf(p.stderr, "factory: discussions not read (%v)\n", err)
	}
}

// print prints the states, as a table or JSON. est, when not nil, adds
// each row's estimate: COST and DUE columns, and an estimate in --json
// (status, T-032).
func (p *proc) print(asJSON bool, base string, list []state.State, est map[string]*runner.ItemEstimate) error {
	if asJSON {
		enc := json.NewEncoder(p.stdout)
		enc.SetIndent("", "  ")
		if est != nil && len(list) > 0 {
			rows := make([]runner.StatusRow, len(list))
			for i, s := range list {
				rows[i] = runner.StatusRow{State: s, Estimate: rowEstimate(est, s)}
			}
			if len(rows) == 1 {
				return enc.Encode(rows[0])
			}
			return enc.Encode(rows)
		}
		if len(list) == 1 {
			return enc.Encode(list[0])
		}
		return enc.Encode(list)
	}
	w := tabwriter.NewWriter(p.stdout, 0, 4, 2, ' ', 0)
	if est != nil {
		fmt.Fprintln(w, "ID\tSTATE\tNEXT\tBRANCH\tCOST\tDUE\tDETAIL")
	} else {
		fmt.Fprintln(w, "ID\tSTATE\tNEXT\tBRANCH\tDETAIL")
	}
	for _, s := range list {
		cols := ""
		var detail []string
		if est != nil {
			cols = "-\t-\t"
			if x := rowEstimate(est, s); x != nil {
				cols = fmt.Sprintf("$%.2f\t%s\t", x.CostUSD, x.Due.Local().Format("2006-01-02T15:04"))
				if len(x.AllKinds) > 0 {
					detail = append(detail, "estimate from all kinds: "+strings.Join(x.AllKinds, ","))
				}
			}
		}
		if s.WaitingSince != nil {
			detail = append(detail, "waiting: "+state.Age(*s.WaitingSince, time.Now()))
		}
		if s.Issue > 0 {
			detail = append(detail, fmt.Sprintf("issue #%d", s.Issue))
		}
		if s.Criterion != "" {
			detail = append(detail, "try: "+s.Criterion)
		}
		if r := state.FirstLine(s.Recommendation); r != "" {
			detail = append(detail, "pick: "+r)
		}
		if b := state.FirstLine(s.Blocked); b != "" {
			detail = append(detail, "blocks: "+b)
		}
		if len(s.Missing) > 0 {
			detail = append(detail, "unnamed: "+strings.Join(s.Missing, ","))
		}
		if len(s.Waiting) > 0 {
			detail = append(detail, "waits on: "+strings.Join(s.Waiting, ","))
		}
		if s.PR != "" {
			detail = append(detail, s.PR)
		}
		if s.GateBehind > 0 {
			unit := "commits"
			if s.GateBehind == 1 {
				unit = "commit"
			}
			detail = append(detail, fmt.Sprintf("gate ran %d %s behind %s", s.GateBehind, unit, adapter.Short(base)))
		}
		detail = append(detail, s.Notes...)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s%s\n", s.ID, s.State, s.Next, s.Branch, cols, strings.Join(detail, "; "))
	}
	return w.Flush()
}

// newEngine reads the repository with the forge's lookups: the pull
// request of each branch unless offline or the forge is none, which has
// no pull requests to ask about (BUG-028), and the review threads of an
// open one only online with forge github (T-023).
func (p *proc) newEngine(repo string, a *adapter.Adapter, offline bool, sn *snapshot) (*state.Engine, error) {
	var lookup state.PRLookup
	var list state.PRList
	if !offline && a.Forge != "none" {
		// Every branch's pull request from one listing, a branch it
		// misses asked on its own (T-122).
		lookup = state.GitHubPR(repo, p.env)
		list = state.GitHubPRs(repo, p.env)
	}
	var e *state.Engine
	var err error
	if sn != nil {
		e, err = state.NewIn(repo, a, lookup, list, sn.refs, sn.cat)
	} else {
		e, err = state.NewListed(repo, a, lookup, list)
	}
	if err != nil {
		return nil, err
	}
	if !offline && a.Forge == "github" {
		e.LookupThreads = state.GitHubThreads(repo, p.env)
		if a.DiscussionsOff() == "" {
			e.LookupDiscussions = state.GitHubDiscussions(repo, p.env)
		}
	}
	return e, nil
}

// snapshot is one command's refs listing and git cat-file, read before
// the adapter and handed to the engine (T-086, D-156). nil when the listing
// fails: the adapter and the engine then read git as before.
type snapshot struct {
	refs *adapter.Refs
	cat  *gitcat.Reader
}

func newSnapshot(repo string) *snapshot {
	refs, err := adapter.ListRefs(repo)
	if err != nil {
		return nil
	}
	return &snapshot{refs: refs, cat: gitcat.New(repo)}
}

// read is adapter.ReadFunc over the snapshot's cat-file.
func (s *snapshot) read(name string) ([]byte, string, bool, error) {
	obj, ok, err := s.cat.Read(name)
	return obj.Body, obj.Type, ok, err
}

// close ends the reader when no engine took it; an engine's Close ends it
// too, and a second Close does nothing.
func (s *snapshot) close() {
	if s != nil {
		s.cat.Close()
	}
}

// outcomeForge is where log --outcomes and retro read merged pull requests:
// GitHub, unless offline or the adapter's forge is another.
func (p *proc) outcomeForge(a *adapter.Adapter, repo string, offline bool) outcome.Forge {
	if !offline && a.Forge == "github" {
		return outcome.GitHub(repo, p.env)
	}
	return nil
}

// retroReports renders factory log and factory log --outcomes as they
// print, for the retrospective's prompt (D-050 §6). A forge that fails is
// a note in the outcomes text, so the session knows the half it lacks.
func (p *proc) retroReports(r *runner.Runner, e *state.Engine, forge outcome.Forge) (runner.Reports, error) {
	var rep runner.Reports
	logs, waited, err := p.logRows(r)
	if err != nil {
		return rep, err
	}
	var lb, ob strings.Builder
	if err := p.logReport(&lb, logs, waited); err != nil {
		return rep, err
	}
	outs, err := p.outcomeRows(e, forge, &ob)
	if err != nil {
		return rep, err
	}
	merges, err := outcome.Merges(e)
	if err != nil {
		return rep, err
	}
	studies, strays, err := outcome.Studies(e, outs)
	if err != nil {
		fmt.Fprintf(&ob, "factory: study reports not read: %v\n", err)
	}
	if err := p.outcomesReport(&ob, outs, merges, outcome.ObservedRows(e, outs), studies, strays, outcome.CountOrigins(outs, e.BaseItems)); err != nil {
		return rep, err
	}
	return runner.Reports{Log: lb.String(), LogRows: len(logs), Outcomes: ob.String(), OutcomeRows: len(outs)}, nil
}

// adoptCmd is factory adopt [--brief] <repo>: --brief prints the session's
// prompt and starts nothing, needing no plugin; otherwise the plugin, one
// session in a worktree of repo, and the branch and pull request on stdout
// (T-036, D-080).
func (p *proc) adoptCmd(r *runner.Runner, args []string, offline bool) error {
	af := flag.NewFlagSet("adopt", flag.ContinueOnError)
	only := af.Bool("brief", false, "print the adopt step's brief and start no session")
	if err := p.parseFlags(af, args); err != nil {
		return err
	}
	if af.NArg() != 1 || strings.TrimSpace(af.Arg(0)) == "" {
		return errors.New(Usages["adopt"])
	}
	// Absolute: the worktree is placed from it, and git and the session
	// would otherwise resolve a relative one from different directories.
	root, err := p.absolute(af.Arg(0))
	if err != nil {
		return err
	}
	r.Root = root
	if *only {
		_, text, err := runner.AdoptBrief(r.Root)
		if err != nil {
			return err
		}
		fmt.Fprint(p.stdout, text)
		return nil
	}
	if err := p.withPlugin(r); err != nil {
		return err
	}
	res, err := r.Adopt(runner.AdoptOptions{Offline: offline})
	if err != nil {
		return err
	}
	fmt.Fprintf(p.stdout, "branch %s\n", res.Branch)
	if res.PR != "" {
		fmt.Fprintf(p.stdout, "pull request %s\n", res.PR)
	}
	return nil
}

// decisionsCmd prints the owner judge's calls on decisions, one line each:
// id, date (- when undated), verdict, title; or a JSON array (T-092). With
// no call to print it says so (after since, when given), then names each
// decision still proposed: id, proposed, title (BUG-029). JSON stays a
// bare list.
func (p *proc) decisionsCmd(e *state.Engine, calls []state.OwnerCall, since string, asJSON bool) error {
	if asJSON {
		if calls == nil {
			calls = []state.OwnerCall{}
		}
		return json.NewEncoder(p.stdout).Encode(calls)
	}
	w := tabwriter.NewWriter(p.stdout, 0, 4, 2, ' ', 0)
	if len(calls) == 0 {
		line := "no decision judged in the owner's place"
		if since != "" {
			line += " after " + since
		}
		fmt.Fprintln(p.stdout, line)
		for _, d := range e.ProposedDecisions() {
			fmt.Fprintf(w, "%s\t%s\t%s\n", d.ID, state.Proposed, d.Title)
		}
		return w.Flush()
	}
	for _, c := range calls {
		d := c.Date
		if d == "" {
			d = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", c.ID, d, c.Verdict, c.Title)
	}
	return w.Flush()
}

// board writes factory board's page (T-132, D-191) to --out or stdout: one
// read of the engine and the run log, offline, no usage command, no
// server, nothing written but the page.
func (p *proc) board(r *runner.Runner, e *state.Engine, args []string) error {
	bf := flag.NewFlagSet("board", flag.ContinueOnError)
	out := bf.String("out", "", "the file to write (default: stdout)")
	if err := p.parseFlags(bf, args); err != nil {
		return err
	}
	if bf.NArg() != 0 {
		return errors.New(Usages["board"])
	}
	entries, err := r.ReadLogFile()
	b, berr := dashboard.ReadBoard(e, entries, time.Now(), time.Local)
	if berr != nil {
		return berr
	}
	if err != nil {
		b.Notes = append(b.Notes, "run log not read: "+err.Error())
	}
	if *out == "" {
		return b.Write(p.stdout)
	}
	var buf bytes.Buffer
	if err := b.Write(&buf); err != nil {
		return err
	}
	return os.WriteFile(p.abs(*out), buf.Bytes(), 0o644)
}
