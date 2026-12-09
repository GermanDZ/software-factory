---
judge: tests
verdict: pass
sha: bc11c25133bd9612a06f6c161c6581a74a80afd0
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/gatetest/untracked_test.go:15` `TestGateUntracked` "BUG-035 AC-1: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/gatetest 1.871s` (On base: red (fails)) |
| AC-2 | `cmd/factory/prtest/untracked_test.go:13` `TestPRUntracked` "BUG-035 AC-2: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 1.425s` (On base: red (fails), `factory pr exited 0, want 1: pr: pushed feat/T-1-ship-it`) |
| AC-3 | `cmd/factory/gatetest/untracked_test.go:43` `TestGateUntracked` "BUG-035 AC-3: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/gatetest 1.871s` (On base: red only because AC-1 shares its package; the criterion is behaviour the base already had, `--untracked-files=no`, kept as a regression guard) |
| smoke | `make smoke` | `smoke: pass` |

AC-1 runs `factory gate` on a fixture clone with a real untracked `stray.go` and a nested `pkg/deep/new_test.go`, and checks the exit, the file named on stderr, the gate command's marker file absent, no `gate.md`, the branch not moved. AC-2 runs `factory pr` with a fake `gh` and checks the exit, the named path, no push of HEAD and no `gh` call; on the base it pushed and opened a pull request. AC-3 commits a `.gitignore` for `/out/`, leaves `out/factory`, and reads the gate's record at `result: pass` with the command run in the worktree. Each asserts output the binary produced, not a value the test handed it. `go test ./internal/tools` and `make test` (TEST_P=8) are green at this head.

D-190 is a new file and supersedes D-021 §1's last sentence by name; D-021 is not edited. The item's `status: in-progress` claims nothing beyond the tests.

| Rule | Holds |
|------|-------|
| R-3 | held: both files sit in their command group's package (`gatetest`, `prtest`), define no new helpers (they reuse the package's `shipRepo`, `shipPRRepo`, `toolsWrite`, `claimGit`), and call `t.Parallel()` first in the test and each subtest |
| R-4 | held: the change under `internal/tools` is one `git status` flag and an error message; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |

## Findings

- Nit: docs/architecture/development-view.md:153: the `factory gate`, `factory evidence` (:155) and `factory pr` (:156) rows, and `docs/architecture/scenarios/17.md:7`, still give the precondition as "no modified tracked file", which no longer says that an untracked file git does not ignore is refused too; add "and no untracked file git does not ignore (D-190)" to each.
