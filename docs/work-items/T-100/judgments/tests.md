---
judge: tests
verdict: pass
sha: fd0938ffa1cc72f9a1b301c6495cbce5f4b76036
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/adapternote_test.go:64` (edited, uncommitted: note; equal: none; comment-only edit: note), `:92` (no adapter on origin: none), `:105` (hop to origin/dev names origin/dev; unedited default-branch checkout: none), `:131` (CRLF only: none) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 0.911s`, all four subtests PASS; On base: red (fails), assertions on the missing stderr line, not a build failure |
| AC-2 | `cmd/factory/statustest/adapternote_test.go:140` | PASS in the same run; On base: red (fails), `adapter lines [], want [...]` |
| AC-3 | `cmd/factory/statustest/adapternote_test.go:154` | PASS in the same run; On base: red (fails), `notes [] lack "adapter: read at origin/main; ..."` |
| smoke | `make smoke` | `smoke: pass` |

Each test runs `factory brief` through `cli.Run` on a real bare origin and clone (`gitfixture.Copy`), writes the checkout's `.claude/factory.yml` on disk, and asserts stdout's brief (`sh tests/run.sh` present, `sh tests/new.sh` absent), the exit code and stderr's `factory: adapter:` lines, which only `adapterNote` (`cmd/factory/internal/cli/cli.go:681`) produces; the expected sentence is the item's criterion, not a value fed to the code. Deleting `adapterNote`'s call (`cli.go:541-545`) turns AC-1, AC-2 and AC-3 red, as the On base column shows. AC-3's `--config` half reads the edited file through `--config` and checks `sh tests/new.sh` is in the brief, so it proves the file was read and no note was added. `internal/adapter/readat_test.go` covers `ReadAt`, `Read` and `DefaultRead` for no hop, a hop, and a hop to a base with no adapter (`ok internal/adapter 0.237s`); `tools/process` (conformance, scenarios, architecture) passes (`ok 19.171s`).

The item's `status: in-progress` claims nothing the tests do not show. D-180 is a new file, accepted by the owner judge's verdict `docs/decisions/judgments/D-180.md`; no decision is edited. The gotcha on the adapter's read, the logical, process, development and physical views and a new scenario `docs/architecture/scenarios/T-100.md` name the note, `adapterNote` and the new fields.

| Rule | Holds |
|------|-------|
| R-3 | not fully: the test sits in `statustest` and calls `t.Parallel()` in the test and each subtest, but two of its three helpers, `briefRun` and `adapterLines`, carry no file prefix (Nit below) |
| R-4 | held: `adapterNote` reads a file with `os.ReadFile` under the resolved `--repo` (`cli.go:116`); no `os.Stdout`, `os.Getenv` or bare `exec.Command`, and the note reaches stderr through `p.stderr` |
| R-5 | held: `ReadAt`, `Read` and `DefaultRead` are `yaml:"-"`, set only by `fromDefault`, not fields a repository can write, so no row in the adapter table, example line, inception line or default applies; the logical view names them in the brief's paragraph |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: a checkout behind origin's adapter gets the note though its user changed nothing (0740d50) | left |
| Not checked: `--repo` naming a subdirectory, or a deleted checkout adapter, gives no note (0740d50) | left |
| Not checked: a symlinked or clean-filtered adapter is compared as the working tree reads it; only CRLF is normalised (0740d50) | left |

## Findings

- Nit: cmd/factory/statustest/adapternote_test.go:37: the helpers `briefRun` and `adapterLines` carry no prefix from their file (R-3), so a parallel branch adding a `briefRun` to `statustest` would fail to compile beside it; rename them `noteBriefRun` and `noteAdapterLines`, as `noteRepo` already is.
