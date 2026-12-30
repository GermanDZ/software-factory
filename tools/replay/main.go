// Command replay is make bench B=replay's tool (T-128): it re-runs merged
// items of a repository from their merges' first parents, through the
// factory binary under test, and scores each result with checks of the
// item's criteria (T-148) and the tests of later bug fixes that changed the
// lines its merge wrote (replaycase). With -reference it scores each merge
// itself, with no session; with -arms, each case runs once more per arm (an
// overlay of a step's model or text, as make judge-eval's arms, T-071). It
// exits 0 once report.json is written (as D-032). With -try it starts no
// session and scores no run: it tries the checks themselves (try.go).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/tools/internal/scratch"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

const usage = "usage: replay -cases <cases.yml> -out <dir> -factory <bin> [-module dir] [-budget usd] [-max steps] [-arms a,b] [-case ID] [-reference | -try]"

func main() {
	os.Exit(replay(os.Args[1:], nil, os.Stdout, os.Stderr))
}

// errUsage marks an error that is the usage's.
var errUsage = errors.New("usage")

// replay runs the tool with env as its children's environment (nil: the
// process's) and returns the exit status.
func replay(args []string, env []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	fs.SetOutput(stderr)
	casesFlag := fs.String("cases", "", "the cases file (benchmarks/replay/cases.yml)")
	outFlag := fs.String("out", "", "the output directory, outside the checkout and empty")
	factory := fs.String("factory", "", "the factory binary under test")
	module := fs.String("module", ".", "this repository's checkout: self, and the module a text arm copies")
	budget := fs.Float64("budget", 80, "USD for the whole run, checked before each step")
	maxSteps := fs.Int("max", 200, "steps per case and arm")
	armsFlag := fs.String("arms", "", "arms under <cases dir>/arms/, comma-separated")
	only := fs.String("case", "", "run this case alone")
	reference := fs.Bool("reference", false, "score each case's merge itself, with no session")
	try := fs.Bool("try", false, "try each case's checks on its merge, its other correct build and its merge's first parent, with no session")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *casesFlag == "" || *outFlag == "" || (!*reference && !*try && *factory == "") || *reference && *try || fs.NArg() != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	r := &run{env: env, stdout: stdout, stderr: stderr, budget: *budget, max: *maxSteps, reference: *reference}
	if err := r.setup(*casesFlag, *module, *factory, *armsFlag, *only, *outFlag); err != nil {
		fmt.Fprintf(stderr, "replay: %v\n", err)
		if errors.Is(err, errUsage) {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		return 1
	}
	if *try {
		faults, err := r.try()
		if err != nil {
			fmt.Fprintf(stderr, "replay: %v\n", err)
		}
		if err != nil || faults > 0 {
			return 1
		}
		return 0
	}
	if err := r.all(); err != nil {
		fmt.Fprintf(stderr, "replay: %v\n", err)
		return 1
	}
	return 0
}

// setup checks the output directory, then reads and checks the arms, the
// cases and their pins, before any case is made.
func (r *run) setup(casesPath, module, factory, arms, only, out string) error {
	var err error
	if r.module, err = filepath.Abs(module); err != nil {
		return err
	}
	if factory != "" {
		if r.factory, err = filepath.Abs(factory); err != nil {
			return err
		}
	}
	casesPath, err = filepath.Abs(casesPath)
	if err != nil {
		return err
	}
	// The output directory first: a run refused after it leaves it empty.
	if r.out, err = scratch.OutDir(out, scratch.Checkouts(r.module)); err != nil {
		return err
	}
	if r.arms, err = pickArms(filepath.Dir(casesPath), arms); err != nil {
		return err
	}
	f, err := replaycase.Load(casesPath)
	if err != nil {
		return err
	}
	if r.src, err = replaycase.Resolve(f.Source, r.module); err != nil {
		return err
	}
	r.until = f.Until
	k, err := replaycase.NewChecker(r.src, f.Until)
	if err != nil {
		return err
	}
	var bad []string
	for _, c := range f.Cases {
		if only != "" && c.Item != only {
			continue
		}
		if err := k.Check(c); err != nil {
			bad = append(bad, err.Error())
			continue
		}
		r.cases = append(r.cases, c)
	}
	if len(bad) > 0 {
		return fmt.Errorf("the pins do not match the history:\n%s", strings.Join(bad, "\n"))
	}
	if len(r.cases) == 0 {
		return fmt.Errorf("%w: no case %q in %s", errUsage, only, casesPath)
	}
	return nil
}

// pickArms resolves -arms against <dir>/arms/: an unknown arm, baseline or
// one named twice is the usage error, before any case is read.
func pickArms(dir, names string) ([]evalcase.Arm, error) {
	if strings.TrimSpace(names) == "" {
		return nil, nil
	}
	all, problems := evalcase.LoadArmsFor(dir, stepNames())
	if len(problems) > 0 {
		return nil, fmt.Errorf("%w: %s", errUsage, strings.Join(problems, "\n"))
	}
	byName := map[string]evalcase.Arm{}
	for _, a := range all {
		byName[a.Name] = a
	}
	var out []evalcase.Arm
	seen := map[string]bool{}
	for _, n := range strings.Split(names, ",") {
		n = strings.TrimSpace(n)
		a, ok := byName[n]
		switch {
		case n == baseline:
			return nil, fmt.Errorf("%w: baseline is the current steps, not an arm", errUsage)
		case !ok:
			return nil, fmt.Errorf("%w: no arm %q under %s", errUsage, n, filepath.Join(dir, evalcase.ArmsDir))
		case seen[n]:
			return nil, fmt.Errorf("%w: arm %q named twice", errUsage, n)
		}
		seen[n] = true
		out = append(out, a)
	}
	return out, nil
}
