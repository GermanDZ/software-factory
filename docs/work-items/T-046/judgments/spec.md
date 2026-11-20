---
judge: spec
verdict: fail
sha: ea86a832bfa7e45c1c8478515dccde4258d6fc44
step_hash: 39a04210de02
release: v0.1.1-0.20261120170743-87e5f4066114
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | Notes (split) |
| 5 within the vision | yes | |

The rewrite answers the last round's findings: Scope now names only the owner judge's four options, counting, routing, `judge_rounds` and `## Earlier rounds` are Out as T-055's and T-054's, and AC-1 is the reachable criterion the last verdict suggested. AC-2 reads through `Engine.Item`'s `it.Status == "parked"` case (`internal/state/state.go:786`), which comes before every branch-derived state, so it is a regression check of a state the engine already derives, as Scope says. What still fails is the split: the states AC-3 names are not the ones the engine derives for the split Notes describe.

## Findings

- 1 testable from outside, AC-3: on "such a branch" (work outside items_dir, a `fail` tests verdict), a split that only edits the item file and files new items changes nothing outside items_dir, so the tests verdict stays current (D-017 §1, D-041; `Engine.tested`, `internal/state/state.go:1038`). Once the owner verdict restarts the rounds, the item reads `refuted` (next `sf-build`) when every narrowed criterion is named by a test, or `building` when one is not. It never reads `claimed` or `planned`, because the `work` cases come before `plan` and `default` (`state.go:838-845`). Rewrite AC-3 to name the state the split leaves, for example: "... `factory state <ID>` reads `refuted` (next `sf-build`), not `needs-owner`, when every narrowed criterion is named by a test, and `building` when one is not." If the split should instead send the narrowed branch back to the tests judge, use `built` and the Note below.
- 4 no open call, Notes (split): the second draft decision keeps "its tests verdicts in place". It does not say whether a fail verdict whose findings were about the criteria the split moved out should still send the narrowed item to `sf-build`. A build would then answer findings against criteria the item no longer has. The alternative is that the owner judge deletes `tests.md`, which leaves the item `built`, next `sf-judge-tests`, the way D-017 §6 has a fix delete it. Decide one in the draft decision and make AC-3 name the state it gives.
- 4 no open call, Notes (split): "new items filed with `factory new item`" does not say where those files are committed. Written on the original item's branch, they are not on the base and not on a branch named for them, so the engine does not list them until the original merges (D-035 §2 reads a new item only on the base or on a pushed branch named after it). Draft the call: either file each slice through `factory file` on its own `docs/<ID>-file` branch (D-035 §3) so it is listed at once, or commit it on the original branch and accept that it waits for the merge. Then say it in AC-3's "files the rest as new items".
