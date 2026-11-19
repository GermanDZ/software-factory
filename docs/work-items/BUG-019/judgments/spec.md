---
judge: spec
verdict: fail
sha: 9eec64dd4635bd2916db2781f16755ed61d0c01a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-3 (`forge: none` under `merge: self`); AC-4 ("leaves a draft pull request") |
| 5 within the vision | yes | |

The earlier verdict's findings are fixed: AC-2 names the two strings that must go and the outcome that replaces them, AC-3 states an outcome, and the Notes draft what an unfinished item does under `merge: self`, with AC-4 for its wording. Every criterion can be reached through `factory brief` and `go test ./steps`. `steps/ship.md` can branch on `{{.MergeBy}}` and `{{.Forge}}` (`internal/brief/brief.go:575`), so the step text alone can carry AC-1 and AC-4. The merge sentence itself is `mergeRule` in `internal/brief/brief.go:585`, not `steps/ship.md`, so a build that keeps the Scope's "only `steps/ship.md`" puts the new rule beside step 7 rather than in `mergeRule`.

## Findings

- Important: 4 no open call, AC-3 and Scope "Not changed: ... the `merge: owner` and `forge: none` flows": with `forge: none` and `merge: self` the session merges too, by fast-forwarding the base (`mergeRule`, `internal/brief/brief.go:588`). It has the same step 5 "If the item is finished" before it, so it can fast-forward an item that reads `in-progress`, and once the branch is in the base it stops claiming the item (BUG-006): the same bug. AC-3 as written forbids the `status: done` merge rule there, and nothing says why that adapter is left out, so a later session will reopen it. Smallest rewrite: either widen AC-1 and AC-4 to "`merge: self` (with a forge, or with `forge: none`, whose merge is a fast-forward of the base)" and narrow AC-3 to "Under `merge: owner`, with or without a forge", or keep the scope and add a Notes line, as a draft decision (agent's choice), saying why `forge: none` with `merge: self` keeps merging before `done`.
- Important: 4 no open call, AC-4 "leaves a draft pull request": `factory pr` sets the draft flag only from the gate, the smoke, the tests judge and the evidence rows (`internal/tools/pr.go:109`), and turns an open draft back to ready when they are green (`internal/tools/forge.go:192`). A criterion the session finds unmet while those are green therefore gets a ready pull request, and the Scope leaves `factory pr` unchanged, so nothing says how the session leaves a draft. Smallest rewrite: record the means in the Notes' third draft decision and in AC-4, for example "runs `factory pr`, then `gh pr ready --undo <number>`, and puts the reason under `## Not checked` in ship-notes.md before `factory pr`"; or drop "draft" from AC-4 and the Notes and say the pull request stays open and unmerged with the reason in its body.
