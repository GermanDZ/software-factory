package tools

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/GermanDZ/software-factory/internal/state"
)

// FileEdit is one file a steering commit writes, or removes (T-033, D-065).
type FileEdit struct {
	Path   string
	Body   []byte
	Remove bool
}

// CommitOnRef makes one commit of edits on top of ref's tip with git
// plumbing, in a temporary index: no worktree, no local branch, nothing
// of the person's checkout touched. It returns the commit's sha.
func CommitOnRef(dir, ref string, edits []FileEdit, msg string) (string, error) {
	tip, err := git(dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	parent := strings.TrimSpace(string(tip))
	idx, err := os.CreateTemp("", "factory-steer-index-*")
	if err != nil {
		return "", err
	}
	idx.Close()
	os.Remove(idx.Name()) // git makes it
	defer os.Remove(idx.Name())
	run := func(stdin []byte, args ...string) (string, error) {
		cmd := exec.Command("git", append(noHooks[:len(noHooks):len(noHooks)], args...)...)
		cmd.Dir, cmd.Env, cmd.Stdin = dir, append(os.Environ(), "GIT_INDEX_FILE="+idx.Name()), bytes.NewReader(stdin)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
		}
		return strings.TrimSpace(string(out)), nil
	}
	if _, err := run(nil, "read-tree", parent); err != nil {
		return "", err
	}
	for _, e := range edits {
		if strings.HasPrefix(e.Path, "/") || strings.Contains("/"+e.Path+"/", "/../") {
			return "", fmt.Errorf("refusing path %q", e.Path)
		}
		if e.Remove {
			if _, err := run(nil, "update-index", "--force-remove", "--", e.Path); err != nil {
				return "", err
			}
			continue
		}
		blob, err := run(e.Body, "hash-object", "-w", "--stdin")
		if err != nil {
			return "", err
		}
		if _, err := run(nil, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+e.Path); err != nil {
			return "", err
		}
	}
	tree, err := run(nil, "write-tree")
	if err != nil {
		return "", err
	}
	return run(nil, "commit-tree", tree, "-p", parent, "-m", msg)
}

// BaseRemote is the remote and branch a full remote-tracking base names:
// refs/remotes/origin/main gives origin and main.
func BaseRemote(base string) (remote, branch string, err error) {
	remote = remoteOf(base)
	if remote == "" {
		return "", "", fmt.Errorf("base %s names no remote", base)
	}
	return remote, strings.TrimPrefix(base, "refs/remotes/"+remote+"/"), nil
}

// PushSHA pushes sha to refs/heads/branch on remote, then fetches, so the
// engine reads what was pushed.
func PushSHA(dir, remote, sha, branch string) error {
	if !remoteName.MatchString(remote) || strings.HasPrefix(branch, "-") {
		return fmt.Errorf("refusing remote %q or branch %q", remote, branch)
	}
	if _, err := git(dir, "push", "--quiet", remote, sha+":refs/heads/"+branch); err != nil {
		return err
	}
	_, err := git(dir, "fetch", "--quiet", remote)
	return err
}

// OpenPR opens a pull request for a pushed branch no item claims: through
// gh under forge github, where it answers the pull request's URL; under
// forge none there is none, and it answers the branch.
func OpenPR(dir string, env []string, forge string, s Shipment) (string, error) {
	switch forge {
	case "github", "":
		return newGitHub(Env{Environ: env}, dir).publishPR(s)
	case "none":
		return s.Branch, nil
	default:
		return "", fmt.Errorf("forge %q is neither github nor none", forge)
	}
}

// NextID is factory next-id's answer for prefix: it fetches, then counts
// every ref, branch and worktree, as the tool does.
func NextID(e *state.Engine, prefix string) (string, error) {
	if _, err := checkPrefix([]string{prefix}); err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := (nextID{}).Run(Env{Engine: e, Stdout: &out, Stderr: io.Discard, Root: e.Root, Args: []string{prefix}}); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}
