---
judge: spec
verdict: owner
sha: d850f4eec44d803e15da555ad601cf4614061ab2
step_hash: 39a04210de02
release: v0.2.1-0.20261130195052-2fda2f79fb7a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 (the two-step run's `--max`); AC-1 to AC-4 otherwise reach a command's output, a fixture's refs and worktrees, a file a script appends to and the run log; AC-5 is `[tried]` on this repository's own clone, which no fixture holds |
| 2 one session's worth | yes | a plan can stage it: `factory sweep` (AC-1, AC-2), then the adapter's `commands.sweep` in `factory run`'s round and this repository's adapter (AC-3, AC-4), with the views |
| 3 scope in and out | no | Scope's Changes and AC-1, AC-5: origin `docs/<ID>-file` branches |
| 4 no open call | no | Notes' owner question (origin deletion); AC-2 (a partly kept item) |
| 5 within the vision | yes | the sweep is an opt-in command of the adapter and a deterministic tool; it grades nothing and adds no gate (D-001, D-007, D-018) |

## Findings

- owner, D-005 §3 case 3 (an action that cannot be undone or that reaches outside the repository), Notes' "Owner question" and AC-1: `factory sweep` runs `git push origin --delete` on the item's origin branch, and AC-1 requires it (`origin branch` on the `swept` line). The item cannot be built until that is answered. The item's recommendation is yes, on three conditions: the item reads `done` on the base, the branch tip is an ancestor of the base, and the adapter names `sweep:`. Each condition is checkable, and every deleted commit is already in the base, so the branch can be pushed again from it. The owner (or `sf-judge-owner` under D-054 §2) answers yes or no. The item then records the answer in its Notes, or as a decision, in place of the question. On a no, AC-1 drops `origin branch` and AC-5 drops its `git ls-remote` clause.
- 1 testable from outside, AC-3: "a run that takes two steps leaves three (one per round, the last round's included)" names no `--max`, and the sentence before it uses `--max 2`. `Run` loops `for steps < max` (`internal/runner/runner.go:673`), so under `--max 2` a run that takes two steps ends without a third round and leaves two lines, not three. State the limit: "`factory run --max 3` in a fixture where two steps are ready and then nothing leaves three lines". Or keep `--max 2` and say it leaves two lines.
- 3 scope in and out, Scope's Changes and AC-1: the sweep removes only a *local* `docs/<ID>-file` branch, but this repository's origin still holds `docs/BUG-024-file` and `docs/T-085-file` after their merges (`git branch -r`). AC-5's "no longer lists their item branches" does not say whether those origin branches go. Say which: add "and its origin `docs/<ID>-file` branch when its tip is an ancestor of the base" to Changes, AC-1's line and AC-5. Or list origin filing branches under "Does not change", with the reason.
- 4 no open call, AC-2: it does not say what happens to the *other* parts of an item when one part is kept. Take a worktree with an uncommitted change: its branch is checked out there, so git cannot delete it, but the origin branch and the `docs/<ID>-file` branch could still go. The criterion does not say whether the sweep removes the parts it can and prints both a `swept` and a `kept` line, or keeps the whole item. Draft the rule in Notes (e.g. "an item is swept whole or kept whole; one `kept T-1: <reason>` line names the first reason") and make AC-2's expected output match it.
