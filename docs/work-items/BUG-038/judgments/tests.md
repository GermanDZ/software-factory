---
judge: tests
verdict: pass
sha: 3ba47e6e984fa14c4e7071f3b4e54edfcdb339d9
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/adaptercheck_test.go:28`, `:39` (TestAdapterBadValues) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.693s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/adaptercheck_test.go:49`, `:65` (TestAdapterBadValues) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.693s`; On base: red (fails) |
| AC-3 | `cmd/factory/statustest/adaptercheck_test.go:79`, `:95` (TestAdapterUnknownKey); `internal/adapter/unknown_test.go:10`, `:48` | `ok .../cmd/factory/statustest 1.693s`, `ok .../internal/adapter 0.166s`; On base: red (fails) |
| AC-4 | `cmd/factory/statustest/adaptercheck_test.go:111` (TestItemsDirSlash); `internal/adapter/unknown_test.go:28`, `:38` | `ok .../cmd/factory/statustest 1.693s`, `ok .../internal/adapter 0.166s`; On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Every criterion is red on the base with the branch's tests laid over it, from a failed assertion for the binary tests (not only `does not build`, which is the adapter package's red). The binary tests run `factory status` and `factory state` on a real bare origin and clone through `noteRepo`, and assert the command's exit, stdout and stderr: the refused value and the allowed list (`questions, tests, spec, owner`, `github, none`, `self, owner`) come from `checkValues`, not from the fixture. AC-1 and AC-2 also check that every allowed value, `judges: []` and an unset `judges` still list the items, and AC-3 that a known-keys adapter prints no note and that the note is on stderr, not stdout. AC-4 runs the trailing slash and `./docs/work-items/` against the unslashed spelling, reading `planned` and `sf-build`. Deleting `checkValues`, the cli's note loop or `cleanDir` turns them red. Also run: `go test -count=1 ./internal/... ./tools/process/ ./docs/... ./cmd/factory/prtest` all ok; `bin/factory status` on this repository and `--config examples/*.yml` print no adapter note.

## Earlier findings

No earlier tests verdict on this branch. These are the lines the build's own review left under `## Not checked`:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `adapter.Parse` is strict for historical and foreign adapters too (`outcome.ObservedRows`, `tools/bench`'s `ownTests`) (d027a73) | left |
| Nit: the unknown-key note names the key and its line, not the file it was read from (d027a73) | left |
| Nit: `factory adopt` and `inception` print no unknown-key note (d027a73) | left |
| Pre-existing: `items_dir` is cleaned but not checked for an absolute path or `..` (d027a73) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held for package, parallelism (every test and subtest calls `t.Parallel()`, none sets env) and compile; helper naming is the Nit below |
| R-4 | held: the note is written to `p.stderr` (`cmd/factory/internal/cli/cli.go:220`); no `os.Stdout`, `os.Getenv` or bare `exec.Command` added |
| R-5 | held: `Adapter.Unknown` is `yaml:"-"`, not an adapter key, so it has no table row, example line or inception line (as `ReadAt`, `Read`); the logical view names it under the table, and the changed `items_dir`, `decisions`, `merge`, `forge`, `judges` rows say what `Parse` now does |

D-193 is a new decision file, accepted by the owner judge with its verdict; no decision was edited. `docs/gotchas.md` and the logical view are updated; the item's status reads `in-progress`, no more than the tests show.

## Findings

- Nit: cmd/factory/statustest/adaptercheck_test.go:16: the helper `statusFails` does not carry the file's prefix as R-3 asks (`checkAdapter` does), so a parallel branch's `statusFails` would collide; rename it `checkStatusFails`.
