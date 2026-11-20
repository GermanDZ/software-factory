package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/environ"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// AdoptBranch is the one branch factory adopt's session pushes. It names no
// item, since the repository has none until it lands; the fixed name makes a
// second run findable without a store (T-036, D-080 §2).
const AdoptBranch = "chore/adopt-factory"

// AdoptOptions: Offline asks GitHub nothing, neither for an open pull
// request before the session nor for the one it opened.
type AdoptOptions struct {
	Offline bool
}

// AdoptResult is what an adoption that passed its checks left: the branch
// and, online with forge github, the pull request's URL.
type AdoptResult struct {
	Branch, PR, Worktree string
}

// adoptGateDelay bounds how long a gate's child may hold the output pipe
// after the gate exits, as factory gate's does.
const adoptGateDelay = 10 * time.Second

// adoptTail is how many lines of a failing check's output its error keeps.
const adoptTail = 40

// adapterForAdopt is the default adapter the session runs under: the
// repository has none yet. Budget $10, as inception's (D-080 §7).
func (r *Runner) adapterForAdopt() *adapter.Adapter {
	a := &adapter.Adapter{Session: adapter.Session{MaxBudgetUSD: 10}}
	a.Defaults()
	return a
}

// AdoptBrief renders the adopt step for the repository at root as the
// session reads it: the step after brief.TurnEnds, with origin's default
// branch as the base, then its judgment. It needs no engine, since the
// repository has no adapter.
func AdoptBrief(root string) (steps.Step, string, error) {
	st, err := steps.Get("adopt")
	if err != nil {
		return st, "", err
	}
	branch := adapter.DefaultBranch(root)
	body, err := st.Render(steps.Ctx{Base: "origin/" + branch, BaseBranch: branch, Items: "docs/work-items",
		Cmd: func(n string) string { return "`" + n + "`" }})
	if err != nil {
		return st, "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s%s\n\n## What good looks like\n\n", st.Skill, brief.TurnEnds, body)
	for _, j := range st.Judgment {
		fmt.Fprintf(&b, "- %s\n", j)
	}
	return st, b.String(), nil
}

// Adopt puts the existing repository at r.Root on the factory: it refuses
// a repository already adopted or being adopted, makes a worktree on
// AdoptBranch from origin's default branch, runs one adopt session there,
// and then checks the pushed branch's tip (adoptChecks). One run-log entry,
// no retry, as Inception (T-036, D-080).
func (r *Runner) Adopt(o AdoptOptions) (*AdoptResult, error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "--prune", "origin"); err != nil {
		return nil, err
	}
	def := adapter.DefaultBranch(r.Root)
	if err := r.adoptRefusal(def, o.Offline); err != nil {
		return nil, err
	}
	st, prompt, err := AdoptBrief(r.Root)
	if err != nil {
		return nil, err
	}
	a := r.adapterForAdopt()
	wt := a.WorktreePath(r.Root, "adopt-factory")
	if _, err := gitOut(r.Root, "worktree", "add", "-q", "--no-track", "-b", AdoptBranch, wt, "refs/remotes/origin/"+def); err != nil {
		return nil, err
	}
	start := time.Now()
	r.logf("adopt in %s", wt)
	sess, runErr := r.claude(a, wt, st, prompt, "", "adopt")
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes, Worktree: wt}
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("adopt: the session ended: %v", runErr)
	}
	pr, cerr := r.adoptChecks(o.Offline)
	if cerr != nil {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+cerr.Error())
		r.record(entry)
		return nil, fmt.Errorf("adopt: %w", cerr)
	}
	entry.Outcome, entry.Reached = "advanced", "adopted"
	r.record(entry)
	r.logf("adopt done ($%.2f, %d turns)", entry.CostUSD, entry.Turns)
	return &AdoptResult{Branch: AdoptBranch, PR: pr, Worktree: wt}, nil
}

// adoptRefusal names what already puts or is putting the repository on the
// factory: an adapter on origin's default branch, AdoptBranch on origin or
// in this clone, or, online, an open pull request from it (AC-5).
func (r *Runner) adoptRefusal(def string, offline bool) error {
	switch _, err := adapter.FromBase(r.Root); {
	case err == nil:
		return fmt.Errorf("adopt: an adapter on origin/%s already puts this repository on the factory", def)
	case !errors.Is(err, adapter.ErrNone):
		return fmt.Errorf("adopt: an adapter on origin/%s that does not read: %w", def, err)
	}
	if _, err := gitOut(r.Root, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+AdoptBranch); err == nil {
		return fmt.Errorf("adopt: origin/%s already exists; delete it (and its worktree) to adopt again", AdoptBranch)
	}
	if _, err := gitOut(r.Root, "rev-parse", "--verify", "--quiet", "refs/heads/"+AdoptBranch); err == nil {
		return fmt.Errorf("adopt: a local branch %s already exists; delete it (and its worktree) to adopt again", AdoptBranch)
	}
	if offline {
		return nil
	}
	url, err := r.openAdoptPR()
	if err != nil {
		return fmt.Errorf("adopt: gh cannot say whether a pull request from %s is open (pass --offline for a repository not on GitHub): %w", AdoptBranch, err)
	}
	if url != "" {
		return fmt.Errorf("adopt: an open pull request from %s: %s", AdoptBranch, url)
	}
	return nil
}

