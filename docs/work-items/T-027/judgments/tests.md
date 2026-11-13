---
judge: tests
verdict: pass
sha: 5e7b7f94de8698db854d8ae599319a072bf2c0d7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:1533` TestPR "T-027 AC-1: …" (built binary over a temp repo: D-001 modified, D-002 added, D-003 deleted, a CRLF decision, a non-.md file in the directory and a decision-shaped file outside it; the fake gh's body, then forge none's `shipped.md` on the pushed branch, and a second run adds no commit) | `ok github.com/GermanDZ/software-factory/cmd/factory 14.160s` (`-run 'TestPR/T-027'`); evidence: pass; On base: red (fails), `ship_test.go:1578: the body has no Decisions section` |
| AC-2 | `cmd/factory/ship_test.go:1597` TestPR "T-027 AC-2: …" (none changed, none declared, one-file form, a diff git cannot make kept the same across runs) | same run: ok; evidence: pass; On base: red (fails), `ship_test.go:1620` and `:1651` |
| AC-3 | `cmd/factory/ship_test.go:1662` TestPR "T-027 AC-3: …" (proposed listed first apart, accepted after, no-status line apart; gh log has `pr create` without `--draft`; stdout says `(ready)`) | same run: ok; evidence: pass; On base: red (fails), `ship_test.go:1679` |
| smoke | `make smoke` | `smoke: pass` (exit 0); gate.md's `## Smoke` at e8f018c: pass |

Re-judged after the merge of origin/main at e8f018c, which made the verdict at 45294c6 stale. Its only change against a clean `git merge-tree` of its parents is in `docs/architecture/scenarios.md`: the Guarantees paragraph, where the resolution keeps T-027's "The Decisions section is a list for the owner" sentence and T-025's `gate --base` wording. Nothing in code differs from a clean merge. `go test -count=1 ./...` is ok for every package at the head. Each test runs the built binary and asserts on the body `factory pr` wrote. Each criterion fails on the base with a failed assertion, not a build error. The diff adds D-046 and edits no existing decision. Scenario 17, the development view, gotchas and `steps/ship.md` (with its regenerated skill) describe the section.

## Findings

- no findings
