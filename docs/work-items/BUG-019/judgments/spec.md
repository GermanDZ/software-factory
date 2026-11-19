---
judge: spec
verdict: fail
sha: 9e513f323f2608437b9b7a4ca580bdf11b609145
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | Scope ("left as an open pull request ... for the owner") |
| 5 within the vision | yes | |

AC-1 and AC-4 can be reached through `factory brief` and `go test ./steps`. `steps/ship.md` can branch on `{{.MergeBy}}` (`internal/brief/brief.go` Ctx sets `MergeBy`), so the step-text-only scope can carry AC-1 without touching the engine.

## Findings

- Important: 1 testable from outside, AC-2: "prints no wording that makes `done` wait on that try" names no string a test can check, so a test cannot tell a pass from a fail. Today the brief prints two such lines: step 5's "If the item is finished, run `factory done`" and the step's judgment line, rendered under "What good looks like": "The item's status tells the truth: done only when every criterion is met." Smallest rewrite: name the outcome. For example, "`factory brief <ID>` for an item at `verified` prints neither 'done only when every criterion is met' nor 'If the item is finished'. Its step and its 'What good looks like' say that done needs every criterion not marked `[tried]` to be met, and that an open `[tried]` criterion ships open (D-085)." Then add the judgment line (`steps/ship.md` frontmatter) to Scope's Changes.
- Important: 1 testable from outside, AC-3: "as at the base, apart from AC-2's sentence" stops being exact once AC-2 also changes step 5's wording and the judgment line, so a test cannot tell which differences are allowed. Smallest rewrite: "...prints the ship step as at the base apart from AC-2's wording (step 5 and the judgment line)". Better, state the outcome: under `merge: owner` and with `forge: none`, the brief holds none of AC-1's new wording.
- Important: 4 no open call, Scope: "an item it judges not finished is left as an open pull request (or a draft) for the owner, not merged". Under D-054 the owner is out of the loop, and D-071 §4 makes every `factory run` spend one ship session on an open pull request that reads `shipped`, next `sf-ship`. Nothing records whether that repeat is accepted, or whether the unfinished item should go back to `built` or `needs-owner` instead. Smallest rewrite: add a Notes line, as a draft decision (agent's choice), saying what an unfinished item does under `merge: self`. For example: a criterion other than `[tried]` that is not met is fixed in the session, or the session commits nothing that reads `done`, leaves a draft and says why; the cost is one ship session per run until a person or a fix closes it. If the step's text must say this, add an AC for that wording.
