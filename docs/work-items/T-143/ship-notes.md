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

## Not checked

- Important: the title's "a tenth" is not reached; the bound is the reached figure, 173000 (D-236). Lowering it further means making the writing tests share histories, a later item.
- Pre-existing: `internal/sandbox`'s `TestProfile` fails when `TMPDIR` is outside `/private` (this machine's `/Volumes/FactoryScratch/tmp`), on any tree; it passes with `env -u TMPDIR`. Not touched here.
- Nit: of the statustest tests, only those on `cliRepo(t, nil)` that run read-only commands share a repository (`cliShared`); the others build per test, since nearly all commit after building.
