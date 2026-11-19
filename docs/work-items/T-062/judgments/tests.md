---
judge: tests
verdict: pass
sha: e08e10a5a12914124542563855c9ed65f1670ea0
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/gitcalls_test.go:136` (`TestGitCalls`, both subtests) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 1.757s`; both `--- PASS: TestGitCalls/T-062_AC-1:_factory_{status,next}_--offline_…`. Evidence On base: red (46 and 28 processes against bounds of 23 and 14). I checked the constants and the goldens myself: I unpacked `git archive 6937635` and ran the branch's `gitcalls_test.go` with `-update-gitcalls` on it. It logged `baseline for status: 46` and `baseline for next: 28`, and `diff -r` against the committed `testdata/gitcalls` found no difference. So the baseline and the golden output are what the base's binary gave, not values copied from the new code. |
| AC-2 | `tools/process/batchedreads_test.go:30` (`TestNoTestIsLostToBatchedReads`) | `ok  github.com/GermanDZ/software-factory/tools/process 5.310s`; `--- PASS: TestNoTestIsLostToBatchedReads/T-062_AC-2:_…`. Evidence On base: red, but only because the overlaid `internal/gitcat/gitcat_test.go` does not build there (`undefined: New`), not because an assertion failed. The criterion is about not losing anything: it says the tip still holds every test name and criterion the base had. The base meets that trivially, so a base that passed would not be a finding. The test reaches the system: it reads `go test -list` and `git grep` over the real repository at 6937635 and at the tip, with sanity floors (>=700 names, >=200 criteria). The ship notes count the `--- PASS` lines by hand: 850 at the base, 866 at the tip. That is left under Not checked (below). |
| AC-3 | `tools/process/batchedreads_test.go:86` (`TestViewsNameTheBatchedReads`) | `ok  github.com/GermanDZ/software-factory/tools/process 5.310s`; `--- PASS: TestViewsNameTheBatchedReads/T-062_AC-3:_…`. Evidence On base: red (`development-view.md does not name internal/gitcat`, and the same for the process view). I also ran `make check` at the tip myself: exit 0 in 1m45s, with no `FAIL` in its log. |
| smoke | `make smoke` | `smoke: pass` |

## Earlier findings

There is no earlier tests verdict on this branch: `git log --first-parent -p -- docs/work-items/T-062/judgments/tests.md` is empty. The ship notes at e08e10a list these lines under Not checked. No commit since then changes the files they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `missing` still runs one `git grep` per criterion (e08e10a) | left |
| Nit: AC-2's `--- PASS` count is measured by hand, not in a test (e08e10a) | left |
| Nit: a branch name git resolves through `refs/<name>` or a pseudo-ref is read from `for-each-ref`'s tip, not git's DWIM (e08e10a) | left |

## Findings

- no findings

## What I read

- The diff, `git diff origin/main...HEAD`: `internal/gitcat`, `internal/state`, `internal/adapter`, `internal/items` and the views. In `ahead`, `rev-list --left-right --count remote...local` with a left count of 0 and a right count above 0 says the same as the old `merge-base --is-ancestor` plus `rev-list --count`. In `merged`, `for-each-ref --merged=<base>` says the same as `merge-base --is-ancestor` for tips taken from the same snapshot. Skipping a branch whose tip is the base's drops only an empty diff.
- Engine lifetime: every non-test `state.New` is called once per command or once per use (`newEngine`, `r.Engine()`, `claim` builds a second engine after it commits). No long-lived caller reuses an engine's snapshot of branch tips. This matches the new process-view invariant.
- Docs: the development and process views, and the gotcha for `internal/gitcat` and the root-only `bin/` skip, are updated in the commits that change that code. No decision file is edited (`git diff --stat origin/main...HEAD -- docs/decisions` is empty). The item's `status: in-progress` claims nothing beyond what the tests show.
