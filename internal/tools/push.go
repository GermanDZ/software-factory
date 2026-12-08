package tools

import (
	"fmt"
	"strings"
)

// push is the built-in push <ID> (T-041, D-C): the runner pushes the
// branch an item or a decision's judge reads (state.Engine.Ref), after a
// session that holds no credentials committed there. No force; nothing when
// the remote already has the local branch's head; never the base's branch.
type push struct{}

func (push) Name() string   { return "push" }
func (push) Source() Source { return BuiltIn }

func (push) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "pushes the branch an item or a decision's judge reads, never forcing and never the base's"}
}

func (push) Run(env Env) error {
	id := env.Vars.ID
	_, name := env.Engine.Ref(id)
	if name == "" {
		_, err := fmt.Fprintf(env.Stdout, "push: no branch holds %s; nothing pushed\n", id)
		return err
	}
	return PushBranch(env.Root, env.Engine.Adapter.Base, name, env.Stdout)
}

// PushBranch pushes the local branch to base's remote under its own name,
// without force, and fetches, so the engine reads what was pushed. A
// branch with no local head, or whose head the remote already has, is
// reported and nothing is pushed. The base's own branch is refused.
func PushBranch(dir, base, branch string, out interface{ Write([]byte) (int, error) }) error {
	remote := remoteOf(base)
	if remote == "" {
		return fmt.Errorf("base %s names no remote", base)
	}
	if !safe.MatchString(branch) {
		return fmt.Errorf("refusing branch %q", branch)
	}
	if branch == strings.TrimPrefix(base, "refs/remotes/"+remote+"/") {
		return fmt.Errorf("push never pushes the base's branch %s", branch)
	}
	local, err := git(dir, "rev-parse", "-q", "--verify", "refs/heads/"+branch+"^{commit}")
	if err != nil {
		_, err := fmt.Fprintf(out, "push: no local branch %s; nothing pushed\n", branch)
		return err
	}
	sha := strings.TrimSpace(string(local))
	if have, err := git(dir, "rev-parse", "-q", "--verify", "refs/remotes/"+remote+"/"+branch+"^{commit}"); err == nil && strings.TrimSpace(string(have)) == sha {
		_, err := fmt.Fprintf(out, "push: %s has %s at %s; nothing pushed\n", remote, branch, sha[:12])
		return err
	}
	// A session could have written a pre-push hook into the shared .git:
	// the runner's push, which holds the operator's credentials, runs none.
	if _, err := git(dir, "-c", "core.hooksPath=/dev/null", "push", "--quiet", "--no-verify", remote, "refs/heads/"+branch+":refs/heads/"+branch); err != nil {
		return fmt.Errorf("push %s to %s: %w", branch, remote, err)
	}
	if _, err := git(dir, "fetch", "--quiet", remote); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "push: %s at %s to %s\n", branch, sha[:12], remote)
	return err
}