// openAdoptPR is the URL of the open pull request from AdoptBranch, or "".
func (r *Runner) openAdoptPR() (string, error) {
	cmd := environ.Command(r.Environ, "gh", "pr", "list", "--head", AdoptBranch, "--state", "open", "--json", "url")
	cmd.Dir = r.Root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var prs []struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(out, &prs); err != nil {
		return "", fmt.Errorf("gh pr list: %w", err)
	}
	if len(prs) == 0 {
		return "", nil
	}
	return prs[0].URL, nil
}

// adoptCommands are the commands an adopted repository's adapter must name,
// each scripts/<name> in its branch (AC-2, D-081).
var adoptCommands = []string{"gate", "test", "worktree", "smoke"}

// adoptChecks fetches and checks AdoptBranch's tip on origin: its items
// read, its commands are scripts it holds, its gate passes in a worktree its
// worktree command fills, and, online with forge github, a pull request is
// open from it, whose URL it returns. The first failing check is the error,
// naming the check and its output's tail.
func (r *Runner) adoptChecks(offline bool) (string, error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "--prune", "origin"); err != nil {
		return "", fmt.Errorf("items check: %w", err)
	}
	ref := "refs/remotes/origin/" + AdoptBranch
	if _, err := gitOut(r.Root, "rev-parse", "--verify", "--quiet", ref); err != nil {
		return "", fmt.Errorf("items check: the session pushed no origin/%s", AdoptBranch)
	}
	a, err := adapter.AtRef(r.Root, ref)
	if err != nil {
		return "", fmt.Errorf("items check: %w", err)
	}
	e, err := state.New(r.Root, a, nil)
	if err != nil {
		return "", fmt.Errorf("items check: %w", err)
	}
	if len(e.Broken) > 0 {
		var lines []string
		for _, err := range e.Broken {
			lines = append(lines, err.Error())
		}
		sort.Strings(lines)
		return "", fmt.Errorf("items check: item files that do not parse on origin/%s:\n%s", AdoptBranch, strings.Join(lines, "\n"))
	}
	if len(e.Items) == 0 {
		return "", fmt.Errorf("items check: no work items under %s on origin/%s", a.ItemsDir, AdoptBranch)
	}
	for _, name := range adoptCommands {
		line, script := a.Commands[name], "scripts/"+name
		if line != script && !strings.HasPrefix(line, script+" ") {
			return "", fmt.Errorf("commands check: commands.%s is %q, want scripts/%s", name, line, name)
		}
		if name == "test" && !strings.Contains(line, "{paths}") {
			return "", fmt.Errorf("commands check: commands.test is %q, without {paths}", line)
		}
		ls, err := gitOut(r.Root, "ls-tree", ref, "--", script)
		if err != nil || len(ls) == 0 {
			return "", fmt.Errorf("commands check: %s is not on origin/%s", script, AdoptBranch)
		}
		if !strings.HasPrefix(string(ls), "100755 ") {
			return "", fmt.Errorf("commands check: %s is not executable on origin/%s", script, AdoptBranch)
		}
	}
	if err := r.adoptGate(ref, a); err != nil {
		return "", fmt.Errorf("gate check: %w", err)
	}
	if offline || a.Forge != "github" {
		return "", nil
	}
	url, err := r.openAdoptPR()
	if err != nil {
		return "", fmt.Errorf("pull request check: %w", err)
	}
	if url == "" {
		return "", fmt.Errorf("pull request check: no open pull request from %s", AdoptBranch)
	}
	return url, nil
}

// adoptGate makes a detached scratch worktree of ref, runs the adapter's
// worktree command there, then its gate, and removes the worktree whatever
// happened. The worktree command gets the checkout's absolute path as
// FACTORY_SOURCE, and {source} in its line reads that variable, quoted by
// the shell, so no path is spliced into the line (D-081 §1).
func (r *Runner) adoptGate(ref string, a *adapter.Adapter) error {
	tmp, err := os.MkdirTemp("", "factory-adopt-*")
	if err != nil {
		return err
	}
	dir := filepath.Join(tmp, "tree")
	defer func() {
		_, _ = gitOut(r.Root, "worktree", "remove", "--force", dir)
		_ = os.RemoveAll(tmp)
	}()
	if _, err := gitOut(r.Root, "worktree", "add", "-q", "--detach", dir, ref); err != nil {
		return err
	}
	src, err := filepath.Abs(r.Root)
	if err != nil {
		return err
	}
	for _, name := range []string{"worktree", "gate"} {
		line := strings.ReplaceAll(a.Commands[name], "{source}", `"$FACTORY_SOURCE"`)
		r.logf("adopt: %s: %s", name, line)
		if out, err := shellIn(r.Environ, dir, line, "FACTORY_SOURCE="+src); err != nil {
			return fmt.Errorf("commands.%s (%s): %v\n%s", name, line, err, lastLines(out, adoptTail))
		}
	}
	return nil
}

// shellIn runs line with /bin/sh -c in dir, with the operator's environment
// cut to PATH's absolute entries (as a tool's, tools.childEnv) plus extra,
// and returns its combined output.
func shellIn(given []string, dir, line string, extra ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &buf, &buf
	cmd.WaitDelay = adoptGateDelay
	var env []string
	for _, kv := range environ.Of(given) {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			var keep []string
			for _, d := range filepath.SplitList(p) {
				if filepath.IsAbs(d) {
					keep = append(keep, d)
				}
			}
			kv = "PATH=" + strings.Join(keep, string(os.PathListSeparator))
		}
		env = append(env, kv)
	}
	cmd.Env = append(env, extra...)
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil // the shell exited 0; a child it left held the pipe
	}
	return buf.String(), err
}

// lastLines is the last n lines of s.
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
