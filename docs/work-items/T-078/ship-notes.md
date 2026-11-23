# T-078 ship notes

Summary: the base was already merged (origin/main unchanged, offline fetch refused); `make check` is green at this head. The branch has no commit of its own outside `docs/work-items` since the tests verdict's sha (6caa49d), so `/code-review` and the acceptance reviewer did not run. The verdict's one Nit (CLAUDE.md's command list lacks `factory study-design`) is left, not fixed: the edit is outside `docs/work-items` and would send the branch back to the tests judge for a one-line doc; the pull request carries it under Not checked.

Test plan: `make check` (lint, every test, build).

Gotchas: `factory study-design` refuses here until T-082 declares `product:`.

## Not checked

- Nit: when `product.Load` at the base fails for a git error rather than a fault (a broken `cat-file` stream, a missing blob), the prompt still lists the error as faults for the session to fix; telling the two apart needs `product.Load` to type its fault error, which `factory journeys` does not need either. Left: such a run is visible in the transcript and the run is no worse than the session reading broken files.
- Nit: a session that rewrites a file to an older blob neither the base nor the branch holds now counts as a change; the check compares blobs held, not the commits the session added (D-143 §4). Left: the owner reads the pull request, and a rename or a restore is still a change to review.
- Nit: the binary test's fake names its branch from the shell's `date +%F` and the runner from Go's clock, as `TestRetroCommand` does; a run across midnight would look at another day's branch. Left as in the retrospective's test; the runner's own tests use a fixed `Runner.Now`.
- Nit: a stuck design still leaves its pushed branch and pull request, as a retrospective does (written in D-143's consequences).
