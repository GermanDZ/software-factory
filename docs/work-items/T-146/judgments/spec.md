---
judge: spec
verdict: pass
sha: 4f3b847d6aa6ab5a0320e2784ccd2c5d337d25ee
step_hash: 95d10e9d3084
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 read `runs.jsonl` after `factory step` with a fake `claude` printing a stream, and `factory log`'s output and exit; AC-4 reads `report.json` |
| 2 one session's worth | yes | one field read from the stream and written on the runner's lines, one field in the evaluation's case result, two passages of the logical view |
| 3 scope in and out | yes | Scope names the run log line, `tools/judgeeval`'s report and the views; Not in scope names pinning, verdict files, `factory log`'s table, the other reports, old lines and the paid comparison |
| 4 no open call | yes | Notes draft the field's name and meaning (`model_id` beside `model`), its source (the `init` event) and no fallback; where the evaluation reads it is left to the plan, with the clone's run log named as the likely place |
| 5 within the vision | yes | the run log is in scope; the id is recorded and nothing is graded or gated on it |

## Findings

None.

Notes for the plan, not findings:

1. The item's last note is wrong on one fact: `tools/judgeeval/main.go:303` takes a case's model from `factory brief --json`, not from the verdict's frontmatter. It is the alias either way, and AC-4 is unaffected. `logCost` (`tools/judgeeval/main.go:517`) already reads the clone's run log.
2. A session that times out or crashes can print its `init` event and no result. AC-1 is worded on what the stream says, so its line should hold the id too, though Scope says "from a session's result"; `resultJSON` (`internal/runner/runner.go:119`) reads only the last result event.
3. One stream can hold more than one `init` event (`20261219-192724.545905000-BUG-050-ship.jsonl` in this clone holds two, both the same model). "Started on" in AC-1 and AC-2 means the first.
