# T-120 ship notes

## Measured

`bin/factory --offline --config .claude/factory.yml evidence T-120` on this branch, at a10870a, 2026-12-17, on an otherwise idle machine: 356 s wall for the head, the On base column and 10 mutants. The plan estimated 5 to 10 minutes, so `mutants_max` stays unset (10). Cells: AC-1 to AC-4 and AC-6 `3/10`, AC-5 `8/10`.

The engine reads `.claude/factory.yml` from `origin/main`, so until this branch merges, `factory evidence T-120` without `--config` prints no `Mutants` column, and the tests judge's run of it shows none. That is not AC-5 failing: AC-5's test runs a fixture module with this repository's `test`, `test_build` and `mutants` lines.

## Not checked

- Nit: a criterion proved by a command test (`cmd/factory/*test`) counts a mutant that breaks `bin/factory`'s build as killed. `test_build` compiles the test package, not the binary the tests build at run time, so its count is an upper bound (docs/gotchas.md). Telling them apart needs a build of the binary per mutant, which the plan did not ask for.
- Nit: `tools/mutants` mutates lines no test covers, and those mutants survive (D-214 §4). A coverage pass is left to a later item.
