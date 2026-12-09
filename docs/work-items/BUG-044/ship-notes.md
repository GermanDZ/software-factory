# BUG-044 ship notes

## Summary

A step's after tools (`gate`, `pr`, `merge`) are skipped when its session was refused by the API: it ended in an `*APIError` after at most one turn and at zero cost. A session with more turns or any cost, including the 429 after 4 turns, still runs them. The tests judge passed at e82965b. The branch has no commits outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run here.

## Test plan

`git merge origin/main` was already up to date. `make check` passed: lint, every package's tests and the build.

Gotchas: `make check` takes more than 10 minutes on a busy machine, so run it in the background and poll.

## Not checked

- Nit: the skip applies to every step's `after:` list, not only the ship's (code review). A `merge` session the API refuses no longer lets its `merge` tool merge a green decision pull request, and a refused judge no longer lets `push` carry an earlier run's commit; both wait for the next run. Kept as the item's scope states it ("the after tools are skipped for an attempt whose session was refused") and recorded in D-197's consequences.
- Nit: whether the CLI's `num_turns` is cumulative over `--resume` is not known here; `neverRan` takes the attempt's turns as the reported value less the previous attempt's, or the reported value when it went down, so it holds either way. The resumed-refusal test uses cumulative totals only.
