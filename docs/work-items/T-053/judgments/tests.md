---
judge: tests
verdict: pass
sha: 61cde004a39bda8ff4efba159da01f043a1aa8ab
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/worktrees_test.go:11` (real binary: `claim`, `done`, `gate` in a temp repository with `session.worktrees: ../w-{id}`); `internal/adapter/worktree_test.go:20` | `ok github.com/GermanDZ/software-factory/cmd/factory 1.948s`; `ok github.com/GermanDZ/software-factory/internal/adapter 0.113s`. On base: red by failed assertion: claim makes `w-{id}/T-1` and `WorktreePath` gives `/r/repo-{id}/T-7`. |
| AC-2 | `internal/adapter/worktree_test.go:6` | `ok github.com/GermanDZ/software-factory/internal/adapter 0.113s`. On base: the file reads red only from AC-1's subtest beside it; AC-2's own subtest passes on the base. That is the base behaviour it describes ("as today"): the unchanged default `../<repo>-worktrees/<ID>`, relative and absolute directories, kept as a regression guard. |
| smoke | `make smoke` | `smoke: pass` |

Every worktree path (`tools.Worktree`, `claim`, `done`, the registry's worktree lookup used by `gate`, `evidence` and `pr`) goes through `Adapter.WorktreePath`, so the one branch covers them all. The physical view and gotchas name `{id}`; no decision is edited; `status: in-progress` claims no more than the tests show.

## Findings

- no findings
