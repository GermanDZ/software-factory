# T-120 ship notes

## Measured

`bin/factory --offline --config .claude/factory.yml evidence T-120` on this branch, at a10870a, 2026-12-17, on an otherwise idle machine: 356 s wall for the head, the On base column and 10 mutants. The plan estimated 5 to 10 minutes, so `mutants_max` stays unset (10). Cells: AC-1 to AC-4 and AC-6 `3/10`, AC-5 `8/10`.

The engine reads `.claude/factory.yml` from `origin/main`, so until this branch merges, `factory evidence T-120` without `--config` prints no `Mutants` column, and the tests judge's run of it shows none. That is not AC-5 failing: AC-5's test runs a fixture module with this repository's `test`, `test_build` and `mutants` lines.

## Summary

`factory evidence` and `factory pr` gain a `Mutants` column when `commands.mutants` is set (`mutants_max`, default 10); this repository's mutator is `tools/mutants`, and the tests judge's step names the column (D-213 to D-215). The column is a report: no threshold, state or routing.

Ship round: `origin/main` was already merged (nothing to merge). `factory state T-120` read `verified` at 44cbfab, with no commit of the branch's own outside `docs/work-items` since the verdict, so `/code-review` and the acceptance reviewer did not run; the judge saw this head's code. The tests verdict's one Nit (`featureTo` and `deleteHelper` in `mutants_test.go` lack the `mutants` prefix) is left, not fixed: a fix outside `docs/work-items` sends the branch back to the judge for a rename that breaks nothing today; `pr` carries the line itself.

Test plan: the tests judge's run at 44cbfab (every row `pass`, `make smoke` pass, `./steps` and `./tools/process` ok); the build's `make check`; the gate runs after this session.

Gotchas: until this branch merges the engine reads `commands.mutants` from `origin/main`, so `factory evidence T-120` prints no `Mutants` column without `--config .claude/factory.yml`.

No pull request template is in the repository.

## Owed checks

None: no criterion is marked `[tried]`; the column is a report in the evidence table.

## Not checked

- Nit: a criterion proved by a command test (`cmd/factory/*test`) counts a mutant that breaks `bin/factory`'s build as killed. `test_build` compiles the test package, not the binary the tests build at run time, so its count is an upper bound (docs/gotchas.md). Telling them apart needs a build of the binary per mutant, which the plan did not ask for.
- Nit: `tools/mutants` mutates lines no test covers, and those mutants survive (D-214 §4). A coverage pass is left to a later item.
- Important (code review): a mutant that makes a test loop forever stalls `factory evidence` and `factory pr`: the mutant's lines run with no deadline, as the head's and the base's already do. Go's own `go test` stops at 10 minutes; a runner with no timeout does not. A deadline from the head's time, killing the process group, is left to a later item: the head and On base runs have the same gap.
- Important (code review): on this repository a mutant that only trips `go vet` reads killed, since `commands.test` runs vet and `test_build` passes `-vet=off`. Changing `test_build` also changes the On base column's `does not build`, which is the repository's call, not this item's.
- Nit (code review): a killed `factory evidence` (a Bash tool's timeout) skips its deferred cleanups and leaves a `factory-mutant-*` worktree registered, as it already leaves a `factory-base-*` one; `git worktree prune` clears it once the temporary directory is gone. The tests judge's step now asks for a timeout of up to ten minutes.
