// Command bench runs a pinned benchmark (T-016, D-019 §3): from
// benchmarks/<name>/brief.md it makes a fresh repository and its bare origin
// in an output directory outside the factory checkout, runs factory
// inception and then factory run within a budget. The benchmark's holdout
// never leaves benchmarks/<name>/holdout. It is a tool of this repository,
// run by make bench; nothing in the engine reads what it writes (D-001).
// Then it clones the result, runs the holdout against it from outside and
// the result's own tests in it, and writes report.json and a table.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
)

func main() {
	if err := bench(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// bench is the command: progress goes to stderr, the report to stdout.
func bench(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "the benchmark, a directory under -benchmarks")
	benchmarks := fs.String("benchmarks", "benchmarks", "where the benchmarks are")
	outFlag := fs.String("out", "", "the output directory: new or empty, outside the factory checkout")
	budget := fs.Float64("budget", 80, "USD for inception and the run together (0: no limit)")
	max := fs.Int("max", 200, "the most steps factory run takes")
	factory := fs.String("factory", "bin/factory", "the factory binary")
	holdoutTimeout := fs.Duration("holdout-timeout", 10*time.Minute, "how long the holdout may run")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !nameRe.MatchString(*name) || *outFlag == "" || fs.NArg() > 0 {
		return errors.New("usage: bench -name <benchmark> -out <dir> [-benchmarks dir] [-budget USD] [-max steps] [-factory bin]")
	}
	dir := filepath.Join(*benchmarks, *name)
	brief := filepath.Join(dir, "brief.md")
	if fi, err := os.Stat(brief); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("no benchmark %s: %s is not a file", *name, brief)
	}
	bin, err := filepath.Abs(*factory)
	if err != nil {
		return err
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("no factory binary: %w", err)
	}
	out, err := outDir(*outFlag, checkouts(dir))
	if err != nil {
		return err
	}
	logf := func(format string, a ...any) { fmt.Fprintf(stderr, "bench: "+format+"\n", a...) }

	repo, origin := filepath.Join(out, "repo"), filepath.Join(out, "origin.git")
	logf("repository %s, origin %s", repo, origin)
	if err := newRepo(origin, repo); err != nil {
		return err
	}
	// Only the brief is copied; the holdout stays where it is (D-019 §4).
	b, err := os.ReadFile(brief)
	if err != nil {
		return err
	}
	outBrief := filepath.Join(out, "brief.md")
	if err := os.WriteFile(outBrief, b, 0o644); err != nil {
		return err
	}

	factoryCmd := func(args ...string) error {
		cmd := exec.Command(bin, append([]string{"--repo", repo}, args...)...)
		cmd.Dir = out
		cmd.Stdout, cmd.Stderr = stderr, stderr
		return cmd.Run()
	}
	rep := &Report{Benchmark: *name, BudgetUSD: *budget, Started: time.Now().UTC()}
	if v, err := exec.Command(bin, "version").Output(); err == nil {
		rep.FactoryVersion = strings.TrimSpace(string(v))
	}
	// finish writes the report and prints the table whatever happened;
	// failed is the tool's own error, if any (D-032).
	finish := func(failed error) error {
		entries, err := readLog(repo)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		rep.fold(entries)
		rep.Finished = time.Now().UTC()
		if failed != nil {
			rep.Error = failed.Error()
		}
		if err := rep.write(out); err != nil {
			return fmt.Errorf("writing the report: %w", err)
		}
		logf("report %s", filepath.Join(out, "report.json"))
		if err := rep.print(stdout); err != nil {
			return err
		}
		return failed
	}

	logf("factory inception %s", outBrief)
	if err := factoryCmd("inception", outBrief); err != nil {
		return finish(fmt.Errorf("factory inception: %w", err))
	}

	runBudget, runIt := 0.0, true
	if *budget > 0 {
		spent, err := inceptionCost(repo)
		if err != nil {
			return finish(err)
		}
		if runBudget = *budget - spent; runBudget <= 0 {
			logf("inception spent $%.2f of the $%.2f budget; no step runs", spent, *budget)
			runIt = false
		}
	}
	if runIt {
		logf("factory run --max %d --budget %.2f", *max, runBudget)
		// A run that stops on an error is the benchmark's result, not the
		// tool's failure (D-032): the run log holds what it did.
		if err := factoryCmd("--offline", "run", "--max", fmt.Sprint(*max), "--budget", fmt.Sprintf("%.4f", runBudget)); err != nil {
			logf("factory run: %v", err)
		}
	}

	// The result is a fresh clone of what origin's main holds; the holdout
	// reads it first, then its own tests run in it.
	result := filepath.Join(out, "result")
	if b, err := exec.Command("git", "clone", "-q", origin, result).CombinedOutput(); err != nil {
		return finish(fmt.Errorf("git clone of the result: %v: %s", err, strings.TrimSpace(string(b))))
	}
	logf("holdout %s against %s", filepath.Join(dir, "holdout"), result)
	holdDir, err := filepath.Abs(filepath.Join(dir, "holdout"))
	if err != nil {
		return finish(err)
	}
	rep.Holdout = runHoldout(holdDir, result, filepath.Join(out, "holdout-scratch"), *holdoutTimeout, stderr)
	logf("own tests in %s", result)
	rep.OwnTests = ownTests(result)
	return finish(nil)
}

