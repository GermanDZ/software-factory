---
judge: spec
verdict: fail
sha: 5cb643fb28974de7e2224125e1534aface59d675
step_hash: 39a04210de02
release: v0.1.1-0.20261120201953-a5c0a13273ca
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 (spec judge has none), AC-4 |
| 2 one session's worth | yes | five criteria over the adapter, state routing, `factory pr` and `factory log --outcomes`; a plan can stage them |
| 3 scope in and out | no | Scope vs Notes: the spec judge |
| 4 no open call | no | AC-3, Notes draft decision |
| 5 within the vision | yes | no gate added; the engine still only reads verdicts (D-001, D-005) |

## Findings

- 1 testable from outside / 3 scope, AC-1 and AC-2: the Notes' draft decision says the spec judge can be observed too, and Scope's "the routing of an observed judge's verdict" covers it, but every criterion names only `tests`; nothing says what an observed spec `fail` does (today `unready`, next `sf-revise-item`, D-036 §5) or where its findings go. Add a criterion: "With `observe: [spec]`, an item with a current spec `fail` reads `ready` or `claimed` with its usual next (`sf-plan` or `sf-build`), and its findings are not in the `sf-revise-item` or any other brief", and say in AC-2 where an observed spec verdict's findings appear (for example the same `## Observed judge: spec` section in `factory pr`'s body); or move the spec judge to Out and edit the Notes to match.
- 1 testable from outside / 4 no open call, AC-4: the Notes say "AC-4's error covers the owner judge", but `owner` and `questions` are both in `adapter.KnownJudges` (internal/adapter/adapter.go:355) and run by default, so as written `observe: [owner]` or `observe: [questions]` passes AC-4; the draft decision (only tests and spec can be observed) is reached by no criterion. Rewrite AC-4 to: "`factory status` given an adapter whose `observe:` names a judge other than `tests` or `spec`, or one the adapter's `judges:` does not run, exits non-zero naming it."
- 4 no open call, AC-3: it does not say which merged items count for an observed judge: every merged item that judge has a verdict for, or only those merged while the adapter observed it (read from the adapter at the merge commit, or from the verdict's own record). A judge observed after a period of enforcing would otherwise mix verdicts that routed with verdicts that did not, which is the comparison the item exists to make. Make the call in AC-3 (smallest: "for each judge the adapter at the merge commit observed") or draft it in Notes as an agent's-choice decision, and say what counts as the verdict when several were written (the one current at the branch's head at merge).
