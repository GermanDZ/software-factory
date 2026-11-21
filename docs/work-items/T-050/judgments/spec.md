---
judge: spec
verdict: pass
sha: e0a8a7103f43d2f6bdb64441d304bce98504bd48
step_hash: 39a04210de02
release: v0.1.1-0.20261121080111-59480fa4d646
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-6 are `factory status`/`state`/`brief` output on fixture repositories; AC-3 is `factory pr`'s body; AC-4 is `factory log --outcomes`'s output; AC-5 is an exit code and message |
| 2 one session's worth | yes | adapter field and its check, routing for two judges, the pull request body, the outcomes columns; a plan can stage routing (AC-1, AC-2, AC-5, AC-6) apart from reporting (AC-3, AC-4) |
| 3 scope in and out | yes | Scope names the four parts in, and the owner judge and a rule for leaving observe mode out; the questions judge is out through Notes and AC-5 |
| 4 no open call | yes | the earlier findings are answered: the observable set (Notes, AC-5), the observed spec judge (Notes, AC-2), and which merges count and which verdict (Notes, AC-4); an observed spec `owner` verdict routes as a pass by the title's "every verdict routes as a pass" |
| 5 within the vision | yes | no gate added; the engine still only reads verdicts and routes on them (D-001, D-005) |

## Findings

No finding stands. For the plan, not the item: the spec verdict is pinned to the item file's blob (D-036 §3), and `factory done` edits the item's `status:` at ship, so AC-3's spec section has to read the verdict from before that edit or say what it prints once the verdict is stale.