// checkouts are the directories a session must not run under: the work
// tree that holds the benchmarks, and the main checkout of its clone (the
// parent of the common git directory), since a worktree may sit elsewhere.
func checkouts(dir string) []string {
	var roots []string
	if b, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output(); err == nil {
		roots = append(roots, strings.TrimSpace(string(b)))
	}
	if b, err := exec.Command("git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir").Output(); err == nil {
		if c := strings.TrimSpace(string(b)); filepath.Base(c) == ".git" {
			roots = append(roots, filepath.Dir(c))
		}
	}
	for i, r := range roots {
		roots[i] = resolve(r)
	}
	return roots
}

// outDir checks and makes the output directory: refused inside a checkout,
// where Claude Code would load the factory's CLAUDE.md and a relative path
// reaches the holdout, and refused when it holds anything.
func outDir(p string, roots []string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	real := resolve(abs)
	for _, r := range roots {
		if rel, err := filepath.Rel(r, real); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("the output directory %s is inside the factory checkout %s: sessions there would read its CLAUDE.md and could reach the holdout", abs, r)
		}
	}
	if entries, err := os.ReadDir(abs); err == nil && len(entries) > 0 {
		return "", fmt.Errorf("the output directory %s is not empty", abs)
	}
	return abs, os.MkdirAll(abs, 0o755)
}

// resolve follows symlinks in the longest part of p that exists, so
// /var/... and /private/var/... compare equal on macOS.
func resolve(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	parent := filepath.Dir(p)
	if parent == p {
		return p
	}
	return filepath.Join(resolve(parent), filepath.Base(p))
}

// newRepo makes the bare origin with one commit on main, so the clone
// records origin/HEAD and inception reads its base from it, and the clone.
func newRepo(origin, repo string) error {
	seed, err := os.MkdirTemp("", "bench-seed")
	if err != nil {
		return err
	}
	defer os.RemoveAll(seed)
	for _, c := range [][]string{
		{"init", "-q", "--bare", "-b", "main", origin},
		{"init", "-q", "-b", "main", seed},
		{"-C", seed, "-c", "user.name=bench", "-c", "user.email=bench@localhost", "commit", "-q", "--allow-empty", "-m", "init"},
		{"-C", seed, "push", "-q", origin, "main"},
		{"clone", "-q", origin, repo},
	} {
		if out, err := exec.Command("git", c...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %v\n%s", strings.Join(c, " "), err, out)
		}
	}
	// Sessions commit as whoever the operator's git says; with none set,
	// as the benchmark.
	for k, v := range map[string]string{"user.name": "bench", "user.email": "bench@localhost"} {
		if b, _ := exec.Command("git", "-C", repo, "config", k).Output(); len(strings.TrimSpace(string(b))) == 0 {
			if out, err := exec.Command("git", "-C", repo, "config", k, v).CombinedOutput(); err != nil {
				return fmt.Errorf("git config %s: %v\n%s", k, err, out)
			}
		}
	}
	return nil
}

// inceptionCost is what the run log says inception spent.
func inceptionCost(repo string) (float64, error) {
	entries, err := readLog(repo)
	if err != nil {
		return 0, err
	}
	cost := 0.0
	for _, e := range entries {
		if e.Item == "-" && e.Step == "inception" {
			cost += e.CostUSD
		}
	}
	return cost, nil
}

// readLog reads the run log of repo through the runner, as factory log does.
func readLog(repo string) ([]runner.Entry, error) {
	p, err := (&runner.Runner{Root: repo}).LogPath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, _, err := runner.ReadLog(f)
	return entries, err
}
