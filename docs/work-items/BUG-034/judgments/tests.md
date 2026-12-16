---
judge: tests
verdict: pass
sha: 24f659961eeff60a993387317d1bab73eb45a9e7
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | cmd/factory/prtest/hooks_test.go:12 (`TestShipToolsRunNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 1.734s`; on base: evidence `red (does not build)`; by hand, base f4e0050 with `factorytest/hooks.go` and the test laid over: `FAIL` at hooks_test.go:46, "hooks ran during gate, done and pr" |
| AC-2 | cmd/factory/claimtest/hooks_test.go:13 (`TestClaimRunsNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/claimtest 7.341s`; on base by hand: `FAIL` at hooks_test.go:32, "hooks ran during factory claim" (and :51 for the new `--fetch` subtest) |
| AC-3 | cmd/factory/sessiontest/hooks_test.go:14 (`TestAdoptRunsNoHooks`) | `ok  github.com/GermanDZ/software-factory/cmd/factory/sessiontest 0.848s`; on base by hand: `FAIL` at hooks_test.go:47, "hooks ran during factory adopt" |
| smoke | `make smoke` | `smoke: pass` (gate.md's `## Smoke` at 1b09a8c: pass, exit 0) |

`factory evidence BUG-034` reads `pass` for all three at 24f6599 and `red (does not build)` on base, since the shared helpers `MarkHooks` and `HookMarks` sit in a non-test file (`cmd/factory/internal/factorytest/hooks.go`) the base lacks. Laying that file over the base along with the three test files shows the red is a failed assertion each time, not a build error. Each test runs the built binary on real temp repositories, checks that the command did its work (the gate's merge of the moved base, `done`'s commit, `pr create`; the claim's branch, commit and push; adopt's worktrees and branch), and reads marker files that the planted hooks themselves wrote. Since 7b84e83 the three AC subtests are unchanged; `5be86e4e` adds a `--fetch` subtest beside AC-2, and `1b09a8c4` moves BUG-030 AC-3's race from a client `pre-push` hook, which the claim now rightly never runs, to a `git` wrapper on PATH. `TestClaim` passes with it.

The gate record at 1b09a8c reads `fail`, on `TestLocked` in `internal/environ` alone, a package this branch does not change. That test fails 4 runs in 5 at HEAD and 1 in 5 at the base f4e0050, so the failure was already on the base (see the Pre-existing finding).

D-204 is the branch's own decision and is not on `origin/main`. `5be86e4e` edited it after its first owner verdict. The owner judge then judged it again at that text (`24f65996`, `docs/decisions/judgments/D-204.md`, sha `3d8641a6`). The base's decision log is untouched, so the append-only rule is not broken. The edit itself is the one 7b84e83's round asked the next round to judge. Its wording, which says the factory's fetches also run no hook and lists the other ways config can run a program as not covered, matches the code at `cli.go:197`, `:461` and `overrule.go:34`. The gotcha and the development view say the same.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: merge.go:204, push.go:58, runner.go:1358 pass their own `-c core.hooksPath=/dev/null` and the helper adds it too (7b84e83) | fixed in 5be86e4 |
| Not checked, Important: other config that makes git run a program (`core.fsmonitor`, filters, merge drivers, `gpg.program`, `core.sshCommand`) is out of scope, its own item (D-204 §4) (7b84e83) | left |
| Not checked, Nit: no test plants hooks for the steer's `CommitOnRef` or the runner's inbox push and study fetches (7b84e83) | left |
| Not checked, Nit: AC-3's `adoptFake` keeps its own git off hooks by rewriting three commands (7b84e83) | left |

## Review rules for this diff

| Rule | Holds |
|------|-------|
| R-3 | held: the new tests are in their command groups' packages (prtest, claimtest, sessiontest) and call `t.Parallel()` first. The shared `MarkHooks`/`HookMarks` are exported in `factorytest`. BUG-030 AC-3's rewrite in claim_test.go reads `os.Getenv("PATH")` but sets no process state |
| R-4 | held: the `cli` fetches go through `environ.Command(p.env, …)`. The runner's and the tools' changed `exec.Command("git", …)` calls start git, which keeps the process's environment by design. The diff adds no `os.Stdout`, `os.Getenv` or bare `gh` under these directories |

## Findings

- Pre-existing: internal/environ/locked_test.go:74: `TestLocked`'s `quick.Check` property fails on a generated `lockedInput{env: nil}` (seen as `#92: failed on input environ.lockedInput{env:[]string(nil)}`), 4 of 5 runs at HEAD and 1 of 5 at the base f4e0050. `Locked(nil, …)` takes a nil environment as the process's, so plain variables appear that `wantPlain` lacks. This turned the gate at 1b09a8c red. Smallest fix: make the generator never return a nil env (use `[]string{}`), or compare against `os.Environ()` when `in.env` is nil. File it with `factory file`.
