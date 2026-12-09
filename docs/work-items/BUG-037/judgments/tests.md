---
judge: tests
verdict: pass
sha: a3012ca6ffe45e9bb1ed479da16e866d4aaaef6a
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/headmatch_test.go:122`, `:141`, `:155`, `:171` (`TestMergeMatchesHead`) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 60.700s`; all four subtests PASS; On base: red (fails) |
| AC-2 | `cmd/factory/mergetest/headmatch_test.go:190` (`TestMergeFetchesBase`) | PASS; On base: red (fails) |
| AC-3 | `cmd/factory/mergetest/headmatch_test.go:210`, `:229` (`TestMergeFetchesBase`) | PASS, both; On base: red (forge none fast-forwarded the origin's main, `headmatch_test.go:248`) |
| AC-4 | `cmd/factory/mergetest/headmatch_test.go:255`, `:273` (`TestMergeDecisionMatchesHead`) | PASS, both; On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the whole `factory merge` command on a real bare origin and clone, with a fake `gh` that refuses a `--match-head-commit` naming a head other than the one it holds and merges the held head when the flag is absent. The assertions read what the fake recorded (`log`, `merged`) and what the command printed, not values the test handed it. AC-1's "same head merges, as before" subtest (`:171`) is behaviour the base already had; it also checks that `--match-head-commit` names the head whose `/status` was read, which the base lacks. AC-3's forge-none case checks the origin's tip with `ls-remote`, with the push URL kept, so it fails if the tool fast-forwards before it fetches.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `headmatch_test.go` is in `mergetest`, its helpers start with `head`, and each test and subtest calls `t.Parallel()` first |
| R-4 | held: `internal/tools/merge.go` writes `gh`'s error to `env.Stderr`, uses the `git`/`g.gh` helpers, and reads no process environment; the `internal/runner/ship_tools_test.go` change is in the fake's shell text only |

## Earlier findings

There is no earlier tests verdict. These are the lines `ship-notes.md` leaves under Not checked. No commit after them changes a file they name: `a3012ca6` only touches `docs/decisions/`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: the adapter is read before the fetch, so one run uses the old adapter (d2f50d3) | left |
| Pre-existing: briefs for a session that merges by hand still say `gh pr merge … --merge` with no `--match-head-commit` (d2f50d3) | left |
| Nit: any `gh pr merge` failure prints the refusal line and exits 0, and skips the fetch after it (d2f50d3) | left |
| Nit: the runner logs a refusal as the merge tool `ok` (d2f50d3) | left |
| Pre-existing: `tools/testtimes` "T-085 AC-1" failed once under load (d2f50d3) | left |

## Findings

- no findings
