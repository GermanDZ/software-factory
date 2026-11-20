---
judge: spec
verdict: fail
sha: b54227954d1798483d3cde381eaef1dae2cef29c
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1 against Notes' first draft decision |
| 5 within the vision | yes | |

AC-2 to AC-5 are each one outcome reachable from outside (`factory status`, `--json`, the exit and message of `factory status` on a bad adapter). Scope names what is in and what is out (gate and smoke currency, studiolo's adapter, globs). The plan's per-place choice of where the list applies is handed to the plan explicitly, with the criteria fixing the three places that must apply it; that is not an open call. Nothing touches the vision's scope: the list narrows what counts as work and never grades (D-001).

## Findings

- 1 testable from outside and 4 no open call, AC-1: "opens the pull request ready, not as a draft" cannot hold under the item's own rule. `factory pr` drafts when the gate record or the smoke result is not current (`internal/tools/pr.go:109`, `Draft: !gateOK || !smokeOK || ...`), and both stay current only while nothing outside `items_dir` changed since their sha (`pr.go:186`, `OnlyItemsChangedSince`), which the Notes' first draft decision keeps with bookkeeping paths included. So after the `docs/progress.md` commit the gate record is stale and the pull request opens as a draft, unless the gate ran again after it, which AC-1 does not say. A test writer cannot tell which setup the criterion means. Smallest rewrite: state the precondition, e.g. "with a passing gate record and smoke result whose sha is the head (the gate run after the done commit), `factory pr <ID>` reports the tests verdict as current and opens the pull request ready, with no Not checked line naming that commit". Or drop the ready/draft clause and keep only "the Tests judge section reports the verdict as current and no Not checked line names that commit". Either way, AC-1 should agree with the Notes' gate rule.
