---
judge: tests
verdict: pass
sha: c4fc00594fc358cba25ba30cc44197e299d4bb8f
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/fuzz_test.go:58` TestFuzzTargets "T-136 AC-1: go test -list lists a fuzz target for each parser…"; runs the real `go test -list '^Fuzz'` over the four packages and holds each of the five targets; On base red (fails) | `ok  github.com/GermanDZ/software-factory/tools/process 1.406s` (PASS) |
| AC-2 | `tools/process/fuzz_test.go:131` TestFuzzSeeds, five subtests "T-136 AC-2: <target> in <pkg> passes over its seeds…"; runs each target with `go test -v -run`, requires `--- PASS`, and holds its `seed <path>` lines against `git ls-files` of the item files, `.claude/factory.yml` and `examples/*.yml`, the verdicts, and `docs/review.md`'s globs as parsed; On base red (fails) | PASS, each subtest 0.59 to 0.89 s; `go test -count=1` of the four parser packages: ok |
| AC-3 | `tools/process/fuzz_test.go:210`, `:241`, `:249`, `:257` TestMakeFuzz's four "T-136 AC-3: …" subtests; run the repository's real Makefile against a temp module with a holding and a failing target (order, exit code, the failing input's path under `testdata/fuzz/FuzzBreaks/` resolved on disk), the usage with no T, and `make -n check` naming no fuzz; On base red (`No rule to make target fuzz`) | PASS, 0.05 to 1.40 s |
| smoke | `make smoke` | `smoke: pass` |
| by hand | `FUZZ_PARALLEL=1 make -s fuzz T=50x` on the branch | each of the five targets fuzzed in turn, every one `ok`, working tree left clean |

Mutants: 0/0 for every criterion (the branch's changed lines are test files, a Makefile target and a shell script, where the mutator made none); the assertions were read instead and each matches output the code produced (go test's listing, the targets' logged seeds against git, make's output and the kept file on disk).

The changed `checks:` paths, `Makefile` and `tools/process/fuzz_test.go`, are named by D-226 (accepted by the owner judge on the branch), whose reasons hold: the Makefile adds a `fuzz` target that `check` does not reach, and `tools/process` gains a test, weakening none. Docs the change affects are updated in the same branch: process.md §3, CLAUDE.md's commands, gotchas.md, the development view.

## Earlier findings

No earlier tests verdict on this branch; the ship notes' Not checked lines, with no commit since changing the files they name:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: `adapter.Parse` accepts absolute or `..` `items_dir` and `decisions` (`cleanDir`) (ship-notes, 9672c96) | left |
| Nit: the targets ran under `make fuzz T=20s` once each during the build; longer runs are a person's (ship-notes, 9672c96) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-7 | held: the branch adds only `internal/brief/fuzz_test.go` and a kept fuzz input under `internal/brief/testdata/`; `brief.Build` and its parts are untouched |

## Findings

- no findings
