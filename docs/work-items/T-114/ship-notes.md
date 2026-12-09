# T-114 ship notes

`make dist` now writes `dist/SHA256SUMS` beside the binaries (AC-1). Origin/main merged clean; `make check` is green after the merge. The item read `verified` (tests judge passed at 6a5edb6) and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run here.

Test plan: `make check` (lint, every test, build).

Gotchas: none.

## Not checked

None.
