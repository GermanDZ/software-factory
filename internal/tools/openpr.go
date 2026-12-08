package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// openPR is the built-in open-pr <ID> (T-041, D-C §3): after a session that
// holds no credentials, the runner opens the pull request its step used to
// open, for a decision's docs/<ID>-judge branch or an item's docs/<ID>-file
// filing branch, when none is open. Any other branch's pull request is the
// ship's (factory pr), so it does nothing there and says so; so it does
// under forge none.
type openPR struct{}

func (openPR) Name() string   { return "open-pr" }
func (openPR) Source() Source { return BuiltIn }

func (openPR) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "opens the pull request of a decision's judge branch or an item's filing branch when none is open"}
}

func (openPR) Run(env Env) error {
	id := env.Vars.ID
	_, name := env.Engine.Ref(id)
	if name != "docs/"+id+"-judge" && name != "docs/"+id+"-file" {
		_, err := fmt.Fprintf(env.Stdout, "open-pr: %s's branch %q is not a filing's or a judge's; factory pr opens its pull request\n", id, name)
		return err
	}
	where, err := OpenPRIfNone(env.Root, env.Environ, env.Engine.Adapter.Forge, env.Engine.Adapter.Base, name)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(env.Stdout, "open-pr: %s\n", where)
	return err
}

// OpenPRIfNone opens a pull request for a pushed branch when none is open,
// titled and described from the branch's last commit, into base's branch.
// Under forge github it answers the pull request's URL; under forge none
// there is none and it answers the branch. An open one is left as it is.
func OpenPRIfNone(dir string, environ []string, forge, base, branch string) (string, error) {
	switch forge {
	case "none":
		return branch + " (forge none: no pull request)", nil
	case "github", "":
	default:
		return "", fmt.Errorf("forge %q is neither github nor none", forge)
	}
	remote := remoteOf(base)
	if remote == "" {
		return "", fmt.Errorf("base %s names no remote", base)
	}
	g := newGitHub(Env{Environ: environ}, dir)
	out, err := g.gh("pr", "list", "--head", branch, "--state", "open", "--json", "number,url,isDraft", "--limit", "1")
	if err != nil {
		return "", err
	}
	var prs []ghPR
	if err := json.Unmarshal(out, &prs); err != nil {
		return "", fmt.Errorf("gh pr list: %w", err)
	}
	if len(prs) > 0 {
		return prs[0].URL + " (already open)", nil
	}
	msg, err := git(dir, "log", "-1", "--format=%s%n%n%b", "refs/remotes/"+remote+"/"+branch)
	if err != nil {
		return "", err
	}
	title, body, _ := strings.Cut(strings.TrimSpace(string(msg)), "\n")
	body = strings.TrimSpace(body)
	if body == "" {
		body = title
	}
	f, err := os.CreateTemp("", "factory-pr-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(body + "\n"); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	short := strings.TrimPrefix(base, "refs/remotes/"+remote+"/")
	out, err = g.gh("pr", "create", "--head", branch, "--base", short, "--title", title, "--body-file", f.Name())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
