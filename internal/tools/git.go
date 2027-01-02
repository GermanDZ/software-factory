package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// git runs git in dir for a built-in tool and returns its stdout. Every
// value goes in as its own argument, never through a shell, so a branch or
// file name is data whatever it holds (D-012 §2). The error carries git's
// stderr. It runs no hook (noHooks, BUG-034).
func git(dir string, args ...string) ([]byte, error) {
	return gitInput(dir, nil, args...)
}

// gitInput is git with stdin, as git runs it.
func gitInput(dir string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append(noHooks[:len(noHooks):len(noHooks)], args...)...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// noHooks goes before every git command a tool starts: core.hooksPath at
// /dev/null turns off every hook, the ones --no-verify leaves (post-merge,
// post-checkout, reference-transaction) included. A session may run git
// config in a worktree, and the setting reaches every worktree of the
// clone; a hook it planted would run with the operator's credentials at
// the next commit, merge or push a tool makes (BUG-034, D-204).
var noHooks = []string{"-c", "core.hooksPath=/dev/null"}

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

// worktreeEntry is one entry of git worktree list --porcelain.
type worktreeEntry struct {
	Path string
	// Branch is the full ref it is on, "" when detached.
	Branch string
	Bare   bool
	Locked bool
}

// listWorktrees is every entry of git worktree list --porcelain for the
// repository dir is in, the main worktree first, bare ones included.
func listWorktrees(dir string) ([]worktreeEntry, error) {
	out, err := git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var list []worktreeEntry
	for _, block := range strings.Split(strings.TrimSpace(string(out)), "\n\n") {
		var w worktreeEntry
		for _, l := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(l, "worktree "):
				w.Path = strings.TrimPrefix(l, "worktree ")
			case strings.HasPrefix(l, "branch "):
				w.Branch = strings.TrimPrefix(l, "branch ")
			case l == "bare":
				w.Bare = true
			case l == "locked", strings.HasPrefix(l, "locked "):
				w.Locked = true
			}
		}
		if w.Path != "" {
			list = append(list, w)
		}
	}
	return list, nil
}

// hereIn is the worktree of list that holds dir, the deepest when they
// nest, as git rev-parse --show-toplevel in dir says; "" when none does.
func hereIn(list []worktreeEntry, dir string) string {
	d, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return ""
	}
	best, depth := "", -1
	for _, w := range list {
		if w.Bare {
			continue
		}
		p, err := filepath.EvalSymlinks(w.Path)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(p, d)
		if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
			continue
		}
		if n := len(p); n > depth {
			best, depth = w.Path, n
		}
	}
	return best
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

// shaRe is a full object name: what it names never changes.
var shaRe = regexp.MustCompile(`^[0-9a-f]{40}$|^[0-9a-f]{64}$`)

// showAt is git show <sha>:<rel> in wt. A full sha's file is read through
// the engine's git cat-file, which needs no process of its own, since an
// object named by its sha is the same whenever it is read (T-086); any
// other name, or a Env with no engine, asks git show.
func showAt(env Env, wt, sha, rel string) ([]byte, error) {
	if env.Engine == nil || !shaRe.MatchString(sha) {
		return git(wt, "show", sha+":"+rel)
	}
	b, ok := env.Engine.Show(sha, rel)
	if !ok {
		return nil, fmt.Errorf("git show %s:%s: no such path at %s", sha, rel, sha[:7])
	}
	return b, nil
}

// toplevel is the root of the checkout dir is in.
func toplevel(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// commitFile writes body to rel under dir, a checkout, and commits that
// path alone with msg when its content changed; it reports whether it
// committed. Nothing else staged or changed in dir goes into the commit.
func commitFile(dir, rel string, body []byte, msg string) (bool, error) {
	return commitFiles(dir, []fileBody{{rel, body}}, msg)
}

// fileBody is one file a tool commits: its slash path below the checkout
// and its content.
type fileBody struct {
	Rel  string
	Body []byte
}

// commitFiles writes each file under dir, a checkout, and commits those
// paths alone in one commit with msg when any of them changed; it reports
// whether it committed. Nothing else staged or changed in dir goes into
// the commit. The commit is a plain git commit, so it honours the
// operator's commit.gpgsign and user.signingkey.
func commitFiles(dir string, files []fileBody, msg string) (bool, error) {
	changed := false
	rels := make([]string, 0, len(files))
	for _, f := range files {
		if err := noSymlinkBelow(dir, f.Rel); err != nil {
			return false, err
		}
		rels = append(rels, f.Rel)
		p := filepath.Join(dir, filepath.FromSlash(f.Rel))
		if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, f.Body) {
			if out, err := git(dir, "status", "--porcelain", "--", f.Rel); err == nil && len(bytes.TrimSpace(out)) == 0 {
				continue
			}
		}
		changed = true
	}
	if !changed {
		return false, nil
	}
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.Rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return false, err
		}
		if err := os.WriteFile(p, f.Body, 0o644); err != nil {
			return false, err
		}
	}
	if _, err := git(dir, append([]string{"add", "--"}, rels...)...); err != nil {
		return false, err
	}
	if _, err := git(dir, append([]string{"commit", "--quiet", "-m", msg, "--"}, rels...)...); err != nil {
		return false, err
	}
	return true, nil
}

// noSymlinkBelow refuses rel when a component of it below dir is a
// symlink: a tool never writes through a symlink a branch committed.
// Every component must be a real directory or file, or not exist yet.
func noSymlinkBelow(dir, rel string) error {
	cur := dir
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("%q is not a path a tool writes", rel)
		}
		cur = filepath.Join(cur, part)
		if fi, err := os.Lstat(cur); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s is a symlink; a tool writes no file through one", cur)
		}
	}
	return nil
}

// signedCommit reports whether the commit rev in dir carries a signature:
// a gpgsig or gpgsig-sha256 header in the commit object. It says nothing
// about whether the signature verifies, which is the reader's to check
// with their own allowed signers (D-022).
func signedCommit(dir, rev string) (bool, error) {
	out, err := git(dir, "cat-file", "commit", rev)
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "gpgsig ") || strings.HasPrefix(line, "gpgsig-sha256 ") {
			return true, nil
		}
	}
	return false, nil
}

// dirtyWorktree refuses when a tracked file in dir has a change not
// committed, or when dir holds a file git neither tracks nor ignores, so
// what a tool runs and records is a commit: a source file a session wrote
// and never added would pass the gate in the worktree and be missing from
// the commit it records (BUG-035). Ignored files (a build's output) pass;
// each untracked file is named, not only its directory.
func dirtyWorktree(dir string) error {
	out, err := git(dir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return err
	}
	if s := strings.TrimSpace(string(out)); s != "" {
		return fmt.Errorf("%s has uncommitted changes or untracked files; commit, discard or ignore them first:\n%s", dir, s)
	}
	return nil
}

// MainWorktree is the repository's main worktree, whichever of its
// worktrees dir is in (the runner's sweep runs there, T-088).
func MainWorktree(dir string) (string, error) { return mainWorktree(dir) }
