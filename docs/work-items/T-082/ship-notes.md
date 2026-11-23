# T-082 ship notes

## Summary

Ship on a verified head: the tests judge passed at 9fe1e21 with no findings; no commits outside `docs/work-items` since, so `/code-review` was not run. `git merge origin/main` was already up to date (the fetch failed here for want of credentials). `make check` passes. AC-5 is `[tried]` and ships open.

Test plan: `make check` (lint, every test including `tools/stage`, build).

Gotchas: the stage tests copy tracked files and run `make stage` from a tree with no `.git`; keep the script free of `git describe`.

## Not checked

- Nit: `make stage`'s cleanup on a failure partway (the `EXIT` trap that empties the stage) has no test: no test makes `go build` or a seed's git command fail after the stage directory is written without changing the script. Read in review; a refusal before anything is written is tested (AC-3).
- Nit: `make stage GO=<toolchain>` passing `$(GO)` through to the script is not tested; it only changes which `go` binary builds the stage.
