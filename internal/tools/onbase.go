package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// The On base column (T-017): each row's test lines run again on the
// base's code, the merge base of HEAD and the adapter's base, with every
// file at HEAD matching test_globs laid over it, in a detached scratch
// worktree in the operator's temporary directory. It reports and gates
// nothing: the exit stays the head's (D-001, D-021 §3).

// The base column's words. They never read pass, so a count of "| pass |"
// stays a count of head results.
const (
	baseGreen        = "green"
	baseFails        = "red (fails)"
	baseNoBuild      = "red (does not build)"
	baseFailsOrBuild = "red (fails or does not build)"
)

// redRank orders the reds: the strongest is reported when a row's files
// differ. green and not run (…) rank 0.
func redRank(r string) int {
	switch r {
	case baseFails:
		return 3
	case baseFailsOrBuild:
		return 2
	case baseNoBuild:
		return 1
	}
	return 0
}

// fillBase sets Base on every row of ev, whose rows' naming files are
// files (same order), from the item's worktree wt at its HEAD sha. It
// never returns an error: what keeps it from running is the column's word,
// and the reason goes to stderr.
func fillBase(env Env, wt, sha string, ev *Evidence, files [][]string) {
	set := func(word string) {
		for i := range ev.Rows {
			if ev.Rows[i].Base == "" {
				ev.Rows[i].Base = word
			}
		}
	}
	// A row the head could not run keeps its own word.
	runnable := false
	for i, r := range ev.Rows {
		if r.Result == "none" || strings.HasPrefix(r.Result, "not run") || PersonsWord(r.Result) {
			ev.Rows[i].Base = r.Result
		} else {
			runnable = true
		}
	}
	if !runnable {
		return
	}
	mb, err := mergeBase(env, wt, sha)
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: evidence: on base: %v\n", err)
		set("not run (no merge base)")
		return
	}
	dir, cleanup, err := scratchTree(env, wt, sha, mb)
	defer cleanup()
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: evidence: on base: %v\n", err)
		set("not run (no scratch tree)")
		return
	}
	// The branch's tests over the base: locked, as on the head (BUG-033).
	vars, done, err := lockedEnv(env)
	defer done()
	if err != nil {
		fmt.Fprintf(env.Stderr, "factory: evidence: on base: %v\n", err)
		set("not run (no environment)")
		return
	}
	ev.BaseSHA = mb
	build := strings.TrimSpace(env.Engine.Adapter.Commands["test_build"])
	ev.BaseSplit = build != ""
	ran := map[string]string{} // expanded test line → base word
	sh := func(line string) bool {
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = dir
		cmd.Env = vars
		cmd.Stdout, cmd.Stderr = env.Stderr, env.Stderr
		return cmd.Run() == nil
	}
	run := func(line, file string) string {
		if w, done := ran[line]; done {
			return w
		}
		w := baseGreen
		if !sh(line) {
			w = baseFailsOrBuild
			if build != "" {
				w = baseNoBuild
				if b, ok := expandTest(build, file); ok && sh(b) {
					w = baseFails
				}
			}
		}
		ran[line] = w
		return w
	}
	for i := range ev.Rows {
		r := &ev.Rows[i]
		if r.Base != "" {
			continue
		}
		r.Base = baseGreen
		for _, f := range files[i] {
			line, ok := expandTest(ev.Command, f)
			if !ok {
				if r.Base == baseGreen {
					r.Base = "not run (unsafe path)"
				}
				continue
			}
			if w := run(line, f); redRank(w) > redRank(r.Base) {
				r.Base = w
			}
		}
	}
}

// mergeBase is the merge base of the item's HEAD sha (in wt) and the
// base: the engine's when sha is a branch tip it listed against this
// base, read before anything wrote; else git's.
func mergeBase(env Env, wt, sha string) (string, error) {
	base := env.Vars.Base
	if base == "" || strings.HasPrefix(base, "-") {
		return "", fmt.Errorf("no base to read a merge base against")
	}
	if env.Engine != nil && base == env.Engine.Adapter.Base {
		if mb, ok := env.Engine.MergeBaseOf(sha); ok {
			return mb, nil
		}
	}
	out, err := git(wt, "merge-base", "HEAD", base)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// scratchTree makes a detached worktree of commit mb in a fresh temporary
// directory and checks out over it every file at sha matching the
// adapter's test_globs, as listed in wt (whose index is sha, since
// dirtyWorktree passed). cleanup removes the worktree and its directory and
// prunes git's record of it; it is safe to call whatever happened, and
// must be.
func scratchTree(env Env, wt, sha, mb string) (dir string, cleanup func(), err error) {
	cleanup = func() {}
	dir, err = os.MkdirTemp("", "factory-base-")
	if err != nil {
		return "", cleanup, err
	}
	cleanup = func() {
		_, err := git(wt, "worktree", "remove", "--force", dir)
		if err != nil {
			fmt.Fprintf(env.Stderr, "factory: evidence: on base: %v\n", err)
		}
		_ = os.RemoveAll(dir)
		if err != nil {
			// Only a remove that failed leaves git's record behind.
			_, _ = git(wt, "worktree", "prune")
		}
	}
	if _, err := git(wt, "worktree", "add", "--detach", "--quiet", dir, mb); err != nil {
		return dir, cleanup, err
	}
	args := append([]string{"ls-files", "-z", "--"}, env.Engine.Adapter.TestGlobs...)
	list, err := git(wt, args...)
	if err != nil {
		return dir, cleanup, err
	}
	if len(bytes.TrimRight(list, "\x00")) == 0 {
		return dir, cleanup, nil
	}
	_, err = gitInput(dir, list, "--literal-pathspecs", "checkout", sha, "--pathspec-from-file=-", "--pathspec-file-nul")
	return dir, cleanup, err
}
