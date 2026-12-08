---
judge: tests
verdict: pass
sha: da923feacfaa905e15381f99741d31794a8cdde7
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/journeys_hint_test.go:88` `TestJourneysHint` "T-101 AC-1: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 2.501s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/journeys_hint_test.go:103` `TestJourneysHint` "T-101 AC-2: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 2.501s`; On base: red (fails) |
| AC-3 | `cmd/factory/statustest/journeys_hint_test.go:133` `TestJourneysHint` "T-101 AC-3: …" | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 2.501s`; On base: red (fails) |
| AC-4 | `cmd/factory/help_test.go:241` `TestStudyDesignHelp` "T-101 AC-4: …" | `ok github.com/GermanDZ/software-factory/cmd/factory 1.061s`; On base: red (fails, help printed only `usage: factory study-design`) |
| smoke | `make smoke` | `smoke: pass` |

All four tests run the built binary (`bin`) on a real clone whose adapter is committed and pushed to `origin/main`, with no `--config`, so the adapter read is the base's. They check output the code produced: AC-1 compares the whole declare line, AC-2 varies the cap and the `models:` override across five cases and checks words that must be absent, AC-3 compares the JSON `hint` with the printed lines and checks that a declared product's output carries none of them, and AC-4 passes a `--config` that does not exist and checks `untouched`, so no adapter is read and no session starts. Each test is red on the base. T-077 AC-6 (`journeys_test.go:162`) now checks only the first line, as the item's scope says, and T-078's `TestStudyDesignCommand` in `mergetest` passes: `ok … cmd/factory/mergetest 3.454s`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: with `--config <file>` the declare line names `.claude/factory.yml`, not the file read (ship-notes, 1853dda) | left |
| Nit: model, effort and cap come from the local `origin/main`, while `study-design` fetches first (ship-notes, 1853dda) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `journeys_hint_test.go` is in `statustest`, its helpers are prefixed `hint*`, and it and its subtests call `t.Parallel()`; `TestStudyDesignHelp` is in `help_test.go` (`package main`, the help tests' file) and calls `t.Parallel()` |
| R-4 | held: `journeys.go` prints only on `p.stdout` and through `p.printJSON`, and `plugin.go` adds a constant; no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

## Findings

- no findings

The diff appends D-181 and its judgment as new files; no accepted decision is edited. The development view and scenarios T-077, T-078 and T-099 name the new code and tests. `docs/product/README.md` is not made stale. The item's `status: in-progress` does not claim more than the tests show.
