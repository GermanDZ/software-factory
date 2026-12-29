---
judge: spec
verdict: pass
sha: c9b1c630f2a35d3f5a77ccefcf28a83314c110df
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: each is a failure of `go test ./tools/process` naming the package and import, which a test reaches by running the check over a view and an import set that disagree; both also say they pass on the tree |
| 2 one session's worth | yes | one table in `docs/architecture/development-view.md`'s `Package dependencies`, one parser and one `go list` comparison in `tools/process`; no Go import changes |
| 3 scope in and out | yes | Scope names the table, the test and the invariants row; Out names test-only imports, the standard library and `yaml.v3`, and the read-only-commands row |
| 4 no open call | yes | Notes draft the three calls (list in the view as a table, both directions fail, test imports out) and the D-117 decision the `tools/process/` change needs |
| 5 within the vision | yes | a repository test on this repository's own architecture; the engine gains no check or gate (D-001) |

## Notes for the plan or build

Read at the branch's base: the drift the Why cites still holds. `go list` shows `environ` imported by `state`, `tools`, `runner`, `outcome` and `cli`, `dashboard` imported by `cli`, `runner` importing ten packages of the module, and the mermaid graph has neither `environ` nor `dashboard`. The line numbers have moved since the item was filed: the invariants row is now `docs/architecture/development-view.md:248` and the dependency prose is at `:127` (which already says `items` imports `gitcat`); the row still reads `adapter`, `items` and `steps` import nothing. `go list ./...` also lists packages with no engine role (`docs/work-items/T-063/bin`, `tools/*`, `cmd/factory/*test`, `internal/gitfixture`); "every package of the module" covers them, so their rows go in the table too.
