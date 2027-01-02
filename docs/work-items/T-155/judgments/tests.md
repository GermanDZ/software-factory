---
judge: tests
verdict: pass
sha: fe336c684ab4da9fa29cada9d073b0fee0e1d83d
step_hash: 5def8a236b95
release: v0.4.2-0.20270102102815-368fac1ea929
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | none, `[tried]` | waiting for a try; the mark is right: whether My tasks was enough for the owner is out of a test's reach |
| AC-2 | none, `[tried]` | waiting for a try; the mark is right: whether one list for two repositories was worth having is the owner's to say |
| smoke | `make smoke` | `smoke: pass` |
| `tools/process` | `go test -count=1 ./tools/process` | ok, with the scenario file changed |

## Checked in the diff

| Rule | Holds | Where |
|------|-------|-------|
| decisions appended, none edited | yes | the diff touches no decision |
| the item's scope | yes | `docs/bridge.md` names T-155 AC-1 in place of the week, and has the section on adding a repository; no code changed |
| the new section agrees with the code | yes | configuration read once, and name, key and dashboard each unique (`internal/bridge/config.go`); archived projects count for the key (`internal/bridge/kaneo.go:234`); priority and parking need only `accounts` (`internal/bridge/act.go:25`), comments and requests need `relay_from` (`internal/bridge/talk.go:238`), `start` needs `relay_from` (`internal/bridge/config.go:116`) |
| other docs | yes | `docs/architecture/scenarios/T-151.md:25` follows the record `docs/work-items/T-151/tried/AC-5.md` on the base |
| status | yes | `in-progress`, with both tries open |

## Findings

- no findings
