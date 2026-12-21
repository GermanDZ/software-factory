---
judge: spec
verdict: fail
sha: 6df3a700bebfa39eb5290375f1ffe19a39407e4f
step_hash: 95d10e9d3084
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 reach `make test-churn`'s output, `tools/churn`'s test, the fixture's object store and a helper started twice; AC-5 is `[tried]` with how to try it |
| 2 one session's worth | yes | Notes split it into five stages a plan can take one at a time |
| 3 scope in and out | yes | Scope's Changes and Not in scope |
| 4 no open call | no | AC-4, Scope's third change, `cmd/factory/binary_test.go:20` |
| 5 within the vision | yes | only tests and test-only packages change |

## Findings

- 4 no open call, AC-4 and Scope ("shared by every command-test package and every test that builds it today"): `cmd/factory/binary_test.go:20` builds with `-ldflags -X main.version=v9.9.9-t064`, and `TestBinary` asserts that stamp (T-064 AC-3, and T-039 AC-1's release is the binary's own stamp), so it cannot run the one unstamped binary the run shares without changing what it asserts, which Scope's Not in scope forbids ("each test proves what it proved before"); the item leaves the build to choose between keeping that build, stamping the shared binary with a fixed version, or something else. Smallest rewrite: drop `cmd/factory/binary_test.go:20` from AC-4's base list and from Scope's "every test that builds it today", and add to Notes a draft decision (agent's choice) that the stamped build in `binary_test.go` stays its own, one `go build` per run, since its stamp is what it tests; or, if the shared binary is to carry a stamp, name it there and say how `TestBinary` keeps proving that `factory version` prints the stamp the binary was built with.
