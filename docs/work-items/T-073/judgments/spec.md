---
judge: spec
verdict: fail
sha: d7ee57fa1b97a5ab8fed496be6e8a0b4cd642934
step_hash: 39a04210de02
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2 (`make smoke` passing with the variables set is reachable by running the script) |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope (the previous verdict's title, Why and AC-2 findings are fixed) |
| 4 no open call | no | Notes |
| 5 within the vision | yes | |

## Findings

- 4 no open call, Notes: the draft decision rests on a false fact. It says `cmd/factory/gatetest` "already runs `smoke.sh`", but no Go test anywhere runs `tools/smoke/smoke.sh` (grep for `tools/smoke` in `*.go` finds nothing); gatetest runs a fixture script, `ci/smoke.sh`, that it writes into a temporary repository (cmd/factory/gatetest/gate_test.go:470-475). So the build would have to reopen where the test goes and how it finds the real script. Rewrite the Note to say what is true and settle the call, for example: "Draft decision (agent's choice): the test is a new Go test, in a package of its own under `tools/smoke` (or in `cmd/factory/gatetest`, naming which), that runs `sh tools/smoke/smoke.sh` from the repository root with the variables of AC-1 and AC-2 set; no test runs the real smoke script today, so it is the first, and `make test` (not `make test-fast` if it lands in gatetest) runs it."
