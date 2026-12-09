---
judge: tests
verdict: pass
sha: d35a276f7979dd3f0478e4b8a93bcee82c7bff1f
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/claimsingle_test.go:34` `TestClaimSingleBranch` "T-107 AC-1: in a --single-branch clone, claim of an item the origin already holds names the holder's branch and makes no branch, worktree or push" (feat/T-2-held-elsewhere, fix/BUG-3) | `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 1.770s`; evidence: pass, On base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

AC-1 against the five questions: On base it fails on a real assertion, not a build error: the base's claim in the `--single-branch` clone makes its own branch, loses the push and prints D-173's "origin already holds fix/BUG-3 … run factory claim BUG-3 again", exactly the bug. The test runs the built binary (`toolsRun(bin, …)`) on a real bare origin, a full clone `w` that claims first and a real `git clone --single-branch` clone `s` whose refspec it checks is the base's alone. It asserts output the code produced (`claimed: <branch> (`, `worktree none`), that `s` has `refs/heads/main` alone and one worktree, that the origin's heads are unchanged (no push), that `s`'s fetch refspec is unwritten, and that a neighbour (`T-25`, `BUG-35`) claimed first does not stand for the item. With `claimFetch` reverted it would fail as the base run shows. `TestRefspecMaps` (`internal/tools/claim_test.go:68`, with a `testing/quick` property) covers `dropUnmapped`'s refspec reading: `ok github.com/GermanDZ/software-factory/internal/tools 1.541s`.

Diff checks: D-199 is a new decision file, accepted by the owner judge's verdict; D-173 is not edited (its consequence line on `--single-branch` clones is answered by D-199, as append-only requires). The development view, process view, scenario 12 (which names both tests) and gotchas are updated for `claimFetch` and `dropUnmapped`. The item reads `in-progress`, no more than the tests show.

| Rule | Holds |
|------|-------|
| R-3 | held: the new test is in `claimtest`, calls `t.Parallel()` first in the test and each subtest, and its one helper is a local closure (`single`); it reuses the package's `claimRepo`, `toolsRun`, `pushGit`, `claimWorktrees` |
| R-4 | held: `internal/tools/claim.go`'s additions start git through the package's `git` and `gitInput` helpers; no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: engine lists branches under `refs/remotes/origin/` alone, a base on another remote unread (ship-notes, fb954ee) | left |
| Not checked: `factory next-id` / `file` in a `--single-branch` clone fetch the base alone (ship-notes, fb954ee) | left |
| Not checked: a successful claim in a `--single-branch` clone leaves its branch with no tracking ref (ship-notes, fb954ee) | left |
| Not checked (Nit): `<type>/<ID>*` fetches neighbours, deleted after by `dropUnmapped` (ship-notes, fb954ee) | left |
| Not checked (Nit): only process.md §3's four branch types are fetched (ship-notes, fb954ee) | left |
| Not checked (Nit): a failed claim fetch's error echoes the `-c` refspecs (ship-notes, fb954ee) | left |

## Findings

- no findings
