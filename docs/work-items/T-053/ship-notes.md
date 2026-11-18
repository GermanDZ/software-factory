# Ship notes T-053

The tests judge passed 61cde00 with no findings; no commit outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run here. Gate and smoke pass at a8a7f06 (`make check`, `make smoke`).

Test plan: `factory gate T-053` (full `make check`), `factory evidence T-053`.

Gotchas: every worktree path goes through `Adapter.WorktreePath`; a new tool that builds a path by hand would miss `{id}`.

## Not checked

- Kaze's own `bin/worktree` is not run; only a temporary repository with `../w-{id}` is.
