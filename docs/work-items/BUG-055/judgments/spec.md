---
judge: spec
verdict: pass
sha: ca6bc7dbe2d1ac3fa9522b5628f13f2d2c28704e
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 (a session started or not, a line printed or not), AC-4 (a directory gone or kept) and AC-5 (`/api/state`'s running list and timeline) are each reached with a live `sleep` and a back-dated line or directory; AC-1 and AC-4 also hold the live run's side |
| 2 one session's worth | yes | one test of a pid against a time, used at `alive`'s two callers (`internal/runner/start.go:44`, `internal/runner/tmp.go:111`), which the hold, the step and the dashboard (`internal/dashboard/view.go:210`) already go through; `leaveHeld` for a done item; one decision and the named docs |
| 3 scope in and out | yes | Scope, In and Out (no lock file or heartbeat, no rewriting of old lines, two clones or machines, the read-to-append window, staticcheck's cache) |
| 4 no open call | yes | Notes draft each call: the rule superseding D-194 §2 and D-241 §3's sweep, the minute's slack, an unreadable start time counting as the run, the modification time, how to read a start time on macOS and Linux, a done item only not reported |
| 5 within the vision | yes | the runner, the run log and the local dashboard are in scope; no check, gate or adapter field added (D-001) |
