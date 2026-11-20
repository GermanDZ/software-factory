---
judge: spec
verdict: fail
sha: ce7725ce20a04bc164ce65d53e6e0203b22ea47d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | one helper shared with `adoptGate`, two callers (`tools.Claim`, `Runner.worktree`), all through `tools.Worktree` |
| 3 scope in and out | yes | Scope: Changes / Not changed |
| 4 no open call | no | AC-4, Notes 3 |
| 5 within the vision | yes | vision §Runs sessions: a session in the item's own worktree |

## Findings

- 1 testable from outside, AC-4: "the claim or step exits non-zero … and the run log records the failure" gives `factory claim` an outcome it has no way to reach: the run log (`runs.jsonl`) is written only by the runner (`internal/runner/runner.go`; `internal/tools` writes none), so a test of a bare `factory claim` cannot find the record, and a builder is left to choose between adding a run log to claim and leaving the clause untested. Rewrite: split AC-4 into one criterion per command: "AC-4 when `commands.worktree` exits non-zero, `factory claim <ID>` exits non-zero naming the command and its output's last lines, and leaves no worktree or local branch for the item; a second claim runs the command again in a new worktree" and "AC-6 when it exits non-zero in a step (`factory step <ID>`), no session is started, the step exits non-zero naming the command, and the run log's line for the step has outcome stuck with the command's line and exit; the next step on the item runs the command again".
- 4 no open call, Notes 3: the note says the run log "carries the command line and exit, not the output's full text", but the runner already logs a failed tool's error text as a stuck outcome's error (process view, the "runs.jsonl outcome stuck, 0 turns, the tool's error" path), and the error the item asks for holds the output's last lines, so as written the tail lands in the log anyway. Rewrite: say which one holds. Either "the run log's error holds the command line, exit and the same last lines shown" or "the run log's error holds the command line and exit only; the last lines go to stderr alone", and carry that into the AC-6 wording above.
