## Summary

`factory sweep`, a built-in tool, removes each done item's worktree, its local and origin item branches and its local and origin `docs/<ID>-file` branches, all of them or none, only when every tip is an ancestor of the base and the worktree is clean. `factory run` runs the adapter's `commands.sweep` at the start of every round, the last `no item needs a session` round included; this repository names `bin/factory sweep` (D-159).

## How to try AC-5

After the merge, rebuild `bin/factory` in the main checkout (build to a temporary name and `mv` it in place: the kaze-dev session runs it), then run `bin/factory run --max 1`. Check `git worktree list` (no BUG-024, BUG-025, T-084, T-085), `git branch` (none of their `fix/`, `feat/` or `docs/<ID>-file` branches), `git ls-remote origin` (no `docs/BUG-024-file`, `docs/T-085-file`), and that T-057's worktree and `chore/T-057-…` are still there. The first sweep removes many old local filing and item branches at once, one `sweep: swept …` line each; any not an ancestor of the base prints `sweep: kept …` once per run.

Ship review: no commit of the branch's own outside `docs/work-items` since the tests verdict's sha e8db480 (the base merge was already up to date; `git fetch` has no credentials here, so the base is the local `origin/main`), so `/code-review` did not run and the sf-ac-reviewer agent was not started. Test plan: `make check`. The repository has no pull request template.

Gotchas: none new.

## Not checked

- Nit: the race between the sweep's ancestor check and its origin push is not reached from outside; `TestSweepDeleteArgs` checks the push carries `--force-with-lease` on the sha the check read, so a commit pushed in between is never deleted.
- Nit: a done item's worktree is clean for the sweep when `git status --porcelain --untracked-files=all` is empty, so gitignored files there (a `.env` that `commands.worktree` copied, a build output) are removed with it; `git worktree remove` without `--force` removes them too. Left so: those files are copies or outputs, and keeping every worktree that holds one would keep nearly all of them.
- Nit: `internal/tools/sweep.go:113` `sweepRefs` ranges over a map, so when two of an item's refs are unmerged the `kept` line may name either one from run to run. Left: the line is correct either way, the runner prints each distinct line once, and a fix outside `docs/work-items` would send the branch back to the tests judge for a message-order nit.
