package tools

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// gateBase is factory gate --base (T-025, D-045): in the checkout factory
// runs in, it fetches the base's remote and runs the gate command at the
// fetched tip, in a detached worktree under the temporary directory, then
// the smoke command when one is declared. Both come from the adapter the
// tip holds, so a merge that changed them is gated by its own commands.
// It prints what ran and the last lines; with forge github it posts
// factory/gate on the tip and, when red, lists the merges since the last
// green tip; with none it posts and reads nothing. It commits nothing and
// moves no local branch, HEAD or file; only the fetch moves
// remote-tracking refs. The result follows the gate command alone,
// whatever the smoke did; it exits 1 on a red gate command, or when the
// status could not be posted (as pr does). It reports; no item's state
// reads what it posts or reads (D-022 §2).
func gateBase(env Env) error {
	a := env.Engine.Adapter
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("the base %q is not a remote-tracking branch; gate --base fetches its remote", a.Base)
	}
	useForge := false
	switch f := a.Forge; f {
	case "github", "":
		useForge = true
	case "none":
	default:
		return fmt.Errorf("forge %q is neither github nor none; gate --base knows no other", f)
	}
	if _, err := git(env.Here, "fetch", "--quiet", remote); err != nil {
		return err
	}
	out, err := git(env.Here, "rev-parse", "--verify", "--end-of-options", a.Base+"^{commit}")
	if err != nil {
		return err
	}
	tip := strings.TrimSpace(string(out))
	base := adapter.Short(a.Base)
	commands := tipCommands(env, a, tip)
	command := strings.TrimSpace(commands["gate"])
	if command == "" {
		return fmt.Errorf("the adapter has no gate command (commands.gate); nothing ran")
	}

	dir, cleanup, err := baseTree(env, tip)
	defer cleanup()
	if err != nil {
		return fmt.Errorf("making a scratch worktree at %s: %w", short7(tip), err)
	}
	fmt.Fprintf(env.Stdout, "gate --base: `%s` at %s (%s)\n", command, tip, base)
	output, result, exit, err := runShell(env, dir, command)
	if err != nil {
		return fmt.Errorf("running the gate %q: %w", command, err)
	}
	red := result != "pass"
	n, block := tailBlock(output)
	fmt.Fprintf(env.Stdout, "\ngate: %s (exit %d): `%s` at %s (%s). The last %d lines:\n\n%s\n", result, exit, command, tip, base, n, block)
	if smoke := strings.TrimSpace(commands["smoke"]); smoke != "" {
		sOut, sResult, sExit, err := runShell(env, dir, smoke)
		if err != nil {
			// The gate's result stands; a smoke that cannot start is said.
			fmt.Fprintf(env.Stdout, "\nsmoke: not run: `%s` at %s could not start: %v\n", smoke, tip, err)
		} else {
			n, block := tailBlock(sOut)
			fmt.Fprintf(env.Stdout, "\nsmoke: %s (exit %d): `%s` at %s. The last %d lines:\n\n%s\n", sResult, sExit, smoke, tip, n, block)
		}
	} else {
		fmt.Fprintf(env.Stdout, "\nsmoke: none. No smoke command is declared (commands.smoke).\n")
	}

	var errs []error
	if red {
		errs = append(errs, fmt.Errorf("the gate %q failed with exit %d at %s (%s)", command, exit, short7(tip), base))
	}
	if !useForge {
		fmt.Fprintf(env.Stdout, "\nforge: none; no status is posted and the forge is not read.\n")
		return errors.Join(errs...)
	}
	gh := newGitHub(env, env.Here)
	st := GateStatus{State: "success", Description: cutBytes(fmt.Sprintf("%s at %s: %s", result, short7(tip), command), statusLimit)}
	if red {
		st.State = "failure"
	}
	if err := gh.postStatus(tip, st); err != nil {
		errs = append(errs, fmt.Errorf("posting the factory/gate status on %s failed: %w", short7(tip), err))
	} else {
		fmt.Fprintf(env.Stdout, "\nfactory/gate: %s posted on %s (%s).\n", st.State, short7(tip), base)
	}
	if red {
		if err := walkBase(env, gh, tip); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// tipCommands are the commands of the adapter the tip holds, read after
// the fetch, since the adapter factory loaded was read before it; the
// loaded adapter's when the tip has none or it does not parse.
func tipCommands(env Env, a *adapter.Adapter, tip string) map[string]string {
	b, err := git(env.Here, "show", tip+":"+adapter.DefaultPath)
	if err != nil {
		return a.Commands
	}
	t, err := adapter.Parse(b, short7(tip)+":"+adapter.DefaultPath)
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: gate --base: the tip's adapter does not parse, so the loaded one's commands run: %v\n", err)
		return a.Commands
	}
	return t.Commands
}

