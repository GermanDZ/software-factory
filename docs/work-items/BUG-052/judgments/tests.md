---
judge: tests
verdict: pass
sha: 368ba6bfea165b6504c50264321f670e2eaa5ce9
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line | On base | Mutants |
|----|------------------|-------------|---------|---------|
| AC-1 | cmd/factory/mergetest/outcomes_work_test.go:190 and :269 | `--- PASS: TestOutcomesWork/BUG-052_AC-1:_a_pull_request_that_gained_only_commits_under_items_dir...` and `...AC-1:_a_signed_commit_under_items_dir...` | red (fails): merged as opened 0/4 | 8/10 |
| AC-2 | cmd/factory/mergetest/outcomes_work_test.go:206 | `--- PASS: TestOutcomesWork/BUG-052_AC-2:...` | red (fails) | 8/10 |
| AC-3 | cmd/factory/mergetest/outcomes_work_test.go:221 | `--- PASS: TestOutcomesWork/BUG-052_AC-3:...` | red (fails) | 8/10 |
| AC-4 | cmd/factory/mergetest/outcomes_work_test.go:247 | `--- PASS: TestOutcomesWork/BUG-052_AC-4:...` | red (fails): no `work_commits_after_opening` | 8/10 |
| package | `go test -count=1 -v -run TestOutcomes ./cmd/factory/mergetest` | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 46.129s` | | |
| smoke | `make smoke` | `smoke: pass` | | |

The tests run the command in-process over a real git clone with real branches and merges, under an `items_dir` that is not the default; only `gh` is faked. The fake holds commit ids and dates, never which commits are work: that count comes from git. AC-1 also checks that the query sent asks for each commit's `oid`, since the fake answers whatever it is asked.

On the base, AC-1's and AC-2's table tests stop at the header check (`no header`, the WORK column being new), so their own totals are not reached there. The output printed under it reads 0/4 where both want 2/4, so AC-1's assertion would fail too. AC-2's exclusion is shown by the mutants: with the work flag never set, the test fails with `merged as opened 4/4`, want 2/4.

The two surviving mutants are equivalent to the code: `r.PR != nil || r.Work != nil` (the two are always set together) and `return 1, err` for `return 0, err` (the caller drops the count on an error).

## Earlier findings

There is no earlier tests verdict on this branch; these are the ship notes' Not checked lines.

| Finding | Now |
|---------|-----|
| Important: a `git log` that fails on a pull request's commits ends the report with git's error | left: reason given, and no commit since that round changed `internal/outcome/outcome.go` |
| Nit: the item's table was not recomputed with the new count | left: it needs `gh` on three repositories |
| Pre-existing: the forge gives the first 100 commits of a pull request | left: named in D-025, D-249 and the logical view |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new file is in `mergetest`, its helpers are prefixed `work`, and `TestOutcomesWork` calls `t.Parallel()` first |
| R-4 | held: `outcomesReport` prints on the writer it is given; no new `gh` or environment read |

## Other checks

| Check | Result |
|-------|--------|
| Decisions | D-249 is new and accepted by the owner judge; D-025 gains only its `Superseded in part by` line |
| Docs | vision measure, scenario 18, logical, process and development views, and gotchas updated; `go test -count=1 ./tools/process` printed `ok` |
| Lint | `make lint` printed no fault |
| Item status | `in-progress`, no more than the tests show |

## Findings

- Nit: internal/outcome/outcome_test.go:36: TestSum's name still says merged as opened counts rows with a pull request and "none after it", while its T-1 row now has two commits after opening and counts; say no commit that changed the work, in the name and in the scenario 18 line that quotes it
- Nit: internal/outcome/outcome.go: workCommits' comment on --ignore-missing and the Totals comment are broken mid-sentence at uneven widths; rewrap them
