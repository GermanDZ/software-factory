# T-095 ship notes

A walk's session now pushes origin to its stage's own bare `origin.git` instead of the runner's `no-push/nowhere.git`, so `factory claim` and `factory file` on the stage leave a branch (D-263, refining D-096). A stage with no `origin.git`, and every step's, judge's and study's session, stays locked as before.

At ship, `origin/main` added nothing to merge and the branch has no commit of its own outside `docs/work-items` since the tests verdict (7ed6a32), so `/code-review` did not run again.

## Test plan

- No tests were run in the ship session; the runner's `gate` runs after it.
- The tests judge at 7ed6a32 recorded `make smoke`, the two walk test functions, `./internal/environ` and `./tools/process` as passing.

Gotchas: a checkout whose own config sets `remote.origin.pushurl` is still pushed to under a session lock (`docs/gotchas.md`).

## Not checked

- Important: a walk session that leaves the stage and runs `factory claim` or a push in the operator's checkout now sees it succeed, the branch landing in the stage and the checkout keeping a local branch and an `origin/<branch>` tracking ref the forge does not hold. Left: the item's Notes and AC-3 choose the redirect for every repository over a failing push, the walk's step keeps the walker in the stage, and D-263 states the consequence for the owner judge.
- Pre-existing: a checkout whose own `.git/config` sets `remote.origin.pushurl` is still pushed to under every session lock, since git pushes to every push URL (`git help config`; read, not run). Left: the item keeps the other sessions' locks as they are; the trap is in `docs/gotchas.md`.
- Nit: AC-4 is `[tried]`, a paid walk after the merge; nothing here ran `factory walk J-7 session` with a real model.
