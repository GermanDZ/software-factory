---
judge: spec
verdict: fail
sha: 871fe6566522c5a246f09cf697d3183901c85f0b
step_hash: 39a04210de02
release: v0.1.1-0.20261120170743-87e5f4066114
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4, AC-5 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope, Why |
| 4 no open call | no | AC-1, AC-5, Notes |
| 5 within the vision | yes | |

Most of this item is already on `origin/main`. T-055 (done) counts a judge's failed rounds and sends the item to `needs-owner`, next `sf-judge-owner`, at `judge_rounds` (default 3, 0 for no limit): `internal/state/rounds.go` `roundsRoute`, called from `Engine.tested` (`internal/state/state.go:1053`), with `adapter.JudgeRounds` (`internal/adapter/adapter.go:68`). T-054 (done, D-079 §5) gives sf-judge-tests a `## Earlier rounds` part with every earlier tests verdict's findings (`internal/brief/earlier.go`, `Engine.Earlier`), and `steps/judge-tests.md:45-57` already tells the judge to mark each earlier finding fixed, still standing or wrongly raised. `steps/judge-owner.md:122-140` already handles "the tests judge failed it in <n> rounds". What is not there yet is the owner judge's choice to split or park the item.

## Findings

- 3 scope in and out, Scope and Why: the item claims as new what T-055 and T-054 shipped (counting fail rounds on the branch, routing to the owner judge, earlier findings in the tests judge's brief), and its Why says the next tests judge "starts from scratch", which no longer holds. Rewrite Scope's In to name only what is left (the owner judge's options when a judge's rounds run out: build again with notes, re-plan, split, park). Move counting, routing, the limit field and the earlier-findings brief to Out, citing T-055, T-054 and D-079. Update the Why to match.
- 1 testable from outside, AC-5: `refute_limit` duplicates the shipped adapter field `judge_rounds`, which already does this (2 sends on the second round, 0 never does). Drop AC-5, or restate it against `judge_rounds` only if it adds a case T-055's tests do not cover.
- 1 testable from outside, AC-4: `factory brief <ID> --step judge-tests` already prints earlier verdicts under `## Earlier rounds`, and the step already tells the judge to check each earlier finding first. In the judge's verdict, `## Earlier findings` is the table heading, not a brief part. As written, AC-4 either passes on main with no change or asks for a second heading that duplicates the first. Drop AC-4.
- 4 no open call, AC-1: T-055 counts rounds by distinct reviewed shas (`Engine.rounds`, consecutive fails since the last pass or owner verdict). AC-1 counts commits that add `tests.md` with `verdict: fail`, and AC-2 says it ignores fails the base holds. These rules disagree for a rerun at the same sha and for fail, pass, fail. Either drop AC-1 and AC-2 as already covered by T-055's AC-2, or record in Notes a draft decision that supersedes T-055's counting rule, with its reason.
- 1 testable from outside, AC-3: the remaining new outcome needs a reachable criterion. For example: "`factory brief <ID> --step judge-owner` for an item whose note reads 'the tests judge failed it in <n> rounds' names four options: build again with notes, re-plan (plan edit), split (new items filed with `factory new item`), or park (`status: parked`). After an owner verdict that parks it, `factory state <ID>` reads `parked`." Keep "its `person` verdict reads `needs-person`" only if it differs from what `roundsRoute` already does.
- 4 no open call, Notes: the draft decision "default limit is 3" is already T-055's `DefaultJudgeRounds`. Replace it with the open calls the reduced item does raise: when the owner judge should split rather than re-plan, and what a split leaves on the original item's branch (its status, and whether its verdicts stay). Draft each as a decision (agent's choice).
