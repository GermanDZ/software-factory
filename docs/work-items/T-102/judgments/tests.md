---
judge: tests
verdict: pass
sha: 576054bf76181704ce1c1c105396acb6797289c2
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/leftout_test.go:34`, `:50` (`TestStatusLeftOut`) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.668s`; both subtests PASS; on base red on the assertions (`left out lines [], want one`, `want ["left out: 1 ready; …"]`), not a build failure |
| AC-2 | `cmd/factory/statustest/leftout_test.go:58`, `:73` | PASS (same run). Evidence reads red on base only from the AC-1 and AC-3 subtests beside them in the same function; these two describe behaviour the base already had (`--all` lists every row and the base prints no `left out:` line at all), which the criterion asks to keep |
| AC-3 | `cmd/factory/statustest/leftout_test.go:89`, `:109` | PASS (same run). `:89` describes base behaviour (`--json` unchanged); `:109` fails on base on its text `left out:` check; its `[]`/`null` checks hold the base's JSON, which the criterion asks to keep |
| AC-4 | `cmd/factory/statustest/leftout_test.go:131` (`TestStatusHelpLeftOut`) | PASS (same run); red on base (the note's sentences are absent). `cmd/factory` `TestBinary` also `ok` (2.706s) |
| smoke | `make smoke` | `smoke: pass` |

Each test runs `cli.Run` on a real fixture repository with a pushed branch (`cliRepo`) and reads the command's own output; none asserts a value it supplied. The whole `cmd/factory/statustest` (24.7s) and `tools/process` (32.6s) packages pass at this head.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `cmd/factory/binary_test.go`'s T-064 AC-3 checks `status --help` only for the usage line as a prefix (ship-notes, 1565b4c) | left |
| Nit: a done item with an open `[tried]` criterion shows as a `try` row and is also counted under `done` in the left-out line (ship-notes, 1565b4c) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `leftout_test.go` is in `statustest`, its helpers are `leftOutRepo` and `leftOutLines`, and both top-level tests and every subtest call `t.Parallel()` first |
| R-4 | held: the left-out line goes to `p.stdout`; no `os.Stdout`, `os.Getenv` or bare `exec.Command` added under `cmd/factory/internal/cli` |

D-182 is a new decision file, accepted through its owner judgment; no decision is edited. The development view, scenario 1 and `docs/gotchas.md` are updated for the new line and the help note.

## Findings

- no findings
