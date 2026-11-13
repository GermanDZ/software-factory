---
judge: tests
verdict: pass
sha: eac96ff549aaa89084644fbd142ceac86f6b22ca
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/doneonbranch_test.go:34` (real binary, `factory status` without `--all`, fake `gh` answering no PR); `internal/state/doneonbranch_test.go:54` (local and pushed, verified/sf-ship), `:70` (code changed since verdict, built/sf-judge-tests), `:81` (closed PR, failed lookup, offline keep done) | `ok github.com/GermanDZ/software-factory/cmd/factory 6.258s`; `ok github.com/GermanDZ/software-factory/internal/state 7.485s`. On base (8b108cc): red, failed assertions (`:60` and `:77` read state `done` with no note) |
| AC-2 | `cmd/factory/doneonbranch_test.go:59` (real binary `factory step`, fake session runs the real `factory done` and no `pr`; reads `runs.jsonl` and stdout/stderr) | `ok github.com/GermanDZ/software-factory/cmd/factory 6.258s`. On base: red, failed assertion (`:88`, step printed `verified → done advanced`) |
| AC-3 | `internal/state/doneonbranch_test.go:98` (real temp git repo, open PR reads shipped, merged + base done reads done) | `ok github.com/GermanDZ/software-factory/internal/state 7.485s`. On base: package red, this subtest green; the criterion describes behaviour the base already had (shipped while open, done once merged), kept as a regression guard |
| AC-4 | `internal/state/doneonbranch_test.go:113` (`forge: none`, not-yet-in-base note, done after fast-forward of base) | `ok github.com/GermanDZ/software-factory/internal/state 7.485s`. On base: package red, this subtest green; the criterion describes base behaviour ("keeps reading as it does today") |
| smoke | `make smoke` | `smoke: pass` |

Since the previous verdict (5a26881) the branch only merged origin/main cleanly (e1c1da1) and committed the gate record; `git diff origin/main...HEAD` outside `docs/work-items` is unchanged.

## Findings

- no findings
