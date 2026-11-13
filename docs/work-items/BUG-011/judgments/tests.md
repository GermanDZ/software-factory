---
judge: tests
verdict: pass
sha: 5a26881557966e4f9b6973dbebf74ad48e7d5783
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/doneonbranch_test.go:34` (real binary, `factory status` without `--all`, fake `gh` answering no PR); `internal/state/doneonbranch_test.go:54` (local and pushed, verified/sf-ship), `:70` (code changed since verdict, built/sf-judge-tests), `:81` (closed PR, failed lookup, offline keep done) | `ok github.com/GermanDZ/software-factory/cmd/factory 5.169s`; `ok github.com/GermanDZ/software-factory/internal/state 5.479s`. On base: red, failed assertions (state `done`, no note; empty status row) |
| AC-2 | `cmd/factory/doneonbranch_test.go:59` (real binary `factory step`, fake session runs the real `factory done` and no `pr`; reads `runs.jsonl` and stdout/stderr) | `ok github.com/GermanDZ/software-factory/cmd/factory 5.169s`. On base: red, failed assertion (outcome `advanced`, reached `done`, output prints `advanced`) |
| AC-3 | `internal/state/doneonbranch_test.go:98` (real temp git repo, open PR reads shipped, merged + base done reads done) | `ok github.com/GermanDZ/software-factory/internal/state 5.479s`. On base: package red; this criterion describes behaviour the base already had (shipped while open, done once merged), kept as a regression guard |
| AC-4 | `internal/state/doneonbranch_test.go:113` (`forge: none`, not-yet-in-base note, done after fast-forward of base) | `ok github.com/GermanDZ/software-factory/internal/state 5.479s`. On base: package red; the criterion describes base behaviour ("keeps reading as it does today"); only the absence of the new note is new |
| smoke | `make smoke` | `smoke: pass` |

## Findings

- no findings
