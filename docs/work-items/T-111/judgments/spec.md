---
judge: spec
verdict: owner
sha: c2952e433f5761a17720324354972619f8bac391
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | one gate script, three adapter lines, one conformance test, one decision |
| 3 scope in and out | no | Scope: a `make` target cannot exit the code |
| 4 no open call | no | Notes: the owner question; D-117 not answered |
| 5 within the vision | no | `docs/vision.md`, Out of scope, "Stopping for a human" |

Owner case: D-005 §3 case 1, a change to the vision's scope. The item's own owner question, "should a pull request that changes the checks wait for you to merge it?", is unanswered, and the whole item rests on it. The vision says only D-054 §2's cases and a `[tried]` criterion wait on a person, and that a try waits after the merge, not before it; this item adds a wait before the merge.

What it would cost, counted for this verdict on `origin/main`'s first-parent merges (all merges, filings and decisions included): with the widened `checks:` list, 84 of the last 380 changed one of those paths, and 21 of the last 100. That is about 1 in 5.

Recommendation: yes, as the item gives it, for the `checks:` paths only, recorded as a decision that says why this repository takes the wait. If 1 in 5 is too many, narrow which paths hand over rather than drop the item: `tools/process/` holds most of the conformance tests, and ordinary items add to it. The findings below need fixing in the same rewrite.

## Findings

- 4 no open call, Notes: the owner question is open (D-005 §3 case 1); replace it with the answer and its reasons as a draft decision, giving the count above, so the build does not start by asking what it costs.
- 5 within the vision, Scope: `docs/vision.md`'s Out of scope lists what waits on a person and this wait is not on it; if the answer is yes, add to Scope that the build amends that line for this repository's `checks:` pull requests, in the commit that adds the decision.
- 4 no open call, Notes: D-117 (accepted) lists "Drafting the pull request on a check change: that is a gate (D-001). The judge's finding is the route" under "Not taken", which is what this item does, and the item does not cite it; have the draft decision name D-117, say why the call changes (the hand-off is the repository's own gate exit, D-151, not the engine's), and supersede that part.
- 3 scope in and out, Scope: "`commands.gate` becomes a target that runs `make check` and then exits the `gate_owner_exit` code" cannot work, since `make` exits 2 for any failing recipe (a recipe with `exit 3` gives `make` exit 2), and setting `gate_owner_exit: 2` would hand every red gate to the owner as well; say instead that `commands.gate` is a script run directly, e.g. `sh tools/gate/gate.sh`, which runs `make check`, and that `checks:` names the script's directory.
- 1 testable from outside, AC-1: a test that only reads the adapter cannot show that the gate command exits the code when the branch changes a `checks:` path, and no criterion covers a failing check or an untouched list; split it, e.g. "AC-1 Run in a fixture repository, the command this repository's adapter names as `commands.gate` exits its `gate_owner_exit` when `make check` passes and the branch changes a `checks:` path against its merge-base with the base, exits 0 when it passes and the branch changes none, and exits another non-zero code when `make check` fails, whatever the branch changes" and "AC-2 This repository's adapter sets `gate_owner_exit`, and its `checks:` also names `tools/smoke/`, `tools/stage/`, `go.mod`, `.github/` and the gate script's directory", with today's AC-2 becoming AC-3.
