## Summary

`factory adopt <repo>` surveys an existing repository, opens one pull request there and checks that its items read and its gate passes in a worktree its own commands make. Ship ran the gate after merging the base (pass, smoke pass). The tests judge passed 7fc4532 with no findings; no branch commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer were not run.

## Test plan

`factory gate T-036` (`make check`, `make smoke`); `factory evidence T-036`.

Gotchas: `factory adopt` refuses while `chore/adopt-factory` exists anywhere; a failed run is cleared by deleting the remote and local branch and the worktree.

## Not checked

- Important: `factory adopt`'s gate check runs the unmerged adopt branch's `commands.worktree` and `commands.gate`, which the session just wrote, with the operator's environment (PATH cut to absolute entries). AC-2 requires running them; it is the same trust `factory gate` gives a branch's commands, and the physical view's trust boundaries say so. No sandbox, no pinning of the sha the session pushed against a third party moving the branch between push and fetch.
- Nit: the commands check accepts any text after `scripts/<name> ` (AC-2 allows arguments), so `scripts/smoke && other` passes; only `worktree` and `gate` are run by the check, so a broken `test` or `smoke` script is found by the first build or ship, not by `factory adopt`.
- Nit: the worktree command and the gate run with no overall timeout, as `factory gate`'s do; a gate that hangs keeps `factory adopt` waiting, and the run-log line is written only once it returns.
- Nit: the scratch worktree is detached, so a gate script that reads the current branch or its upstream sees `HEAD`, unlike in an item's worktree.
- Pre-existing: `adapter.DefaultBranch` falls back to `main` when `origin/HEAD` is unset, so on a clone whose default is `master` with no `origin/HEAD`, an adapter on `master` is not seen and the run fails at `git worktree add` with git's error rather than the AC-5 refusal; inception shares it. `git remote set-head origin -a` fixes the clone.
- Nit: `shellIn` repeats `tools.childEnv`'s PATH filter, and `AdoptBrief` and `adapterForAdopt` repeat `Inception`'s prompt rendering and default adapter; left as copies to keep `internal/tools` and `Inception` unchanged in this item.
- Not run: a real `factory adopt` session; the first run, on bugbunny-sim, spends money and opens a pull request in another repository (D-083).
