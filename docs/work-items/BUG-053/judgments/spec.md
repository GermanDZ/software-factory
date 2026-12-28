---
judge: spec
verdict: pass
sha: b1da707640354262fa86c0609104402022939398
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is the check's outcome in two set-up conditions, both reachable through `Proxy.Listen` on the real `Start` and `stop`: a held duplicate of the descriptor (pass) and a listener whose `Close` does nothing (fail); the subject is a test, so its pass or fail is the outside |
| 2 one session's worth | yes | one test file, `internal/sandbox/proxy_test.go`, and a line in `docs/gotchas.md` |
| 3 scope in and out | yes | Scope takes the check and its reproduction, and leaves out `Proxy` and other tests that dial a closed port |
| 4 no open call | yes | Notes draft both calls: check the listener and not the port; no retry, sleep or removal of `t.Parallel()` |
| 5 within the vision | yes | a repair to this repository's own test; the engine gains no check, gate or grade |

## Notes for the build

The code citations check out at the claim: the dial at `internal/sandbox/proxy_test.go:121-126`, the `Listen` seam at `internal/sandbox/proxy.go:24-25`, and `stop` calling `l.Close()` before it returns. The item's measurements were not re-run here.

The reproduction should show that a dial still succeeds while the duplicate is held; without that, the first half of AC-1 could pass with no duplicate in place.

In the second half the wrapper leaves a real listener open, and the proxy's accept loop still runs on it: the test closes the underlying listener itself when it ends.

`tools/process/benchmarks_test.go:182` also dials a port after a stop, but the listener there belongs to a server in another process, so a fork of the test process holds no copy of it. It is not the same check, and `tools/process/` is a `checks:` path, so changing it would leave the pull request to the owner.
