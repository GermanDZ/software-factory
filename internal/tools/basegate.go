package tools

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// gateBase is factory gate --base (T-025): in the checkout factory runs
// in, it fetches the base's remote and runs the adapter's gate command at
// the fetched tip, in a detached worktree under the temporary directory,
// then the smoke command when one is declared. It prints what ran and the
// last lines; with forge github it posts factory/gate on the tip, with
// none it posts nothing. It commits nothing and moves no local branch,
// HEAD or file; only the fetch moves remote-tracking refs. It exits 1 on
// a red gate command alone, whatever the smoke did. It reports; no item's
// state reads what it posts (D-022 §2).
func gateBase(env Env) error {
	a := env.Engine.Adapter
	command := strings.TrimSpace(a.Commands["gate"])
	if command == "" {
		return fmt.Errorf("the adapter has no gate command (commands.gate); nothing ran")
	}
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("the base %q is not a remote-tracking branch; gate --base fetches its remote", a.Base)
	}
	var gh *github
	switch f := a.Forge; f {
	case "github", "":
		g := newGitHub(env, env.Here)
		gh = &g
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
	n, block := tailBlock(output)
	fmt.Fprintf(env.Stdout, "\ngate: %s (exit %d): `%s` at %s (%s). The last %d lines:\n\n%s\n", result, exit, command, tip, base, n, block)
	if smoke := strings.TrimSpace(a.Commands["smoke"]); smoke != "" {
		sOut, sResult, sExit, err := runShell(env, dir, smoke)
		if err != nil {
			return fmt.Errorf("running the smoke %q: %w", smoke, err)
		}
		n, block := tailBlock(sOut)
		fmt.Fprintf(env.Stdout, "\nsmoke: %s (exit %d): `%s` at %s. The last %d lines:\n\n%s\n", sResult, sExit, smoke, tip, n, block)
	} else {
		fmt.Fprintf(env.Stdout, "\nsmoke: none. No smoke command is declared (commands.smoke).\n")
	}

	var errs []error
	if gh == nil {
		fmt.Fprintf(env.Stdout, "\nforge: none; no status is posted.\n")
	} else {
		st := GateStatus{State: "success", Description: cutBytes(fmt.Sprintf("%s at %s: %s", command, short7(tip), result), statusLimit)}
		if result != "pass" {
			st.State = "failure"
		}
		if err := gh.postStatus(tip, st); err != nil {
			errs = append(errs, fmt.Errorf("posting the factory/gate status on %s failed: %w", short7(tip), err))
		} else {
			fmt.Fprintf(env.Stdout, "\nfactory/gate: %s posted on %s (%s).\n", st.State, short7(tip), base)
		}
	}
	if result != "pass" {
		errs = append([]error{fmt.Errorf("the gate %q failed with exit %d at %s (%s)", command, exit, short7(tip), base)}, errs...)
	}
	return errors.Join(errs...)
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
	cleanup = func() {
		if _, err := git(env.Here, "worktree", "remove", "--force", dir); err != nil {
			_ = os.RemoveAll(dir)
			if _, err2 := git(env.Here, "worktree", "remove", "--force", dir); err2 != nil {
				fmt.Fprintf(env.Stderr, "factory: gate --base: the scratch worktree %s could not be removed: %v\n", dir, err)
			}
		}
		_ = os.RemoveAll(dir)
	}
	_, err = git(env.Here, "worktree", "add", "--detach", "--quiet", dir, sha)
	return dir, cleanup, err
}
