---
judge: tests
verdict: pass
sha: 7afbe40e32f02143846a9ff6e1d824aad38d66fc
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261130095228-9d4a66f2e1d3
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/gitcalls_test.go:194` `TestGitStartsHalved`, "T-086 AC-1: factory status/next starts at most half…" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.595s`; logs `factory status: 7 git processes (17 at 9d4a66f)`, `factory next: 3 git processes (10 at 9d4a66f)`. On base: red, a failed assertion (`factory next: 10 git processes, want at most 5`), not a build failure |
| AC-2 | `cmd/factory/prtest/gitstarts_test.go:25` `TestToolGitStarts`, "T-086 AC-2: factory gate/evidence/pr T-1 starts at most half…" | `ok github.com/GermanDZ/software-factory/cmd/factory/prtest 2.579s`; logs gate 13 (26), evidence 11 (26), pr 15 (34). On base the evidence reads `does not build`, since `factorytest.GitStarts` is new. I copied `gitstarts.go` and the test onto an export of 589952a: the assertion fails there with 26, 26 and 34 starts, the constants exactly |
| AC-3 | `[tried]`, no test | waiting for a try. The mark is right: the criterion is wall-clock seconds on a quiet machine, which D-152 §2 keeps out of tests |
| smoke | `make smoke` | `smoke: pass` |

Both tests run the built binary (`factorytest.Bin` through `gcExec` and `GitStarts`) on real fixture repositories, with only `PATH` changed. They count the git starts the binary made. These counts are not values the test handed in, and the base's code gives counts over the bound. AC-1 also compares stdout with T-062's golden files, so the fewer starts did not change what `status` and `next` print. `make check` at this head is green (lint, every package, build: 2m47s wall on a loaded machine).

I read the engine and tools diff against the old behaviour and found no change in what is derived:

- `criteriaIn` matches `CriterionPattern`'s `<ID> AC-n([^0-9]|$)`, including an id preceded by other capitals.
- A merged branch is one whose single merge-base is its tip.
- `aheadByTrack` keeps the `0 / N>0` rule.
- `registeredIn` and `hereIn` keep `registered`'s and `toplevel`'s answers.
- `Built`'s copies are self-contained: `ClaimRepo` keeps `o.git`, `w`, `v` and `w-worktrees` under one root.

No test function, `t.Run` name or `AC-n` line is removed in the diff.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important (ship notes, 914dfd3): stage 3 moved only `ShipPRRepoFiles`, `ShipPRRepo` and `ShipPRRepoGate` onto `gitfixture.Built`. `ClaimRepo`, `ReviewRepo`, `OwnerRepo`, `NewMergeJudge`, `internal/state`'s `newRepo` and `internal/runner`'s builders were not moved | left: no commit since touched those files. It bears on the Scope and AC-3's try, not on a tested criterion |
| Nit (914dfd3): the per-package git-start counts before and after stage 3 were not taken | left |
| Nit (914dfd3): the AC-3 timings were taken on a loaded machine | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held. `hasWork` and the verdicts' currency are untouched. Only the overlay, `merged`, `ahead` and `missing` changed |
| R-3 | held. `prtest/gitstarts_test.go` and the new test in `statustest/gitcalls_test.go` call `t.Parallel()` first. Their helpers are item-prefixed (`t086ToolBaseline`, `t086Baseline`), and the shared `GitStarts` is exported from `factorytest` |
| R-4 | held. The new code in `cli` and `tools` prints on no process writer and reads no process env. Its git children keep the process's environment, which the development view allows |
| R-5 | held. No field was added to `adapter.Adapter` |

## Findings

- Nit: docs/architecture/development-view.md: the "Engine against real git" and "The real binary against real git" test-layer rows name none of the new tests (`internal/state/batchedreads_test.go`, `internal/gitfixture/built_test.go`, `internal/adapter/refs_test.go`, `TestGitStartsHalved`, `TestToolGitStarts`), though plan stage 3 says the build updates that layer. Add them to those rows.
