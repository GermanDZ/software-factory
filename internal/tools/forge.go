package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/state"
)

// Shipment is what pr hands a forge: the branch, the base's short branch,
// the title for a new pull request, the body, whether it is a draft, the
// head it pushes and the factory/gate status to post on it (D-022 §8).
type Shipment struct {
	Branch, Base, Title, Body string
	Draft                     bool
	SHA                       string
	Gate                      GateStatus
	// ID is the item shipped, and Issue its issue: (0 for none), which
	// the github forge comments once (T-034, D-068).
	ID    string
	Issue int
}

// Forge is the write side of where pull requests live (D-021 §6): Prepare
// runs before pr pushes, Publish after; each returns where the shipment is.
// The read side stays state.PRLookup. Merging is the merge tool's (merge.go,
// T-041, D-095), which reads the forge itself.
type Forge interface {
	Prepare(s Shipment) error
	Publish(s Shipment) (where string, err error)
}

// forgeFor is the adapter's forge: github or none; anything else is an
// error naming it.
func forgeFor(env Env, wt string) (Forge, error) {
	switch f := env.Engine.Adapter.Forge; f {
	case "github", "":
		return newGitHub(env, wt), nil
	case "none":
		return noForge{dir: wt, rel: filepath.ToSlash(filepath.Join(env.Engine.Adapter.ItemsDir, env.Vars.ID, "shipped.md")), id: env.Vars.ID}, nil
	default:
		return nil, fmt.Errorf("forge %q is neither github nor none; pr knows no other", f)
	}
}

// noForge writes the shipment to <items_dir>/<ID>/shipped.md on the branch,
// committed only when it changed, before the push.
type noForge struct{ dir, rel, id string }

func (n noForge) Prepare(s Shipment) error {
	_, err := commitFile(n.dir, n.rel, []byte(s.Body), "chore("+n.id+"): shipped record")
	return err
}

func (n noForge) Publish(Shipment) (string, error) { return n.rel, nil }

// github opens or updates the branch's open pull request with the gh on
// the operator's PATH (its absolute entries), run in the worktree.
type github struct {
	dir string
	env []string
}

type ghPR struct {
	Number  int    `json:"number"`
	URL     string `json:"url"`
	IsDraft bool   `json:"isDraft"`
}

func (github) Prepare(Shipment) error { return nil }

// Publish opens or updates the pull request, then posts the factory/gate
// status on the pushed sha. A refused post is an error after the pull
// request is in place.
func (g github) Publish(s Shipment) (string, error) {
	where, err := g.publishPR(s)
	if err != nil {
		return where, err
	}
	if err := g.postStatus(s.SHA, s.Gate); err != nil {
		return where, fmt.Errorf("the pull request is in place (%s), but posting the factory/gate status on %s failed: %w", where, short7(s.SHA), err)
	}
	if s.Issue > 0 {
		if err := (Issues{g}).CommentOnce(s.Issue, state.ShippedMarker(s.ID), state.ShippedComment(s.ID, where)); err != nil {
			return where, fmt.Errorf("the pull request is in place (%s), but commenting issue #%d failed: %w", where, s.Issue, err)
		}
	}
	return where, nil
}

// newGitHub is the github forge run in dir with the tool's environment;
// gate --base takes it without forgeFor, whose none needs an item.
func newGitHub(env Env, dir string) github {
	return github{dir: dir, env: childEnv(env)}
}

// postStatus posts factory/gate on sha with gh api; its target_url is
// st.Path at that sha on the repository gh names, and none when st.Path
// is empty.
func (g github) postStatus(sha string, st GateStatus) error {
	args := []string{"api", "--method", "POST", "repos/{owner}/{repo}/statuses/" + sha,
		"-f", "state=" + st.State, "-f", "context=factory/gate", "-f", "description=" + st.Description}
	if st.Path != "" {
		out, err := g.gh("repo", "view", "--json", "url", "--jq", ".url")
		if err != nil {
			return err
		}
		url := strings.TrimSpace(string(out))
		if url == "" {
			return fmt.Errorf("gh repo view gave no repository URL")
		}
		args = append(args, "-f", "target_url="+url+"/blob/"+sha+"/"+st.Path)
	}
	_, err := g.gh(args...)
	return err
}

// gateState is the state of the factory/gate status on sha, from
// GitHub's combined status (the latest per context), or "" when it has
// none. gate --base reads it for its own report (D-045 §3).
func (g github) gateState(sha string) (string, error) {
	out, err := g.gh("api", "repos/{owner}/{repo}/commits/"+sha+"/status?per_page=100")
	if err != nil {
		return "", err
	}
	var combined struct {
		Statuses []struct {
			Context string `json:"context"`
			State   string `json:"state"`
		} `json:"statuses"`
	}
	if err := json.Unmarshal(out, &combined); err != nil {
		return "", fmt.Errorf("the combined status of %s: %w", short7(sha), err)
	}
	for _, s := range combined.Statuses {
		if s.Context == "factory/gate" {
			return s.State, nil
		}
	}
	return "", nil
}

func short7(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func (g github) publishPR(s Shipment) (string, error) {
	f, err := os.CreateTemp("", "factory-pr-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(s.Body); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	out, err := g.gh("pr", "list", "--head", s.Branch, "--state", "open", "--json", "number,url,isDraft", "--limit", "1")
	if err != nil {
		return "", err
	}
	var prs []ghPR
	if err := json.Unmarshal(out, &prs); err != nil {
		return "", fmt.Errorf("gh pr list: %w", err)
	}
	if len(prs) == 0 {
		args := []string{"pr", "create", "--head", s.Branch, "--base", s.Base, "--title", s.Title, "--body-file", f.Name()}
		if s.Draft {
			args = append(args, "--draft")
		}
		out, err := g.gh(args...)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(out)), nil
	}
	pr := prs[0]
	n := strconv.Itoa(pr.Number)
	if _, err := g.gh("pr", "edit", n, "--body-file", f.Name()); err != nil {
		return "", err
	}
	switch {
	case pr.IsDraft && !s.Draft:
		_, err = g.gh("pr", "ready", n)
	case !pr.IsDraft && s.Draft:
		_, err = g.gh("pr", "ready", "--undo", n)
	}
	return pr.URL, err
}

func (g github) gh(args ...string) ([]byte, error) {
	bin, err := lookAbs("gh", g.env)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = g.dir
	cmd.Env = g.env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// lookAbs finds an executable name in the PATH of env, absolute entries
// only, as childEnv leaves it.
func lookAbs(name string, env []string) (string, error) {
	var path string
	for _, kv := range env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			path = p
		}
	}
	for _, d := range filepath.SplitList(path) {
		if !filepath.IsAbs(d) {
			continue
		}
		p := filepath.Join(d, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s is not on PATH", name)
}
