---
judge: tests
verdict: pass
sha: a0ad5b5dc777c23c489ad3be11fa09785c613394
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory/claimtest/sharedfixtures_test.go:73` (`TestClaimRepoBuiltOnce`) | pass at the head; on the base red by its assertion: "the second ask started git 10 times, want 0". Real git behind a logging `git` on `PATH`; the test fails if the log records nothing for a commit and a push, so an empty log cannot pass it. A real push from the first `w` is absent from the second origin (`cat-file -e`), and `w2` and `v2` point at their own origin. Other items or adapter lines give another fixture. |
| AC-2 | `cmd/factory/claimtest/sharedfixtures_test.go:114` (`TestPlugRepoBuiltOnce`) | pass at the head; on the base red by its assertion: "the second ask started git 5 times, want 0". Same isolation and log checks. |
| AC-3 | none, `[tried]` | waiting for a try; the mark is right: it compares wall clocks across the merge commit on an idle machine. |
| smoke | `make smoke` | `smoke: pass` |

Mutants read `0/0` for both criteria: the three mutants made did not build (all at `ship.go:107`, a `+` on strings turned into `-`), so the column says nothing either way.

Both tests were also run by name with `-v`: both ran and passed, neither skipped. As the fixtures reach every command-test package, the other five (`gatetest`, `mergetest`, `prtest`, `sessiontest`, `statustest`) were run at the default parallelism and passed; `claimtest` passed whole in the evidence, and `internal/gitfixture` and `tools/process` passed. `tools/process` was red once under `make test-fast FAST_PKGS=...`: that override reaches `TestTestFast`'s own `make` dry run (reproduced with `MAKEFLAGS` set). It passes with plain `go test`, so it is not the branch's fault. `cmd/factory`, which calls `PlugRepo` too, passed.

## Earlier findings

No earlier tests verdict exists on this branch; these are the ship notes' Not checked lines.

| Finding (round's sha) | Now |
|-----------------------|-----|
| `make test-churn` above its bound of 140,000, 143,068 files on this branch (ship notes) | left: the reason is given there and in D-252, and `tools/churn` and `gitfixture.Built` are unchanged; not measured again here |
| AC-3 not tried (ship notes) | left: a person's try after the merge |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | in part: the new file is in `claimtest`, the claim group's package, and both tests are serial because `logGit` calls `t.Setenv`; its helpers carry no prefix of the file's own (the Nit below) |

## Documents

| Check | Result |
|-------|--------|
| decisions | D-252 is a new file, accepted by its owner verdict; no existing decision is edited |
| docs | the development view's `internal/gitfixture` row and the gotcha on borrowed objects are updated and match the code |
| item status | `in-progress`, no more than the tests show |

## Findings

- Nit: cmd/factory/claimtest/sharedfixtures_test.go:16: the helpers `logGit`, `pushFrom`, `originOf` and `ownRepo` carry no prefix of their file's own, as R-3 asks so that files from parallel branches compile together; nothing in `claimtest` collides with them today; rename them with one prefix (`sharedLogGit`, `sharedPushFrom` and so on)