// baseWalk is how many first-parent commits under a red tip gate --base
// reads factory/gate on, looking for the last green one (T-025, D-045 §4).
const baseWalk = 20

// baseCommit is one first-parent commit of the walk.
type baseCommit struct {
	sha, subject string
	merge        bool
}

// walkBase prints, for a red tip, the first-parent merges since the newest
// of the baseWalk commits under it that carries a factory/gate success, or
// the merges among the tip and them when none does. A status it cannot
// read ends the walk and is printed with the merges walked so far. What
// it reads is for this report alone; no item's state comes from it.
func walkBase(env Env, gh github, tip string) error {
	out, err := git(env.Here, "log", "--first-parent", "--format=%H%x00%P%x00%s", "-n", strconv.Itoa(baseWalk+1), tip)
	if err != nil {
		return fmt.Errorf("listing the first-parent commits under %s: %w", short7(tip), err)
	}
	var commits []baseCommit
	for _, l := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		f := strings.SplitN(l, "\x00", 3)
		if len(f) != 3 {
			continue
		}
		commits = append(commits, baseCommit{sha: f[0], subject: f[2], merge: len(strings.Fields(f[1])) > 1})
	}
	fmt.Fprintf(env.Stdout, "\nwalked back up to N = %d first-parent commits from %s (%d under it), reading factory/gate on each:\n", baseWalk, short7(tip), len(commits)-1)
	var merges []baseCommit
	for i, c := range commits {
		if i > 0 {
			st, err := gh.gateState(c.sha)
			if err != nil {
				fmt.Fprintf(env.Stdout, "could not read the factory/gate status of %s (tip~%d), so the walk ends there: %v\nmerges walked so far, newest first:\n", short7(c.sha), i, err)
				printMerges(env, merges)
				return nil
			}
			if st == "success" {
				fmt.Fprintf(env.Stdout, "last green tip: %s %s (tip~%d)\nmerges since, newest first:\n", short7(c.sha), c.subject, i)
				printMerges(env, merges)
				return nil
			}
		}
		if c.merge {
			merges = append(merges, c)
		}
	}
	walked := fmt.Sprintf("%d first-parent commits", baseWalk)
	if len(commits)-1 < baseWalk {
		walked = fmt.Sprintf("the %d first-parent commits under it, down to the root", len(commits)-1)
	}
	fmt.Fprintf(env.Stdout, "no green tip within %s (N = %d); merges among the tip and them, newest first:\n", walked, baseWalk)
	printMerges(env, merges)
	return nil
}

func printMerges(env Env, merges []baseCommit) {
	if len(merges) == 0 {
		fmt.Fprintln(env.Stdout, "  none")
	}
	for _, m := range merges {
		fmt.Fprintf(env.Stdout, "  %s %s\n", short7(m.sha), m.subject)
	}
}

// baseTree makes a detached worktree of sha in a fresh temporary directory
// from the checkout factory runs in. cleanup removes it and its directory;
// it is safe to call whatever happened, and must be. It never runs a
// global git worktree prune, which would also drop another worktree whose
// directory is gone.
func baseTree(env Env, sha string) (dir string, cleanup func(), err error) {
	cleanup = func() {}
	dir, err = os.MkdirTemp("", "factory-gate-base-")
	if err != nil {
		return "", cleanup, err
	}
	cleanup = func() { _ = os.RemoveAll(dir) }
	if _, err = git(env.Here, "worktree", "add", "--detach", "--quiet", dir, sha); err != nil {
		return dir, cleanup, err
	}
	cleanup = func() {
		if _, err := git(env.Here, "worktree", "remove", "--force", dir); err != nil {
			_ = os.RemoveAll(dir)
			if _, err2 := git(env.Here, "worktree", "remove", "--force", dir); err2 != nil {
				fmt.Fprintf(env.Stderr, "factory: gate --base: the scratch worktree %s could not be removed: %v\n", dir, err)
			}
		}
		_ = os.RemoveAll(dir)
	}
	return dir, cleanup, nil
}
