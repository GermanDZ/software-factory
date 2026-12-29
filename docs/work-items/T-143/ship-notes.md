# T-143 ship notes

## Measured

`make test-churn TEST_P=4 TEST_PARALLEL=8`, 2026-12-19, the owner's Mac (other sessions running):

| Tree | Runs | Median |
|---|---|---|
| Stage 1 (`origin/main`'s tests, the counter alone) | 255947, 255077, 255783 | 255783 |
| After T-143 | 171857, 172390, 171885 | 171885 |

A third fewer, not nine tenths: `tools/churn`'s bound is 173000, recorded with why in D-236 (AC-1's fallback). The largest packages after: `tools/process` 41k (copies of this repository's tree for lint, stage and scenario tests), `internal/runner` 31k, `cmd/factory/prtest` 23k, `mergetest` 20k, `statustest` 18k, `internal/state` 16k: tests that commit, push, claim and gate in their own repositories.

## Tries after the merge

- AC-4: run `make test-times` three times at T-143's merge-base and three times at `origin/main` after the merge, on the same idle machine with the same `TEST_P` and `TEST_PARALLEL`; the wall clock after is no worse than before within the noise.
- AC-5: run `make check` with `top -o cpu` (or Activity Monitor) open and watch `fseventsd`'s CPU.

## Summary

Second ship round: `git merge origin/main` brought only item files (BUG-050, T-144). `factory state` read `verified` (tests judge passed at 4373e55, one Nit); no commits outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. `make check TEST_P=8 TEST_PARALLEL=8` is green after the merge. No pull request template exists in the repository.

## Test plan

`make check TEST_P=4 TEST_PARALLEL=4` (and again with a `/private` TMPDIR: green).

## Owed checks

AC-4 and AC-5 are `[tried]`: see Tries after the merge.

Gotchas: none.

## Not checked

- Important: the title's "a tenth" is not reached; the bound is the reached figure, 173000 (D-236). Lowering it further means making the writing tests share histories, a later item.
- Pre-existing, fixed in ship: `internal/sandbox`'s `TestProfile` failed when `TMPDIR` was outside `/private` (the gate failed on it); it now compares `Resolve` with `filepath.EvalSymlinks`.
- Nit: of the statustest tests, only those on `cliRepo(t, nil)` that run read-only commands share a repository (`cliShared`); the others build per test, since nearly all commit after building.
- Nit: `docs/gotchas.md:129` still says `internal/sandbox`'s `TestProfile` fails on a `TMPDIR` outside `/private` and must be run with `env -u TMPDIR`; cf33aad fixed that. Left: editing it is a change outside `docs/work-items` and would send a passing branch back to the tests judge for a one-sentence doc nit; drop the last sentence in the next item that touches the file.
