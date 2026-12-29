---
judge: tests
verdict: pass
sha: 452e4e3ee3e9ac8229bf103a327d089db10a0bf3
step_hash: 5def8a236b95
release: v0.4.2-0.20261229144027-5eb0b1b89a69
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `cmd/factory/statustest/emptyparts_test.go:43` | pass; on base red by its assertion; mutants 6/8. Reads the text and `--json` of `factory brief` on a temp clone; the part is compared with the whole sentence |
| AC-2 | `cmd/factory/statustest/emptyparts_test.go:99` | pass; on base red by its assertion; mutants 6/8. Order, the missing file left out and each size against the committed bytes are asserted |
| AC-3 | `cmd/factory/statustest/emptyparts_test.go:170` | pass; on base red by its assertion; mutants 6/8. Both no citation and a citation of a missing file; `read_first` is `[]`, not null |
| AC-4 [tried] | none | waiting for a try; the mark holds, since it needs a real walk session, and what the brief prints is covered by AC-1 to AC-3 |
| smoke | `make smoke` | smoke: pass |

The mutants column runs all changed lines against each criterion's file, so the three rows share one count.

Also run at the head: `go test -count=1 ./internal/brief` ok, `go test -count=1 ./tools/process` ok (the views, the quoted scenario tests and the conformance checks).

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new file is in `statustest`, its new helper is `emptyPartsBrief`, both top-level tests call `t.Parallel()` first and change no process state |
| R-7 | held: item, plan and cited files are read through the engine at the item's ref; both sentences sit under `wants(st, key)` and are closed with `mark`; the tests check the parts tile the text; the logical view is updated |

## Documents

| Document | Holds |
|----------|-------|
| D-268 | new, accepted by the owner judge, and names the part of D-027 it supersedes; no accepted decision was edited |
| Views, scenario 2, process.md, gotchas.md | updated with the change |
| Item status | `in-progress`, no more than the tests show |

## Findings

- Nit: internal/brief/brief.go:307: the plan step's own two sentences ("the files the item cites", "The adapter and the item name no file to read first.") are asserted by no test, only its list is; assert them in the `--step plan` case of cmd/factory/statustest/emptyparts_test.go
- Nit: docs/work-items/T-098.md:14: AC-4 asks the walk to show the brief naming the files to read first, but the unchanged seed's items cite none, so the walk can show only the sentence saying so; D-268 and ship-notes.md record this, and the person trying it should read them first or the criterion be reworded
