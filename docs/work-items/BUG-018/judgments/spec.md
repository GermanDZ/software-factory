---
judge: spec
verdict: pass
sha: 762dfcf8a8ce21d54e842747e2c4c85c2d5e406a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a `go test -race` run's result; AC-2 is the progress output and the returned error of a fake before or after tool |
| 2 one session's worth | yes | one wrapper in `runTools` (`internal/runner/runner.go:525`) plus a test |
| 3 scope in and out | yes | Scope names what changes, what does not (tools run, `ToolRun`, D-047 §1, the `tail`) and leaves `-race` in the gate out |
| 4 no open call | yes | where to fix it is drafted as an agent's-choice decision in Notes; `-race` in `make test` is out of scope with a recommendation to file it separately |
| 5 within the vision | yes | an engine correctness fix inside M2, nothing in `docs/vision.md`'s out-of-scope list |

## Notes for the build

The `grep` the Notes ask for already turns up one more shared writer: `internal/tools/gate.go:108-109` passes `io.MultiWriter(env.Stdout, &buf)` and `io.MultiWriter(env.Stderr, &buf)`, so the gate's two copy goroutines both write `buf`, and `env.Stdout` and `env.Stderr` too when they are the same writer. The item's Notes already cover fixing it the same way and naming it in the ship notes.
