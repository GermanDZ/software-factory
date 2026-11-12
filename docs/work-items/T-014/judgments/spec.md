---
judge: spec
verdict: fail
sha: d2a909c1f22a8bc4dcb68f82cf19f65ea05505c8
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Scope |
| 4 no open call | no | Scope "Retries", Notes, AC-3 |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-3: "the step's result shows the model turns spent only on the session" names no output a test can read (`runner.Result` has no turns, and `Entry.Turns` already counts only the session); rewrite as "the run log entry's `turns` and `cost_usd` are the session's alone, and each tool run appears with its name, seconds and result in the entry's `tools` list" (or whichever shape the item records, see the log finding below).
- 1 testable from outside, AC-2: "reported with the tool's error" does not say where; rewrite as "the run log entry's `error` and `factory step`'s output name the failing tool and its error, and the tools after it do not run".
- 4 no open call, AC-1 and Scope: what happens when a before tool fails is not said (does the session start, is an entry logged, what is the outcome); D-007 §5 says only that the list stops; add an AC: "a failing before tool stops the list, no session starts, and the step is reported with the tool's error and a log entry with outcome stuck and zero turns" (or the call the plan prefers), drafted in Notes.
- 4 no open call, Scope "Retries re-run the after tools once the session has moved on": "moved on" is undefined, and it is open whether an after tool's failure (e.g. a red gate) makes the runner resume the session with the tool's error in the retry prompt, or ends the step; state the rule in Notes (e.g. "after each attempt the after tools run; a failing one leaves the outcome to the state, and when that is retry the retry prompt carries the tool's error") and add an AC for it.
- 4 no open call, AC-3: whether tool runs are their own run-log lines or a list inside the step's entry is not decided; separate lines with `attempt` would change `factory log`'s step and retry counts (`internal/runner/report.go` counts entries by attempt); record the shape in Notes, e.g. "a `tools` list on the step's entry, so the report's counts are unchanged".
- 3 scope in and out, Scope: it does not say whether the repository's own steps change: which of `steps/*.md` gain `before:`/`after:` (plan and judge-spec claim in their bodies, ship runs gate, evidence and pr inside a fix loop at `steps/ship.md:26-76`), whether their bodies lose those paragraphs, and what the hand-run skill shows (D-007 §2: "the skill rendered for a session by hand shows the same commands"); add a Scope line naming the steps changed (or "no step's frontmatter changes in this item"), and note that ship's gate-then-fix loop cannot simply move gate to `after:`.
- 1 testable from outside, Scope "validated against the registry": no criterion says what a user sees for an unknown tool name in a step's `before:`/`after:`; add an AC such as "a step listing an unknown tool fails `go test ./steps` (and so `make check`) naming the step and the tool".
