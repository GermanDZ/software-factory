---
judge: spec
verdict: fail
sha: bf8260553960f6eb6cddbaebbba7aac45007399c
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: a fake `gh` that logs its calls, as `cmd/factory/statustest/forgenone_test.go` does |
| 2 one session's worth | yes | one lookup in `internal/state/state.go` (`GitHubPR`, `lookupPR`, `staleOf`) |
| 3 scope in and out | yes | Scope: one listing per engine; review threads out |
| 4 no open call | no | Scope, AC-1 |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Scope: the item does not say what the one forge command asks or how far it reaches, so the build has to make that call. Today each branch runs `gh pr list --state all --head <branch> --limit 1` (`GitHubPR`, `internal/state/state.go:2529-2545`; Why cites the old 2369-2386). That finds a branch's newest pull request however old it is. A single listing could be every pull request of the repository (`gh pr list --state all --limit N`; this repository has over 300, so N and paging matter). Or it could be one GraphQL query with an alias per branch (`pullRequests(headRefName:, states: [OPEN, MERGED, CLOSED], last: 1)` with `headRefOid` for BUG-036). A listing bounded to the newest N misses a branch whose pull request is older. That branch then reads as having no pull request and claims its item again, which undoes BUG-036's release. Smallest rewrite: in Notes, draft the call: which query, and what a branch the listing does not cover reads as (asked on its own, or lookup failed per BUG-041). Then add a criterion such as "AC-3 A branch whose merged pull request is older than the newest hundred still reads released in `factory status`", or state the bound as out of scope with the reason.
- 4 no open call, AC-1: "kept for the engine's life" leaves two things open. First, whether `staleOf`'s direct `e.LookupPR` call (`internal/state/state.go:789`, not memoised through `lookupPR`) and the `lookupPR` of `Of` and `Ref` share the one listing. Second, whether a failed listing marks every branch lookup-failed (BUG-041, D-196). Smallest rewrite: one Notes line saying both paths read the one listing, and that a failed listing gives every asked branch the `pull request lookup failed` note, as one failed call does today.
