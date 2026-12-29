---
judge: tests
verdict: pass
sha: a5d682d4ebf4bea6cd8d3f7863ecf16d616e8352
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1, duplicate held: the check passes | `internal/sandbox/proxy_test.go:163` | pass at a5d682d; runs the real `Proxy.Start` and `stop` on a real socket. It also dials the port after `stop` and fails if the dial is refused, so the duplicate is shown to hold the port open: the base's check, that same dial, would have reported the proxy as listening |
| AC-1, listener left open: the check fails | `internal/sandbox/proxy_test.go:184` | pass at a5d682d; a listener whose `Close` does nothing makes `checkStop` return "still listens after stop", so a `stop` that did not close would turn `TestProxyStop` red, which calls the same `checkStop` |
| smoke | `make smoke` | `smoke: pass` |

| Point | Reading |
|-------|---------|
| On base: green | Not a finding. The branch changes no code outside the test file (`internal/sandbox/proxy.go` is untouched), and the evidence lays that file, `checkStop` included, over the base. The proxy closing its listener is behaviour the base already had, as the item says; what was wrong was the base's dial, and the first subtest's own dial shows it succeeding after `stop` |
| Mutants: 0/0 | The branch changes no non-test Go line, so there was nothing to mutate |
| Repeated run | `go test -race -count=100 -run 'TestProxyStop\|TestFindAndProbe' ./internal/sandbox` printed `ok`; by itself this proves little, the held duplicate is the reproduction |
| Decisions | D-255 is new, accepted by the owner judge, and matches the code; no accepted decision is edited |
| Docs | the gotcha the item asks for is added; the architecture views do not name `TestProxyStop` |
| Item status | `in-progress`, no more than the tests show |

## Findings

- no findings
