---
judge: spec
verdict: pass
sha: 8a8bac9966c833161812ea32dde29ca85c7a2282
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are exit codes of the adapter's gate command in a fixture repository; AC-3 is read from the adapter; AC-4 is `[tried]`, on live pull requests after the merge, with how to try it |
| 2 one session's worth | yes | one script, the adapter's lines, two pinned tests and the fixture test, one decision, the doc lines Scope names |
| 3 scope in and out | yes | Scope: no engine change, no other repository, no merge rubric |
| 4 no open call | yes | the owner question is answered in `judgments/owner.md` and drafted in Notes, with D-117 and D-054 §6 superseded in part |
| 5 within the vision | yes | the wait before the merge is new to `docs/vision.md`'s "Stopping for a human"; the owner judge took the call (D-054 §2) and Scope has the build amend that line with the decision |

The five findings of the earlier verdict are answered in the item. Checked against the code: the engine compares only the exit code and the adapter's command (`state.OwnerExit`), `merge` declines such an item (`internal/tools/merge.go:66-68`), and `gate` fetches and merges the base before it runs the command, so `origin/main` is current when the script is read from it. The cost in Notes was counted again and agrees: 85 of 382 first-parent merges, 21 of the last 100. The command form in Notes (`git show` into `sh -c`) was read, not run; AC-1 and AC-2 cover it.

## Findings

None.
