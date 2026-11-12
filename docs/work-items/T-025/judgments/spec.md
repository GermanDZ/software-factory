---
judge: spec
verdict: fail
sha: 5e08793ecd4b7f9dee20d3dfb2c9eebc3f3a6304
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-3 |
| 2 one session's worth | yes | a gate in a scratch tree (`scratchTree`, onbase.go), the status post (`github.postStatus`, forge.go) and one history walk; a plan can split it into two stages if needed |
| 3 scope in and out | no | Notes, smoke |
| 4 no open call | no | AC-3 and Notes, first bullet |
| 5 within the vision | yes | a tool that reports (D-019 §4, D-029 §3); no schedule or trigger in the engine; no state derived from it |

## Findings

- 4 no open call, AC-3 and Notes, first bullet: the Notes leave it to the plan to "confirm" that reading `factory/gate` statuses keeps D-022 §2's line "or drop AC-3", so a criterion depends on a call nobody has made and the plan could remove it. Make the call in the item: add a Notes line saying a tool may read statuses for its own printed report, because D-022 §2 forbids only `Engine.Of` (state) from reading them and no state or next step comes from this output (agent's choice, drafted for the build's decision). Then delete "or drop AC-3 for the tip's own first-parent merge".
- 1 testable from outside, AC-3: the walk back to "the newest commit that carries a factory/gate success" has no limit, and "or says that none does" does not say whether the merges are still listed then. On this repository no base commit carries the status yet, so the first run would ask the forge about every first-parent commit in history. Add a limit and the output for each case, for example: "walks back at most N first-parent commits (N the plan's call, printed); names each merge since the newest success, or, when none of those N carries one, lists the N and says no green tip was found within them".
- 1 testable from outside, AC-1: "the base's tip" does not say whether it is the remote's tip after a fetch (as `factory gate <ID>` does, gate.go: "gate fetches its remote") or the local remote-tracking ref as it is. A fetch also moves `refs/remotes/<remote>/*`, which a test of "changes no branch" could count as a change. "In a scratch worktree" is how it is done, not what the user sees. Rewrite as: "factory gate --base fetches the base's remote and runs the adapter's gate command at the fetched tip; afterwards every local branch, the checkout's HEAD and files, and `git worktree list` are as they were (remote-tracking refs move only by the fetch); it prints the command, the sha, pass or fail and the last lines of output, and exits 0 on pass and 1 on fail" (or say the exit code is passed through, if that is meant).
- 3 scope in and out, Notes, last bullet: the smoke command now exists (T-018 is done, gate.go runs `commands.smoke` after the gate), and the note says it "runs here", but neither Scope nor a criterion includes it, and whether a failing smoke turns the status red is not said. Either move it into Scope with what the output and the status show for a smoke result (for example: printed after the gate; the status follows the gate command alone, as `factory gate <ID>`'s exit does), or put it under "Not in scope".
