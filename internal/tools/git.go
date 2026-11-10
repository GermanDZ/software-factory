package tools

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// git runs git in dir for a built-in tool and returns its stdout. Every
// value goes in as its own argument, never through a shell, so a branch or
// file name is data whatever it holds (D-012 §2). The error carries git's
// stderr.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// remoteName is what a remote's name may be to reach git as an argument:
// no leading '-', so git cannot read it as an option.
var remoteName = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]*$`)

// remoteOf is the remote a full remote-tracking base belongs to:
// refs/remotes/origin/main gives origin. It is "" for a base that is not
// under refs/remotes/ or whose remote's name git could read as an option;
// the base comes from the adapter, which any merged branch can change.
func remoteOf(base string) string {
	rest, ok := strings.CutPrefix(base, "refs/remotes/")
	if !ok {
		return ""
	}
	remote, _, ok := strings.Cut(rest, "/")
	if !ok || !remoteName.MatchString(remote) {
		return ""
	}
	return remote
}

// worktrees are the paths of every worktree of the repository dir is in,
// the main worktree first, as git worktree list --porcelain gives them. A
// bare repository's entry is left out.
func worktrees(dir string) ([]string, error) {
	out, err := git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, block := range strings.Split(string(out), "\n\n") {
		path, bare := "", false
		for _, l := range strings.Split(block, "\n") {
			if p, ok := strings.CutPrefix(l, "worktree "); ok {
				path = p
			}
			if l == "bare" {
				bare = true
			}
		}
		if path != "" && !bare {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// mainWorktree is the repository's main worktree, whichever of its
// worktrees dir is in: the first entry of git worktree list.
func mainWorktree(dir string) (string, error) {
	out, err := git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(string(out), "\n")
	path, ok := strings.CutPrefix(first, "worktree ")
	if !ok || path == "" {
		return "", fmt.Errorf("git worktree list in %s names no worktree", dir)
	}
	return path, nil
}

// toplevel is the root of the checkout dir is in.
func toplevel(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
