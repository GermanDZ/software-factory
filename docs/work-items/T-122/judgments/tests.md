---
judge: tests
verdict: pass
sha: b440c0ad25f34bf2a09f87d93f565bcb3069ec07
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/prlisting_test.go:170` (`TestStatusListsPullRequestsOnce`), `internal/state/prlisting_test.go:56` (`TestLookupPRFromListing`, a `testing/quick` property) | `--- PASS: …/T-122_AC-1:_factory_status_on_ten_pushed_item_branches_runs_one_forge_command…` (2.55s); `--- PASS: TestLookupPRFromListing/T-122_AC-1:…` ; `ok statustest 2.875s`, `ok internal/state 0.126s`. On base: red (fails). The test runs `factory status --all` twice on a real clone with eleven pushed branches and a judge branch, once forced per-branch and once listing-covered, and compares the two outputs byte for byte, so "prints the rows it printed before" is checked against output the code produced, and the one-command count comes from the fake `gh`'s log. |
| AC-2 | `cmd/factory/statustest/prlisting_test.go:215` | `--- PASS: …/T-122_AC-2:_a_branch_left_behind_by_an_item_done_on_the_base_costs_no_forge_call_of_its_own` (2.11s). On base: red (fails). The fake would answer `fix/T-11-old` with an open pull request if asked; the test sees no `--head` call and T-11 reads `done` with its stale branch, checked. |
| AC-3 | `cmd/factory/statustest/prlisting_test.go:245` | `--- PASS: …/T-122_AC-3:_a_branch_whose_merged_pull_request_is_older_than_the_newest_thousand_still_reads_released,_asked_on_its_own` (2.20s). On base: red (fails). The listing is 1000 other pull requests (at the bound), the `--head` answer is the merged one; T-1 reads `ready` with no branch named. |
| AC-4 | `cmd/factory/statustest/prlisting_test.go:272`, `internal/state/prlisting_test.go:100` | `--- PASS: …/T-122_AC-4:_when_the_one_listing_fails_every_asked_branch_reads_pull_request_lookup_failed…` (2.10s); `--- PASS: TestLookupPRFromListing/T-122_AC-4:…`. On base: red (fails). One failed listing, no `--head` retry, each of T-1…T-10 notes the failure with next `none` (D-196), D-1 notes it too. |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/state ./internal/tools ./cmd/factory/statustest ./cmd/factory/prtest ./cmd/factory/mergetest ./tools/process`, all `ok`; `make lint` clean.

Every path that read a pull request (`Of`/`Ref`, `staleOf`, `decisionOf`, `replies`' `ownThreads`) now goes through `Engine.lookupPR`; `grep` finds no other direct `e.LookupPR(` call. `factory merge`'s fresh engine keeps the listing (`internal/tools/merge.go:58`).

## Earlier findings

No earlier tests verdict on this branch; the build's own `## Not checked` lines in `ship-notes.md`:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: every engine with a forge pays the whole listing on its first pull request read, so a single-item command pays more (5ac3cbb) | left: recorded in D-201's consequences, which the owner judge accepted (b440c0a); no commit since changed the code it names |
| Important: past 1000 pull requests, status pays the listing plus one `--head` per missed branch (5ac3cbb) | left: the per-branch fallback is AC-3's and D-201 §2's choice, accepted |
| Nit: one failed listing marks every branch (5ac3cbb) | left: AC-4 and D-201 §3 ask for exactly this |
| Pre-existing: pull requests matched to branches by head name alone, so a fork's same-named branch reads as the item's (5ac3cbb) | left: the base's `--head` lookup did the same |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are untouched; the diff to `internal/state/state.go` changes only the pull request lookups |
| R-3 | held in part: the test sits in `statustest` and every test and subtest calls `t.Parallel()` first; some helpers carry no file prefix (see the Nit below) |
| R-4 | held: `cli.go` passes `p.env` to `state.GitHubPRs`, which starts `gh` through `environ.Command`; `merge.go` and `replies.go` add no process-wide read |

## Findings

- Nit: cmd/factory/statustest/prlisting_test.go:59,123,155: helpers `judgeBranch`, `others` and `headCalls` are generic package-level names, not prefixed for their file as R-3 asks, so a parallel branch's test in `statustest` with the same name would fail to compile on merge; rename them with the file's prefix (`listedJudgeBranch`, `listedOthers`, `listedHeadCalls`).
