---
judge: tests
verdict: pass
sha: 16b5ccc0cc144215f4ef8206dd457de12c122b97
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/claimundo_test.go:46` `TestClaimUndoFails` "T-108 AC-1: …new worktree cannot be removed…" | `--- PASS` (0.86s); `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 1.535s`; On base: red (fails) |
| AC-2 | `cmd/factory/claimtest/claimundo_test.go:81` `TestClaimUndoFails` "T-108 AC-2: …branch cannot be deleted…" | `--- PASS` (1.01s); On base: red (fails) |
| AC-3 | `cmd/factory/claimtest/claimundo_test.go:107` `TestClaimUndoFails` "T-108 AC-3: a claim in "+name+" …" (new worktree and runner's worktree) | both `--- PASS` (0.74s); On base: red, but at file granularity (the package's other T-108 subtests fail there); the criterion says "as before" and describes the base's message, which the base already printed word for word |
| AC-4 | `cmd/factory/claimtest/claimundo_test.go:63` `TestClaimUndoFails` "T-108 AC-4: …worktree cannot be detached…" | `--- PASS` (0.84s); On base: red (fails: base says "put back" and lacks "index.lock") |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the built binary (`toolsRun(bin, …)`) on a real clone whose origin's pre-receive hook refuses the push and, while claim's branch and worktree exist, plants a git lock (`worktrees/T-2/locked`, `worktrees/T-2/index.lock`, `refs/heads/<branch>.lock`) that makes the one cleanup step fail. The assertions read claim's stderr for the code's own clauses ("worktree was kept", "worktree was kept on <branch>", "branch was kept") and git's reasons ("git worktree remove", "locked", "git switch", "index.lock", "git branch", ".lock", "policy: closed"), none of them handed in by the test, and check the repository afterwards (worktree still registered, still on the branch, branch ref still present). Deleting `undone.clause`'s failure branches turns AC-1, AC-2 and AC-4 red, as the On base column shows. Also run: `go test -count=1 ./internal/tools ./tools/process` ok; `TestClaimPushFails` (BUG-030) still passes.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: Pre-existing: setStatus and commit failure paths still discard undo's result (16b5ccc) | left |
| Not checked: Nit: when the worktree step fails, `branch -D` fails too (16b5ccc) | left |
| Not checked: Nit: a partly failed `worktree remove --force` is still said "kept" (16b5ccc) | left |
| Not checked: Nit: kept-branch and kept-worktree wording gives no remedy (16b5ccc) | left |
| Not checked: Nit: AC-2's ref-lock trick holds only under the files ref backend (16b5ccc) | left |
| Not checked: Nit: scenario 12 does not quote the two AC-3 subtests (16b5ccc) | left |
| Not checked: R-3 helper prefix `undoRepo` holds (16b5ccc) | left |

No earlier tests verdict exists on this branch; the ship notes' lines were written after the last code commit (e2158228), and no commit since changed the files they name.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new file is in `claimtest`, its helper `undoRepo` is named for `claimundo_test.go` as `pushGit` is for `claimpush_test.go`, and the test and every subtest call `t.Parallel()` first, with no `t.Setenv`, `os.Chdir` or package variable |
| R-4 | held: `internal/tools/claim.go`'s change adds no `os.Stdout`, `os.Getenv` or bare `exec.Command`; undo's steps go through the package's `git` helper |

Docs: `docs/architecture/scenarios/12.md` step 5 describes the new cleanup clause (`tools.undone`) and quotes the AC-1, AC-2 and AC-4 tests; no other view or doc names the "put back" wording or `pushFailed`. No decision file is changed. The item's `status: in-progress` claims nothing beyond the tests.

## Findings

- no findings
