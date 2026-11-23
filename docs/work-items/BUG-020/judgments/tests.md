---
judge: tests
verdict: pass
sha: a6938bd71c81afb8271392b0d5ff4f969f3e9dcf
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123074030-45c995d7e9ff
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/filed_test.go:121` `TestPushFiledOnlyTheSessionsFilings/BUG-020 AC-1` | `ok github.com/GermanDZ/software-factory/internal/runner 64.565s`; On base red (fails) |
| AC-2 | `internal/runner/filed_test.go:135` `…/BUG-020 AC-2` | same run, ok; On base red (fails) |
| AC-3 | `internal/runner/filed_test.go:154` `…/BUG-020 AC-3` | same run, ok; On base red (fails) |
| AC-4 | `internal/runner/file_test.go:166` `TestFileReadsANewItem/BUG-020 AC-4` | same run, ok; On base red (fails) |
| AC-5 | `internal/runner/filed_test.go:168` `…/BUG-020 AC-5` | same run, ok; On base red: a failed assertion (`origin has docs/T-9-file`, `tool runs "push open-pr push open-pr"`, `T-9: tool push ok`) |
| AC-6 | `internal/runner/filed_test.go:182` `…/BUG-020 AC-6` | same run, ok; On base the package reads red, but run alone on 45c995d with the branch's test files it is `ok` (1.465s): the criterion states behaviour the base already had, as the item's build-stop note says (the overlay reads only the item a branch is named after, so T-8 on `feat/T-7-x` is never read and the after list's `push` carries it); it pins that boundary, not a change |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the real `runner.Step` or `runner.File` on a fixture clone with a bare origin; the fake session makes the other worktree, commits and branches with real git, and the assertions read the bare origin's refs, the run log's entry and the progress output the runner wrote. `go test -count=1 ./internal/dashboard` (the fakes changed to remove their worktree) is `ok` too.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a filing branch the session's own worktree or the main checkout still holds is not pushed (ship-notes Not checked) | left |
| Important: under `factory file`, a filing only on origin gets no `open-pr` run now (ship-notes Not checked) | left |
| Important: a new id also matching a branch `Engine.Ref` prefers is not pushed (ship-notes Not checked) | left |
| Nit: `factory file` ends "on no branch pushed to origin" without saying why (ship-notes Not checked) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: `runner.go`'s new `heldBranches` and `pushFiled` read git through `gitOut`; no `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)`; progress goes to `r.Out` |

D-136 is a new file narrowing D-121 §1 without editing it; the process view's runner flow and extension table and `docs/gotchas.md` follow the change; the item's `status` is `in-progress`.

## Findings

- no findings
