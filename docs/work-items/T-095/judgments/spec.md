---
judge: spec
verdict: pass
sha: 6ec72df99f913d1d18a77616992f39659397b357
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 read what a stub `claude` records, a push's exit and the refs of two bare origins. AC-2 was tried by hand on a `make stage` stage: with `remote.origin.pushurl` from the environment at a missing path `../factory claim T-1` exits 1 and leaves no branch, at the stage's `origin.git` it exits 0 and `feat/T-1-greet-prints-the-time-of-day` is there. AC-4 is `[tried]` with the command and what to read: a paid walk by a real model after the merge, its testable part held by AC-2 |
| 2 one session's worth | yes | one change to the walk session's environment, its tests, a decision and the view |
| 3 scope in and out | yes | In: the walk's push URL and the view; Out: other sessions' lock, `make stage`, the plugin (T-094, done) |
| 4 no open call | yes | Notes draft the push URL over dropping the lock, the `<stage>/origin.git` path with `nowhere.git` when it is missing, and the title |
| 5 within the vision | yes | M4's study of a product in a controlled stage; no session reaches the forge |

## Findings

None that fails a point. For the build:

The item's line numbers in `internal/runner/runner.go` are out of date. The lock is now built by `environ.Locked` (`internal/environ/locked.go`), called from `Runner.lockedEnv` (`internal/runner/runner.go:2074`) and also by the gate and the evidence (`tools.lockedEnv`, D-202), whose push URL stays `nowhere.git`.

The decision should name D-148 beside D-096: D-148 carries over D-147 §5, which says the push lock refuses a push to the staged origin inside a walk, and this item changes that.

The title also names `factory file`, which no criterion runs. It pushes from a child process with the same inherited environment as AC-2's claim, so AC-1 and AC-2 cover the cause; the build may add it to the walk's test.
