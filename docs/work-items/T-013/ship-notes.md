## Summary

`factory gate`, `factory evidence` and `factory pr` are built-in tools; the ship step calls them and keeps the review, the fixes and the merge rule. Decision D-021 (proposed) records the choices.

## Test plan

- `make check` via `factory gate T-013`: pass at 3711755.
- `go test -count=1 ./cmd/factory -run 'TestGate|TestEvidence|TestPR'` and `go test -count=1 ./internal/brief ./steps`: ok.

## Review

Tests judge (67f9dcd): pass, no findings. `/code-review` (medium) findings: fixed the "last 1 lines" empty-output record. Left, not blocking:

- A gate stays "current" if the item file's criteria change after it ran (the item file is under items_dir; marking `status: done` must not stale it).
- A gate killed by a signal records `exit: -1` as a plain fail.
- A gate command that rewrites tracked files leaves the tree dirty, so `pr` refuses with a dirty-tree message.
- `evidence` with a test command that has no placeholder applies one whole-suite result to every row (by design, D-021 §3).
- The unsafe-path row label depends on grep order when a criterion has several test files.
- Output tee errors (closed pipe) can fail the gate run.
- Duplicate `acRe` aliases and a second worktree-list parser in `git.go`.
- A rejected non-fast-forward push shows git's raw error.

## Not checked

- CI on the forge: it does not run on this repository (billing).
- The real `gh` was not exercised by a test (a fake `gh` was); this pull request is its first real use.

## Gotchas

`factory gate` merges the base and commits on the branch; its `gate.md` sha is the head before that commit, so compare with `HEAD^`.
