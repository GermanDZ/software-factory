---
judge: spec
verdict: fail
sha: fc95ba0a5dcfaf86ecfc7a42ec9e0189f49a6e86
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-4 |
| 2 one session's worth | yes | step text, brief data and tests; a plan can stage them |
| 3 scope in and out | yes | `## Scope` names what is in and out |
| 4 no open call | no | AC-3, Notes (the superseded rule) |
| 5 within the vision | yes | the judge grades and the engine only reads `verdict:` (vision "Out of scope", D-001, D-005) |

## Findings

- 4 no open call, AC-3: "a `Nit` or `Pre-existing` finding goes under the item's `## Not checked`" leaves open who writes it there. The tests judge may change only its verdict file (D-017 §6, `steps/judge-tests.md`: "Change nothing else"), and `## Not checked` lives in `ship-notes.md`, which the build and the ship write. Rewrite AC-3 to say who does it, for example: "a `Nit` or `Pre-existing` finding stays in the verdict, and the ship brief tells the session to copy it under `ship-notes.md`'s `## Not checked`". If the judge is meant to write `ship-notes.md`, record that as a draft decision in the Notes, since it partly supersedes D-017 §6.
- 1 testable from outside, AC-4: this already holds at the base. `internal/state/state.go:746-748` routes any current `verdict: pass` to `verified`, next `sf-ship`, whatever is in the body, and its note carries no finding lines, so no build brief lists them. A test of AC-4 would pass on the base, and the tests judge's rubric makes that a finding. The smallest fix is to mark it as kept base behaviour, as AC-5 is ("…routes the item as a pass, as at the base: …"), and to drop "The engine's reading of a verdict, only so far as AC-4 and AC-5 need" from Scope, or to say that neither AC needs an engine change. The other fix is to replace AC-4 with an outcome the change creates, such as the ship brief telling the session to carry a passing verdict's `Nit` and `Pre-existing` lines under `## Not checked`.
- 1 testable from outside, AC-2: "to record under `## Not checked` that a finding an earlier round left with a reason is not raised again unless the code it names changed" can be read as a note to write into Not checked, or as an instruction not to raise such a finding again. A test of the brief's text cannot tell which one is meant. Split it into two outcomes the brief prints: (a) the brief tells sf-ac-reviewer and `/code-review` not to raise again a finding an earlier round left under `## Not checked` with a reason, unless a commit since that round changed the file it names; (b) the brief tells the session to list each earlier finding it leaves under `## Not checked` with its reason.
- 4 no open call, Notes ("Partly supersedes…"): no decision states the rule "the verdict is fail exactly when a finding stands". It exists only in `steps/judge-tests.md` (its `judgment:` and its body). D-017 §3 says only that the judge writes pass or fail, and D-021 is about the gate, evidence and pr tools. Replace "The plan names which one (likely D-017 or D-021) and supersedes it in part" with a sentence saying the rule lives only in the step file. The new decision that defines the severities (the first draft in the Notes) then replaces the rule there and needs to supersede no decision.
