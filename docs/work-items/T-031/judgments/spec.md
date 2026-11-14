---
judge: spec
verdict: fail
sha: 837981dc4a582b209fdffa8b7109068318e0059f
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | a plan can stage AC-1 to AC-7, AC-12 and AC-13 before AC-8 to AC-11, as Notes' "Size" says |
| 3 scope in and out | no | AC-1, AC-2: the adapter's `decisions` unset or a single file |
| 4 no open call | no | Scope "on `supersede` a new decision supersedes it"; Notes "where a decision's verdict lives" |
| 5 within the vision | yes | the out-of-scope line and the measures change under D-054's Consequences, accepted by the owner; the dashboard, inbox, pacing and `merge: self` stay out |

The previous finding (where a judged-but-unmerged decision is read and what it reads) is answered by AC-13 and the third draft decision in Notes.

## Findings

- 1 testable from outside, AC-3 and AC-2: on `accept` the judge itself edits the decision to `status: accepted` and writes `sha` as the blob it was given (Notes), so once merged the decision file always differs from the verdict's `sha`; AC-3 as written ("once the decision file changes after its verdict" it is listed again) then says every accepted decision comes back with next `sf-judge-owner`, contradicting the Notes' rule that a decision no longer `proposed` is not listed, and no criterion names that rule, which is the path every real acceptance takes (AC-2 only covers a verdict on an unedited, still-`proposed` decision); rewrite AC-3 to "once the decision file changes after its verdict and still reads `status: proposed`", and add one criterion: "a decision whose file on the base reads `status: accepted`, with an `accept` verdict whose `sha` is its earlier blob, is not listed by `factory status` or `factory next`".
- 4 no open call, Scope ("on `supersede` a new decision supersedes it") and AC-4: nothing says what status the owner judge's new superseding decision carries or whether the superseded one is marked; if the new one is `status: proposed`, AC-1 lists it for `sf-judge-owner` and each supersede can spawn another opus session on the judge's own call, without end; add a draft decision "(agent's choice)" in Notes naming the new decision's status (e.g. `status: accepted` with the owner-judge `Accepted by` line, so it is not listed) and whether the old one's `status` reads `superseded`, and say in AC-4 that the new decision is not listed with next `sf-judge-owner`.
- 3 scope in and out, AC-1 and AC-2: the criteria hard-code `docs/decisions/` and `docs/decisions/judgments/D-NNN.md`, while the adapter's `decisions` field (internal/adapter/adapter.go) may name another directory, a single file, or be unset, where D-028 §3 already sets nothing aside; state the verdict path as `<decisions>/judgments/D-NNN.md` and add to Scope (or a Note) that with `decisions` unset or naming one file no decision is listed, so the build does not have to choose.
