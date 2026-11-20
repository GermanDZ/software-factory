---
judge: spec
verdict: pass
sha: 01c9fbabb6a5a0eab733ad4e1e9f773eb9637f53
step_hash: 39a04210de02
release: v0.1.1-0.20261120145116-53098a5ff9ed
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 are command output (`factory evidence`, the pull request body `factory pr` writes, `factory brief --step judge-tests`); AC-4 is the same outputs at the base plus the adapter file on the base; AC-5 is `factory status`'s exit and message, as `checkBookkeeping` already does for `bookkeeping:` (internal/adapter/adapter.go:117) |
| 2 one session's worth | yes | an adapter field and its check, one section shared by evidence and pr, a brief section and a step line, an adapter edit; a plan can stage them (field and evidence, then pr, then brief and step) |
| 3 scope in and out | yes | Scope: In names the field, the section, the brief and step text and this repository's adapter; Out excludes refusing or blocking (D-001) and running the base's checks |
| 4 no open call | yes | the report-not-gate call is drafted in Notes; the diff is the merge-base diff (D-028); how a decision "names" a changed path (the file's path or the listed entry it falls under) and whether a decision the branch only changes counts (D-046 lists A and M) are details the plan picks and drafts |
| 5 within the vision | yes | the adapter contract, the engine's tools and the step library are in scope (docs/vision.md, In scope); nothing gates, so D-001 holds |

## Notes for the plan

The plan should draft, as the agent's choice, how AC-2 matches a decision to a changed path (the changed file's path, the `checks:` entry it falls under, or either) and whether D-046's changed (`M`) decisions count as well as added ones, and name the heading AC-3's brief section uses. None of these is reopened by a later session once the plan writes it.
