---
judge: spec
verdict: owner
sha: a39568c38836597bf0789f0d8a5a20f30168c595
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is read from the workflow file, as `tools/process/process_test.go:44` does today; AC-2 needs GitHub after the merge, so `[tried]` is right, and it says what to look at |
| 2 one session's worth | yes | one trigger, one conformance test, one decision, the doc lines below |
| 3 scope in and out | no | Scope: leaves out the test and docs that pin today's trigger; the retrospective claim |
| 4 no open call | no | Notes: the owner question; no draft decision superseding D-022 §1 |
| 5 within the vision | yes | `make check` of this repository's own development; it reports and gates nothing (`docs/vision.md`, Out of scope) |

Owner case: D-005 §3 case 2, money beyond the adapter's budgets (hosted runner minutes on the owner's account, which no adapter budget covers), on a call the owner made in D-022 §1. The question has two halves.

The first half, whether Actions is usable again, is answered by the repository: the release run for `v0.4.0` (50669963470, 2026-12-20) reached `make check`, and the one for `v0.4.1` (50760591408, 2026-12-21) passed it and published the release (`docs/work-items/BUG-027/tried/AC-3.md`).

The second half, whether to spend the minutes on every push to `main`, is open. Counted for this verdict on `origin/main`'s first-parent merges: 164 in the last 30 days, 87 of them changing a file outside `docs/`, and 14 in the last 7 days. At the item's own estimate of five to ten minutes a run, which was not measured here, that is about 820 to 1640 minutes for a month like the last one, or 435 to 870 if merges that touch only `docs/` were skipped. The account's plan, its included minutes and its spending limit were not checked.

Recommendation: yes, as the item gives it, on pushes to `main` only, with the local gate still the gate of record. A second machine has already caught two bugs the Mac's gate missed (BUG-027, BUG-051), each only at a tag. If the minutes are too many, skip merges that touch only `docs/` rather than drop the item; AC-1 and AC-2 would then have to say so.

## Findings

- 4 no open call, Notes: the owner question is open (D-005 §3 case 2); replace it with the answer and its reasons, giving the merge counts above and the runs of `v0.4.0` and `v0.4.1`, so the build does not ask again.
- 4 no open call, Notes: D-022 §1 (accepted) says `check.yml` runs only on `workflow_dispatch`, and no draft decision replaces that; draft one in Notes that supersedes that sentence alone, keeps the local gate as the gate of record, and names `.github/workflows/check.yml` and `tools/process/`, since both are `checks:` paths a branch may change only with a decision naming them (D-117 §4).
- 3 scope in and out, Scope: "`check.yml`'s trigger, and its header comment" leaves out what pins today's trigger; add the T-022 AC-4 test (`tools/process/process_test.go:44-70`), which fails on any trigger but `workflow_dispatch` and must be changed with AC-1's test, and the lines that say it runs by hand only or that Actions starts no job: `docs/process.md:76`, `docs/architecture/development-view.md:45`, `:185` and `:240`, `docs/architecture/physical-view.md:3`, `:24` and `:58`.
- 3 scope in and out, Scope: "the retrospective reads it" is not true today: `steps/retro.md` reads `factory log` and `factory log --outcomes`, and neither the step nor the engine names a workflow run; say instead that the owner sees the run on the commit and that nothing in the factory reads it, or put the change to the retrospective in Scope with a criterion of its own.
