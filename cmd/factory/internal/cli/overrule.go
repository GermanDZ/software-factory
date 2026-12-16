package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// overrule is factory overrule <D-n> "<the owner's call>": the dashboard's
// overrule from the command line, through the one tools.Overrule (T-097,
// D-178). It fetches the base's remote, reads a fresh engine, writes the new decision
// and the old one's status in one commit on the base's tip, pushes it to
// docs/<new>-overrule-<D-n> and, online, opens its pull request. It prints
// the branch, then the pull request's URL when one was opened.
func (p *proc) overrule(r *runner.Runner, repo, base string, args []string, offline bool) error {
	if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
		return errors.New("overrule takes the owner's call as a sentence after the decision id\n" + Usages["overrule"])
	}
	// The base's own remote, as the commit and push go to it.
	full, err := adapter.ResolveBase(repo, base)
	if err != nil {
		return err
	}
	remote, _, err := tools.BaseRemote(full)
	if err != nil {
		return err
	}
	cmd := environ.Command(p.env, "git", "-c", "core.hooksPath=/dev/null", "fetch", "--quiet", "--prune", "--end-of-options", remote)
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git fetch: %w: %s", err, strings.TrimSpace(string(out)))
	}
	e, err := r.Engine()
	if err != nil {
		return err
	}
	defer e.Close()
	branch, where, err := tools.Overrule(e, tools.OverruleReq{
		ID: args[0], Sentence: args[1], Now: time.Now(),
		Via: "factory overrule", From: "with factory overrule",
		Footer: "Opened with `factory overrule` (T-097, D-178).",
		PR:     !offline, Environ: p.env,
	})
	if err != nil && branch != "" {
		fmt.Fprintln(p.stdout, branch)
		return fmt.Errorf("pushed %s, but: %w", branch, err)
	}
	if err != nil {
		if errors.Is(err, tools.ErrNoSentence) {
			return errors.New("overrule takes the owner's call as a sentence after the decision id\n" + Usages["overrule"])
		}
		return err
	}
	fmt.Fprintln(p.stdout, branch)
	if where != branch {
		fmt.Fprintln(p.stdout, where)
	}
	return nil
}
