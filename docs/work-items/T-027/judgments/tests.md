---
judge: tests
verdict: pass
sha: 45294c6f927fa78b0cfb3199e4ebea057172c8c9
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:1533` TestPR "T-027 AC-1: …" (real binary, temp repo with D-001 modified, D-002 added, D-003 deleted, a CRLF decision, a non-.md file and a decision outside the dir; gh body and forge-none shipped.md, second run adds no commit) | `ok github.com/GermanDZ/software-factory/cmd/factory 13.109s` (run -run 'TestPR/T-027'); evidence: pass, On base red (fails), no Decisions section |
| AC-2 | `cmd/factory/ship_test.go:1597` TestPR "T-027 AC-2: …" (none changed, none declared, one-file form, a failed diff stable across runs) | same run: ok; evidence: pass, On base red (fails) |
| AC-3 | `cmd/factory/ship_test.go:1662` TestPR "T-027 AC-3: …" (proposed listed first apart, accepted after, no-status apart; gh log has `pr create` without `--draft`, stdout says `(ready)`) | same run: ok; evidence: pass, On base red (fails) |
| smoke | `make smoke` | `smoke: pass` (exit 0) |

Each test drives the built binary over a temp git repository and asserts on the body `factory pr` wrote (the fake gh's `--body-file`, or `shipped.md` on the pushed branch); every criterion is red on the base with a failed assertion. The diff adds D-046 and edits no decision; scenario 17, the development view, gotchas and `steps/ship.md` (with its regenerated skill) describe the section; `go test ./steps ./tools/process` is ok. The item reads `in-progress`.

## Findings

- no findings
