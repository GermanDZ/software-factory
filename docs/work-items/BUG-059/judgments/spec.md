---
judge: spec
verdict: pass
sha: ae47161b44fee1f06794f4ac927f3389f5c85a81
step_hash: 95d10e9d3084
release: v0.4.2-0.20270102161133-54b9086be49c
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 through `factory brief`'s stderr, stdout, `--json` and exit code in a fixture clone, and the brief a `factory step` session is given |
| 2 one session's worth | yes | one note made by the command, as `adapterNote` is, and two lines in the views |
| 3 scope in and out | yes | |
| 4 no open call | yes | the note on stderr is drafted in the Notes with what was rejected; which steps need none is given to the build, with the step's text as the rule |
| 5 within the vision | yes | the brief is the interface for any runner, a person included; no gate, check or stored state is added |

## Findings

None.

## Beside the verdict

For the build; none is a reason to fail.

`WorktreePath` takes the main worktree's root. `claim` resolves it through `mainWorktree` in `internal/tools/worktree.go`; `factory brief` run from another item's worktree must do the same, or the path printed is not the one claim would use.

AC-1 says the command is run as printed: a path or branch the shell would split needs quoting, and `--repo` may name a repository that is not the current directory, which a bare `git worktree add` would miss.

`git worktree add <path> <branch>` guesses the remote branch only when one remote holds it. `Worktree` names the remote itself (`--track -b <branch> -- <path> <remote>/<branch>`), which also works in a clone with two remotes.

A directory at the item's path that is not on the branch (the runner's detached worktree) is none of the three cases. `claim` tells it apart with `onBranch`; the note should not name it as the item's worktree, nor print a command that fails on it.

`factory claim` refuses an item that is done or parked, so the note for an item no branch claims should not send the reader there for one of those.
