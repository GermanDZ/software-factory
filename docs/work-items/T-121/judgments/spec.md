---
judge: spec
verdict: fail
sha: 5bba0a57bd9b87cc69c1ffdf050161e3f8dda638
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2; AC-1 holds: it reads the adapter and the document, as `tools/process/readfirst_test.go` already does |
| 2 one session's worth | yes | one test, one decision and the entries of three sections over 12 KB moved or removed; "Planning" and "Reading the forge" already fit |
| 3 scope in and out | yes | Scope names the five sections and the three things that can happen to an entry; the architecture views are out |
| 4 no open call | no | Scope's second way out for an entry: a bug or a chore has no plan to name the section it moved to |
| 5 within the vision | yes | the budget is this repository's own test and the engine gains no check (D-001); falling cost is a success measure |

## Findings

- 1 testable from outside, AC-2: the result depends on which ready feature the person picks, not on this item's work. A brief also copies the item and every decision it cites: of the last 15 plan briefs in the run log (50 to 69 KB), 6 would still be over 34 KB with "The engine reads git, not your checkout" cut from 34.5 KB to 12 KB. The part this item controls is also reachable by a test on the branch, so the `[tried]` mark fails (D-085): `readFirstBytes` in `tools/process/readfirst_test.go` already sums a step's `read_first` entries from the working tree. Rewrite it without the mark, for example: "AC-2 A test in `tools/process` fails when the `docs/gotchas.md` sections the adapter's `read_first` names for `plan` total more than 15,000 bytes (35,447 on 2026-12-28), and passes on this tree." If the whole brief is still worth a try, compare the same item's plan brief before and after the merge, at least 20 KB smaller, and not against the median.
- 4 no open call, Scope: "moves to a section a plan names only when the change touches that area" leaves out the sessions with no plan. `.claude/factory.yml` sets `skip_plan_kinds: [bug, chore]`, so an entry moved out of "Writing tests" or "Working in this checkout" reaches no bug or chore build unless something names its new section. Add a draft decision to the Notes saying how those sessions find it; the smallest is one line at the top of each budgeted section naming the sections split from it and when to read each, counted in the 12 KB. The item's `reads` field is the other existing way, but then say who fills it.

## Notes for the rewrite, not findings

1. The sizes in Why are from 2026-12-09. On 2026-12-28 `docs/gotchas.md` is 128,193 bytes; "The engine reads git, not your checkout" is 34,555, "Writing tests" 36,470, "Working in this checkout" 17,162, "Reading the forge" 3,813 and "Planning" 892.
2. "12 KB" can be read as 12,000 or 12,288 bytes. Giving AC-1's budget in bytes settles it.
